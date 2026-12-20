//go:build windows && amd64

package main

import (
	"context"
	"fmt"
	"image"
	"time"
)

// Called on the Windows UI thread. Never show a result after hiding the
// overlay, changing focus, changing league or starting another capture.
func (a *desktop) cancelRead() {
	a.readID++
	a.armed = hoverArm{}
	if a.readCancel != nil {
		a.readCancel()
		a.readCancel = nil
	}
	select {
	case <-a.jobs:
	default:
	}
}

func (a *desktop) startExp(h uintptr, b image.Rectangle, frame Pixels, started time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	a.readStart = started
	a.readBounds = b
	a.readCancel = cancel
	a.jobs <- readRequest{ctx: ctx, id: a.readID, game: h, bounds: b, started: started, im: frame, area: a.cfg.ExpArea}
	a.notice(h, b, "Leyendo Expedición…   "+a.cfg.keyName(hotHide)+" para cancelar.")
}

func (a *desktop) receiveRead(v readReply) {
	if v.id != a.readID || a.readCancel == nil {
		return
	}
	a.cancelRead()
	if foreground() != v.game || gameBounds(v.game) != v.bounds || time.Since(v.started) > 18*time.Second {
		a.closeOverlay()
		return
	}
	if v.card != nil {
		a.receiveTitle(v)
		return
	}
	if v.err != nil || !v.result.recognized(a.prices) {
		msg := "Abre la lista o ajusta el área con " + a.cfg.corners(hotExpBegin) + "."
		if a.cfg.ExpArea != (expBox{}) {
			msg = "Área conservada. Abre la lista en inglés y repite " + a.cfg.keyName(hotExp) + "."
		}
		if v.err != nil && v.err != errNoRows {
			msg = "No pude leer el texto. Aparta el cursor y repite la captura."
		}
		a.notice(v.game, v.bounds, msg)
		a.st.Message = "No se pudo leer la lista de Expedición."
		a.st.Warn = true
		a.st.Last = msg
		a.redraw()
		return
	}
	now := time.Now()
	a.visible = snapshot{game: v.game, bounds: v.bounds, exp: &v.result, until: now.Add(time.Second * time.Duration(durations[a.cfg.Timer]))}
	a.st.Warn = false
	a.expStatus(now)
	a.st.Last = fmt.Sprintf("%s   /   %d × %d   /   %d ms", now.Format("15:04:05"), v.bounds.Dx(), v.bounds.Dy(), time.Since(v.started).Milliseconds())
	if a.cfg.learnExpedition(v.result, v.bounds.Dx(), v.bounds.Dy()) {
		a.save()
	}
	a.showOverlay()
	a.redraw()
}

func (a *desktop) expStatus(now time.Time) {
	if v := a.visible.exp; v != nil {
		ok, maxima, missing, rev := v.counts(a.prices, now)
		a.st.Message = fmt.Sprintf("Expedición · %d con precio · %d s/d · %d por revisar", ok, missing, rev)
		if maxima > 0 {
			a.st.Message = fmt.Sprintf("Expedición · %d precios · %d máx. de referencia · %d s/d · %d por revisar", ok, maxima, missing, rev)
		}
		if a.prices.Loading && missing > 0 {
			a.st.Message = "Expedición · Cargando precios de poe.ninja…"
		}
	}
}
