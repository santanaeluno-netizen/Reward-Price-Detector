package main

import (
	"fmt"
	"testing"
	"time"
)

func testExpPage(category, name string, value float64) CachedPage {
	c := testMarket(Line{ID: "r", PrimaryValue: value})
	c.Category = category
	c.Page.Items = []ExchangeItem{{"r", name, category}}
	return c
}
func TestExpeditionTotals(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testExpPage("Currency", "Orb of Annulment", .25))
	p.add(testExpPage("UncutGems", "Uncut Skill Gem (Level 20)", 3.15))
	p.add(testExpPage("Verisium", "Verisium", 1))
	for _, s := range []string{"2x Orb of Annulment", "2 × Orb of Annulment", "2X ORB OF ANNULMENT"} {
		v := rewardPrice(parseReward(s), p, stamp)
		if !v.Quoted || v.Total != "105 ex" || v.Detail != "2 × 52,5 ex c/u" {
			t.Fatal(s, v)
		}
	}
	for _, s := range []string{"0x Orb of Annulment", "2 Orb of Annulment", "2x Orb of Annulmen", "3x Perfect Orb of Annulment", "Skill Level 2O: Skyfall", "Skill Level 21: Skyfall", "Skill Level 19: Skyfall", "Support: Concussive Runes", "Uncut Spirit Gem (Level 20)", "Verisium Pile", "Uncut Skill Gem (Level 2)"} {
		v := rewardPrice(parseReward(s), p, stamp)
		if v.Quoted {
			t.Fatal(s, v)
		}
	}
	if v := rewardPrice(parseReward("Skill Level 20: Skyfall"), p, stamp); v.Total != "s/d" {
		t.Fatal(v)
	}
	if v := rewardPrice(parseReward("Uncut Skill Gem (Level 20)"), p, stamp); v.Total != "3,15 div" {
		t.Fatal(v)
	}
	if v := rewardPrice(parseReward("1x Orb of Annulment"), p, stamp.Add(2*time.Hour)); v.Quoted {
		t.Fatal(v)
	}
	if len(p.Found) != 0 {
		t.Fatal("Expedition rows leaked into Ritual")
	}
}
func TestExchangeIDsAndLeague(t *testing.T) {
	for _, bad := range []string{"other", "duplicate", "wrong category", "unknown id"} {
		p := emptyPrices(defaultLeague)
		c := testExpPage("Currency", "Chaos Orb", 1)
		switch bad {
		case "other":
			c.League = "Standard"
		case "duplicate":
			c.Page.Items = append(c.Page.Items, c.Page.Items[0])
		case "wrong category":
			c.Page.Items[0].Category = "UncutGems"
		case "unknown id":
			c.Page.Lines[0].ID = "unknown"
		}
		p.add(c)
		if len(p.Rewards) > 0 {
			t.Error(bad, p)
		}
	}
}

// Synthetic market fixtures test matching only. No offline prices ship in the program.
func TestNamedGemRequiresNameAndLevel(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testExpPage("UncutGems", "Uncut Skill Gem (Level 20)", 3))
	p.add(testExpPage("Expedition", "Thaumaturgic Flux (Level 20)", 4))
	p.add(testExpPage("Expedition", "Eternal March (Level 19)", 8))
	p.add(testExpPage("Expedition", "Repulsion", 10))
	p.add(testExpPage("LineageSupportGems", "Ahn's Citadel", 1))
	for _, name := range []string{"Conductive Runes", "Repulsion", "Eternal March", "Frostflame Nova", "Fragments of the Past", "Detonate Living"} {
		r := parseReward("Skill Level 20: " + name)
		if r.Label != name+" · N20" || r.Review || rewardPrice(r, p, stamp).Quoted {
			t.Fatal(r)
		}
	}
	for i, name := range []string{"Repulsion", "Eternal March"} {
		p.add(testExpPage("Expedition", name+" (Level 20)", float64(i+1)))
		if v := rewardPrice(parseReward("Skill Level 20: "+name), p, stamp); !v.Quoted || v.Total != fmt.Sprintf("%d div", i+1) {
			t.Fatal(name, v)
		}
	}
	for _, bad := range []string{"Skill Level 20: Repulsio", "Skill Level 19: Repulsion", "Skill Level 2O: Repulsion", "Skill: Repulsion", "Support: Repulsion", "Support: Concussive Runes", "Skill Level 20: Uncut Skill Gem", "Skill Level 20: Thaumaturgic Flux"} {
		if rewardPrice(parseReward(bad), p, stamp).Quoted {
			t.Fatal(bad)
		}
	}
	if v := rewardPrice(parseReward("Support: Ahn’s Citadel"), p, stamp); v.Total != "1 div" {
		t.Fatal(v)
	}
}
