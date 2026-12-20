//go:build windows && amd64

package main

import (
	"fmt"
	"time"
)

var getKeyState = user.NewProc("GetKeyState")
var registerShortcut = user.NewProc("RegisterHotKey")
var releaseShortcut = user.NewProc("UnregisterHotKey")

func init() {
	// Map punctuation to a readable key cap in the user's keyboard layout.
	mapping := user.NewProc("MapVirtualKeyW")
	punctuation = func(v int) string {
		label, _, _ := mapping.Call(uintptr(v), 2)
		if r := rune(label & 0xffff); r >= 32 && r < 0xd800 {
			return string(r)
		}
		return fmt.Sprintf("OEM %02X", v)
	}
}

// Query modifier state only while the foreground editor is waiting for a
// key-down message. There is no global keystroke listener.
func currentModifiers() int {
	down := func(v uintptr) bool { state, _, _ := getKeyState.Call(v); return state&0x8000 != 0 }
	mods := 0
	if down(0x11) {
		mods |= modCtrl
	}
	if down(0x12) {
		mods |= modAlt
	}
	if down(0x10) {
		mods |= modShift
	}
	if down(0x5b) || down(0x5c) {
		mods |= modWin
	}
	return mods
}

func (a *desktop) bind(id int, k shortcut) bool {
	const noRepeat = 0x4000
	ok, _, _ := registerShortcut.Call(a.main, uintptr(id), uintptr(noRepeat|k.Mods), uintptr(k.Key))
	return ok != 0
}
func (a *desktop) release(id int) { releaseShortcut.Call(a.main, uintptr(id)) }

func (a *desktop) available(k shortcut) bool {
	// Briefly test a changed shortcut, then release it before leaving the
	// editor. Do not keep it registered while using a different application.
	const probeID = hotTitle + 1
	if !a.bind(probeID, k) {
		return false
	}
	a.release(probeID)
	return true
}

func (a *desktop) registerMissing(now time.Time) {
	for i, blocked := range a.st.Blocked {
		if blocked {
			a.st.Blocked[i] = !a.bind(hotScan+i, a.cfg.Shortcuts[i])
		}
	}
	a.keyRetry = now.Add(2 * time.Second)
}
func (a *desktop) hotkeys(enable bool) {
	if a.registered {
		for id := hotScan; id <= hotTitle; id++ {
			a.release(id)
		}
		a.registered = false
	}
	if !enable {
		return
	}
	a.registered = true
	for i := range a.st.Blocked {
		a.st.Blocked[i] = true
	}
	a.registerMissing(time.Now())
	a.redraw()
}
func (a *desktop) keyConflict() string {
	if id := a.st.Blocked.first(); id != 0 {
		return a.cfg.keyName(id) + " en uso. Libera el atajo o abre Atajos para cambiarlo."
	}
	return ""
}

func (a *desktop) startEditor(id int) {
	// The window may receive the click before the next foreground timer tick.
	a.hotkeys(false)
	a.watch, a.game = 0, 0
	a.calWindow = 0
	a.cancelRead()
	a.closeOverlay()
	a.st.Editor = editKeys(a.cfg, id)
	a.redraw()
}
func (a *desktop) editorClick(x, y int) {
	d := &a.st.Editor
	switch {
	case x >= 592 && y >= 0 && y < 69:
		user.NewProc("DestroyWindow").Call(a.main)
		return
	case x >= 549 && x < 592 && y >= 0 && y < 69:
		d.pick(0)
		procShow.Call(a.main, 6)
	case x >= 30 && x < 614 && y >= 158 && y < 526:
		for i, id := range actionOrder {
			top := actionTop(i)
			if y >= top && y < top+40 {
				d.pick(id)
				break
			}
		}
	case d.Other != 0 && x >= 483 && x < 614 && y >= 534 && y < 568:
		d.swap()
	case x >= 30 && x < 239 && y >= 595 && y < 637:
		d.reset()
	case x >= 352 && x < 473 && y >= 595 && y < 637:
		*d = keyEditor{}
	case x >= 483 && x < 614 && y >= 595 && y < 637:
		if d.Picking != 0 {
			d.Note, d.Warning = "Pulsa una tecla o usa Esc para cancelar la selección.", true
		} else if d.commit(&a.cfg, a.available) {
			a.st.Blocked = blockedKeys{}
			a.st.Message = "Atajos guardados."
			a.st.Warn = false
			a.st.Last = "Ritual · " + a.cfg.keyName(hotScan) + "     Expedición · " + a.cfg.keyName(hotExp)
			a.save()
		}
	}
	a.redraw()
}
