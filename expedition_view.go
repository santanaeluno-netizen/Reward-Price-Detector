package main

import (
	"fmt"
	"image"
	"time"
)

func (r rewardRow) center() int { return (r.band.box.Min.Y + r.band.box.Max.Y) / 2 }
func drawExpedition(w, h int, v expeditionResult, s Settings, p Prices, now time.Time) *image.RGBA {
	if len(v.rows) == 0 {
		return drawOverlay(w, h, Grid{}, nil, s, p, errNoRows.Error())
	}
	k := min(2.2, max(.78, float64(v.panel.Dx())/538))
	u := func(i int) int { return ir(float64(i) * k) }
	freeR, freeL := w-v.panel.Max.X, v.panel.Min.X
	pad := u(12)
	pw := min(u(356), max(freeL, freeR)-pad*2)
	if pw < u(210) {
		return drawOverlay(w, h, Grid{}, nil, s, p, "Deja un poco de espacio junto a la lista de Expedición.")
	}
	// Prefer right-hand labels. Place them on the left only when necessary.
	gap := u(44)
	x := v.panel.Max.X + min(gap, freeR-pw-pad)
	if freeR < pw+2*pad {
		x = v.panel.Min.X - min(gap, freeL-pw-pad) - pw
	}
	c := create(w, h, 1)
	rh := u(44)
	for j := 1; j < len(v.rows); j++ {
		rh = min(rh, v.rows[j].center()-v.rows[j-1].center()-2)
	}
	rh = max(14, rh)
	first, last := v.rows[0].center(), v.rows[len(v.rows)-1].center()
	hy := first - rh/2 - u(83)
	if hy < pad {
		hy = last + rh/2 + u(10)
	}
	priced, maxima, missing, review := v.counts(p, now)
	if hy+u(71) < h {
		c.round(x, hy, pw, u(71), u(3), forgeInk, 250)
		c.casing(x, hy, pw, u(71))
		c.box(x+pad, hy, pw-2*pad, max(1, u(2)), goldC)
		c.heading(x+pad, hy+u(23), u(16), goldC, "Expedición", u(106))
		source := "poe.ninja"
		if !p.Oldest.IsZero() {
			source += " · " + p.Oldest.Local().Format("15:04")
		}
		if p.Stale {
			source += " · caché"
		} else if p.Failed > 0 {
			source += " · parcial"
		}
		c.text(x+pw-pad, hy+u(22), u(12), subC, false, source, pw-u(126), 'r')
		c.text(x+pad, hy+u(43), u(13), vellum, true, s.League, pw-2*pad, 'l')
		line := fmt.Sprintf("%d con precio   ·   %d sin datos   ·   %d por revisar", priced, missing, review)
		if maxima > 0 {
			line = fmt.Sprintf("%d precios  ·  %d máximos de referencia", priced, maxima)
			if missing+review > 0 {
				line = fmt.Sprintf("%d precios · %d máx. · %d s/d · %d por revisar", priced, maxima, missing, review)
			}
		}
		if p.Loading && missing > 0 {
			line = fmt.Sprintf("%d con precio   ·   Cargando cotizaciones…", priced)
		} else if p.Loaded == 0 {
			line = "Sin datos de mercado. Revisa la conexión."
		} else if review > 0 && priced+maxima == 0 {
			line = "Revisa el área con " + s.corners(hotExpBegin)
		}
		c.text(x+pad, hy+u(61), u(12), subC, false, line, pw-2*pad, 'l')
	}
	for _, row := range v.rows {
		mid := row.center()
		y := mid - rh/2
		q := rewardPrice(row.item, p, now)
		tint, name := subC, row.item.Label
		if row.item.Review {
			tint = redC
			name = "Lectura dudosa"
			q.Detail = "Repite con " + s.keyName(hotExp)
		} else if q.Maximum {
			tint, name = goldC, q.Title
		} else if q.Quoted {
			tint = mintC
			if exactReward(row.item, p).Div*float64(row.item.Count) >= 1 {
				tint = goldC
			}
		}
		c.round(x, y, pw, rh, u(2), forgeInk, 247)
		c.round(x, y+u(5), max(2, u(3)), rh-u(10), 1, tint, 255)
		right := u(100)
		if !q.Quoted && !q.Maximum {
			right = u(46)
		}
		fs := u(15)
		baseline := mid - u(2)
		if rh >= u(32) {
			c.text(x+pad, mid+u(14), u(12), subC, false, q.Detail, pw-2*pad, 'l')
		} else {
			baseline = mid + u(5)
			fs = min(rh-2, u(13))
		}
		c.text(x+pad, baseline, fs, vellum, true, name, pw-2*pad-right, 'l')
		c.text(x+pw-pad, baseline, fs, tint, true, q.Total, right-u(2), 'r')
	}
	foot := last + rh/2 + u(9)
	if foot+u(31) <= h && (hy < first || hy >= h) {
		c.round(x, foot, pw, u(31), u(5), forgeInk, 242)
		hint, tint := s.keyName(hotExp)+"   Repetir     ·     "+s.keyName(hotHide)+"   Ocultar", subC
		if maxima > 0 {
			hint, tint = "Máx. del catálogo · Premio aleatorio", goldC
		} else if s.ExpArea == (expBox{}) {
			hint, tint = "Calibra la lista con "+s.corners(hotExpBegin), goldC
		}
		c.text(x+pw/2, foot+u(20), u(12), tint, false, hint, pw-2*pad, 'c')
	}
	return c.m
}
