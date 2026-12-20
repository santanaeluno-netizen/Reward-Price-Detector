package main

import (
	"golang.org/x/image/font"
	"strings"
)

func actionTop(i int) int {
	y := 158 + i*41
	if i >= 4 {
		y += 32
	}
	return y
}

func (c Canvas) keyText(x, y, w int, text string, clr int) {
	width := func(size int) int { return font.MeasureString(fontFor(c.d(size), true), text).Ceil() }
	if width(14) > c.d(w-8) {
		text = strings.ReplaceAll(text, " + ", "+")
	}
	size := 14
	for size > 10 && width(size) > c.d(w-8) {
		size--
	}
	c.text(x+w/2, y+16+size/3, size, clr, true, text, w-6, 'c')
}

func (c Canvas) drawEditor(s Settings, st Status) {
	d := st.Editor
	c.t(30, 107, 24, textC, true, "Atajos de teclado")
	help := "Elige una acción y pulsa una tecla sola o con Ctrl, Alt o Shift."
	if d.Picking != 0 {
		help = "Pulsa la nueva tecla. Usa Esc para cancelar la selección."
	}
	c.text(30, 129, 14, subC, false, help, 584, 'l')
	c.t(30, 151, 12, goldC, true, "LECTURA Y CONTROL")
	c.t(30, 347, 12, goldC, true, "CALIBRACIÓN")
	for i, id := range actionOrder {
		y := actionTop(i)
		j := id - hotScan
		bg, fg, tag := body, textC, subC
		if d.Draft[j] != s.Shortcuts[j] {
			tag = mintC
		} else if st.Blocked[j] {
			tag = redC
		}
		if id == d.Picking {
			bg, fg, tag = raised, goldC, goldC
		}
		if id == d.Other {
			tag = redC
		}
		c.round(30, y, 584, 39, 7, bg, 255)
		c.text(45, y+25, 14, fg, true, actionLabels[j], 325, 'l')
		c.round(379, y+4, 220, 31, 6, lineC, 255)
		label := d.Draft[j].String()
		if id == d.Picking {
			label = "Pulsa una tecla…"
		}
		c.keyText(379, y+4, 220, label, tag)
	}
	note, tint, limit := d.Note, mintC, 584
	if note == "" {
		note, tint = "Ejemplo · Pulsa 4 para asignar el número de la fila superior.", subC
	}
	if d.Warning {
		tint = redC
	}
	if d.Other != 0 {
		c.button(483, 534, 131, 34, "Intercambiar", false)
		limit = 445
	}
	c.text(30, 555, 14, tint, true, note, limit, 'l')
	c.text(30, 580, 13, subC, false, "En PoE 2, una tecla asignada puede dejar de servir para jugar o escribir en el chat.", 584, 'l')
	c.button(30, 595, 209, 42, "Restaurar originales", false)
	c.button(352, 595, 121, 42, "Cancelar", false)
	c.button(483, 595, 131, 42, "Guardar", true)
	c.text(homeW/2, 663, 12, dimC, false, "Los atajos se activan cuando el juego está en primer plano.", 584, 'c')
}
