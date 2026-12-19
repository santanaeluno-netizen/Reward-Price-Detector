//go:build windows && amd64

package main

import (
	"context"
	"fmt"
	"image"
	"time"
)

func (a *desktop) armTitle(h uintptr, b image.Rectangle) {
	now := time.Now()
	q := a.lastBoard
	if q.window != h || q.bounds != b || !now.Before(q.expires) || !q.grid.valid(b.Dx(), b.Dy()) {
		a.notice(h, b, "Primero lee el tablero con "+combos[a.cfg.Hot]+" y luego usa "+tipKey+".")
		return
	}
	a.armed = hoverArm{window: h, bounds: b, grid: q.grid, expires: now.Add(pointTimeout)}
	a.notice(h, b, "Señala un objeto y deja el cursor quieto. Ctrl + Alt + X cancela.")
	a.visible.until = a.armed.expires
}
func (a *desktop) pollTitle(active uintptr) {
	start := time.Now()
	h, b, g := a.armed.window, a.armed.bounds, a.armed.grid
	if h != active || h != a.game || gameBounds(h) != b {
		a.armed = hoverArm{}
		a.closeOverlay()
		return
	}
	pos := cursorPos().Sub(b.Min)
	if !a.armed.due(active, b, pos, start) {
		return
	}
	// The request has already been consumed, including on capture failures.
	a.closeOverlay()
	if flush := dwm.NewProc("DwmFlush"); flush.Find() == nil {
		flush.Call()
	}
	frame, err := captureOne(h, b)
	if err != nil {
		a.notice(h, b, err.Error())
		return
	}
	delta := cursorPos().Sub(b.Min).Sub(pos)
	if delta.X*delta.X+delta.Y*delta.Y > max(16, ir(g.Step*g.Step*.02)) {
		a.notice(h, b, "El cursor se movió. Repite "+tipKey+".")
		return
	}
	if start.After(a.refreshAt) {
		a.refresh()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	a.readStart = start
	a.readBounds = b
	a.readCancel = cancel
	a.jobs <- readRequest{ctx: ctx, id: a.readID, game: h, bounds: b, started: start, im: frame, tip: &tipScan{pos, g, a.vision.titleNames(a.prices)}}
	a.notice(h, b, "Leyendo el nombre de la ficha…")
}
func (a *desktop) receiveTitle(v readReply) {
	if v.err != nil || v.card.item.name == "" {
		a.st.Warn = true
		a.st.Message = "No se confirmó la ficha de Ritual."
		a.st.Last = "Apunta al objeto y repite " + tipKey + "."
		a.notice(v.game, v.bounds, errNoTip.Error())
	} else {
		now := time.Now()
		a.visible = snapshot{tip: v.card, grid: v.grid, bounds: v.bounds, game: v.game, until: now.Add(time.Duration(durations[a.cfg.Timer]) * time.Second)}
		a.st.Message = "Ritual por nombre · " + v.card.item.name
		a.st.Last = fmt.Sprintf("%s   /   %d ms", now.Format("15:04:05"), now.Sub(v.started).Milliseconds())
		a.st.Warn = false
		a.showOverlay()
	}
	a.redraw()
}
