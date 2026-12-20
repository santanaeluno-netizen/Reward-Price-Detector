package main

import (
	"math"
	"sort"
)

// A screen's height is only a hint. Window mode, UI scaling and missing
// margins all move the first row, even when the decoration is visible.
// Use narrow, repeated divider lines to measure the pitch in the still
// frame. An inventory also has lines, so require the Ritual ornament too.
func (im Pixels) dividers(vertical bool, start, end, along, span, unit float64) []float64 {
	length := im.Width
	if !vertical {
		length = im.Height
	}
	q := make([]float64, length)
	d := max(2, ir(unit*.075))
	const samples = 72
	for i := max(d, ir(start)); i <= min(length-d-1, ir(end)); i++ {
		sum := 0
		for j := 0; j < samples; j++ {
			a := ir(along + (float64(j)+.5)*span/samples)
			x, y, dx, dy := i, a, d, 0
			if !vertical {
				x, y, dx, dy = a, i, 0, d
			}
			change := im.grey(x, y) - (im.grey(x+dx, y+dy)+im.grey(x-dx, y-dy))/2
			// Limit the influence of artwork crossing an otherwise empty column.
			sum += min(34, max(-14, change))
		}
		q[i] = max(0., float64(sum)/samples-2.0)
	}
	f := make([]float64, length)
	for i := 1; i+1 < length; i++ {
		f[i] = min(32., q[i]+.39*(q[i-1]+q[i+1]))
	}
	return f
}

func fitAxis(values []float64, origin, pitch, radius float64, n int) (float64, float64) {
	best, pos := 0., origin
	for a := ir(origin - radius); a <= ir(origin+radius); a++ {
		val := 0.
		for i := 1; i < n; i++ {
			v := float64(a) + pitch*float64(i)
			id := int(math.Floor(v))
			if id >= 0 && id+1 < len(values) {
				val += values[id] + (v-float64(id))*(values[id+1]-values[id])
			}
		}
		if val > best {
			best, pos = val, float64(a)
		}
	}
	return pos, best / float64(n-1)
}

func fitGrid(im Pixels, hint Grid) (Grid, float64) {
	p := hint.Step
	x, y := hint.X, hint.Y+rows*p
	allX := im.dividers(true, x+.4*p, x+15.3*p, y-.32*p, -7.25*p, p)
	allY := im.dividers(false, y-12.5*p, y-.35*p, x+.42*p, 9*p, p)
	var grid Grid
	best := 0.
	for i := -150; i <= 215; i++ {
		pitch := p * (1. + float64(i)/600)
		if pitch < 21 || pitch*rows > y+p*.2 || pitch*cols+x-p*.2 > float64(im.Width) {
			continue
		}
		left, v := fitAxis(allX, x, pitch, .2*p, cols)
		bottom, h := fitAxis(allY, y, -pitch, .2*p, rows)
		score := math.Sqrt(v * h)
		g := Grid{left + .5, bottom + .5 - rows*pitch, pitch}
		if v >= 4 && h >= 4 && score > best && g.valid(im.Width, im.Height) {
			grid, best = g, score
		}
	}
	return grid, best
}
func (e *Engine) checkBadge(im Pixels, g Grid) float64 {
	s := g.Step / 70.18
	ox, oy := ir(g.X+30*s), ir(g.Y+705*s)
	best := 0.
	rad := max(3, ir(5*s))
	for y := oy - rad; y <= oy+rad; y++ {
		for x := ox - rad; x <= ox+rad; x++ {
			v := similarity(e.anchor, im.anchor(float64(x), float64(y), 80*s, 95*s))
			best = max(best, v)
		}
	}
	return best
}

func (e *Engine) locate(im Pixels) (Grid, float64) {
	hint, score := e.nominal(im)
	if hint.Step == 0 {
		return e.fromLines(im)
	}
	g, d := fitGrid(im, hint)
	if d > 0 {
		if score >= .69 && math.Abs(g.Step-hint.Step) < .004*g.Step && math.Abs(g.Y-hint.Y) < .060*g.Step && math.Abs(g.X-hint.X) < .060*g.Step {
			return hint, score
		}
		if a := e.checkBadge(im, g); a >= .69 {
			return g, a
		}
	}
	if score >= .84 {
		return hint, score
	}
	return e.fromLines(im)
}

// For nonstandard aspect ratios or margins the ornament can move outside
// both usual search bands. Locate repeated separators first, then verify
// the decoration just below the corresponding 12 by 10 board. Never accept
// a bare inventory grid or use a second screen capture.
func (e *Engine) fromLines(im Pixels) (Grid, float64) {
	if g, d := e.lineBand(im, .35, .255); d > 0 {
		return g, d
	}
	// A tooltip in the middle can cover all the lines in the first band.
	// Inspect the bottom rows of the same frame, with the same badge check.
	return e.lineBand(im, .58, .14)
}
func (e *Engine) lineBand(im Pixels, top, span float64) (Grid, float64) {
	if im.Width < 400 || im.Height < 400 {
		return Grid{}, 0
	}
	h, w := float64(im.Height), float64(im.Width)
	unit := 70.18 * h / 1440
	profile := im.dividers(true, 0, w, top*h, span*h, unit)
	var peaks []int
	for i := 1; i+1 < len(profile); i++ {
		if profile[i] > 6 && profile[i] > profile[i-1] && profile[i] >= profile[i+1] {
			peaks = append(peaks, i)
		}
	}
	if len(peaks) > 180 {
		sort.Slice(peaks, func(i, j int) bool { return profile[peaks[i]] > profile[peaks[j]] })
		peaks = peaks[:180]
		sort.Ints(peaks)
	}
	type proposal struct{ x, step, score float64 }
	var candidates []proposal
	for i, u := range peaks {
		for _, v := range peaks[i+1:] {
			if v-u < ir(7*.74*unit) {
				continue
			}
			if v-u > ir(10*1.37*unit) {
				break
			}
			for gap := 7; gap <= 10; gap++ {
				step := float64(v-u) / float64(gap)
				if step < max(21., unit*.74) || step > unit*1.37 {
					continue
				}
				for j := 1; j+gap < cols; j++ {
					x := float64(u) - float64(j)*step
					if x < -2 || x+cols*step > w+2 {
						continue
					}
					left, support := fitAxis(profile, x, step, 1, cols)
					if support >= 6 {
						candidates = append(candidates, proposal{left + .5, step, support})
					}
				}
			}
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })
	var used []proposal
	var best Grid
	confidence := 0.
	for _, c := range candidates {
		redundant := false
		for _, a := range used {
			if math.Abs(c.x-a.x) < .24*unit && math.Abs(c.step-a.step) < .024*unit {
				redundant = true
				break
			}
		}
		if redundant {
			continue
		}
		if len(used) >= 10 {
			break
		}
		used = append(used, c)
		f := im.dividers(false, 0, h, c.x+.42*c.step, 11*c.step, c.step)
		bottom0 := max(ir(.54*h), ir(rows*c.step))
		for y := bottom0; y <= ir(h-1.32*c.step); y++ {
			_, s := fitAxis(f, float64(y), -c.step, 0, rows)
			if s < 5 {
				continue
			}
			g := Grid{c.x, float64(y) + .5 - rows*c.step, c.step}
			if !g.valid(im.Width, im.Height) {
				continue
			}
			// An approximate two-axis match is only a proposal. Compare the
			// actual badge to rule out partial windows and inventory slots.
			if a := max(e.checkBadge(im, g), im.favoursFrame(g)); a >= .69 && a > confidence {
				confidence, best = a, g
			}
			y += max(1, ir(c.step*.07))
		}
		if confidence >= .84 {
			break
		}
	}
	if confidence >= .69 {
		if g, d := fitGrid(im, best); d > 0 {
			if a := max(e.checkBadge(im, g), im.favoursFrame(g)); a >= .69 {
				return g, a
			}
		}
		return best, confidence
	}
	return Grid{}, 0
}
