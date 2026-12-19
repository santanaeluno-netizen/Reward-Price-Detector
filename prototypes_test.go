package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Cross-check external, labelled 24x48 descriptors of game captures from
// Dev-Jahn. They are never loaded into the app or its template compiler.
func TestExternalCrops(t *testing.T) {
	root := os.Getenv("RITUAL_VALIDATION")
	if root == "" {
		t.Skip("opt-in public reference data")
	}
	var c Catalog
	b, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	labels := map[string]string{}
	for _, v := range c.List {
		known[v.ID] = true
		if v.Kind == "unique" || isOmen(v.NameEn) {
			labels[v.ID] = v.NameEn
		}
	}
	var db struct {
		Prototypes []struct {
			CatalogId     string
			Rows, Columns int
			Gray, Color   []float64
		}
	}
	b, err = os.ReadFile(filepath.Join(root, "recognition-model.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &db); err != nil {
		t.Fatal(err)
	}
	e, _ := loadIndex()
	var orphan, checked, accepted, wrong, abstain, cu, fp, first int
	buckets := make(map[Size]*[3]int)
	var omenAll, omenCorrect, omenBoard int
	var runs, uniqueTiles, placed, good, bad, questions int
	var board *image.RGBA
	var occ [10][12]bool
	var truth map[[4]int]string
	begin := func() {
		board = image.NewRGBA(image.Rect(0, 0, 12*64, 10*64))
		truth = make(map[[4]int]string)
		occ = [10][12]bool{}
	}
	begin()
	finish := func() {
		if len(truth) == 0 {
			return
		}
		runs++
		matches := e.detect(pixels(board), Grid{0, 0, 64})
		for _, v := range matches {
			label, ok := truth[[4]int{v.X, v.Y, v.W, v.H}]
			if v.Uncertain {
				questions++
				continue
			}
			if !ok || label == "" || label != v.Name {
				fmt.Println("board conflict", runs, label, v)
				bad++
			} else {
				if isOmen(label) {
					omenBoard++
				} else {
					good++
				}
			}
		}
		begin()
	}
	place := func(img *image.RGBA, z Size, name string) bool {
		for j := 0; j+z.H <= 10; j++ {
			for i := 0; i+z.W <= 12; i++ {
				free := true
				for y := j; y < j+z.H; y++ {
					for x := i; x < i+z.W; x++ {
						if occ[y][x] {
							free = false
						}
					}
				}
				if !free {
					continue
				}
				for y := j; y < j+z.H; y++ {
					for x := i; x < i+z.W; x++ {
						occ[y][x] = true
					}
				}
				draw.Draw(board, img.Bounds().Add(image.Pt(i*64, j*64)), img, image.Point{}, draw.Src)
				truth[[4]int{i, j, z.W, z.H}] = name
				placed++
				if name != "" && !isOmen(name) {
					uniqueTiles++
				}
				return true
			}
		}
		return false
	}
	for _, r := range db.Prototypes {
		if !known[r.CatalogId] {
			orphan++
			fmt.Println("Unpaired identifier", r.CatalogId)
			continue
		}
		name := labels[r.CatalogId]
		a := image.NewRGBA(image.Rect(0, 0, 24, 48))
		for i, v := range r.Gray {
			d := r.Color[3*i : 3*i+3]
			den := d[0]*.114 + d[1]*.587 + d[2]*.299
			chanVal := func(j int) uint8 {
				if den == 0 {
					return uint8(v)
				}
				return uint8(math.Round(min(255., v*d[j]/den)))
			}
			a.SetRGBA(i%24, i/24, color.RGBA{chanVal(2), chanVal(1), chanVal(0), 255})
		}
		z := Size{r.Columns, r.Rows}
		img := image.NewRGBA(image.Rect(0, 0, z.W*64, z.H*64))
		draw.BiLinear.Scale(img, img.Bounds(), a, a.Bounds(), draw.Src, nil)
		if !place(img, z, name) {
			finish()
			if !place(img, z, name) {
				t.Fatal("packing error")
			}
		}
		result := e.compare(pixels(img), Grid{0, 0, 64}, 0, 0, z)
		if name == "" {
			cu++
			if accept(result) {
				fp++
				fmt.Println("non-unique", r.CatalogId, result)
			}
			continue
		}
		if isOmen(name) {
			omenAll++
			if accept(result) {
				if name == result.Name {
					omenCorrect++
				} else {
					wrong++
					fmt.Println("misclassified omen", name, result)
				}
			} else {
				fmt.Println("abstain", name, result)
			}
			continue
		}
		checked++
		if result.Name == name {
			first++
		}
		if buckets[z] == nil {
			buckets[z] = new([3]int)
		}
		buckets[z][0]++
		if !accept(result) {
			abstain++
			continue
		}
		accepted++
		if result.Name != name {
			fmt.Println("different", name, result)
			wrong++
			buckets[z][2]++
		} else {
			buckets[z][1]++
		}
	}
	finish()
	fmt.Println("Boards", runs, "objects", placed, "unique", uniqueTiles, "good", good, "different", bad, "uncertain", questions, "unpaired", orphan)
	fmt.Println("Omen descriptors", omenAll, "accepted", omenCorrect, "board", omenBoard)
	fmt.Println("Game descriptors", checked, "first", first, "accepted", accepted, "abstained", abstain, "wrong", wrong, "controls", cu, "false positives", fp)
	for z, r := range buckets {
		fmt.Println(z, *r)
	}
	if omenAll != 17 || omenCorrect < 11 || omenBoard < 11 || wrong > 0 || fp > 0 || accepted < 140 || bad > 0 || good < 140 {
		t.Fail()
	}
}
