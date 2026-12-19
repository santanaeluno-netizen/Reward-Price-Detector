package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const ninja = "https://poe.ninja/poe2/api/economy/"
const freshness = 30 * time.Minute
const maxAge = 2 * time.Hour
const defaultLeague = "Conquerors of Wraeclast"

// Load the most common rewards first. Only the selected league and fixed
// category names are sent. Row names, quantities and captures stay local.
var types = []string{
	"Currency", "Expedition", "Verisium", "UncutGems", "LineageSupportGems", "Runes", "Ritual",
	"UniqueArmours", "UniqueWeapons", "UniqueAccessories", "UniqueJewels", "UniqueFlasks", "UniqueCharms", "UniqueSanctumRelics", "UniqueTablets",
	"Fragments", "Abyss", "Essences", "SoulCores", "Idols", "Delirium", "Breach", "Forgemarks", "PrecursorTablets",
}

// Numeric stash IDs and string exchange IDs occupy different namespaces.
// Only exchange IDs may be used to associate an Omen with its quote.
type lineID string

func (v *lineID) UnmarshalJSON(b []byte) error {
	*v = ""
	if len(b) == 0 || b[0] != '"' {
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	*v = lineID(s)
	return nil
}

type Line struct {
	ID                      lineID
	Name, BaseType, Variant string
	PrimaryValue            float64
	ListingCount            int
	Corrupted               bool
}
type ExchangeItem struct{ ID, Name, Category string }
type Page struct {
	Items []ExchangeItem
	Core  struct {
		Primary string
		Rates   map[string]float64
	}
	Lines []Line
}
type Quote struct {
	Category                           string
	Name, Base                         string
	Ex, Div                            float64
	Listings                           int
	Normal, LowSupply, Range, Exchange bool
	HighEx, HighDiv                    float64
	Checked                            time.Time
}
type Prices struct {
	League                 string
	Found                  map[string]Quote
	Gear                   equipmentPages
	Rewards                map[string]Quote
	Loaded, Cached, Failed int
	Oldest                 time.Time
	Stale, Loading         bool
}
type CachedPage struct {
	League, Category, ETag string
	Checked                time.Time
	Page                   Page
}
type Network struct {
	Dir    string
	Client *http.Client
	Wait   time.Time
	Now    func() time.Time
}

func network(dir string) *Network {
	return &Network{Dir: dir, Client: &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}, Now: time.Now}
}
func normName(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "’", "'"))
}
func decimal(v float64) string {
	d := 0
	if v < 1 {
		d = 2
	} else if v < 20 {
		d = 1
	}
	if v > 0 && v < .01 {
		return "<0,01"
	}
	s := strconv.FormatFloat(v, 'f', d, 64)
	if d > 0 {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return strings.Replace(s, ".", ",", 1)
}
func (q Quote) price(compact bool) string {
	a, b, cur := q.Ex, q.HighEx, " ex"
	if q.Div >= 1 || q.Ex <= 0 {
		a, b, cur = q.Div, q.HighDiv, " div"
	}
	if a <= 0 {
		return "s/d"
	}
	if q.Range {
		if compact {
			return "var."
		}
		return decimal(a) + "–" + decimal(b) + cur
	}
	if compact && a >= 1000 {
		return decimal(a/1000) + "k" + cur
	}
	if !compact && a >= 1 && a < 100 {
		precision := 1
		if a < 10 {
			precision = 2
		}
		s := strconv.FormatFloat(a, 'f', precision, 64)
		return strings.Replace(strings.TrimRight(strings.TrimRight(s, "0"), "."), ".", ",", 1) + cur
	}
	return decimal(a) + cur
}
func (q Quote) valid(t time.Time) bool {
	return q.Name != "" && (q.Ex > 0 || q.Div > 0) && !q.Checked.After(t.Add(time.Minute)) && t.Sub(q.Checked) < maxAge
}
func emptyPrices(id string) Prices {
	return Prices{League: id, Found: make(map[string]Quote), Rewards: make(map[string]Quote)}
}
func (p *Prices) add(c CachedPage) {
	if c.League != p.League {
		return
	}
	rewards := expCategory(c.Category)
	exchange := c.Category == "Ritual" || rewards
	rewards = rewards || c.Category == "PrecursorTablets"
	names := c.Page.exchangeNames(c.Category)
	index := p.Found
	if rewards {
		if p.Rewards == nil {
			p.Rewards = make(map[string]Quote)
		}
		index = p.Rewards
	}
	exotic := map[string]bool{}
	groups := map[string][]Quote{}
	for _, l := range c.Page.Lines {
		if exchange {
			l.Name = names[string(l.ID)]
			if l.Name == "" {
				continue
			}
			l.ListingCount = 0
			l.BaseType = "Intercambio"
		} else if isOmen(l.Name) {
			continue
		}
		key := normName(l.Name)
		if rewards {
			key = cleanReward(l.Name)
		}
		base := normName(l.BaseType)
		if c.Category == "PrecursorTablets" {
			if !strings.EqualFold(l.Variant, "Normal") || l.Corrupted {
				continue
			}
			l.Variant = ""
		}
		if l.Corrupted || l.Variant != "" || strings.HasPrefix(base, "runemastered ") || strings.HasPrefix(base, "runeforged ") {
			exotic[key] = true
			continue
		}
		if l.PrimaryValue <= 0 || (!exchange && l.ListingCount <= 0) || l.BaseType == "" || key == "" || math.IsInf(l.PrimaryValue, 0) || math.IsNaN(l.PrimaryValue) {
			continue
		}
		q := Quote{Category: c.Category, Name: l.Name, Base: l.BaseType, Listings: l.ListingCount, Exchange: exchange, LowSupply: !exchange && l.ListingCount < 5, Checked: c.Checked}
		switch strings.ToLower(c.Page.Core.Primary) {
		case "divine":
			q.Div = l.PrimaryValue
			if v := c.Page.Core.Rates["exalted"]; v > 0 {
				q.Ex = q.Div * v
			}
		case "exalted":
			q.Ex = l.PrimaryValue
			if v := c.Page.Core.Rates["divine"]; v > 0 {
				q.Div = q.Ex * v
			}
		default:
			continue
		}
		groups[key] = append(groups[key], q)
	}
	for key, group := range groups {
		if exchange && len(group) != 1 {
			continue
		}
		if c.Category == "Ritual" && !isOmen(group[0].Name) {
			p.Rewards[key] = group[0]
			continue
		}
		if old, ok := index[key]; ok {
			if rewards {
				index[key] = Quote{}
				continue
			}
			group = append(group, old)
		}
		q := group[0]
		q.HighEx = q.Ex
		q.HighDiv = q.Div
		q.Normal = exotic[key]
		for _, other := range group[1:] {
			q.Range = true
			q.Base = "Varias bases"
			q.Listings = 0
			q.Ex = min(q.Ex, other.Ex)
			q.Div = min(q.Div, other.Div)
			q.HighEx = max(q.HighEx, other.Ex, other.HighEx)
			q.HighDiv = max(q.HighDiv, other.Div, other.HighDiv)
		}
		index[key] = q
	}
	p.Gear |= equipmentPage[c.Category]
	p.Loaded++
	if p.Oldest.IsZero() || p.Oldest.After(c.Checked) {
		p.Oldest = c.Checked
	}
}
func (n *Network) get(ctx context.Context, part, etag string) ([]byte, string, bool, error) {
	if n.Now().Before(n.Wait) {
		return nil, "", false, errors.New("fuente en pausa")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", ninja+part, nil)
	if err != nil {
		return nil, "", false, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RewardPriceDetector/"+version+" (PoE2 Ritual and Expedition overlay)")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := n.Client.Do(req)
	if err != nil {
		return nil, "", false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 304 && etag != "" {
		return nil, etag, true, nil
	}
	if resp.StatusCode != 200 {
		if resp.StatusCode == 429 || resp.StatusCode == 403 || resp.StatusCode == 503 {
			n.Wait = n.Now().Add(time.Minute)
			raw := resp.Header.Get("Retry-After")
			if sec, err := strconv.Atoi(raw); err == nil && sec > 60 {
				n.Wait = n.Now().Add(time.Duration(sec) * time.Second)
			}
			if t, err := http.ParseTime(raw); err == nil && t.After(n.Wait) {
				n.Wait = t
			}
		}
		return nil, "", false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	const limit = 6 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(b) > limit {
		return nil, "", false, errors.New("respuesta incompleta o excesiva")
	}
	return b, resp.Header.Get("ETag"), false, nil
}
func putFile(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "ritual-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(v); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func getFile(path string, v any) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	return json.NewDecoder(io.LimitReader(f, 6<<20)).Decode(v) == nil
}
func (n *Network) leagues(ctx context.Context) []string {
	type Saved struct {
		Checked time.Time
		IDs     []string
	}
	path := filepath.Join(n.Dir, "ligas.json")
	var s Saved
	if !getFile(path, &s) || s.Checked.After(n.Now()) || n.Now().Sub(s.Checked) > 6*time.Hour {
		if b, _, _, err := n.get(ctx, "leagues", ""); err == nil {
			var raw []struct{ ID string }
			var list []string
			if json.Unmarshal(b, &raw) == nil {
				for _, v := range raw {
					if v.ID != "" && len(v.ID) <= 90 {
						list = append(list, v.ID)
					}
				}
			}
			if len(list) > 0 {
				s = Saved{n.Now(), list}
				putFile(path, s)
			}
		}
	}
	if len(s.IDs) > 0 {
		return s.IDs
	}
	return []string{defaultLeague, "HC " + defaultLeague, "Standard", "Hardcore"}
}

// Exchange rows carry an ID, not the name or the count of offers.
// Never use volume as a listing count or associate rows by position.
func expCategory(t string) bool {
	switch t {
	case "Currency", "Expedition", "UncutGems", "Runes", "Verisium", "LineageSupportGems", "Fragments", "Abyss", "Essences", "SoulCores", "Idols", "Delirium", "Breach", "Forgemarks":
		return true
	}
	return false
}
func validExchangeName(category, name string) bool {
	if category == "Ritual" {
		return isOmen(name) || strings.HasSuffix(normName(name), "'s saga")
	}
	return !isOmen(name)
}
func (p Page) exchangeNames(category string) map[string]string {
	m := map[string]string{}
	for _, v := range p.Items {
		if v.ID == "" {
			continue
		}
		compatible := category == v.Category
		switch category {
		case "Runes":
			compatible = compatible || v.Category == "Expedition"
		case "Currency":
			compatible = compatible || v.Category == "Vaal"
		case "Idols":
			compatible = compatible || v.Category == "Ritual" || v.Category == "Expedition"
		case "Fragments":
			compatible = compatible || v.Category == "Delirium" || v.Category == "Ritual"
		case "SoulCores":
			compatible = compatible || v.Category == "Vaal" || v.Category == "Ritual"
		}
		if _, seen := m[v.ID]; seen || !compatible || !validExchangeName(category, v.Name) {
			m[v.ID] = ""
			continue
		}
		m[v.ID] = v.Name
	}
	return m
}
func (p Page) usable(t string) bool {
	if len(p.Lines) == 0 || (p.Core.Primary != "exalted" && p.Core.Primary != "divine") {
		return false
	}
	if t == "Ritual" || expCategory(t) {
		m := p.exchangeNames(t)
		for _, v := range p.Lines {
			if m[string(v.ID)] != "" && v.PrimaryValue > 0 {
				return true
			}
		}
		return false
	}
	for _, v := range p.Lines {
		if v.Name != "" && v.BaseType != "" {
			return true
		}
	}
	return false
}
func categoryURL(league, t string) string {
	path := "stash/current/item/overview?league="
	if t == "Ritual" || expCategory(t) {
		path = "exchange/current/overview?league="
	}
	return path + strings.ReplaceAll(url.QueryEscape(league), "+", "%20") + "&type=" + url.QueryEscape(t)
}
func (n *Network) load(ctx context.Context, id string) Prices {
	return n.loadWithProgress(ctx, id, nil)
}
func (n *Network) loadWithProgress(ctx context.Context, id string, progress func(Prices)) Prices {
	p := emptyPrices(id)
	consecutive := 0
	for _, t := range types {
		if progress != nil && (t == "UniqueArmours" || t == "UniqueJewels") && p.Loaded > 0 {
			snapshot := p
			snapshot.Loading = true
			snapshot.Rewards = maps.Clone(p.Rewards)
			snapshot.Found = maps.Clone(p.Found)
			progress(snapshot)
		}
		file := filepath.Join(n.Dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(id+"|"+t))))
		var c CachedPage
		ok := getFile(file, &c) && c.League == id && c.Category == t && !c.Checked.After(n.Now()) && c.Page.usable(t)
		if !ok {
			c = CachedPage{League: id, Category: t}
		}
		if ok && n.Now().Sub(c.Checked) < freshness {
			p.Cached++
			p.add(c)
			continue
		}
		success := false
		if !n.Now().Before(n.Wait) && ctx.Err() == nil && consecutive < 3 {
			select {
			case <-ctx.Done():
			case <-time.After(400 * time.Millisecond):
			}
			b, tag, same, err := n.get(ctx, categoryURL(id, t), c.ETag)
			if err == nil {
				var page Page
				if same && ok {
					success = true
				} else if json.Unmarshal(b, &page) == nil && page.usable(t) {
					c.Page = page
					c.ETag = tag
					success = true
				}
			}
			if success {
				c.Checked = n.Now()
				putFile(file, c)
				consecutive = 0
			} else if err != nil {
				consecutive++
			}
		}
		if !success {
			p.Failed++
			if !ok || n.Now().Sub(c.Checked) >= maxAge {
				continue
			}
			p.Cached++
			p.Stale = true
		}
		p.add(c)
	}
	return p
}
