package main

import (
	"context"
	"image"
	"testing"
)

// The gaps before the first and last quantities are smaller than one
// of the internal word spaces. Reducing the blank-run threshold would
// lose the start of the reward, including its quantity.
func TestExpeditionCloseRuneTile(t *testing.T) {
	for _, width := range []int{330, 538, 660, 1076} {
		px := func(v int) int { return ir(float64(v*width) / 538) }
		c := create(width, px(230), 1)
		c.box(0, 0, width, px(230), 0xeaddbb)
		for i, gap := range []int{9, 18, 32, 10} {
			y := px(36 + i*50)
			// The vertical frame is longer than the tallest letter. A
			// real stack has a narrower first digit than the other glyphs.
			c.box(px(210)-px(gap)-px(36), y-px(18), px(36), px(36), 0x49372a)
			c.box(px(210), y-px(7), max(1, px(2)), px(14), 0x14130d)
			c.box(px(216), y-px(6), px(6), px(12), 0x14130d)
			for x := 233; x <= 513; x += 14 {
				c.box(px(x), y-px(7), px(6), px(14), 0x14130d)
			}
		}
		got := pixels(c.m).findBands(c.m.Bounds())
		if len(got) != 4 {
			t.Fatalf("width %d: %d rows", width, len(got))
		}
		for i, band := range got {
			if band.box.Min.X != px(210)-px(2) || band.box.Max.X < px(518) {
				t.Errorf("width %d, row %d: tile included or quantity clipped: %v", width, i+1, band.box)
			}
		}
	}
}

func TestRuneEdgeRequiresBothEndsAndPaper(t *testing.T) {
	for _, tc := range []struct {
		name            string
		top, height, bg int
		want            bool
	}{
		{"frame", 9, 33, 0xeaddbb, true},
		{"capital letter", 15, 19, 0xeaddbb, false},
		{"only above", 9, 19, 0xeaddbb, false},
		{"only below", 22, 19, 0xeaddbb, false},
		{"shadow", 9, 33, 0x756353, false},
	} {
		c := create(110, 55, 1)
		c.box(0, 0, 110, 55, tc.bg)
		c.box(22, tc.top, 1, tc.height, 0x453d36)
		if pixels(c.m).runeTileEdge(22, 25, 14, 2, 210) != tc.want {
			t.Error(tc.name)
		}
	}
}

// The original frame stays private. Pass a local path to run the complete
// OCR and matching check. Fixture quotes exercise association, not current prices.
func TestExpeditionThaneScreen(t *testing.T) {
	im := pixels(boardFile(t, "RPD_RUNE_SCREEN"))
	names := []string{"Thane Girt's Rune of Wildness", "Thane Grannell's Rune of Mastery", "Thane Leld's Rune of Spring", "Thane Myrk's Rune of Summer"}
	p := emptyPrices(defaultLeague)
	for i, n := range names {
		p.add(testExpPage("Runes", n, float64(i+1)/100))
	}
	var scanner localReader
	defer scanner.reset()
	for _, b := range []image.Rectangle{{}, image.Rect(46, 153, 706, 399), image.Rect(46, 211, 706, 340)} {
		area, _ := expCorners(b.Min, b.Max, 1265, 995)
		v, err := scanner.scan(readRequest{ctx: context.Background(), im: im, area: area})
		if err != nil || len(v.rows) != len(names) {
			t.Fatalf("area %v: %d rows, %v", b, len(v.rows), err)
		}
		for i, row := range v.rows {
			if !agree(row.item, parseReward("1x "+names[i])) || exactReward(row.item, p).Name != names[i] {
				t.Errorf("area %v, row %d: %q", b, i+1, row.item.Text)
			}
		}
		if direct, maxima, missing, review := v.counts(p, stamp); direct != 4 || maxima+missing+review != 0 {
			t.Errorf("area %v: %d direct, %d maxima, %d missing, %d uncertain", b, direct, maxima, missing, review)
		}
	}
}
