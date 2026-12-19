package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func guideImage() string {
	if s := os.Getenv("RITUAL_BOARD"); s != "" {
		return s
	}
	return "../tmp/poe2pricer-main/data/guide/ritual.png"
}
func checkGuide(t *testing.T, hits []Hit, h int) {
	t.Helper()
	expected := map[[2]int]string{{4, 0}: "Dusk Vigil", {5, 0}: "Dunkelhalt", {6, 2}: "Doomgate", {3, 4}: "The Everlasting Gaze", {4, 4}: "Hysseg's Claw", {4, 6}: "The Sentry", {6, 6}: "Birthright Buckle"}
	var uniques []Hit
	foundGambling := false
	for _, v := range hits {
		if isOmen(v.Name) {
			if v.X == 5 && v.Y == 3 && v.Name == "Omen of Gambling" && !v.Uncertain {
				foundGambling = true
			}
			fmt.Printf("Omen in guide %d %d,%d %s %.3f gap %.3f uncertain %v\n", h, v.X, v.Y, v.Name, v.Score, v.Gap, v.Uncertain)
		} else {
			uniques = append(uniques, v)
		}
	}
	if !foundGambling {
		t.Error("Omen of Gambling not detected")
	}
	hits = uniques
	if len(hits) != len(expected) {
		t.Fatalf("height %d: %d detected", h, len(hits))
	}
	for _, v := range hits {
		xy := [2]int{v.X, v.Y}
		if want, ok := expected[xy]; !ok || want != v.Name || v.Uncertain && (v.Name != "The Everlasting Gaze" || h == 1440) {
			t.Errorf("height %d: %v got %s uncertain=%t want %s", h, xy, v.Name, v.Uncertain, want)
		}
		delete(expected, xy)
	}
}
func publicPrices() Prices {
	p := emptyPrices(defaultLeague)
	for _, kind := range types {
		var d Page
		b, err := os.ReadFile(filepath.Join("../tmp/market/", kind+".json"))
		if err == nil && json.Unmarshal(b, &d) == nil {
			info, _ := os.Stat(filepath.Join("../tmp/market/", kind+".json"))
			p.add(CachedPage{League: p.League, Category: kind, Page: d, Checked: info.ModTime()})
		}
	}
	return p
}
func onCanvas(src image.Image, h int) *image.RGBA {
	w := ir(float64(h) * 16 / 9)
	g := image.NewRGBA(image.Rect(0, 0, w, h))
	s := float64(h) / 1440
	ratio := s * 70.18 / 59.45
	dx := ir(float64(w)*.13 - 56*ratio)
	dy := ir(356*s - 171*ratio)
	rect := image.Rect(dx, dy, dx+ir(float64(src.Bounds().Dx())*ratio), dy+ir(float64(src.Bounds().Dy())*ratio))
	draw.CatmullRom.Scale(g, rect, src, src.Bounds(), draw.Src, nil)
	return g
}
func TestFull(t *testing.T) {
	if os.Getenv("RITUAL_QA") == "" {
		t.Skip("local public game screen")
	}
	e, _ := loadIndex()
	src, err := readPicture(guideImage())
	if err != nil {
		t.Fatal(err)
	}
	p := publicPrices()
	var with int
	for _, r := range e.bySize {
		for _, x := range r {
			if x.Kind == "unique" && p.Found[normName(x.Name)].Name != "" {
				with++
			}
		}
	}
	fmt.Println("Unique names", e.Unique, "category prices", len(p.Found), "with standard price", with)
	for _, h := range []int{720, 900, 1080, 1200, 1440, 1600, 2160} {
		a := pixels(onCanvas(src, h))
		tm := time.Now()
		g, score := e.locate(a)
		dur := time.Since(tm)
		hits := e.detect(a, g)
		checkGuide(t, hits, h)
		fmt.Printf("height=%d grid=%.1f,%.1f step=%.2f NCC=%.3f search=%v total=%v hits=%d\n", h, g.X, g.Y, g.Step, score, dur, time.Since(tm), len(hits))
		for _, v := range hits {
			fmt.Printf("%s:%s [%v] ", v.Name, p.Found[normName(v.Name)].price(false), v.Uncertain)
		}
		fmt.Println()
	}
}
