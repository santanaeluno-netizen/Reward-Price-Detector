//go:build windows && amd64

package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const instanceID = "Local\\ExileForgeRitualStandalone"
const readyVariable = "RPD_UPDATE_READY"
const readyPrefix = "Local\\RewardPriceDetector-Ready-"

type updateResult struct {
	info   releaseInfo
	files  verifiedFiles
	manual bool
	err    error
}

func (a *desktop) checkApp(manual bool) {
	if a.updateCancel != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	a.updateCancel = cancel
	a.st.AppAction = "Comprobando…"
	a.redraw()
	ch := a.updates
	go func() {
		defer cancel()
		info, err := findRelease(ctx, releaseClient(), version)
		ch <- updateResult{info: info, manual: manual, err: err}
	}()
}

func (a *desktop) fetchApp(info releaseInfo) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	a.updateCancel = cancel
	a.st.AppAction = "Descargando…"
	a.redraw()
	ch := a.updates
	go func() {
		defer cancel()
		files, err := downloadRelease(ctx, releaseClient(), info, version)
		ch <- updateResult{info: info, manual: true, files: files, err: err}
	}()
}

func (a *desktop) confirmInstall(info releaseInfo) bool {
	msg := fmt.Sprintf("¿Descargar e instalar la versión %s de Reward Price Detector?\n\nOrigen: github.com/%s\nDescarga: %.1f MB. El ejecutable se distribuye sin firma digital.\n\nSe comprobará el paquete antes de reiniciar la aplicación. Se conservarán tus ajustes.", info.Version, repository, float64(info.Size)/1e6)
	prompt := windows.StringToUTF16Ptr(msg)
	title := windows.StringToUTF16Ptr("Actualizar Reward Price Detector")
	answer, _, _ := user.NewProc("MessageBoxW").Call(a.main, uintptr(unsafe.Pointer(prompt)), uintptr(unsafe.Pointer(title)), 0x4|0x40|0x100)
	return answer == 6
}

func (a *desktop) onUpdate(v updateResult) {
	a.updateCancel = nil
	a.st.AppAction = ""
	defer a.redraw()
	if v.err != nil {
		if v.manual {
			alert("No se instaló la actualización. " + v.err.Error() + ".")
		}
		return
	}
	a.st.NewVersion = v.info.Version
	if !isNewer(v.info.Version, version) {
		if v.manual {
			alert("Tienes la versión estable más reciente disponible para esta instalación.\n\n" + projectName + " v" + version)
		}
		return
	}
	if !v.manual {
		return
	}
	if v.files == nil {
		if a.confirmInstall(v.info) {
			a.fetchApp(v.info)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil || a.instance == 0 {
		alert(errCannotReplace.Error())
		return
	}
	a.st.AppAction = "Instalando…"
	a.redraw()
	a.cancelRead()
	a.closeOverlay()
	a.hotkeys(false)
	a.watch = 0
	a.game = 0
	a.lastBoard = hoverArm{}
	a.previous = boardContext{}
	err = installFiles(exe, v.files, func(path string) error {
		// Release the single-instance lock only for the verified replacement.
		if e := windows.CloseHandle(a.instance); e != nil {
			return e
		}
		a.instance = 0
		child, e := startUpdated(path, v.info.Version)
		if e != nil {
			a.instance, _ = windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(instanceID))
			return e
		}
		_ = child.Release()
		return nil
	})
	a.st.AppAction = ""
	if err != nil {
		alert("No se completó la actualización. " + err.Error() + ".")
		return
	}
	user.NewProc("DestroyWindow").Call(a.main)
	a.main = 0
}

// A private, one-use Windows event is signalled only after the new
// version has successfully created and displayed its main window.
func readyEventName(token, tag string) string { return readyPrefix + token + "-" + tag }
func signalReady() {
	token := os.Getenv(readyVariable)
	if token == "" {
		return
	}
	_ = os.Unsetenv(readyVariable)
	if len(token) < 20 || len(token) > 80 || strings.Trim(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, windows.StringToUTF16Ptr(readyEventName(token, version)))
	if err == nil {
		defer windows.CloseHandle(event)
		_ = windows.SetEvent(event)
	}
}

func startUpdated(path, tag string) (*os.Process, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), executableName) {
		return nil, errPackage
	}
	token := rand.Text()
	event, err := windows.CreateEvent(nil, 1, 0, windows.StringToUTF16Ptr(readyEventName(token, tag)))
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(event)
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	cmd.Env = append(os.Environ(), readyVariable+"="+token)
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	state, err := windows.WaitForSingleObject(event, 16000)
	if err != nil || state != windows.WAIT_OBJECT_0 {
		// This handle belongs exclusively to the copy we just started.
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, errors.New("no se recibió la confirmación de inicio")
	}
	return cmd.Process, nil
}
