package main

import (
	"context"
	"fmt"
	scale "golang.org/x/image/draw"
	"image"
	"image/draw"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func boardFile(t *testing.T, key string) image.Image {
	t.Helper()
	path := os.Getenv(key)
	if path == "" {
		t.Skip("local screenshots required")
	}
	pic, err := readPicture(path)
	if err != nil {
		t.Fatal(err)
	}
	return pic
}
func checkAwards(t *testing.T, hits []Hit, dim bool) {
	t.Helper()
	expected := map[location]string{
		{0, 0, 2, 4}: "Oro's Sacrifice", {2, 0, 2, 3}: "The Black Doubt", {2, 3, 2, 3}: "Coat of Red", {0, 4, 2, 2}: "Constricting Command",
		{0, 6, 1, 1}: "Omen of the Blessed", {0, 7, 1, 1}: "Evergrasping Ring", {0, 8, 1, 1}: "Omen of Resurgence", {0, 9, 1, 1}: "Omen of Bartering",
		{1, 6, 2, 3}: "Deathrattle", {3, 6, 2, 3}: "The Dark Defiler",
	}
	for _, v := range hits {
		want, ok := expected[v.slot()]
		if !ok || v.Name != want {
			t.Errorf("wrong label (%d,%d): %q vs %q", v.X, v.Y, v.Name, want)
		}
		held := dim && v.X == 0 && v.Y == 8
		if v.Uncertain != held || v.NeedsColor != held {
			t.Errorf("unexpected confidence on %+v", v)
		}
		delete(expected, v.slot())
	}
	if len(expected) > 0 {
		t.Errorf("undetected: %v", expected)
	}
}
func TestTributePair(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	var context boardContext
	for _, key := range []string{"RITUAL_COLOR", "RITUAL_DIM"} {
		p := pixels(boardFile(t, key))
		start := time.Now()
		g, score := e.locate(p)
		hits := e.detect(p, g)
		elapsed := time.Since(start)
		dim := key == "RITUAL_DIM"
		checkAwards(t, hits, dim)
		fmt.Printf("%s %d x %d: %v, %.1f %.1f %.2f, NCC %.3f\n", key, p.Width, p.Height, elapsed, g.X, g.Y, g.Step, score)
		for _, v := range hits {
			fmt.Printf("  %d,%d %s score %.3f gap %.3f shape=%v review=%v\n", v.X+1, v.Y+1, v.Name, v.Score, v.Gap, v.ByShape, v.Uncertain)
		}
		when := stamp
		if dim {
			when = when.Add(time.Second * 18)
		}
		context.apply(e, p, g, hits, when, 1, defaultLeague)
		if dim {
			var marked int
			for _, v := range hits {
				if v.FromColor {
					marked++
					if v.Name != "Omen of Resurgence" || v.Uncertain {
						t.Error(v)
					}
				}
			}
			if marked != 1 {
				t.Error("failed to reuse one colour match", marked)
			}
			fmt.Printf("Colour based on previous reading: %d\n", marked)
		}
	}
}
func TestPairVariants(t *testing.T) {
	e, _ := loadIndex()
	for _, key := range []string{"RITUAL_COLOR", "RITUAL_DIM"} {
		pic := boardFile(t, key)
		for _, h := range []int{900, 1080, 1440, 2160} {
			ratio := float64(h) / float64(pic.Bounds().Dy())
			w := ir(ratio * float64(pic.Bounds().Dx()))
			frame := image.NewRGBA(image.Rect(0, 0, ir(float64(h)*16/9), h))
			target := image.Rect(0, 0, w, h)
			scale.CatmullRom.Scale(frame, target, pic, pic.Bounds(), draw.Src, nil)
			p := pixels(frame)
			g, score := e.locate(p)
			hits := e.detect(p, g)
			fmt.Printf("test %s h=%d, x=%.1f y=%.1f cell=%.2f locator %.3f, hits %d\n", key, h, g.X, g.Y, g.Step, score, len(hits))
			checkAwards(t, hits, key == "RITUAL_DIM")
		}
	}
}
func TestBoardMemoryGuard(t *testing.T) {
	e, _ := loadIndex()
	c := boardContext{}
	a := pixels(boardFile(t, "RITUAL_COLOR"))
	b := pixels(boardFile(t, "RITUAL_DIM"))
	ga, _ := e.locate(a)
	gb, _ := e.locate(b)
	ha, hb := e.detect(a, ga), e.detect(b, gb)
	c.apply(e, a, ga, ha, stamp, 11, "Standard")
	for _, kind := range []string{"expired", "another window", "different league", "missing slot", "changed name", "moved", "different icon", "unrelated anchors"} {
		state, now, window, league, g, im := c, stamp.Add(10*time.Second), uintptr(11), "Standard", gb, b
		list := slices.Clone(hb)
		switch kind {
		case "expired":
			now = stamp.Add(colourTTL)
		case "another window":
			window = 22
		case "different league":
			league = defaultLeague
		case "missing slot":
			list = list[1:]
		case "changed name":
			list[0].Name = "Shiversting"
		case "moved":
			list[0].X += 3
		case "different icon":
			im = Pixels{b.Width, b.Height, make([]byte, len(b.Data))}
		case "unrelated anchors":
			list = list[len(list)-2:]
		}
		state.apply(e, im, g, list, now, window, league)
		for _, r := range list {
			if r.FromColor {
				t.Errorf("reused when %s", kind)
			}
		}
	}
	c.apply(e, b, gb, slices.Clone(hb), stamp.Add(45*time.Second), 11, "Standard")
	if c.at != stamp {
		t.Fatal("grey scan must not prolong the time limit")
	}
}
func TestPairOutput(t *testing.T) {
	dir := os.Getenv("RITUAL_MARKET_DIR")
	if dir == "" {
		t.Skip("opt-in development market cache")
	}
	e, _ := loadIndex()
	n := network(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 95*time.Second)
	defer cancel()
	prices := n.load(ctx, defaultLeague)
	if prices.Loaded != len(types) {
		t.Fatalf("only %d categories", prices.Loaded)
	}
	var prev boardContext
	var frames []image.Image
	var counts []string
	reused := -1
	for step, key := range []string{"RITUAL_COLOR", "RITUAL_DIM", "RITUAL_DIM"} {
		pic := boardFile(t, key)
		p := pixels(pic)
		g, _ := e.locate(p)
		hits := e.detect(p, g)
		mode := "colour"
		if key == "RITUAL_DIM" {
			mode = "grey"
		}
		if mode == "colour" {
			prev.apply(e, p, g, hits, stamp, 55, defaultLeague)
		}
		if step == 2 {
			prev.apply(e, p, g, hits, stamp.Add(time.Second*20), 55, defaultLeague)
			mode = "recent"
		}
		labels := results(hits, prices, time.Now())
		priced := 0
		for idx, v := range labels {
			if v.FromColor {
				reused = idx
				fmt.Printf("From earlier colour scan %s %s\n", v.Name, v.Label)
			}
			if v.Q.Name != "" {
				priced++
			}
			if mode == "colour" {
				fmt.Printf("%s  %s\n", v.Name, v.Label)
			}
			if v.NeedsColor && mode == "grey" && (v.Q.Name != "" || v.Short != "?") {
				t.Error("unverified price")
			}
			if v.FromColor && !strings.HasPrefix(v.Label, "~") {
				t.Error("unmarked price")
			}
		}
		fmt.Printf("Frame %s, prices %d, total %d\n", mode, priced, len(hits))
		want := 10
		if mode == "grey" {
			want = 9
		}
		if priced != want {
			t.Errorf("expected %d prices", want)
		}
		if out := os.Getenv("RITUAL_PROOF"); out != "" {
			line := fmt.Sprintf("%d precios", priced)
			if priced != len(labels) {
				line += fmt.Sprintf(" y %d por revisar", len(labels)-priced)
			}
			counts = append(counts, line)
			frames = append(frames, renderProof(pic, g, labels, prices))
			if step == 2 && !t.Failed() {
				if reused < 0 {
					t.Fatal("missing prior colour row")
				}
				proofSheet(t, frames, counts, reused, out+".png")
			}
		}
	}
}

// Reflow only the occupied columns and the app's actual summary panel
// for the diagnostic sheet. Matching always runs on the unaltered frames.
func renderProof(pic image.Image, g Grid, v []Entry, p Prices) image.Image {
	const step = 54
	view := create(1152, 1150, 1)
	view.box(0, 0, 1152, 1150, ink)
	target := Grid{50, 190, step}
	rect := target.box(0, 0, 5, 10)
	scale.CatmullRom.Scale(view.m, rect, pic, g.box(0, 0, 5, 10), draw.Src, nil)
	ov := drawOverlay(1152, 1150, target, v, fixSettings(Settings{}), p, "")
	draw.Draw(view.m, view.m.Bounds(), ov, image.Point{}, draw.Over)
	tile := create(628, 550, 1)
	tile.box(0, 0, 628, 550, ink)
	draw.Draw(tile.m, image.Rect(0, 4, 270, 544), view.m, rect.Min, draw.Src)
	draw.Draw(tile.m, image.Rect(284, 0, 628, 550), view.m, image.Pt(target.box(0, 0, cols, rows).Max.X+12, 190), draw.Src)
	return tile.m
}
func proofSheet(t *testing.T, frames []image.Image, counts []string, reused int, path string) {
	t.Helper()
	c := create(1340, 795, 1)
	c.box(0, 0, 1340, 795, ink)
	c.mark(42, 36, 14)
	c.t(70, 44, 21, textC, true, projectName+"   /   "+credit)
	c.text(1310, 43, 15, subC, false, "Prueba de lectura   ·   "+version+"   ·   Conquerors of Wraeclast", 800, 'r')
	c.box(30, 69, 1280, 1, lineC)
	c.box(669, 92, 1, 596, lineC)
	for i, title := range []string{"A color   ·   584 de tributo", "En gris   ·   49 de tributo"} {
		x := 30 + 652*i
		c.t(x, 109, 20, goldC, true, title)
		c.text(x+615, 108, 16, mintC, true, counts[i], 260, 'r')
		draw.Draw(c.m, image.Rect(x, 135, x+628, 685), frames[i], image.Point{}, draw.Src)
	}
	c.round(30, 707, 1280, 66, 8, body, 255)
	c.box(30, 716, 3, 48, mintC)
	c.t(51, 735, 16, textC, true, "Al leer el mismo tablero en gris 20 segundos después de verlo a color, se obtuvieron "+counts[2]+".")
	c.t(51, 758, 14, subC, false, "El símbolo ~ indica que se usó el color previo. Los precios de poe.ninja son orientativos y pueden cambiar.")
	draw.Draw(c.m, image.Rect(956, 719, 1300, 760), frames[2], image.Pt(284, 65+reused*41), draw.Src)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, c.m); err != nil {
		t.Fatal(err)
	}
}

func TestColourPriceGuard(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testOmenMarket())
	hit := Hit{W: 1, H: 1, Name: "Omen of Amelioration", NeedsColor: true, Score: .95, Gap: .25}
	if accept(hit) {
		t.Fatal("unverified identity")
	}
	if entry := results([]Hit{hit}, p, stamp)[0]; entry.Short != "?" || entry.Q.Name != "" || !entry.Uncertain {
		t.Error("review required", entry)
	}
	hit.FromColor = true
	if entry := results([]Hit{hit}, p, stamp)[0]; !strings.HasPrefix(entry.Label, "~") || !strings.HasPrefix(entry.Short, "~") || entry.Q.Name == "" {
		t.Error("missing previous scan indicator", entry)
	}
	if entry := results([]Hit{hit}, p, stamp.Add(maxAge))[0]; entry.Q.Name != "" || entry.Short != "s/d" {
		t.Error("stale price", entry)
	}
}

func TestOutlineAndBoardGuard(t *testing.T) {
	base := outline{0x5555555555555555, 0x5555555555555555, 0x5555555555555555}
	other := base
	other[3] = 0xffffffff
	if !base.agrees(other) || (outline{}).agrees(outline{}) {
		t.Fatal("fingerprint guard")
	}
	other[4] = 1
	if base.agrees(other) {
		t.Error("changed outline")
	}
	var hits []Hit
	c := boardContext{session: 1, at: stamp, step: 50, league: defaultLeague, icons: map[location]savedIcon{{0, 0, 1, 1}: {}}, names: map[location]string{}}
	for i, name := range []string{"a", "b", "c"} {
		hit := Hit{X: i + 1, W: 1, H: 1, Score: .97, Gap: .30, Name: name}
		hits = append(hits, hit)
		c.names[hit.slot()] = name
	}
	if !c.same(hits, stamp.Add(89*time.Second), 1, defaultLeague, 50) || c.same(hits, stamp.Add(colourTTL), 1, defaultLeague, 50) || c.same(hits, stamp, 1, defaultLeague, 55) {
		t.Error("board validity")
	}
}
