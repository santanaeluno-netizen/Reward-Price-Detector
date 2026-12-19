package main

import (
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"os"
	"testing"
	"time"
)

func TestWindowGrid(t *testing.T) {
	file := os.Getenv("RITUAL_LOCAL")
	if file == "" {
		t.Skip("Optional local Favours screenshot")
	}
	src, err := readPicture(file)
	if err != nil {
		t.Fatal(err)
	}
	if src.Bounds().Dx() != 2048 || src.Bounds().Dy() != 1055 {
		t.Fatal("Expected original 2048 × 1055 test frame")
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	expected := map[[4]int]string{{0, 5, 1, 1}: "Omen of Amelioration", {0, 0, 2, 1}: "Meginord's Girdle", {0, 1, 2, 4}: "Slivertongue", {0, 6, 2, 1}: "Soul Tether", {0, 7, 1, 3}: "The Wicked Quill", {1, 7, 2, 3}: "Feathered Fortress"}
	for _, c := range [][5]int{
		{2048, 1055, 2048, 0, 0},
		{2560, 1319, 2560, 0, 0},
		{1600, 824, 1600, 0, 0},
		{1920, 989, 1920, 0, 0},
		{1366, 704, 1366, 0, 0},
		{2560, 1440, 2560, 0, 60},
		{1920, 1080, 1920, 0, 45},
		{3440, 1440, 2795, 266, 0},
		{2048, 1152, 2048, 0, 0},
		{2048, 1152, 2048, 0, 97},
		{2048, 1055, 1810, 67, 92},
		{2048, 1055, 1690, 12, 31},
		{2048, 1055, 2130, -50, -30},
	} {
		scale := float64(c[2]) / 2048
		r := image.Rect(0, 0, c[2], ir(1055*scale)).Add(image.Pt(c[3], c[4]))
		canvas := image.NewRGBA(image.Rect(0, 0, c[0], c[1]))
		if scale == 1 {
			draw.Draw(canvas, r, src, image.Point{}, draw.Src)
		} else {
			draw.CatmullRom.Scale(canvas, r, src, src.Bounds(), draw.Src, nil)
		}
		p := pixels(canvas)
		start := time.Now()
		g, score := e.locate(p)
		hits := e.detect(p, g)
		fmt.Printf("%d x %d input %d, shift %d,%d: left %.1f top %.1f pitch %.2f score %.3f, %d hits, %v\n", c[0], c[1], c[2], c[3], c[4], g.X, g.Y, g.Step, score, len(hits), time.Since(start))
		if len(hits) != len(expected) {
			t.Errorf("wrong number for %v", c)
		}
		for _, v := range hits {
			if v.Uncertain || expected[[4]int{v.X, v.Y, v.W, v.H}] != v.Name {
				t.Errorf("unexpected label %+v", v)
			}
		}
	}
}
