package main

import (
	"math"
	"strings"
)

func isOmen(name string) bool { return strings.HasPrefix(name, "Omen of ") }

// A number in the upper left of a stack is not part of its icon.
// Reweight the colour independently of brightness: several Omens have
// nearly identical frames, but different glows. Reuse the existing local
// catalogue and compare against all 1x1 items, including non-Omens.
type Tile struct{ Shape, Chroma Vec }

func tileMask() []int {
	var out []int
	offset := 0
	for j := 0; j < fh; j++ {
		for i := 0; i < fw; i++ {
			x, y := (float64(i)+.5)/fw, (float64(j)+.5)/fh
			if excluded(x, y, 1-x, 1-y) {
				continue
			}
			if !(x < .33 && y < .38) && min(x, 1-x, y, 1-y) > .067 {
				out = append(out, offset)
			}
			offset += 3
		}
	}
	return out
}

var tileChannels = tileMask()

func tile(v Vec) Tile {
	var mean [3]int
	for _, i := range tileChannels {
		for k := 0; k < 3; k++ {
			mean[k] += int(v.Bytes[i+k])
		}
	}
	for k := range mean {
		mean[k] /= len(tileChannels)
	}
	shape := make([]byte, 0, len(tileChannels))
	hue := make([]byte, 0, 2*len(tileChannels))
	for _, i := range tileChannels {
		shape = append(shape, boundbyte(int(v.Bytes[i])-mean[0]))
		hue = append(hue, boundbyte(int(v.Bytes[i+1])-mean[1]), boundbyte(int(v.Bytes[i+2])-mean[2]))
	}
	return Tile{norm(shape), norm(hue)}
}

func (e *Engine) identifyOmen(im Pixels, left, top, w float64, a choice) (choice, choice) {
	var opt []Tile
	for _, dx := range []float64{0, -.021, .021} {
		for _, dy := range []float64{0, -.021, .021} {
			for _, k := range []float64{1, .955, 1.045} {
				opt = append(opt, tile(im.feature(left+w*(dx+.5*(1-k)), top+w*(dy+.5*(1-k)), w*k, w*k, Size{1, 1})))
			}
		}
	}
	best, second := choice{s: -2}, choice{s: -2}
	for i, r := range e.bySize[Size{1, 1}] {
		q := e.tiles[i]
		if similarity(q.Shape, opt[0].Shape) < .21 && !isOmen(r.Name) {
			continue
		}
		score := -1.
		for _, v := range opt {
			sc := similarity(q.Shape, v.Shape)
			if sc < .35 {
				continue
			}
			color := similarity(q.Chroma, v.Chroma)
			score = math.Max(score, .58*sc+.42*color)
		}
		c := choice{r.Name, r.Kind, score}
		if c.s > best.s {
			second, best = best, c
		} else if c.s > second.s && c.name != best.name {
			second = c
		}
	}
	if best.kind != "omen" {
		return choice{}, choice{}
	}
	if best.name != a.name {
		second.s = best.s
	}
	return best, second
}
