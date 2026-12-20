//go:build windows && amd64

package main

import (
	"os"
	"runtime"
	"testing"
	"time"
)

// Use the real Windows registration table on an isolated CI desktop.
// No game, keyboard events or capture. Bind to the current thread.
func TestTitleRegistrationWindows(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" && os.Getenv("RPD_HOTKEY_TEST") != "1" {
		t.Skip("isolated Windows desktop only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var d desktop
	release := func(id uintptr) { user.NewProc("UnregisterHotKey").Call(0, id) }
	const other = 1897
	if !d.bind(other, 'T') {
		t.Fatal("test desktop already has a conflicting Ctrl+Alt+T")
	}
	defer release(other)
	defer release(hotTitle)
	start := time.Now()
	d.bindTitle(start)
	if !d.st.TipPaused || !d.tipRetry.After(start) {
		t.Fatal("missed hotkey conflict")
	}
	release(other)
	d.bindTitle(d.tipRetry)
	if d.st.TipPaused {
		t.Fatal("did not recover Ctrl+Alt+T")
	}
}
