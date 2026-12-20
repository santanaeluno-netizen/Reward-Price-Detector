package main

import (
	"encoding/json"
	"golang.org/x/image/draw"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Generated, isolated controls. Independent game descriptors and actual
// user boards are tested separately. Keep all external art out of Git.
func TestCatalogueShadow(t *testing.T) {
	root := os.Getenv("RPD_ICON_STRESS")
	if root == "" {
		t.Skip("optional catalogue controls")
	}
	raw, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c Catalog
	if err = json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	const pitch = 35
	g := Grid{0, 0, pitch}
	type counts struct{ identified, held, missed, wrong int }
	var table [2][3]counts
	for _, o := range c.List {
		z := Size{o.Width, o.Height}
		pic, err := readPicture(filepath.Join(root, o.Image))
		if err != nil {
			t.Fatal(err)
		}
		w, h := z.W*pitch, z.H*pitch
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{6, 7, 31, 255}), image.Point{}, draw.Src)
		k := math.Min(float64(w)/float64(pic.Bounds().Dx()), float64(h)/float64(pic.Bounds().Dy()))
		iw, ih := ir(k*float64(pic.Bounds().Dx())), ir(k*float64(pic.Bounds().Dy()))
		box := image.Rect(0, 0, iw, ih).Add(image.Pt((w-iw)/2, (h-ih)/2))
		draw.CatmullRom.Scale(img, box, pic, pic.Bounds(), draw.Over, nil)
		kind := 2
		if o.Kind == "unique" {
			kind = 0
		} else if isOmen(o.NameEn) {
			kind = 1
		}
		for dim := 0; dim <= 1; dim++ {
			if dim == 1 {
				for i := 0; i < len(img.Pix); i += 4 {
					p := img.Pix[i : i+3]
					if p[0] == 6 && p[1] == 7 && p[2] == 31 {
						continue
					}
					c := uint8((299*int(p[0]) + 587*int(p[1]) + 114*int(p[2])) / 2400)
					p[0], p[1], p[2] = c, c, c
				}
			}
			count := 0
			m := pixels(img)
			for y := 0; y < z.H; y++ {
				for x := 0; x < z.W; x++ {
					if m.lit(g.box(x, y, 1, 1)) {
						count++
					}
				}
			}
			row := &table[dim][kind]
			if count*3 < z.W*z.H {
				row.missed++
				continue
			}
			v := e.refine(m, g, e.compare(m, g, 0, 0, z), count)
			if accept(v) {
				if v.Name != o.NameEn || kind == 2 || dim == 1 && e.family[o.NameEn] {
					row.wrong++
					t.Errorf("dim=%d %s instead of %s", dim, v.Name, o.NameEn)
				} else {
					row.identified++
				}
			} else {
				row.held++
			}
		}
	}
	if table[0][0].identified < 508 || table[1][0].identified < 500 || table[0][1].identified != 39 || table[1][1].identified != 23 || table[1][1].held != 16 || table[1][2].held != 757 {
		t.Error("unexpected coverage for pinned catalogue")
	}
	for i, r := range table {
		t.Logf("dim=%d uniques %+v omens %+v controls %+v", i, r[0], r[1], r[2])
	}
}
