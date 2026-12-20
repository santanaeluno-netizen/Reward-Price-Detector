package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"errors"
	"image"
	"math"
	"sort"
)

//go:embed firmas.gz
var embedded []byte

const cols = 12
const rows = 10

type Grid struct{ X, Y, Step float64 }

func ir(a float64) int { return int(math.Round(a)) }
func (g Grid) box(i, j, w, h int) image.Rectangle {
	return image.Rect(ir(g.X+float64(i)*g.Step), ir(g.Y+float64(j)*g.Step), ir(g.X+float64(i+w)*g.Step), ir(g.Y+float64(j+h)*g.Step))
}
func (g Grid) valid(w, h int) bool {
	return g.Step >= 21 && g.Step < 375 && g.box(0, 0, cols, rows).In(image.Rect(0, 0, w, h))
}
func fromCorners(a, b image.Point, w, h int) (Grid, error) {
	sx, sy := float64(b.X-a.X)/cols, float64(b.Y-a.Y)/rows
	g := Grid{float64(a.X), float64(a.Y), (sx + sy) / 2}
	if math.Abs(sx-sy) > 0.025*g.Step || !g.valid(w, h) {
		return Grid{}, errors.New("Las esquinas deben abarcar solo la cuadrícula de 12 × 10. Repite el ajuste.")
	}
	return g, nil
}

type Engine struct {
	bySize map[Size][]Signature
	masks  map[Size]stencil
	family map[string]bool
	anchor Vec
	Unique int
	Omens  int
	tiles  []Tile
	Date   string
}

func loadIndex() (*Engine, error) {
	z, err := gzip.NewReader(bytes.NewReader(embedded))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var d Index
	if err = gob.NewDecoder(z).Decode(&d); err != nil {
		return nil, err
	}
	if d.Format != 2 || len(d.Anchor.Bytes) != aw*ah {
		return nil, errors.New("formato de firmas no válido")
	}
	t := &Engine{bySize: make(map[Size][]Signature), anchor: d.Anchor, Date: d.Source}
	for _, ref := range d.List {
		if ref.Size == (Size{1, 1}) {
			if ref.Kind == "currency" && isOmen(ref.Name) {
				ref.Kind = "omen"
				t.Omens++
			}
			t.tiles = append(t.tiles, tile(ref.V))
		}
		t.bySize[ref.Size] = append(t.bySize[ref.Size], ref)
		if ref.Kind == "unique" {
			t.Unique++
		}
	}
	t.masks = map[Size]stencil{}
	for z, refs := range t.bySize {
		t.masks[z] = makeStencil(z, refs)
	}
	t.family = t.colourFamilies()
	return t, nil
}

// Cell spacing and the location of the tribute-bar detail were documented
// in poe2pricer (see notices). Find the detail, not the title text. Refine
// both the scale and position on the same still image.
func (e *Engine) nominal(im Pixels) (Grid, float64) {
	var result Grid
	best := 0.
	s := float64(im.Height) / 1440
	if im.Width < 400 || im.Height < 400 {
		return result, best
	}
	for _, mode := range []struct{ top, dx, dy float64 }{{356, 30, 705}, {411, 31, 706}} {
		sy := ir(s * (mode.top + mode.dy))
		gap := max(1, ir(2.5*s))
		peak, bx, by := -1., 0, 0
		for y := sy - ir(20*s); y <= sy+ir(20*s); y += gap {
			for x := ir(mode.dx * s); x < im.Width-ir(806*s); x += gap {
				a := similarity(e.anchor, im.anchor(float64(x), float64(y), 80*s, 95*s))
				if a > peak {
					peak, bx, by = a, x, y
				}
			}
		}
		if peak < .51 {
			continue
		}
		for ds := -2; ds <= 2; ds++ {
			z := s * (1 + float64(ds)*.006)
			for y := by - gap; y <= by+gap; y++ {
				for x := bx - gap; x <= bx+gap; x++ {
					a := similarity(e.anchor, im.anchor(float64(x), float64(y), 80*z, 95*z))
					if a > best {
						// Use the client height for the exact pitch. Only the rasterized
						// ornament itself can vary slightly at fractional screen scales.
						g := Grid{float64(x) - mode.dx*s, float64(y) - mode.dy*s, 70.18 * s}
						if g.valid(im.Width, im.Height) {
							best, result = a, g
						}
					}
				}
			}
		}
	}
	return result, best
}

type Hit struct {
	ByShape, NeedsColor, FromColor bool
	X, Y, W, H                     int
	Name, Other                    string
	Score, Gap                     float64
	Corners                        int
	Uncertain                      bool
}
type choice struct {
	name, kind string
	s          float64
}

func (im Pixels) lit(b image.Rectangle) bool {
	count, blue := 0, 0
	low, high, detail := 255, 0, 0
	for y := 1; y < 12; y++ {
		for x := 1; x < 12; x++ {
			r, g, v := im.rgb(b.Min.X+x*b.Dx()/12, b.Min.Y+y*b.Dy()/12)
			// Desaturated offerings can have almost no navy background
			// and never reach the normal brightness cutoff. Look for
			// interior detail, excluding borders and the stack numeral.
			if x >= 2 && x <= 10 && y >= 2 && y <= 10 && (x >= 5 || y >= 5) {
				l := (r*77 + g*150 + v*29) >> 8
				low, high = min(low, l), max(high, l)
				if l >= 29 {
					detail++
				}
			}
			if max(r, g, v) > 64 {
				count++
			}
			if v-r > 16 || r-v > 25 {
				blue++
			}
		}
	}
	return count >= 4 || blue >= 26 || detail >= 5 && high-low >= 22
}
func (im Pixels) seal(b image.Rectangle, right bool) bool {
	n := 0
	for j := 0; j < 8; j++ {
		for i := 0; i < 8; i++ {
			if i+j > 9 {
				continue
			}
			x, y := int((.018+.028*float64(i))*float64(b.Dx())), int((.018+.028*float64(j))*float64(b.Dy()))
			px, py := b.Min.X+x, b.Min.Y+y
			if right {
				px, py = b.Max.X-1-x, b.Max.Y-1-y
			}
			r, g, v := im.rgb(px, py)
			if r > 120 && r > g*13/10 && g > 23 && g > v*13/10 && v < 98 {
				n++
			}
		}
	}
	return n >= 10
}
func (e *Engine) compare(im Pixels, g Grid, x, y int, z Size) Hit {
	refs := e.bySize[z]
	left, top := g.X+float64(x)*g.Step, g.Y+float64(y)*g.Step
	w, h := g.Step*float64(z.W), g.Step*float64(z.H)
	var opts [5]Vec
	for i, k := range []float64{1, .955, 1.048, .91, 1.10} {
		opts[i] = im.feature(left+.5*w*(1-k), top+.5*h*(1-k), w*k, h*k, z)
	}
	a, b := choice{s: -2}, choice{s: -2}
	for _, ref := range refs {
		score := similarity(ref.V, opts[0])
		if score > .27 {
			for _, o := range opts[1:] {
				score = max(score, similarity(ref.V, o))
			}
		}
		v := choice{ref.Name, ref.Kind, score}
		if score > a.s {
			b = a
			a = v
		} else if score > b.s && v.name != a.name {
			b = v
		}
	}
	if a.kind == "omen" && a.s >= .50 {
		a, b = e.identifyOmen(im, left, top, w, a)
	}
	hit := Hit{X: x, Y: y, W: z.W, H: z.H, Name: a.name, Other: b.name, Score: a.s, Gap: a.s - b.s}
	if a.kind == "omen" && a.s >= .50 {
		return hit
	}
	if a.kind != "unique" {
		hit.Name = ""
		return hit
	}
	if im.seal(g.box(x, y, 1, 1), false) {
		hit.Corners++
	}
	if im.seal(g.box(x+z.W-1, y+z.H-1, 1, 1), true) {
		hit.Corners++
	}
	return hit
}
func accept(v Hit) bool {
	if v.Uncertain || v.NeedsColor {
		return false
	}
	threshold, margin := .715, .10
	if v.W*v.H == 1 {
		threshold, margin = .77, .12
	}
	if v.Corners == 2 {
		threshold, margin = .605, .085
	}
	if v.Corners == 1 {
		threshold, margin = .67, .10
	}
	if v.W*v.H == 1 {
		threshold = max(threshold, .74)
		margin = max(margin, .10)
	}
	return v.Name != "" && v.Score >= threshold && v.Gap >= margin
}
func (e *Engine) detect(im Pixels, g Grid) []Hit {
	if !g.valid(im.Width, im.Height) {
		return nil
	}
	var lit [rows][cols]bool
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			lit[y][x] = im.lit(g.box(x, y, 1, 1))
		}
	}
	var out []Hit
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {

			for z := range e.bySize {
				if x+z.W > cols || y+z.H > rows {
					continue
				}
				count := 0
				for j := y; j < y+z.H; j++ {
					for i := x; i < x+z.W; i++ {
						if lit[j][i] {
							count++
						}
					}
				}
				if count*3 < z.H*z.W {
					if count > 0 && z.H == 4 {
						if v, ok := e.sparseWeapon(im, g, x, y, z); ok {
							out = append(out, v)
						}
					}
					continue
				}
				v := e.refine(im, g, e.compare(im, g, x, y, z), count)
				if !accept(v) && !v.NeedsColor {
					if v.Name == "" || !((v.Corners == 2 && v.Score > .44) || (v.Score > .76 && v.Gap < .12)) {
						continue
					}
					v.Uncertain = true
				}
				out = append(out, v)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Uncertain != b.Uncertain {
			return !a.Uncertain
		}
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return a.Name < b.Name
	})
	var kept []Hit
	for _, v := range out {
		overlap := false
		for _, old := range kept {
			if g.box(v.X, v.Y, v.W, v.H).Overlaps(g.box(old.X, old.Y, old.W, old.H)) {
				overlap = true
				break
			}
		}
		if !overlap {
			kept = append(kept, v)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Y*cols+kept[i].X < kept[j].Y*cols+kept[j].X })
	return kept
}
