//go:build windows && amd64

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Use the actual registration table on a test desktop. Bind to the locked
// thread and send no input to the game or any other window.
func winKeyTest(t *testing.T) *desktop {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") != "true" && os.Getenv("RPD_HOTKEY_TEST") != "1" {
		t.Skip("isolated Windows desktop only")
	}
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	a := &desktop{cfg: fixSettings(Settings{}), path: filepath.Join(t.TempDir(), "ajustes.json")}
	t.Cleanup(func() { a.hotkeys(false) })
	return a
}

func TestTitleRegistrationWindows(t *testing.T) {
	a := winKeyTest(t)
	const other = 1897
	if !a.bind(other, shortcut{'T', modCtrl | modAlt}) {
		t.Fatal("test desktop has a conflicting Ctrl+Alt+T")
	}
	defer a.release(other)
	start := time.Now()
	a.hotkeys(true)
	if !a.st.Blocked[hotTitle-hotScan] || !a.keyRetry.After(start) {
		t.Fatal("missed hotkey conflict")
	}
	a.release(other)
	a.registerMissing(a.keyRetry)
	if a.st.Blocked[hotTitle-hotScan] {
		t.Fatal("did not recover Ctrl+Alt+T")
	}
}

func TestCustomNumberWindows(t *testing.T) {
	a := winKeyTest(t)
	four := shortcut{'4', 0}
	a.click(552, 187) // Cambiar, Ritual
	if a.st.Editor.Picking != hotScan {
		t.Fatal(a.st.Editor)
	}
	a.st.Editor.press(four)
	a.click(546, 615) // Guardar
	var s Settings
	if a.st.Editor.Open || !getFile(a.path, &s) || fixSettings(s).keyName(hotScan) != "4" {
		t.Fatal("number lost", a.st.Editor, s)
	}
	a.cfg = fixSettings(s)
	a.hotkeys(true)
	if a.st.Blocked[hotScan-hotScan] || a.st.Blocked[hotExpEnd-hotScan] {
		t.Fatal("4 and Ctrl+Alt+4 should coexist", a.st.Blocked)
	}
	if a.available(four) {
		t.Error("4 should be occupied")
	}
	a.hotkeys(false)
	if !a.available(four) {
		t.Error("4 was not released")
	}
	const other = 1896
	taken := shortcut{'5', 0}
	if !a.bind(other, taken) {
		t.Fatal("cannot reserve test key")
	}
	defer a.release(other)
	a.click(553, 293) // Cambiar, Expedición
	a.st.Editor.press(taken)
	a.click(533, 620)
	if !a.st.Editor.Warning || a.st.Editor.Picking != hotExp || a.cfg != s {
		t.Fatal("busy key committed", a.st.Editor)
	}
	a.release(other)
	a.st.Editor.press(taken)
	a.click(533, 620)
	if a.st.Editor.Open || a.cfg.keyName(hotExp) != "5" || a.cfg.keyName(hotScan) != "4" {
		t.Fatal(a.st.Editor, a.cfg)
	}
}
