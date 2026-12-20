//go:build windows && amd64

package main

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	"unsafe"
)

type snapshot struct {
	tip    *tipCard
	exp    *expeditionResult
	game   uintptr
	bounds image.Rectangle
	grid   Grid
	hits   []Hit
	note   string
	until  time.Time
}
type pricesDone struct {
	list   []string
	prices Prices
}
type desktop struct {
	keyRetry                time.Time
	armed                   hoverArm
	lastBoard               hoverArm
	jobs                    chan readRequest
	answers                 chan readReply
	readID                  uint64
	readCancel              context.CancelFunc
	readBounds              image.Rectangle
	readStart               time.Time
	expCal                  bool
	partial                 chan Prices
	previous                boardContext
	main, over, watch, game uintptr
	k                       float64
	home                    image.Point
	st                      Status
	cfg                     Settings
	path                    string
	vision                  *Engine
	prices                  Prices
	net                     *Network
	leagues                 []string
	results                 chan pricesDone
	updates                 chan updateResult
	updateCancel            context.CancelFunc
	instance                windows.Handle
	refreshAt               time.Time
	cancel                  context.CancelFunc
	visible                 snapshot
	start                   image.Point
	calWindow               uintptr
	registered              bool
	painting                bool
}

var app desktop
var defaultProc = user.NewProc("DefWindowProcW")

func (a *desktop) save() bool {
	a.st.Unsaved = putFile(a.path, a.cfg) != nil
	if a.st.Unsaved {
		a.st.Message = "No se pudo guardar la configuración."
		a.st.Warn = true
		a.st.Last = "Los ajustes solo estarán disponibles durante esta sesión."
		return false
	}
	if a.st.Message == "No se pudo guardar la configuración." {
		a.st.Message, a.st.Last, a.st.Warn = "", "", false
	}
	return true
}
func (a *desktop) redraw() {
	if a.painting {
		return
	}
	a.painting = true
	defer func() { a.painting = false }()
	if a.main == 0 {
		return
	}
	iconic, _, _ := user.NewProc("IsIconic").Call(a.main)
	if iconic != 0 {
		return
	}
	var r rect
	visible, _, _ := user.NewProc("IsWindowVisible").Call(a.main)
	if visible != 0 {
		user.NewProc("GetWindowRect").Call(a.main, uintptr(unsafe.Pointer(&r)))
		a.home = image.Pt(int(r.L), int(r.T))
	}
	paint(a.main, a.home, drawHome(a.k, a.cfg, a.st, a.prices))
}
func (a *desktop) closeOverlay() {
	if !a.visible.until.IsZero() {
		procShow.Call(a.over, 0)
	}
	a.visible = snapshot{}
}
func (a *desktop) showOverlay() {
	v := a.visible
	if time.Now().After(v.until) || foreground() != v.game || gameBounds(v.game) != v.bounds {
		a.closeOverlay()
		return
	}
	var panel *image.RGBA
	if v.tip != nil {
		panel = drawNamed(v.bounds.Dx(), v.bounds.Dy(), v.grid, a.cfg, a.prices, *v.tip, time.Now())
	} else if v.exp != nil {
		panel = drawExpedition(v.bounds.Dx(), v.bounds.Dy(), *v.exp, a.cfg, a.prices, time.Now())
	} else {
		panel = drawOverlay(v.bounds.Dx(), v.bounds.Dy(), v.grid, results(v.hits, a.prices, time.Now()), a.cfg, a.prices, v.note)
	}
	if !paint(a.over, v.bounds.Min, panel) {
		a.closeOverlay()
		a.st.Message = "Windows impidió dibujar las etiquetas."
		a.st.Warn = true
		a.redraw()
		return
	}
	user.NewProc("SetWindowPos").Call(a.over, ^uintptr(0), 0, 0, 0, 0, 0x1|0x2|0x10|0x40)
}
func (a *desktop) notice(h uintptr, r image.Rectangle, note string) {
	a.visible = snapshot{game: h, bounds: r, note: note, until: time.Now().Add(6 * time.Second)}
	a.showOverlay()
}
func (a *desktop) refresh() {
	if a.st.Busy {
		return
	}
	a.st.Busy = true
	a.prices.Loading = true
	id := a.cfg.League
	a.redraw()
	ctx, cancel := context.WithTimeout(context.Background(), 95*time.Second)
	a.cancel = cancel
	go func() {
		defer cancel()
		ids := a.net.leagues(ctx)
		p := a.net.loadWithProgress(ctx, id, func(p Prices) {
			select {
			case a.partial <- p:
			case <-ctx.Done():
			}
		})
		a.results <- pricesDone{ids, p}
	}()
}
func (a *desktop) received(v pricesDone) {
	a.st.Busy = false
	a.leagues = v.list
	if v.prices.League != a.cfg.League {
		a.refresh()
		return
	}
	a.prices = v.prices
	a.expStatus(time.Now())
	a.st.Num = 0
	for _, refs := range a.vision.bySize {
		for _, r := range refs {
			if (r.Kind == "unique" || r.Kind == "omen") && a.prices.Found[normName(r.Name)].Name != "" {
				a.st.Num++
			}
		}
	}
	a.refreshAt = a.prices.Oldest.Add(freshness)
	if a.prices.Failed > 0 || a.refreshAt.Before(time.Now().Add(30*time.Second)) {
		a.refreshAt = time.Now().Add(2 * time.Minute)
	}
	if a.prices.Failed > 0 {
		a.st.Message = fmt.Sprintf("%d de %d categorías disponibles.", a.prices.Loaded, len(types))
		a.st.Last = "Revisa la liga y la conexión a internet."
		a.st.Warn = true
	} else if a.st.Warn {
		a.st.Message = ""
		a.st.Last = ""
		a.st.Warn = false
	}
	a.redraw()
	if !a.visible.until.IsZero() {
		a.showOverlay()
	}
}
func (a *desktop) tick() {
	select {
	case value := <-a.answers:
		a.receiveRead(value)
	case p := <-a.partial:
		if a.st.Busy && a.cfg.League == p.League && p.Loaded > a.prices.Loaded {
			a.prices = p
			a.expStatus(time.Now())
			a.redraw()
			if !a.visible.until.IsZero() {
				a.showOverlay()
			}
		}
	case update := <-a.updates:
		a.onUpdate(update)
		return
	case v := <-a.results:
		a.received(v)
	default:
	}
	active := foreground()
	if a.armed.window != 0 {
		a.pollTitle(active)
	}
	if !a.previous.at.IsZero() && time.Since(a.previous.at) >= colourTTL {
		a.previous = boardContext{}
	}
	if a.readCancel != nil && (active != a.game || gameBounds(active) != a.readBounds || time.Since(a.readStart) > 18*time.Second) {
		a.cancelRead()
		a.closeOverlay()
	}
	if active != 0 && active == a.game && a.registered && a.st.Blocked.first() != 0 && !time.Now().Before(a.keyRetry) {
		was := a.keyConflict()
		a.registerMissing(time.Now())
		if a.keyConflict() != was {
			if a.visible.note == was {
				a.closeOverlay()
			}
			a.redraw()
		}
	}
	if a.watch != active {
		a.lastBoard = hoverArm{}
		a.calWindow = 0
		a.previous = boardContext{}
		a.watch = active
		a.game = 0
		a.hotkeys(false)
		if active != 0 && active != a.main && active != a.over && gameWindow(active) {
			a.game = active
			a.hotkeys(true)
			if msg := a.keyConflict(); msg != "" {
				a.notice(active, gameBounds(active), msg)
			}
		}
	}
	if !a.visible.until.IsZero() && (time.Now().After(a.visible.until) || active != a.visible.game || gameBounds(active) != a.visible.bounds) {
		a.closeOverlay()
	}
	if time.Now().After(a.refreshAt) && !a.st.Busy && a.game != 0 {
		a.refresh()
	}
}
func (a *desktop) savedCorners(h uintptr, b image.Rectangle, mode, shortcut string) {
	if a.save() {
		a.notice(h, b, mode+" · Área guardada. Aparta el cursor y pulsa "+shortcut+".")
	} else {
		a.notice(h, b, "No se pudo guardar el área en disco. Se usará durante esta sesión.")
	}
}

func (a *desktop) hot(id int) {
	if id < hotScan || id > hotTitle || !a.registered || a.st.Blocked[id-hotScan] || foreground() != a.game {
		return
	}
	a.cancelRead()
	if id != hotTitle {
		a.lastBoard = hoverArm{}
	}
	if id == hotHide {
		a.previous = boardContext{}
		a.closeOverlay()
		a.calWindow = 0
		return
	}
	h := foreground()
	if h == 0 || h != a.game || !gameWindow(h) {
		return
	}
	b := gameBounds(h)
	if b.Empty() {
		return
	}
	a.closeOverlay()
	if id == hotTitle {
		a.calWindow = 0
		a.armTitle(h, b)
		return
	}
	if id == hotExpBegin || id == hotExpEnd {
		a.previous = boardContext{}
		pos := cursorPos().Sub(b.Min)
		if id == hotExpBegin {
			a.expCal = true
			a.start = pos
			a.calWindow = h
			a.notice(h, b, a.cfg.keyName(hotExpEnd)+" en la esquina inferior derecha, después del último nombre.")
		} else if !a.expCal || h != a.calWindow {
			a.notice(h, b, "Primero marca la esquina superior izquierda de la lista con "+a.cfg.keyName(hotExpBegin)+".")
		} else {
			area, ok := expCorners(a.start, pos, b.Dx(), b.Dy())
			if !ok {
				a.notice(h, b, "Área no válida. Incluye las runas y los nombres de la lista.")
				return
			}
			a.cfg.setExpedition(area, false)
			a.calWindow = 0
			a.savedCorners(h, b, "Expedición", a.cfg.keyName(hotExp))
			a.redraw()
		}
		return
	}
	if id == hotBegin || id == hotEnd {
		a.previous = boardContext{}
		pos := cursorPos().Sub(b.Min)
		if id == hotBegin {
			a.expCal = false
			a.start = pos
			a.calWindow = h
			a.notice(h, b, "Ahora sitúa el cursor en la esquina inferior derecha y pulsa "+a.cfg.keyName(hotEnd)+".")
		} else if a.expCal || h != a.calWindow {
			a.notice(h, b, "Primero usa "+a.cfg.keyName(hotBegin)+" en la esquina superior izquierda del tablero.")
		} else {
			g, err := fromCorners(a.start, pos, b.Dx(), b.Dy())
			if err != nil {
				a.notice(h, b, err.Error())
				return
			}
			a.cfg.setRitual(g, b.Dx(), b.Dy(), false)
			a.calWindow = 0
			a.savedCorners(h, b, "Ritual", a.cfg.keyName(hotScan))
			a.redraw()
		}
		return
	}
	if id != hotScan && id != hotExp {
		return
	}
	a.calWindow = 0
	if time.Now().After(a.refreshAt) {
		a.refresh()
	}
	// Flush our previous composited window before the single manual sample.
	if flush := dwm.NewProc("DwmFlush"); flush.Find() == nil {
		flush.Call()
	}
	start := time.Now()
	snap, err := captureOne(h, b)
	if err != nil {
		a.previous = boardContext{}
		a.notice(h, b, err.Error())
		return
	}
	if id == hotExp {
		a.previous = boardContext{}
		a.startExp(h, b, snap, start)
		return
	}
	grid := a.vision.ritualGrid(snap, a.cfg.ritualHint(b.Dx(), b.Dy()))
	if !grid.valid(b.Dx(), b.Dy()) {
		a.previous = boardContext{}
		msg := "Abre Ritual y repite la lectura. Puedes marcar el tablero con " + a.cfg.corners(hotBegin) + "."
		if a.cfg.Grid.Step > 0 {
			msg = "Área conservada. Abre Ritual y repite " + a.cfg.keyName(hotScan) + " sin tapar el tablero."
		}
		a.notice(h, b, msg)
		a.st.Message = "No se detectó el tablero de Ritual."
		a.st.Last = msg
		a.st.Warn = true
		a.redraw()
		return
	}
	a.lastBoard = hoverArm{window: h, bounds: b, grid: grid, expires: time.Now().Add(colourTTL)}
	hits := a.vision.detect(snap, grid)
	a.previous.apply(a.vision, snap, grid, hits, time.Now(), h, a.cfg.League)
	snap.Data = nil
	a.visible = snapshot{game: h, bounds: b, grid: grid, hits: hits, until: time.Now().Add(time.Second * time.Duration(durations[a.cfg.Timer]))}
	if len(hits) == 0 {
		a.visible.until = time.Now().Add(6 * time.Second)
	}
	a.st.Warn = false
	recognized, review := 0, 0
	for _, v := range hits {
		if v.Uncertain {
			review++
		} else {
			recognized++
		}
	}
	a.st.Message = fmt.Sprintf("Última lectura · %d identificados · %d por revisar", recognized, review)
	a.st.Last = fmt.Sprintf("%s   /   %d × %d   /   %d ms", time.Now().Format("15:04:05"), b.Dx(), b.Dy(), time.Since(start).Milliseconds())
	if a.cfg.learnRitual(grid, b.Dx(), b.Dy(), recognized) {
		a.save()
	}
	a.showOverlay()
	a.redraw()
}
func (a *desktop) confirmReset(mode string) bool {
	prompt := windows.StringToUTF16Ptr("¿Borrar solo el área de " + mode + "? La siguiente lectura correcta guardará la nueva posición.")
	title := windows.StringToUTF16Ptr("Restablecer área")
	answer, _, _ := user.NewProc("MessageBoxW").Call(a.main, uintptr(unsafe.Pointer(prompt)), uintptr(unsafe.Pointer(title)), 0x4|0x20|0x100)
	return answer == 6
}
func (a *desktop) click(x, y int) {
	if a.st.Editor.Open {
		a.editorClick(x, y)
		return
	}
	in := func(i, j, w, h int) bool { return x >= i && x < i+w && y >= j && y < j+h }
	switch {
	case in(331, 18, 151, 34):
		a.checkApp(true)
		return
	case in(487, 18, 62, 34):
		if err := windows.ShellExecute(windows.Handle(a.main), windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(releasesPage), nil, nil, 1); err != nil {
			alert("Abre esta página en tu navegador para ver las versiones disponibles.\n\n" + releasesPage)
		}
		return
	case in(592, 0, 52, 69):
		user.NewProc("DestroyWindow").Call(a.main)
		return
	case in(549, 0, 43, 69), in(448, 602, 166, 34):
		procShow.Call(a.main, 6)
		return
	case in(364, 285, 231, 31):
		a.startEditor(hotExp)
		return
	case in(448, 561, 166, 34):
		a.startEditor(0)
		return
	case in(303, 216, 146, 34):
		a.startEditor(hotTitle)
		return
	case in(334, 415, 139, 31):
		a.startEditor(hotHide)
		return
	case in(456, 328, 139, 31):
		if a.cfg.ExpArea != (expBox{}) {
			if !a.confirmReset("Expedición") {
				return
			}
			a.cfg.setExpedition(expBox{}, false)
		} else {
			alert("La primera lectura correcta guarda el área. Para ajustarla a mano abre la lista en inglés.\n\n1. Coloca el cursor justo antes de la primera runa, en la esquina superior izquierda de la primera fila, y pulsa " + a.cfg.keyName(hotExpBegin) + ".\n\n2. Marca el borde inferior derecho de la última fila con " + a.cfg.keyName(hotExpEnd) + ". Incluye todas las letras y el margen claro a la derecha.\n\nDeja fuera el título y el marco. Aparta el cursor y pulsa " + a.cfg.keyName(hotExp) + ". Usa Restablecer para volver al modo automático.")
			return
		}
	case in(364, 172, 231, 31):
		a.startEditor(hotScan)
		return
	case in(491, 411, 123, 40):
		a.cfg.Timer = (a.cfg.Timer + 1) % len(durations)
	case in(30, 411, 286, 40):
		a.lastBoard = hoverArm{}
		a.cancelRead()
		if len(a.leagues) == 0 {
			return
		}
		i := slices.Index(a.leagues, a.cfg.League)
		a.cfg.League = a.leagues[(i+1)%len(a.leagues)]
		a.prices = emptyPrices(a.cfg.League)
		a.st.Num = 0
		a.st.Message = ""
		a.st.Last = ""
		a.closeOverlay()
		a.save()
		if a.st.Busy && a.cancel != nil {
			a.cancel()
		}
		a.refresh()
	case in(456, 215, 139, 31):
		if a.cfg.Grid.Step > 0 {
			if !a.confirmReset("Ritual") {
				return
			}
			a.cfg.setRitual(Grid{}, 0, 0, false)
			a.lastBoard = hoverArm{}
			a.previous = boardContext{}
		} else {
			alert("La primera lectura correcta guarda el área. Para ajustarla a mano abre el tablero de Ritual.\n\n1. Pon el cursor en la esquina superior izquierda de la primera casilla y pulsa " + a.cfg.keyName(hotBegin) + ".\n\n2. Ponlo en la esquina inferior derecha de la última casilla y pulsa " + a.cfg.keyName(hotEnd) + ".\n\nIncluye solo las 12 columnas y 10 filas. Retira el cursor y pulsa " + a.cfg.keyName(hotScan) + ". Para volver al modo automático, usa Restablecer.")
			return
		}
	case in(439, 491, 155, 41):
		a.refresh()
		return
	default:
		return
	}
	a.save()
	a.redraw()
}
func windowProc(h uintptr, code uint32, w, l uintptr) uintptr {
	if h != 0 && h == app.over {
		if code == 0x84 {
			return ^uintptr(0)
		} // HTTRANSPARENT
		if code == 0x21 {
			return 3
		} // MA_NOACTIVATE
	}
	if h != 0 && h == app.main {
		switch code {
		case 0x84:
			p := point{int32(int16(l)), int32(int16(l >> 16))}
			user.NewProc("ScreenToClient").Call(h, uintptr(unsafe.Pointer(&p)))
			x, y := float64(p.X)/app.k, float64(p.Y)/app.k
			if y < 69 && x < 549 && !(x >= 331 && x < 549 && y >= 18 && y < 52) {
				return 2
			}
			return 1
		case 0x202:
			app.click(ir(float64(int16(l))/app.k), ir(float64(int16(l>>16))/app.k))
			return 0
		case 0x113:
			app.tick()
			return 0
		case 0x312:
			app.hot(int(w))
			return 0
		case 0x5:
			if w == 0 {
				app.redraw()
			}
			return 0
		case 0x8: // WM_KILLFOCUS
			if app.st.Editor.Picking != 0 {
				app.st.Editor.pick(0)
				app.redraw()
			}
		case 0x100, 0x104: // WM_KEYDOWN, WM_SYSKEYDOWN (Alt)
			if app.st.Editor.Open && (app.st.Editor.Picking != 0 || w == 27) {
				if foreground() == h && l&(1<<30) == 0 && !modifier(int(w)) {
					app.st.Editor.press(shortcut{int(w), currentModifiers()})
					app.redraw()
				}
				return 0
			}
			if code == 0x104 {
				break
			}
			if w == 27 {
				procShow.Call(h, 6)
			}
			return 0
		case 0x2:
			if app.updateCancel != nil {
				app.updateCancel()
			}
			if app.cancel != nil {
				app.cancel()
			}
			app.cancelRead()
			close(app.jobs)
			app.hotkeys(false)
			app.closeOverlay()
			user.NewProc("DestroyWindow").Call(app.over)
			user.NewProc("PostQuitMessage").Call(0)
			return 0
		}
	}
	v, _, _ := defaultProc.Call(h, uintptr(code), w, l)
	return v
}
func main() {
	runtime.LockOSThread()
	aware := user.NewProc("SetProcessDpiAwarenessContext")
	if aware.Find() == nil {
		aware.Call(^uintptr(3))
	} else {
		user.NewProc("SetProcessDPIAware").Call()
	}
	m, er := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(instanceID))
	if er == windows.ERROR_ALREADY_EXISTS {
		alert("Ya hay una instancia abierta. Cierra la versión anterior antes de iniciar " + projectName + ".")
		return
	}
	if er != nil || m == 0 {
		alert("No se pudo reservar la ventana de la aplicación.")
		return
	}
	defer func() {
		if app.instance != 0 {
			_ = windows.CloseHandle(app.instance)
		}
	}()
	dataDir := os.Getenv("LOCALAPPDATA")
	if dataDir == "" {
		dataDir, _ = os.UserConfigDir()
	}
	dataDir = filepath.Join(dataDir, "ExileForgeRitual")
	engine, er := loadIndex()
	if er != nil {
		alert("No se pudo leer el catálogo local.")
		return
	}
	app = desktop{instance: m, path: filepath.Join(dataDir, "ajustes.json"), k: 1, vision: engine, results: make(chan pricesDone, 1), net: network(filepath.Join(dataDir, "mercado"))}
	getFile(app.path, &app.cfg)
	app.cfg = fixSettings(app.cfg)
	app.prices = emptyPrices(app.cfg.League)
	if dpi := user.NewProc("GetDpiForSystem"); dpi.Find() == nil {
		v, _, _ := dpi.Call()
		if v >= 96 {
			app.k = float64(v) / 96
		}
	}
	cx, _, _ := user.NewProc("GetSystemMetrics").Call(0)
	cy, _, _ := user.NewProc("GetSystemMetrics").Call(1)
	app.k = max(.78, min(app.k, float64(cy-72)/homeH, float64(cx-40)/homeW))
	app.home = image.Pt((int(cx)-ir(homeW*app.k))/2, (int(cy)-ir(homeH*app.k))/2)
	app.main, app.over, er = classAndWindows(windows.NewCallback(windowProc), app.k)
	if er != nil {
		alert("No se pudieron abrir las ventanas de " + projectName + ". " + er.Error())
		return
	}
	app.partial = make(chan Prices, 2)
	app.jobs = make(chan readRequest, 1)
	app.answers = make(chan readReply, 1)
	go runReader(app.jobs, app.answers)
	app.updates = make(chan updateResult, 1)
	app.checkApp(false)
	app.refresh()
	procShow.Call(app.main, 5)
	app.redraw()
	signalReady()
	user.NewProc("SetTimer").Call(app.main, 1, 180, 0)
	var event msg
	for {
		v, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&event)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&event)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&event)))
	}
}
