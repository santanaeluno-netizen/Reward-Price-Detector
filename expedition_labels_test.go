package main

import (
	"context"
	"image"
	"strings"
	"testing"
)

func TestExpeditionVariableRewards(t *testing.T) {
	prices := emptyPrices(defaultLeague)
	// Even stray entries with apparently useful prices cannot supply missing information.
	for _, name := range []string{"Skyfall (Level 20)", "Skill: Skyfall", "Uncut Skill Gem (Level 20)", "Uncut Support Gem", "Uncut Spirit Gem (Level 19)", "Verisium Pile", "Verisium", "Random Currency"} {
		prices.add(testExpPage("Expedition", name, 2))
	}
	for _, tc := range []struct{ label, reason string }{
		{"Skill: Skyfall", "nivel"}, {"Uncut Skill Gem", "nivel"}, {"Uncut Support Gem", "nivel"}, {"Uncut Spirit Gem", "nivel"},
		{"Verisium Pile", "Cantidad"}, {"5x Random Currency", "5 monedas"},
	} {
		item := scanLabel(tc.label)
		result := expeditionResult{rows: []rewardRow{{item: item}}}
		q := rewardPrice(item, prices, stamp)
		if item.Review || item.Level != 0 || !result.recognized(emptyPrices(defaultLeague)) || q.Total != "s/d" || q.Quoted || q.Maximum || !strings.Contains(q.Detail, tc.reason) || exactReward(item, prices).Name != "" {
			t.Errorf("%s: %+v %+v", tc.label, item, q)
		}
	}
	named := scanLabel("Skill Level 20: Skyfall")
	if q := rewardPrice(named, prices, stamp); q.Total != "2 div" || agree(named, scanLabel("Skill: Skyfall")) {
		t.Fatal(named, q)
	}
}

func TestExpeditionMissingMultiplier(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testExpPage("Currency", "Chaos Orb", .001))
	for _, s := range []string{"Chaos Orb", "1@x Chaos Orb", "Ix Chaos Orb |", "0x Chaos Orb", "2O x Chaos Orb", "3x", "Skill: 20 Skyfall", "Skill: Level 20 Skyfall", "1x Uncut Spirit Gem", "1x Uncut Skill Gem (Level 2", "2x Support: Healing Runes", "1x Thaumaturgic Flux (Level 2@)", "Unique Two Hand", "Unique Boots i"} {
		item := scanLabel(s)
		if !item.Review || rewardPrice(item, p, stamp).Quoted {
			t.Errorf("accepted %q: %+v", s, item)
		}
	}
	for _, s := range []string{"10x Chaos Orb", "10 × Chaos Orb", "10x Chaos Orb,"} {
		item := scanLabel(s)
		if item.Review || item.Count != 10 || rewardPrice(item, p, stamp).Total != "2,1 ex" {
			t.Error(item)
		}
	}
	if agree(scanLabel("10x Chaos Orb"), scanLabel("1x Chaos Orb")) {
		t.Error("different stack sizes agreed")
	}
}

// The dark strip sits just outside the text. A combination with many
// runes moves its label below the tiles. All positions are generated.
func TestExpeditionNarrowGutter(t *testing.T) {
	names := []string{"1x Ancient Rune of Dueling", "3x Perfect Exalted Orb", "Skill: Skyfall", "2x Gemcutter's Prism", "5x Random Currency", "1x Thaumaturgic Flux (Level 20)", "Unique Two Hand Mace"}
	c := create(1140, 670, 1)
	c.box(0, 0, 1140, 670, ink)
	top := 48
	for i, s := range names {
		height, tiles := 48, 3
		if i == 1 || i == 5 {
			height, tiles = 84, 7
		}
		c.box(40, top, 538, height-3, 0xe2ceb4)
		for j := 0; j < tiles; j++ {
			c.box(46+45*j, top+5, 38, 36, 0x674d38)
			c.box(48+45*j, top+7, 34, 32, 0xd8c9a2)
			c.t(55+45*j, top+30, 22, ink, false, "#")
		}
		c.text(570, top+height-17, 18, ink, false, s, 488, 'r')
		top += height
	}
	c.box(577, 48, 3, top-48, 0x433123)
	frame := pixels(c.m)
	area, _ := expCorners(image.Pt(40, 48), image.Pt(578, top), frame.Width, frame.Height)
	var scanner localReader
	defer scanner.reset()
	v, err := scanner.scan(readRequest{ctx: context.Background(), im: frame, area: area})
	if err != nil || len(v.rows) != len(names) {
		t.Fatal(err, len(v.rows))
	}
	for i, name := range names {
		if !agree(parseReward(name), v.rows[i].item) {
			t.Errorf("want %q, got %+v", name, v.rows[i].item)
		}
	}
}
