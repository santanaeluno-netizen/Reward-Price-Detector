package main

import (
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	homeW  = 644
	homeH  = 680
	ink    = 0x0c1219
	body   = 0x111b25
	raised = 0x192632
	lineC  = 0x29404d
	textC  = 0xf1f4ef
	subC   = 0xa7bbc6
	goldC  = 0xf6c870
	mintC  = 0x67e3c8
	dimC   = 0x7b97a5
	redC   = 0xf1967b
)

type Settings struct {
	Shortcuts         shortcutSet
	ExpHot            int
	ExpArea           expBox
	League            string
	Hot               int
	Timer             int
	Grid              Grid
	ScreenW, ScreenH  int
	GridAuto, ExpAuto bool
}

var durations = []int{18, 30, 10}

func fixSettings(v Settings) Settings {
	if v.ExpHot < 0 || v.ExpHot >= len(expCombos) {
		v.ExpHot = 0
	}
	if v.ExpArea.rect(10000, 10000).Empty() {
		v.setExpedition(expBox{}, false)
	}
	if len(v.League) > 90 || v.League == "" {
		v.League = defaultLeague
	}
	if v.Timer < 0 || v.Timer >= len(durations) {
		v.Timer = 0
	}
	if v.Hot < 0 || v.Hot >= len(combos) {
		v.Hot = 0
	}
	if !v.Grid.valid(v.ScreenW, v.ScreenH) {
		v.setRitual(Grid{}, 0, 0, false)
	}
	if !v.Shortcuts.valid() {
		v.Shortcuts = legacyKeys(v.Hot, v.ExpHot)
	}
	return v
}

type Status struct {
	Unsaved    bool
	Blocked    blockedKeys
	Editor     keyEditor
	NewVersion string
	AppAction  string
	Busy       bool
	Message    string
	Total      int
	Num        int
	Mode       string
	Last       string
	Warn       bool
}
type Canvas struct {
	m *image.RGBA
	k float64
}

func create(w, h int, scale float64) Canvas {
	return Canvas{image.NewRGBA(image.Rect(0, 0, ir(float64(w)*scale), ir(float64(h)*scale))), scale}
}
func col(hex, a int) color.RGBA {
	return color.RGBA{uint8((hex >> 16 & 255) * a / 255), uint8((hex >> 8 & 255) * a / 255), uint8((hex & 255) * a / 255), uint8(a)}
}
func (c Canvas) d(i int) int             { return ir(c.k * float64(i)) }
func (c Canvas) box(x, y, w, h, rgb int) { c.round(x, y, w, h, 0, rgb, 255) }
func (c Canvas) round(x, y, w, h, r, rgb, a int) {
	box := image.Rect(c.d(x), c.d(y), c.d(x+w), c.d(y+h))
	rd := min(c.d(r), min(box.Dx(), box.Dy())/2)
	co := image.NewUniform(col(rgb, a))
	rect := func(x1, y1, x2, y2 int) { draw.Draw(c.m, image.Rect(x1, y1, x2, y2), co, image.Point{}, draw.Src) }
	rect(box.Min.X, box.Min.Y+rd, box.Max.X, box.Max.Y-rd)
	for j := 0; j < rd; j++ {
		u := float64(rd-j) - .5
		ch := rd - ir(math.Sqrt(float64(rd*rd)-u*u))
		rect(box.Min.X+ch, box.Min.Y+j, box.Max.X-ch, box.Min.Y+j+1)
		rect(box.Min.X+ch, box.Max.Y-j-1, box.Max.X-ch, box.Max.Y-j)
	}
}
func (c Canvas) mark(x, y, r int) {
	for dy := -r; dy <= r; dy++ {
		t := r - int(math.Abs(float64(dy)))
		c.box(x-t, y+dy, 2*t+1, 1, goldC)
		if t >= 3 {
			c.box(x-t+3, y+dy, 2*t-5, 1, ink)
		}
		if t > r/2 {
			z := t - r/2
			c.box(x-z, y+dy, 2*z+1, 1, goldC)
		}
	}
}

var regular, _ = opentype.Parse(goregular.TTF)
var boldFont, _ = opentype.Parse(gobold.TTF)
var fonts = map[int]font.Face{}

func fontFor(size int, b bool) font.Face {
	src := regular
	k := size
	if b {
		src = boldFont
		k = -size
	}
	if f := fonts[k]; f != nil {
		return f
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	fonts[k] = f
	return f
}
func (c Canvas) text(x, y, s, rgb int, b bool, str string, maxW int, alignment byte) {
	d := font.Drawer{Dst: c.m, Src: image.NewUniform(col(rgb, 255)), Face: fontFor(c.d(s), b)}
	measure := func(t string) int { return d.MeasureString(t).Ceil() }
	if maxW > 0 && measure(str) > c.d(maxW) {
		a := []rune(str)
		for len(a) > 0 && measure(string(a)+"…") > c.d(maxW) {
			a = a[:len(a)-1]
		}
		str = string(a) + "…"
	}
	xx := c.d(x)
	if alignment == 'c' {
		xx -= measure(str) / 2
	} else if alignment == 'r' {
		xx -= measure(str)
	}
	d.Dot = fixed.P(xx, c.d(y))
	d.DrawString(str)
}
func (c Canvas) t(x, y, s, rgb int, b bool, str string) { c.text(x, y, s, rgb, b, str, 0, 'l') }
func (c Canvas) button(x, y, w, h int, str string, primary bool) {
	bg, fg := raised, textC
	if primary {
		bg, fg = goldC, ink
	}
	c.round(x, y, w, h, 7, bg, 255)
	c.text(x+w/2, y+h/2+5, 14, fg, true, str, w-12, 'c')
}
func (c Canvas) key(x, y, w int, str string) {
	c.round(x, y, w, 31, 6, lineC, 255)
	c.round(x+1, y+1, w-2, 29, 5, raised, 255)
	c.keyText(x, y, w, str, textC)
}
func drawHome(k float64, s Settings, st Status, p Prices) *image.RGBA {
	c := create(homeW, homeH, k)
	c.box(0, 0, homeW, homeH, ink)
	c.box(0, 0, homeW, 2, goldC)
	c.mark(40, 36, 16)
	c.t(68, 31, 19, textC, true, projectName)
	c.t(68, 53, 13, goldC, true, credit)
	c.t(174, 53, 13, subC, false, "·   Desarrollador   "+author)
	c.text(320, 31, 12, subC, false, "v"+version, 55, 'r')
	if st.Editor.Open {
		c.t(565, 40, 19, subC, false, "−")
		c.t(607, 42, 22, subC, false, "×")
		c.box(0, 70, homeW, 1, raised)
		c.drawEditor(s, st)
		return c.m
	}
	tab := "Actualizar app"
	if st.NewVersion != "" {
		tab = "Instalar v" + st.NewVersion
	}
	if st.AppAction != "" {
		tab = st.AppAction
	}
	c.button(331, 18, 151, 34, tab, st.NewVersion != "" && st.AppAction == "")
	c.button(487, 18, 62, 34, "GitHub", false)
	c.t(565, 40, 19, subC, false, "−")
	c.t(607, 42, 22, subC, false, "×")
	c.box(0, 70, homeW, 1, raised)
	c.t(30, 111, 25, textC, true, "Recompensas de Path of Exile 2")
	hint := areaHint(s)
	hintColor := subC
	if s.Grid.Step == 0 || s.ExpArea == (expBox{}) {
		hintColor = goldC
	}
	if st.Unsaved {
		hint, hintColor = "No se pudo guardar en disco. Cambios válidos solo en esta sesión.", redC
	}
	c.text(30, 137, 14, hintColor, true, hint, 584, 'l')
	drawMode := func(y int, title, desc, key string, saved, auto, blocked bool) {
		c.round(30, y, 584, 103, 10, body, 255)
		c.t(50, y+31, 17, textC, true, title)
		c.text(50, y+54, 13, subC, false, desc, 295, 'l')
		area, action, tint := "Detección automática", "Calibrar", goldC
		if saved {
			area, action, tint = "Área guardada manualmente", "Restablecer", mintC
			if auto {
				area = "Área guardada automáticamente"
			}
			if st.Unsaved {
				area, tint = "Área en uso", goldC
			}
		}
		if blocked {
			area = "Atajo ocupado"
			tint = redC
		}
		c.t(50, y+83, 13, tint, true, area)
		if title == "Ritual" {
			hint := "Ficha   " + s.keyName(hotTitle)
			color := subC
			if st.Blocked[hotTitle-hotScan] {
				hint = "Atajo de ficha en uso"
				color = redC
			}
			c.text(442, y+83, 13, color, true, hint, 175, 'r')
		}
		c.key(364, y+15, 147, key)
		c.button(523, y+15, 72, 31, "Cambiar", false)
		c.button(456, y+58, 139, 31, action, false)
	}
	drawMode(157, "Ritual", "Tablero por iconos · ficha por nombre en inglés", s.keyName(hotScan), s.Grid.Step > 0, s.GridAuto, st.Blocked[hotScan-hotScan])
	drawMode(270, "Expedición", "Nombre, cantidad y nivel en inglés", s.keyName(hotExp), s.ExpArea != (expBox{}), s.ExpAuto, st.Blocked[hotExp-hotScan])
	c.t(31, 400, 12, dimC, true, "LIGA")
	c.t(335, 400, 12, dimC, true, "OCULTAR")
	c.t(492, 400, 12, dimC, true, "DURACIÓN")
	c.round(30, 411, 286, 40, 6, raised, 255)
	c.text(45, 436, 15, textC, true, s.League, 230, 'l')
	c.t(286, 437, 18, goldC, true, "›")
	c.key(334, 415, 139, s.keyName(hotHide))
	c.button(491, 411, 123, 40, fmt.Sprintf("%d segundos", durations[s.Timer]), false)
	c.round(30, 473, 584, 78, 9, body, 255)
	tint := mintC
	msg := "Precios listos"
	if p.Loaded == 0 {
		msg = "Sin precios disponibles"
		tint = redC
	} else if p.Failed > 0 || p.Stale {
		msg = "Cobertura parcial"
		tint = goldC
	}
	if st.Busy {
		msg = "Consultando poe.ninja…"
		tint = goldC
	}
	if st.Blocked.first() != 0 {
		msg = "Atajo ocupado. Revisa Atajos."
		tint = redC
	}
	c.round(50, 495, 9, 9, 5, tint, 255)
	c.t(69, 505, 16, tint, true, msg)
	detail := "Los precios se consultan por liga, sin clave."
	if !p.Oldest.IsZero() {
		detail = fmt.Sprintf("poe.ninja   ·   %d de %d categorías   ·   %s", p.Loaded, len(types), p.Oldest.Local().Format("15:04"))
	}
	c.text(50, 531, 13, subC, false, detail, 378, 'l')
	c.button(439, 491, 155, 41, "Actualizar precios", false)
	if st.Message != "" {
		clr := subC
		if st.Warn {
			clr = redC
		}
		c.text(31, 596, 14, clr, true, st.Message, 396, 'l')
		c.text(31, 618, 12, dimC, false, st.Last, 396, 'l')
	} else {
		c.t(31, 596, 14, textC, true, "Funciona en ventana o sin bordes.")
		c.t(31, 618, 12, dimC, false, "Vuelve a pulsar el atajo al cambiar la lista.")
	}
	c.button(448, 561, 166, 34, "Atajos", false)
	c.button(448, 602, 166, 34, "Minimizar", true)
	c.text(homeW/2, 661, 11, dimC, false, "Aplicación independiente, sin afiliación ni respaldo de Grinding Gear Games.", 570, 'c')
	return c.m
}

type Entry struct {
	Hit
	Q            Quote
	Label, Short string
	Color        int
}

func results(hits []Hit, p Prices, now time.Time) []Entry {
	list := make([]Entry, 0, len(hits))
	for _, v := range hits {
		a := Entry{Hit: v, Label: "Sin precio", Short: "s/d", Color: subC}
		if v.Uncertain || (v.NeedsColor && !v.FromColor) {
			a.Uncertain = true
			a.Short = "?"
			a.Label = "Revisar"
			a.Color = redC
		} else if q := p.Found[normName(v.Name)]; q.valid(now) {
			a.Q = q
			a.Short = q.price(true)
			a.Label = q.price(false)
			a.Color = mintC
			if q.Range || q.LowSupply {
				a.Color = subC
			} else if q.Div >= 1 {
				a.Color = goldC
			}
		} else if p.Loading {
			a.Short, a.Label = "…", "Cargando…"
		}
		if a.FromColor && a.Q.Exchange {
			a.Label = "~" + a.Label
			a.Short = "~" + a.Short
		}
		list = append(list, a)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Q.Div > list[j].Q.Div })
	return list
}
func drawOverlay(w, h int, g Grid, list []Entry, s Settings, p Prices, info string) *image.RGBA {
	c := create(w, h, 1)
	k := min(1.9, max(.84, float64(h)/1150))
	u := func(x int) int { return ir(float64(x) * k) }
	if info != "" || !g.valid(w, h) || len(list) == 0 {
		if info == "" {
			info = "Sin iconos claros. Señala un objeto y pulsa " + s.keyName(hotTitle) + "."
		}
		tw := min(w-24, u(650))
		th := u(84)
		x := (w - tw) / 2
		y := max(12, h/12)
		c.round(x, y, tw, th, u(9), ink, 249)
		c.box(x, y+u(11), u(3), th-u(22), goldC)
		c.t(x+u(21), y+u(28), u(13), goldC, true, projectName+"   /   "+credit)
		c.text(x+u(21), y+u(59), u(16), textC, true, info, tw-u(35), 'l')
		return c.m
	}
	for i, a := range list {
		r := g.box(a.X, a.Y, a.W, a.H).Inset(max(1, u(2)))
		x, y := r.Min.X, r.Min.Y
		lw := max(1, u(2))
		clr := a.Color
		c.box(x, y, r.Dx(), lw, clr)
		c.box(x, r.Max.Y-lw, r.Dx(), lw, clr)
		c.box(x, y, lw, r.Dy(), clr)
		c.box(r.Max.X-lw, y, lw, r.Dy(), clr)
		fs := max(9, ir(g.Step*.235))
		th := fs + u(6)
		label := a.Short
		if a.Q.Name != "" && !a.Q.Range && font.MeasureString(fontFor(max(10, fs-2), true), a.Label).Ceil() <= r.Dx()-4 {
			label = a.Label
		}
		measure := func() int { return font.MeasureString(fontFor(fs, true), label).Ceil() }
		if measure() > r.Dx()-u(5) {
			label = strings.ReplaceAll(label, " ", "")
		}
		for measure() > r.Dx()-4 && fs > 9 {
			fs--
		}
		tw := min(r.Dx(), measure()+u(10))
		x += (r.Dx() - tw) / 2
		y = r.Max.Y - th - lw
		c.round(x, y, tw, th, u(4), ink, 249)
		c.text(x+tw/2, y+(th+fs)/2-1, fs, clr, true, label, tw-2, 'c')
		if g.Step >= 38 {
			sz := max(14, u(16))
			lx, ly := r.Min.X+lw, r.Min.Y+lw
			if isOmen(a.Name) {
				lx = r.Max.X - lw - sz
			}
			c.round(lx, ly, sz, sz, 3, ink, 245)
			c.text(lx+sz/2, ly+sz-3, max(9, sz-5), clr, true, strconvI(i+1), sz, 'c')
		}
	}
	// The summary never covers a reward. On very narrow layouts show only
	// the in-cell values and a slim source banner.
	block := g.box(0, 0, cols, rows)
	margin := u(12)
	freeR, freeL := w-block.Max.X, block.Min.X
	pw := min(u(344), max(freeR, freeL)-margin*2)
	limit := min(len(list), max(1, min(16, (h-u(160))/u(41))))
	ph := u(139) + limit*u(41)
	px := block.Max.X + margin
	py := min(block.Min.Y, max(margin, h-ph-margin))
	if freeR < freeL {
		px = block.Min.X - margin - pw
	}
	source := "poe.ninja"
	if !p.Oldest.IsZero() {
		source += "  ·  " + p.Oldest.Local().Format("15:04")
	}
	if p.Loaded == 0 && p.Loading {
		source = "Cargando precios…"
	} else if p.Loaded == 0 {
		source = "Sin cotización"
	} else if p.Stale {
		source += "  ·  caché"
	} else if p.Failed > 0 {
		source += "  ·  parcial"
	}
	if pw < u(248) || ph > h-margin {
		boxW := min(w-u(12), u(445))
		by := block.Min.Y - u(42)
		if by < 0 {
			by = block.Max.Y + u(4)
		}
		if by+u(34) <= h {
			c.round((w-boxW)/2, by, boxW, u(34), u(6), ink, 247)
			c.text(w/2, by+u(22), u(14), textC, true, source+"  ·  "+s.keyName(hotTitle)+" Ficha  ·  "+s.keyName(hotHide)+" Ocultar", boxW-10, 'c')
		}
		return c.m
	}
	c.round(px, py, pw, ph, u(10), ink, 246)
	c.box(px+u(14), py, pw-u(28), u(2), goldC)
	c.t(px+u(15), py+u(30), u(17), goldC, true, fmt.Sprintf("Ritual   /   %d", len(list)))
	c.text(px+pw-u(14), py+u(29), u(12), subC, false, source, pw-u(128), 'r')
	c.text(px+u(15), py+u(52), u(12), subC, false, s.League+"  ·  Por icono", pw-u(27), 'l')
	for i, a := range list[:limit] {
		yy := py + u(65) + i*u(41)
		c.box(px+u(14), yy, pw-u(28), 1, lineC)
		c.text(px+u(23), yy+u(24), u(13), a.Color, true, strconvI(i+1), u(22), 'c')
		name := a.Name
		caption := a.Q.Base
		if a.Uncertain {
			name = "Identidad dudosa"
			caption = a.Name + " / " + a.Other
			if a.NeedsColor {
				name = "Omen sin color"
				caption = "Repetir al recuperar el color"
			}
		} else if a.Q.Name == "" {
			caption = "Sin precio de base normal"
			if isOmen(a.Name) {
				caption = "Omen sin cotización"
			}
		} else if a.Q.Exchange {
			caption = "Intercambio · por unidad"
			if a.FromColor {
				caption = "Color previo · por unidad"
			}
		} else if a.Q.Listings > 0 {
			if a.Q.LowSupply {
				caption = "Pocos anuncios"
			} else if a.Q.Normal {
				caption = "Base normal"
			}
			caption += fmt.Sprintf("  ·  %d anuncios", a.Q.Listings)
		}
		c.text(px+u(40), yy+u(18), u(14), textC, true, name, pw-u(133), 'l')
		c.text(px+u(40), yy+u(33), u(11), subC, false, caption, pw-u(51), 'l')
		c.text(px+pw-u(12), yy+u(19), u(14), a.Color, true, a.Label, u(87), 'r')
	}
	yy := py + ph - u(74)
	c.box(px+u(14), yy, pw-u(28), 1, lineC)
	line := "Únicos sin ajustar tiradas · Omens por unidad"
	if len(list) > limit {
		line = fmt.Sprintf("+%d en el tablero · Precios de referencia", len(list)-limit)
	}
	c.text(px+u(14), yy+u(21), u(12), subC, false, line, pw-u(25), 'l')
	c.text(px+u(14), yy+u(42), u(12), subC, false, s.keyName(hotTitle)+"   Leer una ficha por nombre", pw-u(25), 'l')
	c.text(px+u(14), yy+u(60), u(12), subC, false, s.keyName(hotScan)+"   Repetir    ·    "+s.keyName(hotHide)+"   Ocultar", pw-u(25), 'l')
	return c.m
}
func strconvI(n int) string { return fmt.Sprint(n) }
