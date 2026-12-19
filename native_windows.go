//go:build windows && amd64

package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"image"
	"runtime"
	"strings"
	"unsafe"
)

var (
	user           = windows.NewLazySystemDLL("user32.dll")
	gdi            = windows.NewLazySystemDLL("gdi32.dll")
	dwm            = windows.NewLazySystemDLL("dwmapi.dll")
	procForeground = user.NewProc("GetForegroundWindow")
	procShow       = user.NewProc("ShowWindow")
	procDC         = user.NewProc("GetDC")
	procRelease    = user.NewProc("ReleaseDC")
	procDib        = gdi.NewProc("CreateDIBSection")
	procSelect     = gdi.NewProc("SelectObject")
	procDelete     = gdi.NewProc("DeleteObject")
	procULW        = user.NewProc("UpdateLayeredWindow")
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type wndClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ExtraClass, ExtraWin               int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type msg struct {
	Win     uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Pos     point
	Private uint32
}
type bmpInfo struct {
	Size                   uint32
	W, H                   int32
	Planes, Depth          uint16
	Compression, SizeImage uint32
	HRes, VRes             int32
	Colors, Important      uint32
}
type surface struct {
	dest, dc, bitmap, old uintptr
	data                  []byte
}

func (d *surface) close() {
	if d.old != 0 {
		procSelect.Call(d.dc, d.old)
	}
	if d.bitmap != 0 {
		procDelete.Call(d.bitmap)
	}
	if d.dc != 0 {
		gdi.NewProc("DeleteDC").Call(d.dc)
	}
	if d.dest != 0 {
		procRelease.Call(0, d.dest)
	}
}
func dib(w, h int) (*surface, error) {
	if w <= 0 || h <= 0 || w > 12000 || h > 8000 || w*h > 36000000 {
		return nil, errors.New("Tamaño de pantalla no admitido")
	}
	d := &surface{}
	d.dest, _, _ = procDC.Call(0)
	if d.dest != 0 {
		d.dc, _, _ = gdi.NewProc("CreateCompatibleDC").Call(d.dest)
	}
	if d.dc == 0 {
		d.close()
		return nil, errors.New("No se pudo abrir la pantalla")
	}
	meta := bmpInfo{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Depth: 32}
	var data unsafe.Pointer
	d.bitmap, _, _ = procDib.Call(d.dest, uintptr(unsafe.Pointer(&meta)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if d.bitmap == 0 || data == nil {
		d.close()
		return nil, errors.New("Memoria de pantalla insuficiente")
	}
	d.old, _, _ = procSelect.Call(d.dc, d.bitmap)
	if d.old == 0 || d.old == ^uintptr(0) {
		d.old = 0
		d.close()
		return nil, errors.New("No se pudo preparar la captura")
	}
	d.data = unsafe.Slice((*byte)(data), 4*w*h)
	return d, nil
}
func paint(win uintptr, at image.Point, pic *image.RGBA) bool {
	w, h := pic.Rect.Dx(), pic.Rect.Dy()
	d, e := dib(w, h)
	if e != nil {
		return false
	}
	defer d.close()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			j := (y*w + x) * 4
			i := y*pic.Stride + x*4
			d.data[j], d.data[j+1], d.data[j+2], d.data[j+3] = pic.Pix[i+2], pic.Pix[i+1], pic.Pix[i], pic.Pix[i+3]
		}
	}
	loc, size, zero := point{int32(at.X), int32(at.Y)}, point{int32(w), int32(h)}, point{}
	alpha := [4]byte{0, 0, 255, 1}
	r, _, _ := procULW.Call(win, d.dest, uintptr(unsafe.Pointer(&loc)), uintptr(unsafe.Pointer(&size)), d.dc, uintptr(unsafe.Pointer(&zero)), 0, uintptr(unsafe.Pointer(&alpha)), 2)
	return r != 0
}
func foreground() uintptr { h, _, _ := procForeground.Call(); return h }
func gameWindow(h uintptr) bool {
	if h == 0 {
		return false
	}
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	// Process names only. No process handles, memory reads or game file access.
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var record windows.ProcessEntry32
	record.Size = uint32(unsafe.Sizeof(record))
	for er := windows.Process32First(snap, &record); er == nil; er = windows.Process32Next(snap, &record) {
		if record.ProcessID != pid {
			continue
		}
		name := strings.ToLower(windows.UTF16ToString(record.ExeFile[:]))
		return strings.HasPrefix(name, "pathofexile") && strings.HasSuffix(name, ".exe")
	}
	return false
}
func gameBounds(h uintptr) image.Rectangle {
	if h == 0 {
		return image.Rectangle{}
	}
	var r rect
	var p point
	ok, _, _ := user.NewProc("GetClientRect").Call(h, uintptr(unsafe.Pointer(&r)))
	good, _, _ := user.NewProc("ClientToScreen").Call(h, uintptr(unsafe.Pointer(&p)))
	if ok == 0 || good == 0 || r.R < 480 || r.B < 400 {
		return image.Rectangle{}
	}
	return image.Rect(int(p.X), int(p.Y), int(p.X+r.R), int(p.Y+r.B))
}

// The only screen-read operation in the application. One call, no retry loop.
func captureOne(h uintptr, r image.Rectangle) (Pixels, error) {
	w, k := r.Dx(), r.Dy()
	d, e := dib(w, k)
	if e != nil {
		return Pixels{}, e
	}
	defer d.close()
	if h != foreground() || gameBounds(h) != r {
		return Pixels{}, errors.New("La ventana cambió. Pulsa el atajo de nuevo.")
	}
	ok, _, _ := gdi.NewProc("BitBlt").Call(d.dc, 0, 0, uintptr(w), uintptr(k), d.dest, uintptr(r.Min.X), uintptr(r.Min.Y), 0x00cc0020)
	gdi.NewProc("GdiFlush").Call()
	if ok == 0 || h != foreground() {
		return Pixels{}, errors.New("No se pudo leer PoE 2. Usa ventana sin bordes.")
	}
	b := make([]byte, len(d.data))
	lit := 0
	for i := 0; i < len(b); i += 4 {
		b[i] = d.data[i+2]
		b[i+1] = d.data[i+1]
		b[i+2] = d.data[i]
		b[i+3] = 255
		if b[i] > 40 || b[i+1] > 40 || b[i+2] > 40 {
			lit++
		}
	}
	if lit < 300 {
		return Pixels{}, errors.New("Pantalla negra. Prueba con el juego en ventana sin bordes.")
	}
	return Pixels{w, k, b}, nil
}
func cursorPos() image.Point {
	var p point
	user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	return image.Pt(int(p.X), int(p.Y))
}
func alert(message string) {
	title := windows.StringToUTF16Ptr(projectName + " · " + credit)
	text := windows.StringToUTF16Ptr(message)
	user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x40|0x40000)
	runtime.KeepAlive(text)
	runtime.KeepAlive(title)
}
func classAndWindows(fn uintptr, scale float64) (uintptr, uintptr, error) {
	inst, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	title := windows.StringToUTF16Ptr(projectName + " · " + credit)
	class := windows.StringToUTF16Ptr("RitualPriceDetector")
	cur, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user.NewProc("LoadIconW").Call(inst, 2)
	if icon == 0 {
		icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	wc := wndClass{WndProc: fn, Instance: inst, Icon: icon, SmallIcon: icon, Cursor: cur, Name: class}
	wc.Size = uint32(unsafe.Sizeof(wc))
	a, _, err := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if a == 0 {
		return 0, 0, err
	}
	createWin := func(style, ex uintptr) (uintptr, error) {
		h, _, er := user.NewProc("CreateWindowExW").Call(ex, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style,
			0, 0, uintptr(ir(scale*homeW)), uintptr(ir(scale*homeH)), 0, 0, inst, 0)
		if h == 0 {
			return 0, er
		}
		return h, nil
	}
	// Main: popup with taskbar and system menu. Overlay: no focus or mouse input.
	main, er := createWin(0x80000000|0x80000|0x20000, 0x80000|0x40000)
	if er != nil {
		return 0, 0, er
	}
	overlay, er := createWin(0x80000000, 0x80000|0x20|0x80|0x08000000|0x8)
	runtime.KeepAlive(class)
	runtime.KeepAlive(title)
	return main, overlay, er
}
