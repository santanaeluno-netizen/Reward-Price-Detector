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
func (a *desktop) cancelExp() {
	a.expID++
	if a.expCancel != nil {
		a.expCancel()
		a.expCancel = nil
	}
	select {
	case <-a.jobs:
	default:
	}
}

func (a *desktop) startExp(h uintptr, b image.Rectangle, frame Pixels, started time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	a.expStart = started
	a.expBounds = b
	a.expCancel = cancel
	a.jobs <- expRequest{ctx, a.expID, h, b, started, frame, a.cfg.ExpArea}
	a.notice(h, b, "Leyendo Expedición…   Ctrl + Alt + X para cancelar.")
}

func (a *desktop) receiveExp(v expReply) {
	if v.id != a.expID || a.expCancel == nil {
		return
	}
	a.cancelExp()
	if foreground() != v.game || gameBounds(v.game) != v.bounds || time.Since(v.started) > 18*time.Second {
		a.closeOverlay()
		return
	}
	if v.err != nil || !v.result.recognized(a.prices) {
		msg := errNoRows.Error()
		if v.err != nil && v.err != errNoRows {
			msg = "No pude leer el texto. Aparta el cursor y repite la captura."
		}
		a.notice(v.game, v.bounds, msg)
		a.st.Message = "No se pudo leer la lista de Expedición."
		a.st.Warn = true
		a.st.Last = "Comprueba el idioma y ajusta el área de Expedición."
		a.redraw()
		return
	}
	now := time.Now()
	a.visible = snapshot{game: v.game, bounds: v.bounds, exp: &v.result, until: now.Add(time.Second * time.Duration(durations[a.cfg.Timer]))}
	a.st.Warn = false
	a.expStatus(now)
	a.st.Last = fmt.Sprintf("%s   /   %d × %d   /   %d ms", now.Format("15:04:05"), v.bounds.Dx(), v.bounds.Dy(), time.Since(v.started).Milliseconds())
	a.showOverlay()
	a.redraw()
}

func (a *desktop) expStatus(now time.Time) {
	if v := a.visible.exp; v != nil {
		ok, missing, rev := v.counts(a.prices, now)
		a.st.Message = fmt.Sprintf("Expedición · %d con precio · %d s/d · %d por revisar", ok, missing, rev)
	}
}
