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
)

// Optional developer test. Renders the UI through the same paths as the game.
// The user's frame is not embedded. No screenshot or name goes to the provider.
func TestMarketOnLocalBoard(t *testing.T) {
	src := os.Getenv("RITUAL_LOCAL")
	if src == "" || os.Getenv("RITUAL_MARKET_DIR") == "" {
		t.Skip("Optional screenshot + price cache test")
	}
	picture, err := readPicture(src)
	if err != nil {
		t.Fatal(err)
	}
	p := pixels(picture)
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	grid, score := e.locate(p)
	hits := e.detect(p, grid)
	fmt.Printf("%d x %d, position %.1f %.1f, step %.2f, correlation %.3f, time %v\n", p.Width, p.Height, grid.X, grid.Y, grid.Step, score, time.Since(start))
	if len(hits) != 6 {
		t.Fatal("expected five uniques and one Omen")
	}
	n := network(os.Getenv("RITUAL_MARKET_DIR"))
	ctx, cancel := context.WithTimeout(context.Background(), 95*time.Second)
	defer cancel()
	prices := n.load(ctx, defaultLeague)
	fmt.Printf("%s, categories %d/%d, cached %d, oldest %s\n", prices.League, prices.Loaded, len(types), prices.Cached, prices.Oldest.Format(time.RFC3339))
	if prices.Loaded != len(types) {
		t.Fatal("incomplete market")
	}
	entries := results(hits, prices, time.Now())
	if !prices.Found["omen of amelioration"].Exchange {
		t.Error("expected exchange value")
	}
	nOmen := 0
	for _, q := range prices.Found {
		if q.Exchange {
			nOmen++
		}
	}
	fmt.Println("Omen prices", nOmen)
	for _, v := range entries {
		if v.Q.Name == "" || v.Uncertain || (!v.Q.Exchange && v.Q.Listings < 1) {
			t.Errorf("unpriced %s", v.Name)
		}
		fmt.Printf("%s | %s | %s | %d | similarity %.3f | cell %d,%d\n", v.Name, v.Q.Base, v.Label, v.Q.Listings, v.Score, v.X+1, v.Y+1)
	}
	win := drawOverlay(p.Width, p.Height, grid, entries, fixSettings(Settings{}), prices, "")
	for j := 0; j < p.Height; j++ {
		for i := 1334; i < p.Width; i++ {
			if win.RGBAAt(i, j).A != 0 {
				t.Fatal("overlaps inventory")
			}
		}
	}
	if out := os.Getenv("RITUAL_PREVIEW_OUT"); out != "" {
		section := image.Rect(268, 26, 1331, 893)
		display := image.NewRGBA(section)
		draw.Draw(display, section, picture, section.Min, draw.Src)
		draw.Draw(display, section, win, section.Min, draw.Over)
		f, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, display); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
