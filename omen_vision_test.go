package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestOmenInSecondScreenshot(t *testing.T) {
	path := os.Getenv("RITUAL_SHOWN")
	if path == "" {
		t.Skip("Optional confirmation frame")
	}
	im, err := readPicture(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	p := pixels(im)
	grid, confidence := e.locate(p)
	if !grid.valid(p.Width, p.Height) {
		t.Fatal("no board")
	}
	for _, v := range e.detect(p, grid) {
		if v.X == 0 && v.Y == 5 && v.Name == "Omen of Amelioration" && !v.Uncertain {
			fmt.Printf("Second screenshot %dx%d, board %.3f, Omen match %.3f, gap %.3f\n", p.Width, p.Height, confidence, v.Score, v.Gap)
			return
		}
	}
	t.Fatal("unresolved Omen in second frame")
}
func TestOmenAmbiguity(t *testing.T) {
	a := Hit{W: 1, H: 1, Name: "Omen of Amelioration", Other: "Omen of Dextral Erasure", Score: .90, Gap: .07}
	if accept(a) {
		t.Fatal("similar icons should be held back")
	}
	a.Score = .76
	a.Gap = .27
	if accept(a) {
		t.Fatal("low visual similarity should be held back")
	}
}

// Generated control frames use catalogue pictures. This is a stress test
// for the stack numeral and tile scale, not independent gameplay evidence.
func TestOmenCatalogue(t *testing.T) {
	root := os.Getenv("RITUAL_VALIDATION")
	if root == "" {
		t.Skip("Optional public catalogue")
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	var raw Catalog
	b, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []int{35, 57, 72} {
		img := image.NewRGBA(image.Rect(0, 0, k*cols, k*rows))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{6, 7, 31, 255}), image.Point{}, draw.Src)
		c := Canvas{img, 1}
		dict := map[[2]int]string{}
		for _, r := range raw.List {
			if !isOmen(r.NameEn) {
				continue
			}
			pic, err := readPicture(filepath.Join(root, r.Image))
			if err != nil {
				t.Fatal(err)
			}
			i := len(dict)
			x, y := i%cols, i/cols
			rect := image.Rect(x*k, y*k, (x+1)*k, (y+1)*k)
			draw.CatmullRom.Scale(img, rect, pic, pic.Bounds(), draw.Over, nil)
			c.t(x*k+ir(.045*float64(k)), y*k+ir(float64(k)*.27), ir(float64(k)*.265), textC, false, "1")
			dict[[2]int{x, y}] = r.NameEn
		}
		good, unknown := 0, 0
		for _, v := range e.detect(pixels(img), Grid{0, 0, float64(k)}) {
			if v.Uncertain {
				unknown++
				continue
			}
			want := dict[[2]int{v.X, v.Y}]
			if want != v.Name {
				t.Errorf("wrong match %s expected %s", v.Name, want)
			} else {
				good++
			}
		}
		fmt.Printf("Rendered control, pitch %d: %d / %d, uncertain %d\n", k, good, len(dict), unknown)
		if len(dict) != 39 || good < 32 {
			t.Fail()
		}
		// Simulate dimmed rewards, preserving the blue cell background.
		// A look-alike must not receive a quote based on greyscale alone.
		for i := 0; i < len(img.Pix); i += 4 {
			p := img.Pix[i : i+3]
			if p[0] == 6 && p[1] == 7 && p[2] == 31 {
				continue
			}
			y := uint8((299*int(p[0]) + 587*int(p[1]) + 114*int(p[2])) / 2400)
			p[0], p[1], p[2] = y, y, y
		}
		detected, held, families := 0, 0, 0
		for _, name := range dict {
			if e.family[name] {
				families++
			}
		}
		for _, v := range e.detect(pixels(img), Grid{0, 0, float64(k)}) {
			if v.Uncertain {
				held++
				continue
			}
			want := dict[[2]int{v.X, v.Y}]
			if want != v.Name || e.family[want] {
				t.Errorf("unreliable dim match %s expected %s, pitch %d", v.Name, want, k)
			} else {
				detected++
			}
		}
		fmt.Printf("Dim control, pitch %d: %d / %d identified, %d held, %d similar icons in catalog\n", k, detected, len(dict), held, families)
		if detected < 16 || families == 0 {
			t.Fail()
		}
	}
}
