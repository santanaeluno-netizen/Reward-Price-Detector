package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
	"time"
)

// This table contains identities only. Never infer a drop from the market
// page alone: e.g. boss-only body armours also trade on UniqueArmours.
// See docs/unicos.md for sources, scope and maintenance.
//
//go:embed unique_pool.tsv
var uniquePoolTSV string

type equipmentPages uint8

const (
	armourPage equipmentPages = 1 << iota
	weaponPage
	accessoryPage
	allGear = armourPage | weaponPage | accessoryPage
)

var equipmentPage = map[string]equipmentPages{
	"UniqueArmours": armourPage, "UniqueWeapons": weaponPage, "UniqueAccessories": accessoryPage,
}

var slotPage = map[string]equipmentPages{
	"helmet": armourPage, "boots": armourPage, "gloves": armourPage, "body armour": armourPage,
	"shield": armourPage, "focus": armourPage, "quiver": armourPage,
	"bow": weaponPage, "crossbow": weaponPage, "spear": weaponPage, "sceptre": weaponPage,
	"one hand mace": weaponPage, "two hand mace": weaponPage, "quarterstaff": weaponPage,
	"staff": weaponPage, "wand": weaponPage, "sword": weaponPage, "talisman": weaponPage,
	"ring": accessoryPage, "amulet": accessoryPage, "belt": accessoryPage,
	"jewellery": accessoryPage, "global": allGear,
}

type uniqueCandidate struct {
	key, base, slot string
	uncertain       bool
}

var uniquePool = func() map[string][]uniqueCandidate {
	pool := make(map[string][]uniqueCandidate)
	for i, line := range strings.Split(strings.TrimSpace(uniquePoolTSV), "\n") {
		if i == 0 {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[3] != "reference" && f[3] != "uncertain" {
			continue // The repository test rejects invalid rows.
		}
		v := uniqueCandidate{normName(f[1]), normName(f[2]), normName(f[0]), strings.TrimSpace(f[3]) == "uncertain"}
		pool[v.slot] = append(pool[v.slot], v)
		if slotPage[v.slot] == accessoryPage {
			pool["jewellery"] = append(pool["jewellery"], v)
		}
		pool["global"] = append(pool["global"], v)
	}
	return pool
}()

// Accept complete recipe labels only. Do not treat an unread suffix as
// a global reward or mistake a gem, a quantity or a real name for a slot.
func uniqueSlot(v expReward) string {
	if v.Review || v.HasCount || v.Count != 1 || v.Level != 0 || v.Skill != "" {
		return ""
	}
	switch v.Key {
	case "rare unique item", "very rare unique item":
		return "global"
	case "unique body armor":
		return "body armour"
	case "unique jewelry":
		return "jewellery"
	}
	slot, ok := strings.CutPrefix(v.Key, "unique ")
	if !ok || slot == "global" || slotPage[slot] == 0 {
		return ""
	}
	return slot
}

// Compare only in a common unit. Divine prices are the primary quotes
// on the stash pages, whose Exalted conversions may differ slightly.
func higherQuote(q, best Quote, breakTies bool) (bool, bool) {
	if q.Name == "" {
		return false, true
	}
	if best.Name == "" {
		return true, true
	}
	a, b := q.Div, best.Div
	if a <= 0 || b <= 0 {
		a, b = q.Ex, best.Ex
		if a <= 0 || b <= 0 {
			return false, false
		}
	}
	return a > b || breakTies && a == b && (q.Listings > best.Listings || q.Listings == best.Listings && q.Name < best.Name), true
}

// A disputed drop source must never raise the primary maximum. Show it
// separately only when it exceeds the regular reference in the same slot.
func (p Prices) maxima(slot string, now time.Time) (best, uncertain Quote) {
	scope := slotPage[slot]
	if scope == 0 || p.Gear&scope != scope {
		return
	}
	var covered equipmentPages
	for _, item := range uniquePool[slot] {
		q, ok := p.Found[item.key]
		if !ok || q.Exchange || q.Range || q.Listings <= 0 || !q.valid(now) ||
			equipmentPage[q.Category] != slotPage[item.slot] ||
			normName(q.Name) != item.key || normName(q.Base) != item.base ||
			math.IsInf(q.Div, 0) || math.IsInf(q.Ex, 0) || math.IsNaN(q.Div) || math.IsNaN(q.Ex) {
			continue
		}
		target := &best
		if item.uncertain {
			target = &uncertain
		} else {
			covered |= slotPage[item.slot]
		}
		if wins, comparable := higherQuote(q, *target, true); !comparable {
			return Quote{}, Quote{}
		} else if wins {
			*target = q
		}
	}
	// A page can expire between two scans, even with its loaded bit set.
	if scope == allGear && covered != scope {
		return Quote{}, Quote{}
	}
	if wins, _ := higherQuote(uncertain, best, false); !wins {
		uncertain = Quote{}
	}
	return
}

func uniqueReference(v expReward, slot string, p Prices, now time.Time) expPrice {
	q, extra := p.maxima(slot, now)
	if q.Name == "" && p.Loading {
		return expPrice{Total: "…", Detail: "Cargando únicos de poe.ninja"}
	}
	r := expPrice{Total: "s/d", Detail: "Sin máximo de referencia"}
	if q.Name != "" {
		r.Maximum = true
		r.Title = "Máx. · " + q.Name
		r.Total = q.price(false)
		r.Detail = fmt.Sprintf("%s · %d anuncios", v.Label, q.Listings)
		if q.LowSupply {
			r.Detail = v.Label + " · poca oferta"
		}
		if slot == "global" {
			r.Title = "Máx. global · " + q.Name
			r.Detail = "Solo referencia de equipo · receta sin confirmar"
		}
	}
	if extra.Name != "" && slot != "global" && !q.LowSupply {
		r.Detail = "Sin confirmar · " + extra.Name + " (" + extra.price(true) + ")"
	}
	return r
}
