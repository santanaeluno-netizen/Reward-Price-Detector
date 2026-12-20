package main

import (
	"image"
	"math"
)

// Shape matching uses contrast-normalized luminance. The same operation
// runs on the catalogue and the single frame supplied by the player.
type stencil struct {
	indices []int
	vectors []Vec
}

func (s stencil) project(v Vec) Vec {
	sum := 0
	for _, i := range s.indices {
		sum += int(v.Bytes[i])
	}
	avg := (sum + len(s.indices)/2) / len(s.indices)
	a := make([]byte, len(s.indices))
	for j, i := range s.indices {
		a[j] = boundbyte(int(v.Bytes[i]) - avg)
	}
	return norm(a)
}
func makeStencil(z Size, refs []Signature) stencil {
	var s stencil
	pos := 0
	for j := 0; j < fh; j++ {
		for i := 0; i < fw; i++ {
			u, v := (float64(i)+.5)/fw, (float64(j)+.5)/fh
			x, y := u*float64(z.W), v*float64(z.H)
			r, b := float64(z.W)-x, float64(z.H)-y
			if excluded(x, y, r, b) {
				continue
			}
			idx := pos
			pos += 3
			// The icon corners can carry stack counts, deferral stamps and
			// price badges that are absent from the source artwork.
			if min(x, y, r, b) < .082 || (x < .48 && y < .48) || (b < .42 && r < .42) {
				continue
			}
			if z.W*z.H > 1 && b < .52 {
				continue
			}
			// The socket in the centre is circular, fixed in game-cell units.
			if z.H >= 4 && math.Hypot(x-.5*float64(z.W), y-.5*float64(z.H)) < .44 {
				continue
			}
			s.indices = append(s.indices, idx)
		}
	}
	for _, v := range refs {
		s.vectors = append(s.vectors, s.project(v.V))
	}
	return s
}
func (im Pixels) desaturated(b image.Rectangle) bool {
	// Ignore the navy background and any white quantity glyph.
	active, colored := 0, 0
	for j := 2; j < 23; j++ {
		for i := 2; i < 23; i++ {
			if i < 8 && j < 8 {
				continue
			}
			r, g, bl := im.rgb(b.Min.X+i*b.Dx()/25, b.Min.Y+j*b.Dy()/25)
			if max(r, g, bl) < 51 {
				continue
			}
			active++
			if max(r, g, bl)-min(r, g, bl) >= 30 {
				colored++
			}
		}
	}
	return active < 5 || colored*14 < active
}
func (e *Engine) structure(im Pixels, g Grid, x, y int, z Size) Hit {
	s := e.masks[z]
	refs := e.bySize[z]
	a, b := choice{s: -2}, choice{s: -2}
	step := g.Step
	left, top := g.X+float64(x)*step, g.Y+float64(y)*step
	w, h := float64(z.W)*step, float64(z.H)*step
	// Search small shifts relative to a cell, not the whole screen.
	var variants []Vec
	for _, k := range []float64{1, .955, 1.045, .91, 1.09} {
		for _, dx := range []float64{0, -.032, .032} {
			for _, dy := range []float64{0, -.032, .032} {
				f := im.feature(left+dx*step+w*(1-k)*.5, top+dy*step+h*(1-k)*.5, w*k, h*k, z)
				variants = append(variants, s.project(f))
			}
		}
	}
	for i, v := range refs {
		ref := s.vectors[i]
		best := similarity(ref, variants[0])
		// Compressed or dim edges may shift the peak by a pixel. Include
		// large icons at all offsets even with a weak centred response.
		if best >= .26 || z.W*z.H >= 4 {
			for _, test := range variants[1:] {
				best = max(best, similarity(ref, test))
			}
		}
		c := choice{v.Name, v.Kind, best}
		if best > a.s {
			b, a = a, c
		} else if c.name != a.name && c.s > b.s {
			b = c
		}
	}
	if a.kind != "unique" && a.kind != "omen" {
		a.name = ""
	}
	return Hit{X: x, Y: y, W: z.W, H: z.H, Name: a.name, Other: b.name, Score: a.s, Gap: a.s - b.s}
}

// Derive colour-dependent families from visual similarity at load time.
// Names and prices do not influence the ranking of the candidates.
func (e *Engine) colourFamilies() map[string]bool {
	refs := e.bySize[Size{1, 1}]
	family := map[string]bool{}
	for i, a := range refs {
		if a.Kind != "omen" {
			continue
		}
		for j := i + 1; j < len(refs); j++ {
			b := refs[j]
			if b.Kind == "omen" && similarity(e.tiles[i].Shape, e.tiles[j].Shape) >= .82 {
				family[a.Name] = true
				family[b.Name] = true
			}
		}
	}
	return family
}

func (e *Engine) refine(im Pixels, g Grid, v Hit, count int) Hit {
	z := Size{v.W, v.H}
	valid := accept(v)
	dim := z == (Size{1, 1}) && im.desaturated(g.box(v.X, v.Y, 1, 1))
	needsHue := e.family[v.Name] && dim
	if valid && !needsHue {
		return v
	}
	// Only revisit plausible regions. Nothing is sampled from the screen here.
	// A bright frame or socket can dominate the unmasked descriptor on
	// a large, dark item. Require both a clear first choice and a
	// separated second opinion for such cases.
	occluded := z.W*z.H >= 4 && count*2 >= z.W*z.H && v.Gap >= .10 && v.Score < .4
	if !dim && (v.Name == "" || (v.Score < .4 && !occluded) || (count*2 < z.W*z.H && v.Score < .60)) {
		return v
	}
	other := e.structure(im, g, v.X, v.Y, z)
	if needsHue || (dim && e.family[other.Name] && other.Score >= .77) {
		if e.family[other.Name] && other.Score >= .77 {
			v = other
		}
		v.Uncertain = true
		v.NeedsColor = true
		return v
	}
	if other.Name == "" || e.family[other.Name] || (occluded && other.Gap < .20) {
		return v
	}
	// The muted glow can knock an Omen out of the colour shortlist.
	// Require two different crops to agree across the entire 1x1 catalogue.
	if dim && isOmen(other.Name) && other.Score >= .89 && other.Gap >= .09 {
		whole := e.fullTileShape(im, g, v.X, v.Y)
		if whole.Name == other.Name && whole.Score >= .89 && whole.Gap >= .12 {
			whole.ByShape = true
			return whole
		}
	}
	// An unambiguous, aligned silhouette and the unmasked descriptor must
	// agree. Unrelated look-alikes cannot win just by removing some pixels.
	// For a visually distinct Omen require agreement of both classifiers.
	// The product of their runner-up scores bounds every alternative
	// from above, even when the two runners-up are different.
	if isOmen(v.Name) && other.Name == v.Name && v.Score >= .82 && other.Score >= .90 && v.Gap >= .10 && other.Gap >= .05 {
		joint := v.Score * other.Score
		runnerUp := max(0, v.Score-v.Gap) * max(0, other.Score-other.Gap)
		consensus := v
		consensus.Score, consensus.Gap, consensus.ByShape = joint, joint-runnerUp, true
		if accept(consensus) {
			return consensus
		}
	}
	if z.W*z.H == 1 && (other.Gap < .20 || v.Gap < .15 || v.Score < .56) {
		return v
	}
	if other.Name == v.Name && other.Score >= .77 && other.Gap >= .12 && v.Gap >= .05 {
		other.ByShape = true
		return other
	}
	return v
}

// fullTileShape uses the wider, stack-neutral mask as a cross-check.
func (e *Engine) fullTileShape(im Pixels, g Grid, x, y int) Hit {
	z := Size{1, 1}
	w := g.Step
	left, top := g.X+float64(x)*w, g.Y+float64(y)*w
	var samples []Vec
	for _, dx := range []float64{0, -.022, .022} {
		for _, dy := range []float64{0, -.022, .022} {
			samples = append(samples, tile(im.feature(left+w*dx, top+w*dy, w, w, z)).Shape)
		}
	}
	a, b := choice{s: -2}, choice{s: -2}
	for i, r := range e.bySize[z] {
		best := -2.
		for _, q := range samples {
			best = max(best, similarity(q, e.tiles[i].Shape))
		}
		c := choice{r.Name, r.Kind, best}
		if best > a.s {
			b, a = a, c
		} else if best > b.s && r.Name != a.name {
			b = c
		}
	}
	if a.kind != "omen" {
		a.name = ""
	}
	return Hit{X: x, Y: y, W: 1, H: 1, Name: a.name, Other: b.name, Score: a.s, Gap: a.s - b.s}
}

// A long, thin weapon can occupy just a couple of visibly bright cells.
// Require separate full-image and masked rankings on the entire rectangle.
func (e *Engine) sparseWeapon(im Pixels, g Grid, x, y int, z Size) (Hit, bool) {
	v := e.compare(im, g, x, y, z)
	if v.Name == "" || v.Score < .6 || v.Gap < .10 {
		return Hit{}, false
	}
	shape := e.structure(im, g, x, y, z)
	if shape.Name != v.Name || shape.Score < .9 || shape.Gap < .15 {
		return Hit{}, false
	}
	shape.ByShape = true
	return shape, accept(shape)
}
