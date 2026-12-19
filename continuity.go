package main

import (
	"math"
	"math/bits"
	"time"
)

// An optional hint from a preceding explicit reading. Only item slots,
// names and binary comparisons are retained; no screenshots or prices.
// Identifications cannot carry over to a different player window or league.
type location struct{ x, y, w, h int }

func (v Hit) slot() location { return location{v.X, v.Y, v.W, v.H} }

type outline [6]uint64

func markOutline(im Pixels, g Grid, v Hit) outline {
	s := g.Step
	a := tile(im.feature(g.X+s*float64(v.X), g.Y+s*float64(v.Y), s, s, Size{1, 1})).Shape.Bytes
	var data outline
	for i := 0; i < len(data)*64; i++ {
		if a[i%len(a)] > a[(i*29+17)%len(a)] {
			data[i/64] |= 1 << uint(i%64)
		}
	}
	return data
}
func (o outline) agrees(p outline) bool {
	changed, n := 0, 0
	for i, v := range o {
		n += bits.OnesCount64(v)
		changed += bits.OnesCount64(v ^ p[i])
	}
	return n > 64 && changed <= 32
}

type savedIcon struct {
	name string
	mark outline
}
type boardContext struct {
	at      time.Time
	session uintptr
	league  string
	step    float64
	names   map[location]string
	icons   map[location]savedIcon
}

const colourTTL = 90 * time.Second

// Require identical recognized slots, including at least three distinct
// reliable non-Omen neighbours. Any unexplained difference drops the hint.
func (c boardContext) same(hits []Hit, now time.Time, session uintptr, league string, step float64) bool {
	if len(c.icons) == 0 || len(c.names) != len(hits) || session != c.session || league != c.league || now.Before(c.at) || now.Sub(c.at) >= colourTTL || math.Abs(c.step-step) > .04*step {
		return false
	}
	anchors := map[string]bool{}
	for _, v := range hits {
		if v.Name == "" || c.names[v.slot()] != v.Name || (v.Uncertain && !v.NeedsColor) {
			return false
		}
		if !isOmen(v.Name) && accept(v) {
			anchors[v.Name] = true
		}
	}
	return len(anchors) >= 3
}
func (c *boardContext) apply(e *Engine, im Pixels, g Grid, hits []Hit, now time.Time, session uintptr, league string) {
	valid := c.same(hits, now, session, league, g.Step)
	next := boardContext{at: now, session: session, league: league, step: g.Step, names: make(map[location]string), icons: make(map[location]savedIcon)}
	for i, v := range hits {
		if v.Uncertain && !v.NeedsColor {
			*c = boardContext{}
			return
		}
		next.names[v.slot()] = v.Name
		if !e.family[v.Name] {
			continue
		}
		mark := markOutline(im, g, v)
		if v.NeedsColor {
			old, ok := c.icons[v.slot()]
			if valid && ok && v.Name == old.name && v.Score >= .77 && mark.agrees(old.mark) {
				hits[i].Uncertain = false
				hits[i].FromColor = true
				next.icons[v.slot()] = old
				next.at = c.at // a grey frame cannot renew the colour
			}
		} else if accept(v) && !v.FromColor && !im.desaturated(g.box(v.X, v.Y, v.W, v.H)) {
			next.icons[v.slot()] = savedIcon{v.Name, mark}
		}
	}
	if len(next.icons) == 0 {
		*c = boardContext{}
		return
	}
	*c = next
}
