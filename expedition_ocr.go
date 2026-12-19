package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"image"
	"image/png"
	"io"
	"strings"

	"github.com/danlock/gogosseract"
)

//go:embed eng.traineddata
var englishModel []byte

// Only segmented name strips from the in-memory capture reach the local
// OCR engine. No subprocesses, user OCR installs, uploads or temporary PNGs.
type rowReader struct{ engine *gogosseract.Tesseract }

func openReader(ctx context.Context) (*rowReader, error) {
	cfg := gogosseract.Config{
		Language: "eng", TrainingData: bytes.NewReader(englishModel),
		Variables: map[string]string{"tessedit_pageseg_mode": "7"},
	}
	cfg.Stdout = io.Discard
	cfg.Stderr = io.Discard
	engine, err := gogosseract.New(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &rowReader{engine}, nil
}
func (r *rowReader) close() { _ = r.engine.Close(context.Background()) }
func (r *rowReader) read(ctx context.Context, im Pixels, b expBand, height int) (string, error) {
	if b.box.Empty() || b.box.Dy() < 6 || b.box.Dx() > 45*b.box.Dy() || height < 18 || height > 96 {
		return "", errors.New("invalid text rectangle")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return r.recognize(ctx, im.ocrCrop(b, height))
}
func (r *rowReader) recognize(ctx context.Context, crop image.Image) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var encoded bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&encoded, crop); err != nil {
		return "", err
	}
	if err := r.engine.LoadImage(ctx, &encoded, gogosseract.LoadImageOptions{}); err != nil {
		return "", err
	}
	text, err := r.engine.GetText(ctx, nil)
	if clearErr := r.engine.ClearImage(ctx); err == nil && clearErr != nil {
		err = clearErr
	}
	return strings.Join(strings.Fields(text), " "), err
}
