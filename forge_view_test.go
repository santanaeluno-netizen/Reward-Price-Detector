package main

import (
	"bytes"
	"image/jpeg"
	"testing"
)

func TestForgeAssets(t *testing.T) {
	if titles == nil {
		t.Fatal("missing title font")
	}
	for _, s := range []string{"Recompensas", "Expedición", "Ritual · Por nombre", "DURACIÓN", projectName} {
		for _, ch := range s {
			if id, err := titles.GlyphIndex(nil, ch); id == 0 || err != nil {
				t.Fatalf("missing glyph %q in %q", ch, s)
			}
		}
	}
	for _, asset := range [][]byte{smithy, relics} {
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(asset))
		if err != nil || cfg.Width < 2*cfg.Height {
			t.Fatal("unexpected image in UI", cfg, err)
		}
	}
}

func TestForgeWindowStates(t *testing.T) {
	s := fixSettings(Settings{})
	edited := Status{Editor: editKeys(s, hotScan)}
	for _, k := range []float64{.78, 1, 1.25, 1.50, 2} {
		home := drawHome(k, s, Status{}, Prices{})
		editor := drawHome(k, s, edited, Prices{})
		if home.Bounds() != editor.Bounds() || home.Bounds().Dx() != ir(k*homeW) || home.Bounds().Dy() != ir(k*homeH) {
			t.Fatal("window dimensions", k)
		}
		if !home.Opaque() || !editor.Opaque() || bytes.Equal(home.Pix, editor.Pix) {
			t.Fatal("window rendering", k)
		}
		again := drawHome(k, s, Status{}, Prices{})
		if !bytes.Equal(home.Pix, again.Pix) {
			t.Fatal("editor left stale pixels", k)
		}
	}
}

// Preserve the original foregrounds used to generate the OCR and Omen test
// frames. A visual change to the application must not recolour the input.
const (
	ink   = 0x0c1219
	textC = 0xf1f4ef
)
