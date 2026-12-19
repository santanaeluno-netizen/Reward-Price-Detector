package main

import (
	"context"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestArmConsumesOnlyOneSample(t *testing.T) {
	g := Grid{100, 180, 40}
	bounds := image.Rect(1280, 0, 2560, 720)
	point := image.Pt(158, 263)
	start := time.Now()
	makeArm := func() hoverArm {
		return hoverArm{window: 11, bounds: bounds, grid: g, expires: start.Add(pointTimeout)}
	}
	a := makeArm()
	if a.due(11, bounds, image.Pt(4, 12), start) || a.due(11, bounds, point, start.Add(time.Second)) {
		t.Fatal("captured outside or too early")
	}
	if a.due(11, bounds, point.Add(image.Pt(22, 0)), start.Add(2*time.Second)) || a.due(11, bounds, point, start.Add(3*time.Second)) {
		t.Fatal("did not wait for movement")
	}
	if !a.due(11, bounds, point, start.Add(3*time.Second+holdTime)) {
		t.Fatal("no capture")
	}
	for i := 4; i < 13; i++ {
		if a.due(11, bounds, point, start.Add(time.Duration(i)*time.Second)) {
			t.Fatal("second capture on same press")
		}
	}
	for _, bad := range []string{"focus", "resize", "timeout"} {
		a = makeArm()
		a.due(11, bounds, point, start)
		w, b, at := uintptr(11), bounds, start.Add(time.Second)
		switch bad {
		case "focus":
			w = 9
		case "resize":
			b.Max.X++
		case "timeout":
			at = start.Add(pointTimeout)
		}
		if a.due(w, b, point, at) || a.window != 0 || a.due(11, bounds, point, start.Add(2*time.Second)) {
			t.Fatal(bad)
		}
	}
}
func TestTitleExact(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	p := emptyPrices(defaultLeague)
	p.add(testOmenMarket())
	m := e.titleNames(p)
	for _, label := range []string{"OmEN OF WHITTLING", "Omen of Resurgence", "Headhunter", "ASTRAMENTIS", "OmenofAmelioration"} {
		if m[titleKey(label)].name == "" {
			t.Error(label)
		}
	}
	for _, bad := range []string{"Omen of Whittlin", "Heavy Belt", "Omen of", "Tribute Remaining", "1x Omen of Resurgence", "Item Level 20", "Omen of Resurgenc3", "Exalted"} {
		if m[titleKey(bad)].name != "" {
			t.Error(bad)
		}
	}
	v := m[titleKey("Omen of Amelioration")]
	if !v.currency || v.price(p, stamp).Ex != 105 || v.price(p, stamp.Add(maxAge)).Name != "" {
		t.Fatal(v)
	}
	v.currency = false
	if v.price(p, stamp).Name != "" {
		t.Fatal("wrong market class")
	}
	if m[titleKey("Headhunter")].price(p, stamp).Name != "" {
		t.Fatal("unpriced")
	}
}
func TestTitleOCROffline(t *testing.T) {
	// A freshly rendered strip exercises the same local OCR worker as the
	// game. No game artwork, screenshots or private data are included.
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	p := emptyPrices(defaultLeague)
	p.add(testOmenMarket())
	g := Grid{110, 130, 52}
	pt := image.Pt(398, 540)
	var w localReader
	defer w.reset()
	for _, f := range []struct {
		name string
		clr  int
		want string
	}{
		{"OMEN OF AMELIORATION", 0xe9dfd2, "Omen of Amelioration"},
		{"HEADHUNTER", 0xf77726, "Headhunter"},
		{"OMEN OF AMELIORATION", 0x7777ea, ""},
		{"UNKNOWN SWORD", 0xff7021, ""},
	} {
		c := create(1440, 820, 1)
		c.box(0, 0, 1440, 820, ink)
		c.box(110, 288, 610, 2, 0xb69769)
		c.text(pt.X, 314, 21, f.clr, true, f.name, 580, 'c')
		req := readRequest{ctx: context.Background(), id: 64, game: 17, im: pixels(c.m), tip: &tipScan{pt, g, e.titleNames(p)}}
		r := w.process(req)
		if r.card == nil || r.card.item.name != f.want || r.id != 64 || r.game != 17 || (f.want == "") != (r.err != nil) {
			t.Fatalf("%s got %+v err %v", f.name, r.card, r.err)
		}
		if f.want != "" {
			if !pt.In(r.card.cell) {
				t.Fatal(r.card.cell)
			}
			o := drawNamed(1440, 820, g, fixSettings(Settings{}), p, *r.card, stamp)
			if o.RGBAAt(1, 2).A != 0 || o.RGBAAt(398, 304).A != 0 {
				t.Fatal("unexpected occlusion")
			}
		}
	}
}

// Optional external regression set, kept outside the repository.
func TestRitualTitleExamples(t *testing.T) {
	dir := os.Getenv("RPD_TIP_CASES")
	if dir == "" {
		t.Skip("external tooltips")
	}
	ctx := context.Background()
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	p := emptyPrices(defaultLeague)
	if market := os.Getenv("RITUAL_MARKET_DIR"); market != "" {
		p = network(market).load(ctx, defaultLeague)
	}
	var reader localReader
	defer reader.reset()
	for _, s := range []struct {
		file  string
		point image.Point
		grid  Grid
		want  string
	}{
		{"tiOm1.img", image.Pt(502, 510), Grid{259, 225, 44}, "Omen of Resurgence"},
		{"tiOm3.img", image.Pt(222, 510), Grid{200, 178, 35.4}, "Omen of Sinistral Exaltation"},
		{"tiUn2.img", image.Pt(295, 410), Grid{0, 0, 55}, "Headhunter"},
		{"tipB0.img", image.Pt(190, 388), Grid{0, 0, 59}, "Omen of Whittling"},
		{"tipD3.img", image.Pt(1196, 705), Grid{0, 0, 70}, "Astramentis"},
		{"tipC4.img", image.Pt(680, 359), Grid{300, 200, 54}, ""},
	} {
		pic, err := readPicture(filepath.Join(dir, s.file))
		if err != nil {
			t.Fatal(err)
		}
		im := pixels(pic)
		start := time.Now()
		r := reader.process(readRequest{ctx: ctx, im: im, tip: &tipScan{s.point, s.grid, e.titleNames(p)}})
		if r.card == nil || r.card.item.name != s.want || (s.want == "") != (r.err != nil) {
			t.Errorf("%s got %+v %v", s.file, r.card, r.err)
			continue
		}
		t.Log(s.file, s.want, r.card.item.price(p, time.Now()).price(false), time.Since(start))
		if path := os.Getenv("RPD_TIP_RENDER"); path != "" && s.file == "tiOm1.img" {
			ov := drawNamed(im.Width, im.Height, s.grid, fixSettings(Settings{}), p, *r.card, time.Now())
			dst := image.NewRGBA(ov.Bounds())
			draw.Draw(dst, dst.Bounds(), pic, image.Point{}, draw.Src)
			draw.Draw(dst, dst.Bounds(), ov, image.Point{}, draw.Over)
			f, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, dst)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

// An item icon alone (or an old overlaid name) is not a tooltip.
func TestRitualBoardsWithoutTitles(t *testing.T) {
	if os.Getenv("RITUAL_LOCAL") == "" {
		t.Skip("external boards")
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	names := e.titleNames(emptyPrices(defaultLeague))
	var reader localReader
	defer reader.reset()
	for _, key := range []string{"RITUAL_LOCAL", "RITUAL_COLOR", "RITUAL_DIM", "RITUAL_SHOWN"} {
		if os.Getenv(key) == "" {
			continue
		}
		im := pixels(boardFile(t, key))
		g, _ := e.locate(im)
		if !g.valid(im.Width, im.Height) {
			t.Log("grid obscured", key)
			continue
		}
		cell := g.box(0, 1, 1, 1)
		pt := cell.Min.Add(image.Pt(cell.Dx()/2, cell.Dy()/2))
		r := reader.process(readRequest{ctx: context.Background(), im: im, tip: &tipScan{pt, g, names}})
		if r.err != errNoTip || r.card == nil || r.card.item.name != "" {
			t.Errorf("false identification on %s: %+v %v", key, r.card, r.err)
		}
		t.Log(key, "no tooltip")
	}
}
