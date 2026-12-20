package main

import (
	"strings"
	"testing"
)

func freeKey(shortcut) bool { return true }

func TestShortcutMigration(t *testing.T) {
	for i, r := range []string{"R", "F8", "F9"} {
		for j, e := range []string{"E", "F6", "F7"} {
			s := fixSettings(Settings{Hot: i, ExpHot: j})
			if s.keyName(hotScan) != "Ctrl + Alt + "+r || s.keyName(hotExp) != "Ctrl + Alt + "+e || s.keyName(hotTitle) != "Ctrl + Alt + T" || s.keyName(hotHide) != "Ctrl + Alt + X" || !s.Shortcuts.valid() {
				t.Fatal(s)
			}
			if roundTrip(t, s) != s {
				t.Fatal("legacy hotkeys not preserved")
			}
		}
	}
}

func TestShortcutFour(t *testing.T) {
	s := fixSettings(Settings{Hot: 2, ExpHot: 1, ScreenW: 1280, ScreenH: 720, Grid: Grid{200, 178, 35}, ExpArea: expBox{.1, .2, .6, .8}, League: "Standard", Timer: 1})
	old := s
	d := editKeys(s, hotScan)
	d.press(shortcut{'4', 0})
	if d.Picking != 0 || d.Warning || s != old || !d.commit(&s, freeKey) {
		t.Fatal(d)
	}
	s = roundTrip(t, s)
	if s.keyName(hotScan) != "4" || s.keyName(hotExpEnd) != "Ctrl + Alt + 4" || s.keyName(hotExp) != "Ctrl + Alt + F6" {
		t.Fatal(s)
	}
	if old.Grid != s.Grid || old.ExpArea != s.ExpArea || old.League != s.League || old.Timer != s.Timer {
		t.Fatal("other settings changed")
	}
	d = editKeys(s, hotExp)
	d.press(shortcut{0x64, 0})
	if !d.commit(&s, freeKey) || s.keyName(hotExp) != "Num 4" || s.keyName(hotScan) != "4" {
		t.Fatal(s)
	}
}

func TestEveryShortcutEditable(t *testing.T) {
	s := fixSettings(Settings{})
	d := editKeys(s, 0)
	labels := []string{"4", "Shift + F1", "Ctrl + B", "Alt + 9", "Espacio", "F11", "Num 0", "Ctrl + Alt + Shift + F24"}
	for i, k := range []shortcut{{'4', 0}, {0x70, modShift}, {'B', modCtrl}, {'9', modAlt}, {0x20, 0}, {0x7a, 0}, {0x60, 0}, {0x87, modShift | modCtrl | modAlt}} {
		d.pick(actionOrder[i])
		d.press(k)
		if d.Warning || d.Picking != 0 {
			t.Fatal(d)
		}
	}
	if !d.commit(&s, freeKey) {
		t.Fatal("commit")
	}
	s = roundTrip(t, s)
	for i, id := range actionOrder {
		if s.keyName(id) != labels[i] {
			t.Fatal(id, s.keyName(id))
		}
	}
	if s.corners(hotBegin) != "Espacio y F11" {
		t.Fatal("stale calibration hint")
	}
	d = editKeys(s, hotTitle)
	d.reset()
	if !d.commit(&s, freeKey) || roundTrip(t, s) != fixSettings(Settings{}) {
		t.Fatal("reset")
	}
}

func TestShortcutConflictAndCancel(t *testing.T) {
	s := fixSettings(Settings{})
	original := s
	d := editKeys(s, hotScan)
	d.press(shortcut{'E', modCtrl | modAlt})
	if !d.Warning || d.Other != hotExp || d.commit(&s, freeKey) || s != original {
		t.Fatal("silently replaced existing action")
	}
	d.swap()
	if !d.commit(&s, freeKey) || s.keyName(hotExp) != "Ctrl + Alt + R" || s.keyName(hotScan) != "Ctrl + Alt + E" {
		t.Fatal("swap")
	}
	s = original
	d = editKeys(s, hotScan)
	d.press(shortcut{'5', 0})
	d.pick(hotExp)
	d.press(shortcut{'4', 0})
	if d.commit(&s, func(k shortcut) bool { return k.Key != '4' }) || !d.Warning || d.Picking != hotExp || s != original {
		t.Fatal("busy key changed settings")
	}
	d.press(shortcut{27, 0})
	if !d.Open || d.Picking != 0 || d.Other != 0 {
		t.Fatal("escape in capture")
	}
	d.press(shortcut{27, 0})
	if d.Open || s != original {
		t.Fatal("escape in editor")
	}
}
func TestShortcutReserved(t *testing.T) {
	s := fixSettings(Settings{})
	d := editKeys(s, hotScan)
	for _, k := range []shortcut{{0x10, 0}, {0x11, 0}, {0x12, 0}, {0x7b, 0}, {'E', modWin}, {9, modAlt}, {0x73, modAlt}, {0x2e, modCtrl | modAlt}, {0, 0}, {'4', -1}} {
		d.press(k)
		if d.Picking != hotScan || d.Draft != s.Shortcuts {
			t.Fatal("accepted invalid key", k)
		}
	}
	d.press(shortcut{'4', modShift})
	if d.Warning || d.Picking != 0 || !d.commit(&s, freeKey) || s.keyName(hotScan) != "Shift + 4" {
		t.Fatal(d, s)
	}
	for _, k := range []shortcut{{}, s.Shortcuts[hotExp-hotScan], {0x7b, 0}, {'Q', 932}} {
		bad := s
		bad.Shortcuts[hotScan-hotScan] = k
		if roundTrip(t, bad).Shortcuts != legacyKeys(0, 0) {
			t.Fatal("invalid map persisted")
		}
	}
}
func TestShortcutViews(t *testing.T) {
	s := fixSettings(Settings{})
	p := emptyPrices(defaultLeague)
	for _, scale := range []float64{.78, 1, 1.25, 2} {
		for _, id := range actionOrder {
			d := editKeys(s, id)
			d.press(shortcut{'4', 0})
			d.pick(id)
			d.press(shortcut{'E', modCtrl | modAlt})
			im := drawHome(scale, s, Status{Editor: d}, p)
			if im.Rect.Dx() != ir(homeW*scale) || im.Rect.Dy() != ir(homeH*scale) {
				t.Fatal("wrong window size")
			}
		}
	}
	if strings.Contains(s.keyName(hotExpEnd), "Num") {
		t.Fatal("wrong default keyboard row")
	}
}
