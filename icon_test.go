package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"testing"
)

func TestIconResource(t *testing.T) {
	if os.Getenv("RITUAL_ICON") != "1" {
		t.Skip("Sólo al regenerar los recursos")
	}
	c := create(64, 64, 4)
	c.round(0, 0, 64, 64, 13, ink, 255)
	c.mark(32, 32, 24)
	var img bytes.Buffer
	if err := png.Encode(&img, c.m); err != nil {
		t.Fatal(err)
	}
	ico := []byte{0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 1, 0, 32, 0}
	ico = binary.LittleEndian.AppendUint32(ico, uint32(img.Len()))
	ico = binary.LittleEndian.AppendUint32(ico, 22)
	if err := os.WriteFile("Ritual.ico", append(ico, img.Bytes()...), 0644); err != nil {
		t.Fatal(err)
	}
}
