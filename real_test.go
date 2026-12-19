package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBoards(t *testing.T) {
	if os.Getenv("RITUAL_QA") == "" {
		t.Skip("Local public game screenshots required")
	}
	e, err := loadIndex()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct {
		file  string
		g     Grid
		known [][4]int
	}{
		{guideImage(), Grid{56, 171, 59.45}, [][4]int{{4, 0, 1, 4}, {5, 0, 2, 2}, {6, 2, 2, 4}, {4, 4, 2, 2}, {6, 6, 2, 1}, {4, 6, 2, 4}}},
		{"../testdata/web1.9.img", Grid{39, 42, 84.3}, [][4]int{{0, 0, 2, 2}, {2, 0, 2, 4}, {0, 2, 2, 4}, {0, 6, 1, 1}, {0, 7, 2, 2}}},
		{"../testdata/ref1.png", Grid{122, 148, 40.53}, nil},
	} {
		if _, err := os.Stat(r.file); os.IsNotExist(err) && r.file != guideImage() {
			t.Log("optional image missing", r.file)
			continue
		}
		a, err := readPicture(r.file)
		if err != nil {
			t.Fatal(err)
		}
		p := pixels(a)
		for _, v := range r.known {
			z := Size{v[2], v[3]}
			b := e.compare(p, r.g, v[0], v[1], z)
			fmt.Printf("%d,%d %s %.3f (+%.3f vs %s) %d corners\n", v[0], v[1], b.Name, b.Score, b.Gap, b.Other, b.Corners)
		}
		st := time.Now()
		out := e.detect(p, r.g)
		if r.file == guideImage() {
			checkGuide(t, out, 0)
		}
		fmt.Printf("%s %v %d hits\n", r.file, time.Since(st), len(out))
		for _, v := range out {
			fmt.Printf(" - %d,%d %s %.3f %.3f uncertain=%v\n", v.X, v.Y, v.Name, v.Score, v.Gap, v.Uncertain)
		}
	}
}
