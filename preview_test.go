package main

import (
	"context"
	"golang.org/x/image/draw"
	"image"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestPreview(t *testing.T) {
	if os.Getenv("RITUAL_QA") == "" {
		t.Skip("developer snapshots")
	}
	p := publicPrices()
	if dir := os.Getenv("RITUAL_MARKET_DIR"); dir != "" {
		p = network(dir).load(context.Background(), defaultLeague)
	}
	save := func(f string, im image.Image) {
		w, err := os.Create("../tmp/" + f + ".png")
		if err != nil {
			t.Fatal(err)
		}
		defer w.Close()
		if err = png.Encode(w, im); err != nil {
			t.Fatal(err)
		}
	}
	s := fixSettings(Settings{})
	e, _ := loadIndex()
	var with int
	for _, arr := range e.bySize {
		for _, x := range arr {
			if (x.Kind == "unique" || x.Kind == "omen") && p.Found[normName(x.Name)].Name != "" {
				with++
			}
		}
	}
	if err := os.MkdirAll("../tmp", 0700); err != nil {
		t.Fatal(err)
	}
	save("home", drawHome(1, s, Status{Num: with}, p))
	src, err := readPicture(guideImage())
	if err != nil {
		t.Fatal(err)
	}
	im := onCanvas(src, 1080)
	a := pixels(im)
	g, _ := e.locate(a)
	hits := e.detect(a, g)
	ov := drawOverlay(a.Width, a.Height, g, results(hits, p, p.Oldest.Add(time.Minute)), s, p, "")
	draw.Draw(im, im.Bounds(), ov, image.Point{}, draw.Over)
	save("view", im.SubImage(image.Rect(185, 135, 1245, 903)))
}
