package main

import (
	"fmt"
	"image"
	"math"
	"time"
)

const holdTime = 360 * time.Millisecond
const pointTimeout = 12 * time.Second
const tipConflict = "Ctrl + Alt + T ocupado. Reintentaré cuando se libere."
const tipKey = "Ctrl + Alt + T"

// One explicit request authorizes one sample. Waiting checks cursor
// coordinates only. Movement, timeout or a different window cannot arm
// another capture.
type hoverArm struct {
	window         uintptr
	bounds         image.Rectangle
	grid           Grid
	expires, since time.Time
	anchor         image.Point
}

func (h *hoverArm) due(window uintptr, bounds image.Rectangle, pos image.Point, now time.Time) bool {
	if h.window == 0 || window != h.window || bounds != h.bounds || !now.Before(h.expires) {
		h.window = 0
		return false
	}
	allowed := h.grid.box(0, 0, cols, rows)
	// The first request may have no calibration. In this case the board
	// and hovered cell must both be found in the one requested frame.
	if h.grid.Step == 0 {
		allowed = clientRect(h.bounds)
	}
	if !pos.In(allowed) {
		h.since = time.Time{}
		return false
	}
	dx, dy := pos.X-h.anchor.X, pos.Y-h.anchor.Y
	tolerance := max(2, ir(h.grid.Step*.08))
	if h.since.IsZero() || dx*dx+dy*dy > tolerance*tolerance {
		h.anchor = pos
		h.since = now
		return false
	}
	if now.Sub(h.since) < holdTime {
		return false
	}
	h.window = 0
	return true
}

type tipCard struct {
	item tipResult
	cell image.Rectangle
}

func (s tipScan) card(item tipResult) tipCard {
	g := s.grid
	x := max(0, min(cols-1, int(math.Floor((float64(s.pos.X)-g.X)/g.Step))))
	y := max(0, min(rows-1, int(math.Floor((float64(s.pos.Y)-g.Y)/g.Step))))
	return tipCard{item, g.box(x, y, 1, 1)}
}

func drawNamed(w, h int, g Grid, s Settings, p Prices, card tipCard, now time.Time) *image.RGBA {
	c := create(w, h, 1)
	scale := max(.8, min(2., float64(h)/1080))
	u := func(a int) int { return max(1, ir(scale*float64(a))) }
	q := card.item.price(p, now)
	value, caption, tint := "s/d", "Sin cotización en esta liga", subC
	if q.Name != "" {
		value = q.price(false)
		tint = mintC
		caption = "Base normal · sin ajustar tiradas"
		if q.Exchange {
			caption = "Intercambio · por unidad"
		} else if q.Range {
			caption = "Varias bases · rango de precios"
		} else if q.LowSupply {
			caption = "Pocos anuncios · base normal"
		}
		if q.Div >= 1 {
			tint = goldC
		}
	} else if p.Loaded == 0 {
		caption = "Precios de mercado pendientes"
	}
	// A single cell is indicated, even for a multi-cell object. Avoid
	// inferring the object's top left from an arbitrary cursor position.
	slot := card.cell.Inset(u(2))
	thick := u(2)
	for _, x := range []int{slot.Min.X, slot.Max.X - thick} {
		c.box(x, slot.Min.Y, thick, slot.Dy(), tint)
	}
	for _, y := range []int{slot.Min.Y, slot.Max.Y - thick} {
		c.box(slot.Min.X, y, slot.Dx(), thick, tint)
	}
	if q.Name != "" && !q.Range {
		sz := max(10, ir(g.Step*.235))
		width := max(slot.Dx(), sz*(len(value)+1)*2/3)
		x := max(1, min(w-width, (slot.Min.X+slot.Max.X-width)/2))
		c.round(x, slot.Max.Y-sz-u(6), width, sz+u(6), u(4), ink, 250)
		c.text(x+width/2, slot.Max.Y-u(4), sz, tint, true, value, width-2, 'c')
	}
	grid := g.box(0, 0, cols, rows)
	pad := u(14)
	pw, ph := min(w-pad*2, u(374)), min(h-pad*2, u(162))
	cx := (card.item.title.Min.X + card.item.title.Max.X) / 2
	x := w - pw - pad
	if grid.Max.X+pw+2*pad <= w && grid.Max.X > card.item.title.Max.X {
		x = grid.Max.X + pad
	} else if grid.Min.X >= pw+2*pad && cx > w/2 {
		x = grid.Min.X - pw - pad
	}
	y := max(pad, min(h-ph-pad, slot.Min.Y-ph/2))
	if !slot.Intersect(image.Rect(x, y, x+pw, y+ph)).Empty() {
		y = pad
		if slot.Min.Y < h/2 {
			y = h - ph - pad
		}
	}
	c.round(x, y, pw, ph, u(10), ink, 250)
	c.box(x+pad, y, pw-2*pad, u(2), goldC)
	c.t(x+pad, y+u(26), u(14), goldC, true, "Ritual  /  Por nombre")
	source := "poe.ninja"
	if !q.Checked.IsZero() {
		source += " · " + q.Checked.Local().Format("15:04")
	}
	if p.Stale {
		source += " · caché"
	}
	c.text(x+pw-pad, y+u(26), u(12), subC, false, source, pw-u(186), 'r')
	c.text(x+pad, y+u(54), u(19), textC, true, card.item.name, pw-2*pad, 'l')
	c.text(x+pad, y+u(85), u(21), tint, true, value, pw-2*pad, 'l')
	c.text(x+pad, y+u(106), u(13), subC, false, caption, pw-2*pad, 'l')
	c.text(x+pad, y+u(126), u(12), subC, false, s.League, pw-2*pad, 'l')
	c.text(x+pad, y+u(148), u(12), textC, false, fmt.Sprintf("%s   Otra ficha    ·    Ctrl + Alt + X   Ocultar", tipKey), pw-2*pad, 'l')
	return c.m
}

// The recent board is only a shortcut to exact coordinates, not a
// prerequisite. Never transfer the old window's hits, prices or colours.
func (s Settings) armFor(window uintptr, b image.Rectangle, recent hoverArm, now time.Time) hoverArm {
	g := s.ritualHint(b.Dx(), b.Dy())
	if recent.window == window && recent.bounds == b && now.Before(recent.expires) && recent.grid.valid(b.Dx(), b.Dy()) {
		g = recent.grid
	}
	return hoverArm{window: window, bounds: b, grid: g, expires: now.Add(pointTimeout)}
}
