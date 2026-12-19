package main

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"

	scale "golang.org/x/image/draw"
)

func TestExpeditionSettings(t *testing.T) {
	a, ok := expCorners(image.Pt(250, 80), image.Pt(750, 620), 1000, 800)
	if !ok || a.rect(2000, 1600) != image.Rect(500, 160, 1500, 1240) {
		t.Fatal(a)
	}
	if _, ok := expCorners(image.Pt(750, 80), image.Pt(250, 620), 1000, 800); ok {
		t.Fatal("reversed corners")
	}
	cfg := fixSettings(Settings{Hot: 1, ExpHot: -1, ExpArea: expBox{Left: -1}})
	if cfg.Hot != 1 || cfg.ExpHot != 0 || cfg.ExpArea != (expBox{}) {
		t.Fatal(cfg)
	}
	for _, e := range expCombos {
		for _, r := range combos {
			if e == r {
				t.Fatal("duplicate shortcuts")
			}
		}
	}
	for _, s := range []string{"3x Orb of Annulment", "Orb of Annulment", "2x Orb of Alchemy", "0x Orb of Annulment"} {
		if agree(parseReward("2x Orb of Annulment"), parseReward(s)) {
			t.Fatal(s)
		}
	}
	if agree(parseReward("Skill Level 20: Repulsion"), parseReward("Skill Level 70: Repulsion")) {
		t.Fatal("level confusion")
	}
	if agree(parseReward("Skill Level 20: Repulsion"), parseReward("Skill Level 19: Repulsion")) {
		t.Fatal("level confusion")
	}
}
func TestReaderOnPlainText(t *testing.T) {
	// Render a fresh test strip. Exercises the embedded model and the exact
	// production WebAssembly runtime on CI without any user or game files.
	c := create(470, 50, 1)
	c.box(0, 0, 470, 50, 0xdecdb2)
	c.t(14, 35, 29, 0x13110f, false, "2x Orb of Annulment")
	ctx := context.Background()
	r, err := openReader(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	item, err := r.vote(ctx, pixels(c.m), expBand{c.m.Bounds(), 205})
	if err != nil || item.Review || item.Count != 2 || item.Key != "orb of annulment" {
		t.Fatal(item, err)
	}
}
func TestExpeditionOverlaySides(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testExpPage("Currency", "Orb of Annulment", .25))
	for _, x := range []int{20, 700} {
		panel := image.Rect(x, 100, x+538, 650)
		v := expeditionResult{panel, []rewardRow{{expBand{image.Rect(x+150, 258, x+520, 282), 130}, parseReward("2x Orb of Annulment")}}}
		out := drawExpedition(1280, 720, v, fixSettings(Settings{}), p, stamp)
		for y := 100; y < 650; y++ {
			for a := x; a < x+538; a++ {
				if out.RGBAAt(a, y).A != 0 {
					t.Fatal("panel overlap")
				}
			}
		}
		sample := panel.Max.X + 70
		if x > 600 {
			sample = panel.Min.X - 70
		}
		if out.RGBAAt(sample, 270).A == 0 || out.RGBAAt(sample, 340).A != 0 {
			t.Fatal("row position")
		}
	}
}
func TestExpeditionNoPanel(t *testing.T) {
	blank := pixels(create(1280, 720, 1).m)
	var e localReader
	_, err := e.scan(readRequest{ctx: context.Background(), im: blank})
	if err != errNoRows || e.r != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.scan(readRequest{ctx: ctx, im: blank}); err != context.Canceled {
		t.Fatal(err)
	}
}
func TestExpeditionRealFrame(t *testing.T) {
	src := boardFile(t, "EXP_SCREEN")
	names := []string{
		"2x Orb of Annulment", "1x Orb of Annulment", "Skill Level 20: Conductive Runes", "Skill Level 20: Repulsion", "Skill Level 20: Frostflame Nova",
		"Skill Level 20: Fragments Of The Past", "Skill Level 20: Eternal March", "Skill Level 20: Detonate Living", "Verisium Pile", "Support: Concussive Runes",
	}
	ctx := context.Background()
	var e localReader
	defer e.reset()
	for _, height := range []int{1076, 720, 900, 1440, 2160, 0} {
		test := src
		if height == 0 {
			// Stress test a brighter, offset panel without the surrounding selection.
			dest := image.NewRGBA(image.Rect(0, 0, 2560, 1440))
			draw.Draw(dest, image.Rect(1200, 315, 1734, 895), src, image.Pt(555, 212), draw.Src)
			for i := range dest.Pix {
				if i%4 != 3 {
					dest.Pix[i] = uint8(min(255, int(dest.Pix[i])*16/10))
				}
			}
			test = dest
		} else if height != src.Bounds().Dy() {
			dest := image.NewRGBA(image.Rect(0, 0, height*src.Bounds().Dx()/src.Bounds().Dy(), height))
			scale.CatmullRom.Scale(dest, dest.Bounds(), src, src.Bounds(), draw.Src, nil)
			test = dest
		}
		im := pixels(test)
		start := time.Now()
		result, err := e.scan(readRequest{ctx: ctx, im: im})
		if err != nil || len(result.rows) != len(names) {
			t.Errorf("%d, rows %d region %v, %v", height, len(result.rows), result.panel, err)
			continue
		}
		good := 0
		for j, row := range result.rows {
			if agree(row.item, parseReward(names[j])) {
				good++
			} else {
				t.Errorf("%d row %d wanted %s got %+v", height, j+1, names[j], row.item)
			}
		}
		t.Logf("%dx%d %d/%d names, quantities and levels in %s", im.Width, im.Height, good, len(names), time.Since(start))
		if height == 1076 {
			b, _ := expCorners(image.Pt(552, 206), image.Pt(1098, 802), im.Width, im.Height)
			if manual := im.expedition(b); len(manual.bands) != 10 {
				t.Error("manual", manual)
			}
			if dir := os.Getenv("RITUAL_MARKET_DIR"); dir != "" {
				p := network(dir).load(ctx, defaultLeague)
				now := time.Now()
				t.Logf("league %s, categories %d/%d, %d exchange/tablet and %d other keys", p.League, p.Loaded, len(types), len(p.Rewards), len(p.Found))
				for _, row := range result.rows {
					q := rewardPrice(row.item, p, now)
					t.Logf("%s | %s | %s", row.item.Label, q.Total, q.Detail)
				}
				if p.Loaded != len(types) || !rewardPrice(result.rows[0].item, p, now).Quoted {
					t.Fatal("incomplete feed")
				}
				if path := os.Getenv("RITUAL_EXP_PROOF"); path != "" {
					expProof(t, path, src, result, p, now)
				}
			}
			if os.Getenv("EXP_SINGLE") != "" {
				return
			}
		}
	}
}
func expProof(t *testing.T, path string, src image.Image, v expeditionResult, p Prices, now time.Time) {
	t.Helper()
	s := fixSettings(Settings{League: p.League})
	overlay := drawExpedition(src.Bounds().Dx(), src.Bounds().Dy(), v, s, p, now)
	// Only include the game panel, never the neighbouring UI / desktop.
	c := create(1050, 835, 1)
	c.box(0, 0, 1050, 835, raised)
	c.box(0, 0, 1050, 66, ink)
	c.mark(35, 32, 14)
	c.t(62, 32, 20, textC, true, projectName)
	c.t(62, 51, 13, goldC, true, credit+"  ·  "+author)
	c.text(1020, 40, 15, subC, false, "Prueba de lectura   /   Expedición   ·   v"+version, 500, 'r')
	draw.Draw(c.m, image.Rect(20, 78, 645, 806), src, image.Pt(510, 123), draw.Src)
	draw.Draw(c.m, c.m.Bounds(), overlay, image.Pt(490, 45), draw.Over)
	priced, _, missing, review := v.counts(p, now)
	t.Log(fmt.Sprintf("priced %d, no exact price %d, review %d", priced, missing, review))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, c.m); err != nil {
		t.Fatal(err)
	}
}
