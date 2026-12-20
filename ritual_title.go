package main

import (
	"context"
	"errors"
	"image"
	"math"
	"sort"
	"strings"
	"time"
)

type tipLine struct {
	box    image.Rectangle
	unique bool
	score  float64
}
type tipResult struct {
	name     string
	title    image.Rectangle
	currency bool
}
type tipScan struct {
	pos   image.Point
	grid  Grid
	names map[string]tipResult
}

var errNoTip = errors.New("No se pudo confirmar el nombre. Deja la ficha visible y repite Ctrl + Alt + T.")

// The in-game font uses small caps, punctuation and tightly spaced words.
// Do not guess a nearby item name when a character is missing.
func titleKey(name string) string {
	var text strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			text.WriteRune(r)
		case r == ' ' || r == '-' || r == '\'' || r == '’' || r == ',' || r == '.' || r == '‘':
		default:
			return ""
		}
	}
	if text.Len() < 4 || text.Len() > 65 {
		return ""
	}
	return text.String()
}
func (e *Engine) titleNames(p Prices) map[string]tipResult {
	m := map[string]tipResult{}
	add := func(name string, currency bool) {
		key := titleKey(name)
		if key == "" {
			return
		}
		if old, exists := m[key]; exists && (normName(old.name) != normName(name) || old.currency != currency) {
			m[key] = tipResult{}
			return
		}
		m[key] = tipResult{name: name, currency: currency}
	}
	for _, list := range e.bySize {
		for _, v := range list {
			if v.Kind == "unique" || v.Kind == "omen" {
				add(v.Name, v.Kind == "omen")
			}
		}
	}
	for _, q := range p.Found {
		add(q.Name, q.Exchange)
	}
	for _, q := range p.Rewards {
		if q.Exchange && q.Category != "UncutGems" {
			add(q.Name, true)
		}
	}
	return m
}

func titleInk(r, g, b int, unique bool) bool {
	if unique {
		return r >= 120 && r-g >= 44 && r-b >= 68 && g >= 39 && g*10 >= r*3
	}
	return r >= 116 && g >= 105 && b >= 68 && r >= b-9 && g >= b-12 && r-g < 55 && r-b < 98
}

// Connect neighbouring glyph strokes horizontally. Search around the
// cursor at the scale of the Ritual grid, independently of monitor DPI.
func (im Pixels) titleRule(box image.Rectangle) bool {
	// Look for the long rule immediately above a title, not the blue
	// modifiers, flavour text, tribute counter or the name of the item base.
	for y := max(0, box.Min.Y-box.Dy()); y < box.Min.Y-1; y++ {
		count := 0
		for i := 1; i <= 40; i++ {
			r, g, b := im.rgb(box.Min.X+i*box.Dx()/41, y)
			if r > 75 && r >= b-5 && g > 24 {
				count++
			}
		}
		if count >= 26 {
			return true
		}
	}
	return false
}

func (im Pixels) titleLines(pos image.Point, step float64) []tipLine {
	px := func(n float64) int { return max(1, ir(n*step)) }
	region := image.Rect(pos.X-px(10), 0, pos.X+px(10), pos.Y+px(5)).Intersect(image.Rect(0, 0, im.Width, im.Height))
	w, h := region.Dx(), region.Dy()
	if w <= 0 || h <= 0 || w*h > 16000000 {
		return nil
	}
	var lines []tipLine
	for _, unique := range []bool{true, false} {
		gap := px(.24)
		// A one-dimensional closing operation joins letters but leaves the
		// decorative border and the next line outside the OCR crop.
		mask := make([]byte, w*h)
		for y := 0; y < h; y++ {
			last := -gap - 1
			for x := 0; x < w; x++ {
				r, g, b := im.rgb(region.Min.X+x, region.Min.Y+y)
				if !titleInk(r, g, b, unique) {
					continue
				}
				if x-last <= gap {
					for k := last + 1; k < x; k++ {
						mask[y*w+k] = 1
					}
				}
				mask[y*w+x] = 2
				last = x
			}
		}
		queue := make([]int, 0, 4096)
		for i, v := range mask {
			if v == 0 {
				continue
			}
			queue = append(queue[:0], i)
			mask[i] = 0
			l, t, r, b := w, h, 0, 0
			for j := 0; j < len(queue); j++ {
				pt := queue[j]
				x, y := pt%w, pt/w
				l = min(l, x)
				r = max(r, x+1)
				t = min(t, y)
				b = max(b, y+1)
				for _, d := range [4]int{-1, 1, -w, w} {
					n := pt + d
					if n < 0 || n >= len(mask) || mask[n] == 0 || d == -1 && x == 0 || d == 1 && x == w-1 {
						continue
					}
					mask[n] = 0
					queue = append(queue, n)
				}
			}
			dx, dy := r-l, b-t
			if dy < max(6, px(.15)) || dy > px(.52) || dx < px(1.1) || dx > px(14) || dx < dy*3 || dx > dy*41 || len(queue) < dx*dy/4 {
				continue
			}
			box := image.Rect(l, t, r, b).Add(region.Min)
			cx, cy := (box.Min.X+box.Max.X)/2, (box.Min.Y+box.Max.Y)/2
			dist := math.Abs(float64(cx-pos.X)) / step
			if dist > 7.7 || float64(cy-pos.Y) > step*4 {
				continue
			}
			// Reject bright scenery. The lettering sits on an almost black panel.
			background := im.background(box.Inset(-px(.11)))
			if background > 151 {
				continue
			}
			score := 4.0 - dist*.52 - math.Abs(float64(cy-pos.Y)/step)*.08 - math.Abs(float64(dy)/step-.29)*6
			if unique {
				score += 1.1
			}
			if dx > px(3) {
				score += .7
			}
			if im.titleRule(box) {
				score += 5
			} else if !unique {
				continue
			}
			lines = append(lines, tipLine{box, unique, score})
		}
	}
	// A unique item's second orange line is its base. Do not read it as a
	// separate item. Demote ordinary body text and keep the work bounded.
	for i, a := range lines {
		if !a.unique {
			continue
		}
		for _, b := range lines {
			if !b.unique || a.box == b.box || math.Abs(float64(a.box.Min.X+a.box.Max.X-b.box.Min.X-b.box.Max.X)) > step*.55 {
				continue
			}
			d := b.box.Min.Y - a.box.Min.Y
			if d > px(.18) && d < px(.66) {
				lines[i].score += 3
			}
			if d < -px(.18) && d > -px(.66) {
				lines[i].score -= 5
			}
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].score > lines[j].score })
	end := 0
	for end < len(lines) && end < 6 && lines[end].score >= 5 {
		end++
	}
	return lines[:end]
}

func (im Pixels) titleCrop(line tipLine, height int, isolate bool) *image.Gray {
	box := line.box.Inset(-max(1, line.box.Dy()/6))
	scale := float64(height) / float64(box.Dy())
	w := ir(float64(box.Dx()) * scale)
	pad := height / 2
	dst := image.NewGray(image.Rect(0, 0, w+2*pad, height+2*pad))
	for i := range dst.Pix {
		dst.Pix[i] = 255
	}
	for j := 0; j < height; j++ {
		for i := 0; i < w; i++ {
			x, y := box.Min.X+int(float64(i)/scale), box.Min.Y+int(float64(j)/scale)
			r, g, b := im.rgb(x, y)
			value := (r + g) / 2
			if line.unique {
				value = r
				// The orange unique name can touch similarly bright ornaments.
				// Suppress the neutral/gold background without editing the OCR text.
				if isolate {
					value = min(2*(r-100), 3*(r-g), 2*(r-b))
				}
			} else if b > r+25 {
				value = 0
			}
			dst.Pix[(j+pad)*dst.Stride+i+pad] = uint8(255 - min(255, max(0, (value-45)*2)))
		}
	}
	return dst
}

func (r *rowReader) readTitle(ctx context.Context, im Pixels, t tipScan) (tipResult, error) {
	var result tipResult
	for _, line := range im.titleLines(t.pos, t.grid.Step) {
		if ctx.Err() != nil {
			return tipResult{}, ctx.Err()
		}
		first := ""
		heights := []int{42, 56, 66}
		if line.unique && im.titleRule(line.box) {
			heights = append(heights, 36, 52, 62)
		}
		for i, height := range heights {
			if i == 2 && first == "" {
				continue
			}
			s, err := r.recognize(ctx, im.titleCrop(line, height, i >= 3))
			if err != nil {
				return tipResult{}, err
			}
			key := titleKey(s)
			m, ok := t.names[key]
			if !ok || m.name == "" || m.currency == line.unique {
				continue
			}
			if first != "" && first != key {
				return tipResult{}, errNoTip
			}
			if first == key {
				if result.name != "" && result.name != m.name {
					return tipResult{}, errNoTip
				}
				result = m
				result.title = line.box
				break
			}
			first = key
		}
	}
	if result.name == "" {
		return result, errNoTip
	}
	return result, nil
}

func (t tipResult) price(p Prices, now time.Time) Quote {
	q, ok := p.Found[normName(t.name)]
	if !ok {
		q = p.Rewards[cleanReward(t.name)]
	}
	if !q.valid(now) || q.Exchange != t.currency || normName(q.Name) != normName(t.name) {
		return Quote{}
	}
	return q
}
