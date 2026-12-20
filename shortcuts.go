package main

import (
	"fmt"
	"strings"
)

// The hotkey identifiers and their order are stable, including in ajustes.json.
const (
	hotScan = 101 + iota
	hotHide
	hotBegin
	hotEnd
	hotExp
	hotExpBegin
	hotExpEnd
	hotTitle
	shortcutCount = hotTitle - hotScan + 1
)
const (
	modAlt   = 1
	modCtrl  = 2
	modShift = 4
	modWin   = 8
)

type shortcut struct{ Key, Mods int }
type shortcutSet [shortcutCount]shortcut
type blockedKeys [shortcutCount]bool

// Only for importing the old index-based settings.
var combos = [...]int{'R', 0x77, 0x78}
var expCombos = [...]int{'E', 0x75, 0x76}

func legacyKeys(ritual, exp int) shortcutSet {
	var out shortcutSet
	for i, v := range [...]int{combos[ritual], 'X', '1', '2', expCombos[exp], '3', '4', 'T'} {
		out[i] = shortcut{v, modCtrl | modAlt}
	}
	return out
}

var actionLabels = [...]string{"Leer Ritual", "Ocultar o cancelar", "Ritual · Esquina superior izquierda", "Ritual · Esquina inferior derecha", "Leer Expedición", "Expedición · Esquina superior izquierda", "Expedición · Esquina inferior derecha", "Leer ficha por nombre"}
var actionOrder = [...]int{hotScan, hotExp, hotTitle, hotHide, hotBegin, hotEnd, hotExpBegin, hotExpEnd}

func (b blockedKeys) first() int {
	for _, id := range actionOrder {
		if b[id-hotScan] {
			return id
		}
	}
	return 0
}

func (s Settings) keyName(id int) string {
	k := s.Shortcuts[id-hotScan]
	if k.Key == 0 {
		k = legacyKeys(0, 0)[id-hotScan]
	}
	return k.String()
}

func (s Settings) corners(first int) string {
	return s.keyName(first) + " y " + s.keyName(first+1)
}

func (s shortcutSet) valid() bool {
	for i, k := range s {
		if k.issue() != "" {
			return false
		}
		for _, prior := range s[:i] {
			if k == prior {
				return false
			}
		}
	}
	return true
}

func modifier(key int) bool {
	return key == 0x10 || key == 0x11 || key == 0x12 || key == 0x5b || key == 0x5c || key >= 0xa0 && key <= 0xa5
}

// Win32 virtual keys. Resolve punctuation using the active keyboard layout
// on Windows. No text input or keyboard history is stored.
var punctuation = func(v int) string { return fmt.Sprintf("OEM %02X", v) }
var specialKeys = map[int]string{
	0x08: "Retroceso", 0x09: "Tab", 0x0c: "Borrar", 0x0d: "Enter", 0x13: "Pausa", 0x14: "Bloq Mayús",
	0x20: "Espacio", 0x21: "Re Pág", 0x22: "Av Pág", 0x23: "Fin", 0x24: "Inicio",
	0x25: "Izquierda", 0x26: "Arriba", 0x27: "Derecha", 0x28: "Abajo", 0x2c: "Impr Pant", 0x2d: "Insert", 0x2e: "Supr", 0x5d: "Menú",
	0x6a: "Num *", 0x6b: "Num +", 0x6c: "Num sep", 0x6d: "Num -", 0x6e: "Num .", 0x6f: "Num /",
	0x90: "Bloq Num", 0x91: "Bloq Despl",
	0xa6: "Atrás", 0xa7: "Adelante", 0xa8: "Recargar", 0xa9: "Detener", 0xaa: "Buscar", 0xab: "Favoritos", 0xac: "Portada",
	0xad: "Silencio", 0xae: "Volumen -", 0xaf: "Volumen +", 0xb0: "Siguiente", 0xb1: "Anterior", 0xb2: "Parar", 0xb3: "Play/Pausa",
}

func keyLabel(v int) string {
	switch {
	case v >= '0' && v <= '9' || v >= 'A' && v <= 'Z':
		return string(rune(v))
	case v >= 0x60 && v <= 0x69:
		return fmt.Sprintf("Num %d", v-0x60)
	case v >= 0x70 && v <= 0x87:
		return fmt.Sprintf("F%d", v-0x6f)
	case v >= 0xba && v <= 0xc0 || v >= 0xdb && v <= 0xdf || v == 0xe2:
		return punctuation(v)
	default:
		return specialKeys[v]
	}
}
func (k shortcut) String() string {
	var parts []string
	if k.Mods&modCtrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if k.Mods&modAlt != 0 {
		parts = append(parts, "Alt")
	}
	if k.Mods&modShift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, keyLabel(k.Key))
	return strings.Join(parts, " + ")
}
func (k shortcut) issue() string {
	switch {
	case k.Key == 0x7b || k.Mods&modWin != 0 || k.Key == 0x5b || k.Key == 0x5c:
		return "Windows reserva F12 y los atajos con la tecla Windows."
	case k.Mods == modAlt && (k.Key == 0x73 || k.Key == 9) || k.Mods == modCtrl|modAlt && k.Key == 0x2e:
		return "Esa combinación pertenece al sistema. Prueba otra."
	case k.Mods & ^(modAlt|modCtrl|modShift) != 0 || keyLabel(k.Key) == "":
		return "Elige otra tecla o combínala con Ctrl, Alt o Shift."
	}
	return ""
}

// Editing is transactional. Escape, focus changes and a failed availability
// check cannot change the live bindings or either saved game area.
type keyEditor struct {
	Open           bool
	Draft          shortcutSet
	Picking, Other int
	Note           string
	Warning        bool
}

func editKeys(s Settings, id int) keyEditor {
	return keyEditor{Open: true, Draft: s.Shortcuts, Picking: id}
}
func (d *keyEditor) pick(id int) {
	d.Picking, d.Other, d.Note, d.Warning = id, 0, "", false
}
func (d *keyEditor) escape() {
	if d.Picking != 0 {
		d.pick(0)
		return
	}
	*d = keyEditor{}
}
func (d *keyEditor) press(k shortcut) {
	if !d.Open {
		return
	}
	if k.Key == 27 {
		d.escape()
		return
	}
	if d.Picking == 0 || modifier(k.Key) {
		return
	}
	d.Other = 0
	if msg := k.issue(); msg != "" {
		d.Note, d.Warning = msg, true
		return
	}
	for i, prior := range d.Draft {
		if prior == k && i+hotScan != d.Picking {
			d.Other = i + hotScan
			d.Note = fmt.Sprintf("%s ya se usa para «%s».", k, actionLabels[i])
			d.Warning = true
			return
		}
	}
	d.Draft[d.Picking-hotScan] = k
	d.pick(0)
	d.Note = "Pulsa Guardar para aplicar los cambios."
}
func (d *keyEditor) swap() {
	if d.Other == 0 || d.Picking == 0 {
		return
	}
	a, b := d.Picking-hotScan, d.Other-hotScan
	d.Draft[a], d.Draft[b] = d.Draft[b], d.Draft[a]
	d.pick(0)
	d.Note = "Atajos intercambiados. Pulsa Guardar para aplicarlos."
}
func (d *keyEditor) reset() {
	d.pick(0)
	d.Draft = legacyKeys(0, 0)
	d.Note = "Atajos originales seleccionados. Pulsa Guardar para aplicarlos."
}

func (d *keyEditor) commit(s *Settings, available func(shortcut) bool) bool {
	if !d.Open || d.Picking != 0 || !d.Draft.valid() {
		return false
	}
	for i, k := range d.Draft {
		if k != s.Shortcuts[i] && !available(k) {
			d.pick(hotScan + i)
			d.Warning, d.Note = true, "Windows no pudo usar "+k.String()+". Elige otra tecla o libera el atajo."
			return false
		}
	}
	s.Shortcuts = d.Draft
	// Keep the nearest representable indexes for older installations.
	s.Hot, s.ExpHot = 0, 0
	for i, v := range combos {
		if d.Draft[hotScan-hotScan] == (shortcut{v, modCtrl | modAlt}) {
			s.Hot = i
		}
	}
	for i, v := range expCombos {
		if d.Draft[hotExp-hotScan] == (shortcut{v, modCtrl | modAlt}) {
			s.ExpHot = i
		}
	}
	*d = keyEditor{}
	return true
}
