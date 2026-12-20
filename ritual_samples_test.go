package main

import (
	"context"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/draw"
)

// Reference screenshots stay outside the repository. Coordinates here
// describe the cursor in the source images, never production crop boxes.
func sampleFrame(t *testing.T, name string) image.Image {
	t.Helper()
	root := os.Getenv("RPD_RITUAL_SAMPLES")
	if root == "" {
		t.Skip("optional public Ritual images")
	}
	im, err := readPicture(filepath.Join(root, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestRitualLayouts(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		x, y, step float64
	}{
		{"arrows", 122, 148, 40.6}, {"resurgence", 255, 222, 44}, {"favours", 104, 118, 31.8}, {"sinistral", 205, 178, 35.1}, {"reroll", 882, 175, 52.7},
	} {
		im := pixels(sampleFrame(t, tc.name))
		g, score := e.locate(im)
		if !g.valid(im.Width, im.Height) || math.Abs(g.X-tc.x) > 3 || math.Abs(g.Y-tc.y) > 3 || math.Abs(g.Step-tc.step) > .42 {
			t.Errorf("%s %v %.2f", tc.name, g, score)
		}
	}
}

func TestTitleScales(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	var r localReader
	defer r.reset()
	names := e.titleNames(emptyPrices(defaultLeague))
	total := 0
	for _, tc := range []struct {
		file, name string
		x, y       int
		step       float64
	}{
		{"resurgence", "Omen of Resurgence", 502, 510, 44},
		{"sinistral", "Omen of Sinistral Exaltation", 222, 510, 35.4},
		{"belt", "Headhunter", 800, 520, 92},
		{"whittling", "Omen of Whittling", 190, 388, 59},
		{"amulet", "Astramentis", 301, 345, 58},
		{"exchange", "Omen of Whittling", 1150, 484, 51},
	} {
		pic := sampleFrame(t, tc.file)
		for _, ratio := range []float64{1, .8, 1.25, .68} {
			size := func(a int) int { return ir(float64(a) * ratio) }
			src := pic
			if ratio != 1 {
				m := image.NewRGBA(image.Rect(0, 0, size(pic.Bounds().Dx()), size(pic.Bounds().Dy())))
				draw.CatmullRom.Scale(m, m.Bounds(), pic, pic.Bounds(), draw.Src, nil)
				src = m
			}
			ts := tipScan{image.Pt(size(tc.x), size(tc.y)), Grid{0, 0, tc.step * ratio}, names}
			v := r.process(readRequest{ctx: context.Background(), im: pixels(src), tip: &ts})
			if v.err != nil || v.card == nil || v.card.item.name != tc.name {
				t.Errorf("%s %.2f %v %v", tc.file, ratio, v.card, v.err)
			} else {
				total++
			}
		}
	}
	t.Logf("%d/24 titles at four scales", total)
}
