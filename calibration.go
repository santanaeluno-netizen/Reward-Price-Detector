package main

import (
	"image"
	"math"
)

// Keep the on-disk keys from 0.3.3. Only Ritual uses ScreenW/H.
// Expedition coordinates are fractions of the game client area.
func (s *Settings) setRitual(g Grid, w, h int, auto bool) {
	s.Grid, s.ScreenW, s.ScreenH, s.GridAuto = g, w, h, auto
}
func (s *Settings) setExpedition(b expBox, auto bool) {
	s.ExpArea, s.ExpAuto = b, auto
}

// Never write a transient measurement over an existing calibration. Require
// a positive recognition as well as the board/panel before remembering it.
func (s *Settings) learnRitual(g Grid, w, h, recognized int) bool {
	if s.Grid.Step > 0 || recognized < 1 || !g.valid(w, h) {
		return false
	}
	s.setRitual(g, w, h, true)
	return true
}
func (s *Settings) learnExpedition(result expeditionResult, w, h int) bool {
	if s.ExpArea != (expBox{}) || !result.recognized(Prices{}) {
		return false
	}
	area, ok := expCorners(result.panel.Min, result.panel.Max, w, h)
	if !ok {
		return false
	}
	s.setExpedition(area, true)
	return true
}

func (s Settings) ritualHint(w, h int) Grid {
	g := s.Grid
	if w < 1 || h < 1 || s.ScreenH < 1 || s.ScreenW < 1 || !g.valid(s.ScreenW, s.ScreenH) {
		return Grid{}
	}
	if math.Abs(float64(h-s.ScreenH)) <= 3 && math.Abs(float64(w-s.ScreenW)) <= 3 && g.valid(w, h) {
		return g
	}
	// Client origin follows the window, slots stay square. At a radically
	// different aspect ratio require a new visual measurement.
	k := float64(h) / float64(s.ScreenH)
	if math.Abs(float64(w)/float64(s.ScreenW)/k-1) > .09 {
		return Grid{}
	}
	g = Grid{g.X * k, g.Y * k, g.Step * k}
	if g.valid(w, h) {
		return g
	}
	return Grid{}
}

// A profile is an anchor, not a reason to blindly crop a shifted board.
// The ornament plus divider fit can repair a loose manual corner. When
// the ornament is obscured allow the saved area to remain usable.
func (e *Engine) ritualGrid(im Pixels, hint Grid) Grid {
	// A few pixels of error in a scaled hint can shift an entire row.
	// Always prefer the current ornament + divider solution.
	if g, _ := e.locate(im); g.valid(im.Width, im.Height) {
		return g
	}
	if hint.valid(im.Width, im.Height) {
		if g, d := fitGrid(im, hint); d > 0 && math.Abs(g.Step-hint.Step) < .06*hint.Step && e.checkBadge(im, g) >= .69 {
			return g
		}
		return hint
	}
	return Grid{}
}

func areaHint(s Settings) string {
	switch {
	case s.Grid.Step > 0 && s.ExpArea != (expBox{}):
		return "Ritual y Expedición guardados. Puedes alternar sin volver a calibrar."
	case s.Grid.Step > 0:
		return "Ritual guardado. Usa Expedición para guardar también su área."
	case s.ExpArea != (expBox{}):
		return "Expedición guardada. Usa Ritual para guardar también su área."
	default:
		return "El primer acierto guarda cada área. Si hace falta, calibra una sola vez."
	}
}

func (im Pixels) expeditionFallback(area expBox, old expList) expList {
	if area == (expBox{}) {
		return expList{}
	}
	// Only retry on the same immutable frame. An unrelated isolated text
	// line must not override a user selection.
	full := im.expedition(expBox{})
	if len(full.bands) == 0 || len(full.bands) == 1 && !im.panelBevel(full) {
		return expList{}
	}
	if old.box == full.box && len(old.bands) == len(full.bands) {
		return expList{}
	}
	return full
}

func clientRect(bounds image.Rectangle) image.Rectangle { return bounds.Sub(bounds.Min) }
