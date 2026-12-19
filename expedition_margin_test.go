package main

import (
	"context"
	"image"
	"os"
	"testing"
	"time"

	"golang.org/x/image/draw"
)

func TestExpeditionSharedSuffix(t *testing.T) {
	// Synthetic strips with identical endings. Selecting an edge in the
	// middle of the shared suffix used to look like perfect alignment.
	c := create(960, 600, 1)
	c.box(0, 0, 960, 600, ink)
	c.box(60, 70, 536, 414, 0xeaddbb)
	for i, name := range []string{"Mystic", "Prismatic", "Swift", "Cyclonic", "Expansive", "Protective", "Adaptive", "Runic"} {
		c.text(580, 102+50*i, 18, ink, false, "1x "+name+" Alloy", 450, 'r')
	}
	im := pixels(c.m)
	for _, end := range []int{554, 578, 596, 611, 623} {
		region, ok := expCorners(image.Pt(60, 70), image.Pt(end, 484), 960, 600)
		if !ok {
			t.Fatal(end)
		}
		got := im.expedition(region)
		if len(got.bands) != 8 {
			t.Fatalf("edge %d produced %d bands", end, len(got.bands))
		}
		for _, row := range got.bands {
			if row.box.Max.X < 579 || row.box.Max.X > 588 {
				t.Fatalf("edge %d clipped to %v", end, row.box)
			}
		}
	}
	b := expBand{image.Rect(450, 81, 553, 106), 215}
	if im.clearRight(b, 538) {
		t.Fatal("accepted cut through shared suffix")
	}
}

func TestExpeditionMalformedStacks(t *testing.T) {
	p := emptyPrices(defaultLeague)
	p.add(testExpPage("Verisium", "Runic Alloy", .02))
	for _, txt := range []string{"ax Runic Alloy", "x Runic Alloy", "2y Runic Alloy", "2x Runic All", "0x Runic Alloy", "26 Runic Alloy"} {
		v := parseReward(txt)
		if rewardPrice(v, p, stamp).Quoted || (txt != "2x Runic All" && !v.Review) {
			t.Fatal(txt, v)
		}
	}
	for _, txt := range []string{"2x Runic Alloy", "2 × Runic Alloy"} {
		q := rewardPrice(parseReward(txt), p, stamp)
		if !q.Quoted || q.Total != "8,4 ex" || q.Detail != "2 × 4,2 ex c/u" {
			t.Fatal(txt, q)
		}
	}
}

func TestExpeditionPendingPrices(t *testing.T) {
	p := emptyPrices(defaultLeague)
	item := parseReward("1x Swift Alloy")
	p.Loading = true
	if q := rewardPrice(item, p, stamp); q.Total != "…" || q.Quoted {
		t.Fatal(q)
	}
	p.add(testExpPage("Verisium", "Swift Alloy", .01))
	if q := rewardPrice(item, p, stamp); !q.Quoted || q.Total != "2,1 ex" {
		t.Fatal(q)
	}
	p.Loading = false
	if q := rewardPrice(parseReward("1x Swift All"), p, stamp); q.Quoted || q.Total != "s/d" {
		t.Fatal(q)
	}
}

// Opt-in comparison against the original private screen, including the
// right edge that reproduced the failure. Never embed the player's image.
func TestExpeditionAlloyScreen(t *testing.T) {
	src := boardFile(t, "RPD_ALLOY_SCREEN")
	ctx := context.Background()
	var reader localReader
	defer reader.reset()
	names := []string{"1x Mystic Alloy", "1x Prismatic Alloy", "1x Swift Alloy", "1x Cyclonic Alloy", "1x Orb of Alchemy", "1x Expansive Alloy", "1x Protective Alloy", "1x Adaptive Alloy", "2x Runic Alloy"}
	p := emptyPrices(defaultLeague)
	market := os.Getenv("RITUAL_MARKET_DIR")
	if market != "" {
		p = network(market).load(ctx, defaultLeague)
	}
	for _, h := range []int{720, 900, 1080, 1440, 2160} {
		pic := src
		if h != src.Bounds().Dy() {
			dst := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx()*h/src.Bounds().Dy(), h))
			draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
			pic = dst
		}
		im := pixels(pic)
		rects := []image.Rectangle{{}, image.Rect(28, 102, 370, 395), image.Rect(33, 103, 361, 383)}
		if h == 720 {
			rects = append(rects, image.Rect(34, 103, 344, 383), image.Rect(6, 56, 387, 490), image.Rect(29, 94, 358, 388), image.Rect(28, 96, 365, 476), image.Rect(30, 95, 339, 413))
		}
		for _, b := range rects {
			area, _ := expCorners(b.Min, b.Max, 1274, 720)
			start := time.Now()
			req := readRequest{ctx: ctx, im: im, area: area}
			res := reader.process(req)
			v := res.result
			if res.err != nil || len(v.rows) != len(names) || !v.recognized(p) {
				t.Errorf("%dp area %v: %v rows, %v", h, b, len(v.rows), res.err)
				continue
			}
			now := time.Now()
			for j, row := range v.rows {
				want := parseReward(names[j])
				if !agree(row.item, want) {
					t.Errorf("%dp %v row %d: got %q want %q", h, b, j+1, row.item.Text, names[j])
				}
				if market != "" && h == 720 && b.Max.X == 370 {
					price := rewardPrice(row.item, p, now)
					t.Logf("%s | %s | %s", row.item.Text, price.Total, price.Detail)
				}
			}
			priced, _, missing, review := v.counts(p, now)
			if review != 0 || market != "" && (priced != 9 || missing != 0) {
				t.Errorf("%dp %v: %d prices, %d missing, %d for review", h, b, priced, missing, review)
			}
			t.Logf("%dp edge %d, %d prices, %d review in %v", h, b.Max.X, priced, review, now.Sub(start))
		}
	}
}
