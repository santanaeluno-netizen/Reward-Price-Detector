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
	a.armed = a.cfg.armFor(h, b, a.lastBoard, now)
	a.notice(h, b, "Señala un objeto y deja el cursor quieto. "+a.cfg.keyName(hotHide)+" cancela.")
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
	if !start.Before(a.armed.expires) {
		a.armed = hoverArm{}
		a.notice(h, b, "Tiempo agotado. Señala el objeto en Ritual y repite "+a.cfg.keyName(hotTitle)+".")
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
		a.notice(h, b, "El cursor se movió. Repite "+a.cfg.keyName(hotTitle)+".")
		return
	}
	if !g.valid(frame.Width, frame.Height) {
		g, _ = a.vision.locate(frame)
	}
	if !g.valid(frame.Width, frame.Height) || !pos.In(g.box(0, 0, cols, rows)) {
		a.notice(h, b, "No vi la casilla. Abre Ritual y pulsa "+a.cfg.keyName(hotScan)+" sin tapar el tablero.")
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
		a.st.Last = "Apunta al objeto y repite " + a.cfg.keyName(hotTitle) + "."
		a.notice(v.game, v.bounds, errNoTip.Error()+" Repite "+a.cfg.keyName(hotTitle)+" con la ficha visible.")
	} else {
		now := time.Now()
		a.visible = snapshot{tip: v.card, grid: v.grid, bounds: v.bounds, game: v.game, until: now.Add(time.Duration(durations[a.cfg.Timer]) * time.Second)}
		a.st.Message = "Ritual por nombre · " + v.card.item.name
		a.st.Last = fmt.Sprintf("%s   /   %d ms", now.Format("15:04:05"), now.Sub(v.started).Milliseconds())
		a.st.Warn = false
		if a.cfg.learnRitual(v.grid, v.bounds.Dx(), v.bounds.Dy(), 1) {
			a.save()
		}
		a.showOverlay()
	}
	a.redraw()
}
