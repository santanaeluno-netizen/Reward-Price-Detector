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
	homeW    = 644
	homeH    = 680
	forgeInk = 0x100f0e
	body     = 0x1c1916
	raised   = 0x312921
	lineC    = 0x55442d
	vellum   = 0xf7f0e2
	subC     = 0xcdc3b1
	goldC    = 0xf0c57d
	mintC    = 0x8adac3
	dimC     = 0xb8aa96
	redC     = 0xff9988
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
			c.box(x-t+3, y+dy, 2*t-5, 1, forgeInk)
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
func drawHome(k float64, s Settings, st Status, p Prices) *image.RGBA {
	c := create(homeW, homeH, k)
	c.backdrop(st.Editor.Open)
	c.mark(37, 35, 16)
	c.jewel(37, 35, 7, 0xb32c12)
	c.heading(63, 32, 19, vellum, projectName, 209)
	c.t(64, 53, 13, goldC, true, credit)
	c.t(166, 53, 13, subC, false, "·  Desarrollador  "+author)
	c.text(319, 31, 12, subC, false, "v"+version, 45, 'r')
	c.text(571, 41, 20, subC, false, "−", 26, 'c')
	c.text(614, 42, 22, goldC, false, "×", 26, 'c')
	if st.Editor.Open {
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
	c.heading(30, 110, 27, vellum, "Recompensas", 226)
	c.jewel(256, 101, 4, 0xbd864b)
	c.heading(273, 107, 15, goldC, "Path of Exile 2", 163)
	hint := areaHint(s)
	hintColor := subC
	if s.Grid.Step == 0 || s.ExpArea == (expBox{}) {
		hintColor = goldC
	}
	if st.Unsaved {
		hint, hintColor = "No se pudo guardar en disco. Cambios válidos solo en esta sesión.", redC
	}
	c.text(30, 137, 13, hintColor, true, hint, 514, 'l')
	drawMode := func(y int, title, desc, key string, saved, auto, blocked bool) {
		c.heading(142, y+33, 21, vellum, title, 211)
		c.text(142, y+55, 13, subC, false, desc, 288, 'l')
		area, action, tint := "Detección automática", "Calibrar", goldC
		if saved {
			area, action, tint = "Área guardada · Manual", "Restablecer", mintC
			if auto {
				area = "Área guardada · Auto"
			}
			if st.Unsaved {
				area, tint = "Área en uso", goldC
			}
		}
		if blocked {
			area = "Atajo ocupado"
			tint = redC
		}
		c.jewel(146, y+78, 4, tint)
		c.text(157, y+83, 12, tint, true, area, 144, 'l')
		if title == "Ritual" {
			hint := "Ficha   " + s.keyName(hotTitle)
			color := subC
			if st.Blocked[hotTitle-hotScan] {
				hint = "Atajo de ficha en uso"
				color = redC
			}
			c.socket(303, y+59, 146, 32)
			c.text(376, y+80, 12, color, true, hint, 139, 'c')
		}
		c.key(364, y+15, 147, key)
		c.button(523, y+15, 72, 31, "Cambiar", false)
		c.button(456, y+58, 139, 31, action, false)
	}
	drawMode(157, "Ritual", "Iconos y fichas en inglés", s.keyName(hotScan), s.Grid.Step > 0, s.GridAuto, st.Blocked[hotScan-hotScan])
	drawMode(270, "Expedición", "Nombre, cantidad y nivel en inglés", s.keyName(hotExp), s.ExpArea != (expBox{}), s.ExpAuto, st.Blocked[hotExp-hotScan])
	c.heading(31, 401, 13, goldC, "LIGA", 119)
	c.heading(335, 401, 13, goldC, "OCULTAR", 119)
	c.heading(492, 401, 13, goldC, "DURACIÓN", 119)
	c.socket(30, 411, 286, 40)
	c.text(45, 436, 15, vellum, true, s.League, 230, 'l')
	c.t(286, 437, 18, goldC, true, "›")
	c.key(334, 415, 139, s.keyName(hotHide))
	c.button(491, 411, 123, 40, fmt.Sprintf("%d segundos", durations[s.Timer]), false)
	c.rule(30, 462, 584)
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
	c.jewel(55, 499, 6, tint)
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
		c.t(31, 596, 14, vellum, true, "Funciona en ventana o sin bordes.")
		c.t(31, 618, 12, dimC, false, "Vuelve a pulsar el atajo al cambiar la lista.")
	}
	c.button(448, 561, 166, 34, "Atajos", false)
	c.button(448, 602, 166, 34, "Minimizar", true)
	c.rule(30, 644, 584)
	c.text(homeW/2, 662, 11, dimC, false, "Aplicación independiente, sin afiliación ni respaldo de Grinding Gear Games.", 570, 'c')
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
		c.round(x, y, tw, th, u(9), forgeInk, 249)
		c.box(x, y+u(11), u(3), th-u(22), goldC)
		c.t(x+u(21), y+u(28), u(13), goldC, true, projectName+"   /   "+credit)
		c.text(x+u(21), y+u(59), u(16), vellum, true, info, tw-u(35), 'l')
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
		c.round(x, y, tw, th, u(4), forgeInk, 249)
		c.text(x+tw/2, y+(th+fs)/2-1, fs, clr, true, label, tw-2, 'c')
		if g.Step >= 38 {
			sz := max(14, u(16))
			lx, ly := r.Min.X+lw, r.Min.Y+lw
			if isOmen(a.Name) {
				lx = r.Max.X - lw - sz
			}
			c.round(lx, ly, sz, sz, 3, forgeInk, 245)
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
			c.round((w-boxW)/2, by, boxW, u(34), u(6), forgeInk, 247)
			c.text(w/2, by+u(22), u(14), vellum, true, source+"  ·  "+s.keyName(hotTitle)+" Ficha  ·  "+s.keyName(hotHide)+" Ocultar", boxW-10, 'c')
		}
		return c.m
	}
	c.round(px, py, pw, ph, u(3), forgeInk, 246)
	c.casing(px, py, pw, ph)
	c.box(px+u(14), py, pw-u(28), u(2), goldC)
	c.heading(px+u(15), py+u(30), u(17), goldC, fmt.Sprintf("Ritual · %d", len(list)), u(107))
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
		c.text(px+u(40), yy+u(18), u(14), vellum, true, name, pw-u(133), 'l')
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
