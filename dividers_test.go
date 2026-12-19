package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"testing"
)

func unmarkedBoard(g Grid) Pixels {
	im := image.NewRGBA(image.Rect(0, 0, 1440, 920))
	divider := image.NewUniform(color.RGBA{62, 52, 35, 255})
	b := g.box(0, 0, cols, rows)
	for x := 1; x < cols; x++ {
		pos := g.box(x, 0, 1, 1).Min.X
		draw.Draw(im, image.Rect(pos-1, b.Min.Y, pos+1, b.Max.Y), divider, image.Point{}, draw.Src)
	}
	for y := 1; y < rows; y++ {
		pos := g.box(0, y, 1, 1).Min.Y
		draw.Draw(im, image.Rect(b.Min.X, pos-1, b.Max.X, pos+1), divider, image.Point{}, draw.Src)
	}
	return pixels(im)
}
func TestMeasurePitch(t *testing.T) {
	nominal := 920. * 70.18 / 1440
	for _, step := range []float64{36.2, 45.9, 49.52, 52.31, 58.77} {
		g := Grid{212.6, 684. - 10*step, step}
		actual, quality := fitGrid(unmarkedBoard(g), Grid{217, 687. - 10*nominal, nominal})
		if quality < 4 || math.Abs(actual.X-g.X) > 2 || math.Abs(actual.Y-g.Y) > 2 || math.Abs(actual.Step-g.Step) > .25 {
			t.Errorf("want %v, got %v support %.2f", g, actual, quality)
		}
	}
}
func TestInventoryIsNotRitual(t *testing.T) {
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	p := unmarkedBoard(Grid{212.6, 181.4, 50.1})
	if g, s := e.locate(p); g.Step > 0 {
		t.Fatal("accepted grid without Ritual badge", g, s)
	}
}
func TestOnlyInventoryVisible(t *testing.T) {
	src := os.Getenv("RITUAL_LOCAL")
	if src == "" {
		t.Skip("Optional inventory image")
	}
	file, err := readPicture(src)
	if err != nil {
		t.Fatal(err)
	}
	a := image.NewRGBA(file.Bounds())
	b := image.Rect(1334, 0, file.Bounds().Dx(), file.Bounds().Dy())
	draw.Draw(a, b, file, b.Min, draw.Src)
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	if g, s := e.locate(pixels(a)); g.Step > 0 {
		t.Fatal("inventory-only view", g, s)
	}
}
