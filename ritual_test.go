package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"
)

var stamp = time.Date(2026, time.December, 18, 19, 0, 0, 0, time.UTC)

func testMarket(lines ...Line) CachedPage {
	v := CachedPage{League: defaultLeague, Checked: stamp}
	v.Page.Lines = lines
	v.Page.Core.Primary = "divine"
	v.Page.Core.Rates = map[string]float64{"exalted": 210}
	return v
}
func ex(v float64) Line {
	return Line{Name: "Control", BaseType: "Belt", PrimaryValue: v, ListingCount: 22}
}
func TestCatalog(t *testing.T) {
	e, err := loadIndex()
	if err != nil || e.Unique != 519 || e.Omens != 39 || len(e.bySize) < 9 {
		t.Fatal(err, e)
	}
	for k, tt := range e.bySize {
		for _, v := range tt {
			if v.Name == "" || v.V.Inv <= 0 || len(v.V.Bytes) < 100 {
				t.Fatal(k, v.Name)
			}
		}
	}
}
func TestSharedArtAbstain(t *testing.T) {
	e, _ := loadIndex()
	var a, b Signature
	for _, r := range e.bySize[Size{2, 3}] {
		if r.Name == "Elysium" {
			a = r
		}
		if r.Name == "Requiem" {
			b = r
		}
	}
	if similarity(a.V, b.V) < .9999 {
		t.Fatal("shared-art fixture missing")
	}
	if accept(Hit{W: 2, H: 3, Score: 1, Gap: 0, Corners: 2, Name: a.Name}) {
		t.Fatal("tied icons")
	}
}
func TestNoise(t *testing.T) {
	e, _ := loadIndex()
	p := Pixels{800, 720, make([]byte, 800*720*4)}
	if g, _ := e.locate(p); g.Step != 0 {
		t.Fatal(g)
	}
	if len(e.detect(p, Grid{10, 10, 60})) > 0 {
		t.Fatal("empty board")
	}
	for i := range p.Data {
		p.Data[i] = byte(i*31 + i/17)
	}
	if g, _ := e.locate(p); g.Step != 0 {
		t.Fatal(g)
	}
	if len(e.detect(p, Grid{10, 10, 60})) > 0 {
		t.Fatal("texture without items")
	}
}
func TestManual(t *testing.T) {
	g, er := fromCorners(image.Pt(38, 27), image.Pt(878, 727), 2560, 1440)
	if er != nil || g.Step != 70 || g.box(11, 9, 1, 1).Max != image.Pt(878, 727) {
		t.Fatal(g)
	}
	for _, b := range []image.Point{{38, 25}, {712, 450}, {2674, 790}, {26, 25}} {
		if _, er := fromCorners(image.Pt(38, 27), b, 2560, 1440); er == nil {
			t.Fatal("accepted bad corners", b)
		}
	}
	out := fixSettings(Settings{ScreenW: 600, ScreenH: 600, Grid: g, Hot: 80, Timer: -1})
	if out.Grid.Step != 0 || out.Timer != 0 || out.Hot != 0 {
		t.Fatal(out)
	}
}
func TestOrdinaryQuotation(t *testing.T) {
	p := emptyPrices(defaultLeague)
	a := ex(42)
	a.BaseType = "Runemastered Belt"
	b := ex(33)
	b.BaseType = "Runeforged Belt"
	c := ex(99)
	c.Corrupted = true
	p.add(testMarket(a, b, c, ex(.125)))
	q := p.Found["control"]
	if q.Ex != 26.25 || q.Div != .125 || q.Range || !q.Normal || q.Listings != 22 || q.price(true) != "26 ex" {
		t.Fatal(q)
	}
}
func TestUnknownOrCorrupt(t *testing.T) {
	bad := ex(2)
	bad.BaseType = ""
	zer := ex(3)
	zer.ListingCount = 0
	x := ex(1)
	x.Corrupted = true
	m := ex(8)
	m.Variant = "special"
	p := emptyPrices(defaultLeague)
	p.add(testMarket(x, zer, bad, ex(-5), m, ex(math.NaN())))
	if len(p.Found) > 0 {
		t.Fatal(p)
	}
}
func TestRangeNoMean(t *testing.T) {
	a, b := ex(1.5), ex(10)
	a.BaseType = "Ruby"
	b.BaseType = "Emerald"
	p := emptyPrices(defaultLeague)
	p.add(testMarket(a, b))
	q := p.Found["control"]
	if !q.Range || q.price(true) != "var." || q.price(false) != "1,5–10 div" {
		t.Fatal(q)
	}
}
func TestCrossLeague(t *testing.T) {
	p := emptyPrices("Standard")
	p.add(testMarket(ex(3)))
	if len(p.Found) != 0 {
		t.Fatal("mixed leagues")
	}
	if strings.Contains(categoryURL("HC Conquerors of Wraeclast", types[0]), " ") {
		t.Fatal("unescaped league")
	}
}
func TestUnknownRate(t *testing.T) {
	pg := testMarket(ex(.5))
	pg.Page.Core.Rates = nil
	p := emptyPrices(defaultLeague)
	p.add(pg)
	if p.Found["control"].price(true) != "0,5 div" {
		t.Fatal("invented exchange")
	}
	pg.Page.Core.Primary = "chaos"
	p = emptyPrices(defaultLeague)
	p.add(pg)
	if len(p.Found) > 0 {
		t.Fatal("invented unit")
	}
}
func TestProjection(t *testing.T) {
	hits := []Hit{{Name: "Control"}, {Name: "Control", Uncertain: true}, {Name: "Missing"}}
	p := emptyPrices(defaultLeague)
	p.add(testMarket(ex(2)))
	v := results(hits, p, stamp)
	if v[0].Short != "2 div" || v[1].Short != "?" || v[2].Short != "s/d" {
		t.Fatal(v)
	}
	if results(hits, p, stamp.Add(121*time.Minute))[0].Short != "s/d" {
		t.Fatal("stale price")
	}
	if results(hits, p, stamp.Add(-3*time.Minute))[0].Short != "s/d" {
		t.Fatal("future price")
	}
}
func TestDisplayContrast(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testMarket(ex(3)))
	g := Grid{100, 245, 53}
	s := fixSettings(Settings{})
	ov := drawOverlay(1920, 1080, g, results([]Hit{{X: 0, Y: 0, W: 2, H: 2, Name: "Control"}}, p, stamp), s, p, "")
	if ov.RGBAAt(50, 50).A != 0 || ov.RGBAAt(102, 247).A == 0 || ov.RGBAAt(118, 285).A != 0 {
		t.Fatal("overlay should remain transparent")
	}
	if drawHome(1.25, s, Status{}, p).Bounds().Dx() != 805 {
		t.Fatal("DPI")
	}
}

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}
func TestCacheAndRevalidation(t *testing.T) {
	n := network(t.TempDir())
	clock := stamp
	n.Now = func() time.Time { return clock }
	b, _ := json.Marshal(testMarket(ex(1)).Page)
	calls := 0
	n.Client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.Host != "poe.ninja" || r.Body != nil || r.Header.Get("Authorization") != "" || r.URL.Query().Get("league") != defaultLeague {
			t.Fatal("unsafe request")
		}
		calls++
		if r.Header.Get("If-None-Match") == "ritual" {
			return response(304, ""), nil
		}
		data := b
		if r.URL.Query().Get("type") == "Ritual" {
			data, _ = json.Marshal(testOmenMarket().Page)
		}
		if category := r.URL.Query().Get("type"); expCategory(category) {
			data, _ = json.Marshal(testExpPage(category, "Control "+category, 1).Page)
		}
		s := response(200, string(data))
		s.Header.Set("ETag", "ritual")
		return s, nil
	})
	ctx := context.Background()
	one := n.load(ctx, defaultLeague)
	two := n.load(ctx, defaultLeague)
	if calls != len(types) || one.Loaded != len(types) || two.Cached != len(types) {
		t.Fatal(calls, one.Loaded, two.Cached)
	}
	clock = stamp.Add(31 * time.Minute)
	third := n.load(ctx, defaultLeague)
	if calls != 2*len(types) || third.Oldest != clock || third.Failed > 0 {
		t.Fatal(third)
	}
	n.Wait = stamp.Add(6 * time.Hour)
	clock = stamp.Add(time.Hour * 2)
	if got := n.load(ctx, defaultLeague); !got.Stale || got.Cached != len(types) {
		t.Fatal(got)
	}
	clock = stamp.Add(time.Hour * 3)
	if got := n.load(ctx, defaultLeague); got.Loaded != 0 || len(got.Found) > 0 {
		t.Fatal("stale fallback")
	}
}
func TestRetryAfter(t *testing.T) {
	n := network(t.TempDir())
	n.Now = func() time.Time { return stamp }
	calls := 0
	n.Client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		d := response(429, "")
		d.Header.Set("Retry-After", "101")
		return d, nil
	})
	if p := n.load(context.Background(), defaultLeague); calls != 1 || p.Loaded != 0 || p.Failed != len(types) || n.Wait != stamp.Add(101*time.Second) {
		t.Fatal(calls, n.Wait)
	}
}
func TestFailClosed(t *testing.T) {
	n := network(t.TempDir())
	n.Client.Transport = fakeTransport(func(r *http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	if p := n.load(context.Background(), defaultLeague); p.Loaded != 0 || p.Failed != len(types) {
		t.Fatal(p)
	}
}
func TestPrivateByConstruction(t *testing.T) {
	b, _ := json.Marshal(fixSettings(Settings{League: "Standard"}))
	if strings.Contains(string(b), "Data") || strings.Contains(string(b), "Pixels") {
		t.Fatal(string(b))
	}
	if fmt.Sprint(normName(" Atziri’s Disdain ")) != "atziri's disdain" {
		t.Fatal("name normalization")
	}
}
