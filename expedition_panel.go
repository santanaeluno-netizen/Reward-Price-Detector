package main

import (
	"image"
	"math"
	"sort"
)

// Runeshape Combinations uses a warm parchment panel, dark, right-aligned
// English labels, and square runes on the left. All coordinates below are
// measured from the current frame, never from a fixed monitor position.
type expBox struct {
	Left, Top, Right, Bottom float64
}

func (b expBox) rect(w, h int) image.Rectangle {
	if b.Left < 0 || b.Top < 0 || b.Right > 1 || b.Bottom > 1 || b.Right <= b.Left || b.Bottom <= b.Top {
		return image.Rectangle{}
	}
	return image.Rect(ir(b.Left*float64(w)), ir(b.Top*float64(h)), ir(b.Right*float64(w)), ir(b.Bottom*float64(h)))
}
func expCorners(a, b image.Point, w, h int) (expBox, bool) {
	if a.X < 0 || a.Y < 0 || b.X > w || b.Y > h || b.X-a.X < 165 || b.Y-a.Y < 32 || w < 1 || h < 1 {
		return expBox{}, false
	}
	return expBox{float64(a.X) / float64(w), float64(a.Y) / float64(h), float64(b.X) / float64(w), float64(b.Y) / float64(h)}, true
}

type expBand struct {
	box   image.Rectangle
	paper int
}
type expList struct {
	box   image.Rectangle
	bands []expBand
}

func (im Pixels) paperPanels(minRed int) []image.Rectangle {
	// Majority filter at reduced resolution joins the rows through narrow shadows.
	step := min(8, max(2, im.Height/480))
	w, h := im.Width/step, im.Height/step
	if w < 50 || h < 20 || w*h > 7000000 {
		return nil
	}
	stride := w + 1
	sat := make([]int32, (h+1)*stride)
	for y := 0; y < h; y++ {
		var total int32
		for x := 0; x < w; x++ {
			r, g, b := im.rgb(x*step+step/2, y*step+step/2)
			if r > minRed && r < 245 && g >= b+2 && r >= g-4 && r-b >= 9 && r-b < 84 && r*20 < b*31+200 {
				total++
			}
			sat[(y+1)*stride+x+1] = sat[y*stride+x+1] + total
		}
	}
	mask := make([]bool, w*h)
	for y := 2; y < h-2; y++ {
		for x := 2; x < w-2; x++ {
			l, u := x-2, (y-2)*stride
			d := u + 5*stride
			mask[y*w+x] = sat[d+l+5]-sat[d+l]-sat[u+l+5]+sat[u+l] >= 16
		}
	}
	type block struct {
		size int
		box  image.Rectangle
	}
	var found []block
	q := make([]int, 0, 8192)
	for start, on := range mask {
		if !on {
			continue
		}
		mask[start] = false
		q = append(q[:0], start)
		x1, y1, x2, y2 := w, h, 0, 0
		for j := 0; j < len(q); j++ {
			p := q[j]
			x, y := p%w, p/w
			x1, y1, x2, y2 = min(x1, x), min(y1, y), max(x2, x+1), max(y2, y+1)
			for _, to := range [4]int{p - 1, p + 1, p - w, p + w} {
				if mask[to] {
					mask[to] = false
					q = append(q, to)
				}
			}
		}
		bw, bh := x2-x1, y2-y1
		if bw*step < 160 || bw*step > im.Height*13/10 || bh*step < 30 || len(q)*100 < 47*bw*bh || bh*4 > bw*11 {
			continue
		}
		found = append(found, block{len(q), image.Rect(x1*step, y1*step, x2*step, y2*step)})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].size > found[j].size })
	var out []image.Rectangle
	for _, v := range found[:min(5, len(found))] {
		out = append(out, v.box)
	}
	return out
}
func (im Pixels) background(r image.Rectangle) int {
	var bins [256]int
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		for x := r.Min.X; x < r.Max.X; x += 2 {
			bins[im.grey(x, y)]++
			n++
		}
	}
	sum := 0
	for i, c := range bins {
		sum += c
		if 4*sum >= 3*n {
			return i
		}
	}
	return 0
}

// The last rune can be closer to the quantity than two words are to
// each other. Its frame runs above and below the lettering, with a strip
// of blank parchment on the right. Require both ends of that border so
// an ordinary word space or the stroke of a digit cannot split the label.
func (im Pixels) runeTileEdge(x, center, radius, inset, paper int) bool {
	if center-radius < 0 || center+radius >= im.Height || x+inset >= im.Width {
		return false
	}
	for _, direction := range [...]int{-1, 1} {
		hits := 0
		for dy := 1; dy <= radius; dy++ {
			y := center + direction*dy
			dark, light := im.grey(x, y), im.grey(x+inset, y)
			if dark*100 < paper*74 && light*100 >= paper*80 && (light-dark)*5 >= paper {
				hits++
			}
		}
		if hits*5 < radius*4 {
			return false
		}
	}
	return true
}

func (im Pixels) findBands(b image.Rectangle) []expBand {
	if b.Dx() < 155 || b.Dy() < 26 || !b.In(image.Rect(0, 0, im.Width, im.Height)) {
		return nil
	}
	scale := float64(b.Dx()) / 538
	px := func(f float64) int { return max(1, ir(f*scale)) }
	// A short vertical scan at the end of each title avoids the runes at left.
	left, right := b.Max.X-px(101), b.Max.X-px(19)
	active := make([]bool, b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		bg := im.background(image.Rect(left, y-px(9), right, y+px(9)))
		if bg < 45 {
			continue
		}
		dark := 0
		for x := left; x < right; x++ {
			if im.grey(x, y)*100 < bg*55 {
				dark++
			}
		}
		active[y-b.Min.Y] = dark >= px(3) && dark*10 < (right-left)*7
	}
	var bands []expBand
	for i := 0; i < len(active); {
		if !active[i] {
			i++
			continue
		}
		start, stop := i, i
		for i < len(active) && i-stop <= px(2)+1 {
			if active[i] {
				stop = i
			}
			i++
		}
		if stop-start+1 < px(7) || stop-start+1 > px(25) {
			continue
		}
		center := b.Min.Y + (start+stop)/2
		paper := im.background(image.Rect(left, center-px(11), right, center+px(11)))
		// Walk backwards to a wide gap or a verified rune frame.
		end, first, blank := 0, 0, 0
		shortGap, radius := max(4, px(5)), max(7, px(14))
		for x := b.Max.X - px(10); x > b.Min.X+px(4); x-- {
			if blank >= shortGap && im.grey(x, center)*100 < paper*74 &&
				im.runeTileEdge(x, center, radius, shortGap/2, paper) {
				break
			}
			n := 0
			for yy := center - px(10); yy <= center+px(10); yy++ {
				if im.grey(x, yy)*100 < paper*47 {
					n++
				}
			}
			if n >= max(1, px(1)) {
				if end == 0 {
					end = x + 1
				}
				first = x
				blank = 0
			} else if end != 0 {
				blank++
				if blank >= max(11, px(13)) {
					break
				}
			}
		}
		if end-first < px(50) || end < b.Max.X-px(37) || first < b.Min.X+px(10) {
			continue
		}
		// Descenders and the last pixels of a high-resolution
		// italic glyph can extend past the usual 24-pixel band.
		halfHeight := max(px(12), (stop-start+2)/2)
		box := image.Rect(first-px(2), center-halfHeight, end+px(4), center+halfHeight).Intersect(b)
		if box.Dy() < px(19) {
			continue
		}
		if len(bands) > 0 && center-bands[len(bands)-1].box.Min.Y < px(37) {
			continue
		}
		bands = append(bands, expBand{box, paper})
		if len(bands) == 20 {
			break
		}
	}
	return bands
}

// A common suffix (for example, Alloy) aligns even when every row is
// clipped in the same place. Verify the empty margin beyond the last glyph
// using pixels from this same frame, including immediately outside the ROI.
func (im Pixels) clearRight(row expBand, width int) bool { return im.clearGap(row, width, 9) }
func (im Pixels) clearGap(row expBand, width, gap int) bool {
	px := func(n int) int { return max(1, ir(float64(n*width)/538)) }
	end := row.box.Max.X - px(4)
	if end+px(gap) > im.Width {
		return false
	}
	for x := end; x < end+px(gap); x++ {
		n := 0
		for y := row.box.Min.Y + px(2); y < row.box.Max.Y-px(2); y++ {
			if im.grey(x, y)*100 < row.paper*47 {
				n++
			}
		}
		if n >= px(1) {
			return false
		}
	}
	return true
}

// The bevel can start less than a letter away, particularly on rows with
// a scroll bar. Look for a strip of bright paper followed by a persistent
// vertical shadow. Ink alone cannot qualify as a panel boundary.
func (im Pixels) bevel(row expBand, width int) bool {
	px := func(n int) int { return max(1, ir(float64(width*n)/538)) }
	end := row.box.Max.X - px(4)
	if end+px(12) > im.Width {
		return false
	}
	mid := (row.box.Min.Y + row.box.Max.Y) / 2
	high, low := 0, 255
	for x := end; x < end+px(12); x++ {
		n := 0
		for y := mid - px(9); y < mid+px(9); y++ {
			n += im.grey(x, y)
		}
		mean := n / (2 * px(9))
		if x < end+px(4) {
			high = max(high, mean)
		}
		if x >= end+px(6) && mean < low {
			// A neighboring letter can be dark through the middle of a
			// word. Check the same column above and below the strokes.
			outer := 0
			for dy := px(11); dy < px(16); dy++ {
				outer += im.grey(x, mid-dy) + im.grey(x, mid+dy)
			}
			if outer*100 < row.paper*85*2*(px(16)-px(11)) {
				low = mean
			}
		}
	}
	return high*100 >= row.paper*83 && low*100 <= high*76
}

func (im Pixels) panelBevel(p expList) bool {
	n := 0
	for _, b := range p.bands {
		if im.bevel(b, p.box.Dx()) {
			n++
		}
	}
	return n*2 > len(p.bands)
}

// A first scan may have been calibrated with just a few rewards. The
// list can grow above or below those rows. Only consider a candidate on
// the same parchment, with matching scale and substantial overlap.
func sameExpeditionPanel(selection, panel image.Rectangle) bool {
	overlap := selection.Intersect(panel)
	return !overlap.Empty() &&
		min(selection.Dx(), panel.Dx())*4 >= max(selection.Dx(), panel.Dx())*3 &&
		overlap.Dx()*4 >= min(selection.Dx(), panel.Dx())*3 &&
		overlap.Dy()*2 >= min(selection.Dy(), panel.Dy())
}

func (candidate expList) extends(selected expList) bool {
	if len(candidate.bands) == 0 || len(candidate.bands) < len(selected.bands) {
		return false
	}
	if len(selected.bands) == 0 {
		return true
	}
	// A matching crop wins ties unless a too-narrow box stopped at
	// inter-word spaces before a shared suffix such as " Orb".
	if len(candidate.bands) == len(selected.bands) &&
		candidate.bands[0].box.Max.X-selected.bands[0].box.Max.X <= selected.box.Dx()/40 {
		return false
	}
	matched := 0
	for _, prior := range selected.bands {
		y := (prior.box.Min.Y + prior.box.Max.Y) / 2
		for _, current := range candidate.bands {
			dx := current.box.Max.X - prior.box.Max.X
			if y >= current.box.Min.Y && y < current.box.Max.Y && max(dx, -dx)*6 <= candidate.box.Dx() {
				matched++
				break
			}
		}
	}
	return matched*4 >= len(selected.bands)*3
}

func (im Pixels) expedition(area expBox) expList {
	manual := area.rect(im.Width, im.Height)
	var best expList
	if !manual.Empty() {
		best = im.expPanelRows([]image.Rectangle{manual})
	}
	// A dark frame needs the lower threshold. In a warm, brown scene it
	// can merge the parchment with the map. Re-segment the SAME frame
	// using just the brighter paper. Do not replace the saved calibration.
	for _, floor := range []int{57, 104} {
		panels := im.paperPanels(floor)
		if !manual.Empty() {
			nearby := panels[:0]
			for _, p := range panels {
				if sameExpeditionPanel(manual, p) {
					nearby = append(nearby, p)
				}
			}
			panels = nearby
		}
		full := im.expPanelRows(panels)
		// Auto mode can compare disjoint panels. A one-row false positive
		// on the map must not anchor the next pass to the wrong position.
		// With equal coverage, a visible paper edge outweighs a longer
		// crop. The latter may contain the frame or scroll bar.
		if len(full.bands) > 0 && len(full.bands) == len(best.bands) {
			edge := im.panelBevel(full)
			if edge != im.panelBevel(best) {
				if edge {
					best = full
				}
				continue
			}
		}
		if manual.Empty() && len(full.bands) > len(best.bands) || full.extends(best) {
			best = full
		}
	}
	return best
}

func (im Pixels) expPanelRows(panels []image.Rectangle) expList {
	bestScore := -1
	var best expList
	for _, p := range panels {
		// Probe both sides of the selected right edge. A broad selection
		// may include the frame; a tight one may end inside the final word.
		// Leave the vertical limits and the left edge under user control.
		for offset := -13; offset <= 9; offset++ {
			r := p
			r.Max.X += ir(float64(p.Dx()*offset) / 100)
			if r.Max.X > im.Width {
				continue
			}
			rows := im.findBands(r)
			if len(rows) == 0 {
				continue
			}
			var ends []int
			for _, row := range rows {
				ends = append(ends, row.box.Max.X)
			}
			sort.Ints(ends)
			median := ends[len(ends)/2]
			// Use a smaller gutter only if most aligned rows show
			// the bevel. Still reject cuts through letters in every row.
			edge := im.panelBevel(expList{r, rows})
			gap := 9
			if edge {
				gap = 5
			}
			aligned := rows[:0]
			for _, row := range rows {
				if math.Abs(float64(row.box.Max.X-median)) <= float64(r.Dx())*.012 && im.clearGap(row, r.Dx(), gap) {
					aligned = append(aligned, row)
				}
			}
			if len(aligned) == 0 || len(aligned)*2 < len(rows) {
				continue
			}
			score := len(aligned)*100 - (len(rows)-len(aligned))*10 - max(offset, -offset)
			if edge {
				score += 24
			}
			if score > bestScore {
				bestScore = score
				best = expList{r, aligned}
			}
		}
	}
	return best
}

// Normalize each row against its own paper instead of a fixed brightness.
// A white margin isolates the text and avoids leaking adjacent icon edges.
func (im Pixels) ocrCrop(row expBand, height int) *image.Gray {
	b := row.box
	scale := float64(height) / float64(max(1, b.Dy()))
	pad := height / 2
	w := ir(float64(b.Dx()) * scale)
	dst := image.NewGray(image.Rect(0, 0, w+2*pad, height+2*pad))
	for i := range dst.Pix {
		dst.Pix[i] = 255
	}
	for j := 0; j < height; j++ {
		for i := 0; i < w; i++ {
			x := b.Min.X + min(b.Dx()-1, int((float64(i)+.5)/scale))
			y := b.Min.Y + min(b.Dy()-1, int((float64(j)+.5)/scale))
			l := float64(im.grey(x, y)) / float64(max(1, row.paper))
			dst.Pix[(pad+j)*dst.Stride+pad+i] = byte(math.Min(255, math.Max(0, (l-.20)*445)))
		}
	}
	return dst
}
