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
	scale "golang.org/x/image/draw"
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

// Sharpen the tiny native strokes before enlargement. Work only on a
// private, padded text strip. Do not sharpen the game frame or Ritual.
func sharpenText(src *image.Gray) {
	original := bytes.Clone(src.Pix)
	for y := 1; y < src.Bounds().Dy()-1; y++ {
		for x := 1; x < src.Bounds().Dx()-1; x++ {
			i := y*src.Stride + x
			v := int(original[i])
			edge := 4*v - int(original[i-1]) - int(original[i+1]) - int(original[i-src.Stride]) - int(original[i+src.Stride])
			src.Pix[i] = byte(min(255, max(0, (v-55)*6/5+edge/5)))
		}
	}
}

func (r *rowReader) read(ctx context.Context, im Pixels, b expBand, height int, smooth, sharpen bool) (string, error) {
	if b.box.Empty() || b.box.Dy() < 6 || b.box.Dx() > 45*b.box.Dy() || height < 18 || height > 96 {
		return "", errors.New("invalid text rectangle")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// The stack multiplier is often only a few pixels across. Preserve
	// the complete outlines before scaling; nearest-neighbour sampling
	// alone can turn "2x" into "Ix" or "ax" at small window sizes.
	if smooth {
		b.box = b.box.Inset(-max(1, b.box.Dy()/16)).Intersect(image.Rect(0, 0, im.Width, im.Height))
		src := im.ocrCrop(b, b.box.Dy())
		if sharpen {
			sharpenText(src)
		}
		dst := image.NewGray(image.Rect(0, 0, ir(float64(src.Bounds().Dx())*float64(height)/float64(b.box.Dy())), 2*height))
		scale.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), scale.Src, nil)
		return r.recognize(ctx, dst)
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
