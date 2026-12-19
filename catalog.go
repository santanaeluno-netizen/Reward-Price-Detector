// Catalogue compiler and visual descriptors. This app stores no source images.
package main

import (
	"compress/gzip"
	"encoding/gob"
	"encoding/json"
	"errors"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Size struct{ W, H int }
type Pixels struct {
	Width, Height int
	Data          []byte
}

func pixels(im image.Image) Pixels {
	if a, ok := im.(*image.RGBA); ok && a.Rect.Min == image.Pt(0, 0) && a.Stride == 4*a.Rect.Dx() {
		return Pixels{a.Rect.Dx(), a.Rect.Dy(), a.Pix}
	}
	r := im.Bounds()
	m := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(m, m.Bounds(), im, r.Min, draw.Src)
	return Pixels{r.Dx(), r.Dy(), m.Pix}
}
func readPicture(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	meta, _, err := image.DecodeConfig(f)
	if err != nil || meta.Width < 1 || meta.Height < 1 || meta.Width > 10000 || meta.Height > 8000 || meta.Width*meta.Height > 36000000 {
		return nil, errors.New("imagen no compatible o demasiado grande")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, err
	}
	pic, _, err := image.Decode(f)
	return pic, err
}

type Vec struct {
	Bytes []byte
	Inv   float64
}
type Signature struct {
	Name, Kind string
	Size       Size
	V          Vec
}
type Index struct {
	Format int
	Source string
	List   []Signature
	Anchor Vec
}
type Catalog struct {
	List []struct {
		ID, NameEn, Kind, Image, Art string
		Width, Height                int
	} `json:"items"`
	RetrievedAt string
}

func norm(a []byte) Vec {
	t := 0
	for _, v := range a {
		i := int(v) - 128
		t += i * i
	}
	if t == 0 {
		return Vec{a, 0}
	}
	return Vec{a, 1 / math.Sqrt(float64(t))}
}
func similarity(a, b Vec) float64 {
	if len(a.Bytes) != len(b.Bytes) {
		return -1
	}
	dot := 0
	for i, x := range a.Bytes {
		dot += (int(x) - 128) * (int(b.Bytes[i]) - 128)
	}
	return float64(dot) * a.Inv * b.Inv
}
func boundbyte(a int) byte { return byte(max(0, min(255, a+128))) }
func (im Pixels) rgb(x, y int) (int, int, int) {
	x = max(0, min(im.Width-1, x))
	y = max(0, min(im.Height-1, y))
	a := (y*im.Width + x) * 4
	return int(im.Data[a]), int(im.Data[a+1]), int(im.Data[a+2])
}
func (im Pixels) grey(x, y int) int { r, g, b := im.rgb(x, y); return (r*77 + g*150 + b*29) >> 8 }

const aw = 14
const ah = 16

func (im Pixels) anchor(x, y, w, h float64) Vec {
	a := make([]byte, aw*ah)
	s := 0
	for j := 0; j < ah; j++ {
		for i := 0; i < aw; i++ {
			v := im.grey(int(x+(float64(i)+.5)*w/aw), int(y+(float64(j)+.5)*h/ah))
			a[j*aw+i] = byte(v)
			s += v
		}
	}
	for i, v := range a {
		a[i] = boundbyte(int(v) - s/len(a))
	}
	return norm(a)
}

// A spatial contrast descriptor. The three ornaments of a Ritual reward and the
// outer frame are not part of the object. Chroma is given less weight than luma.
const fw = 20
const fh = 24

func excluded(left, top, right, bottom float64) bool {
	return min(left, right) < .045 || min(top, bottom) < .045 || left+top < .3 || right+bottom < .3 || right+top < .52
}
func (im Pixels) feature(x, y, w, h float64, z Size) Vec {
	var l, c1, c2 [fw * fh]int
	total, count := 0, 0
	for j := 0; j < fh; j++ {
		fy := (float64(j) + .5) / fh
		for i := 0; i < fw; i++ {
			fx := (float64(i) + .5) / fw
			k := j*fw + i
			left, top := fx*float64(z.W), fy*float64(z.H)
			right, bottom := float64(z.W)-left, float64(z.H)-top
			if excluded(left, top, right, bottom) {
				l[k] = -1
				continue
			}
			ox, oy := x+fx*w, y+fy*h
			dx, dy := w*.29/fw, h*.29/fh
			a, b, c := im.rgb(int(ox-dx), int(oy-dy))
			d, e, f := im.rgb(int(ox+dx), int(oy-dy))
			g, m, q := im.rgb(int(ox-dx), int(oy+dy))
			u, v, t := im.rgb(int(ox+dx), int(oy+dy))
			r, gr, bl := (a+d+g+u)>>2, (b+e+m+v)>>2, (c+f+q+t)>>2
			l[k] = (r*77 + gr*150 + bl*29) >> 8
			c1[k] = (r - bl) * 2 / 5
			c2[k] = (2*gr - r - bl) / 4
			total += l[k]
			count++
		}
	}
	mean := total / max(1, count)
	vec := make([]byte, 0, fw*fh*3)
	for i, val := range l {
		if val >= 0 {
			vec = append(vec, boundbyte(val-mean), boundbyte(c1[i]), boundbyte(c2[i]))
		}
	}
	return norm(vec)
}
func compileCatalog(path, out string) error {
	b, err := os.ReadFile(filepath.Join(path, "catalog", "catalog.json"))
	if err != nil {
		return err
	}
	var c Catalog
	if err = json.Unmarshal(b, &c); err != nil {
		return err
	}
	data := Index{Format: 2, Source: c.RetrievedAt}
	a, err := readPicture(filepath.Join(path, "ui", "favours-tribute-bar.png"))
	if err != nil {
		return err
	}
	data.Anchor = pixels(a).anchor(0, 0, float64(a.Bounds().Dx()), float64(a.Bounds().Dy()))
	for _, v := range c.List {
		if !filepath.IsLocal(v.Image) || v.Width < 1 || v.Width > 4 || v.Height < 1 || v.Height > 4 {
			return errors.New("entrada inválida")
		}
		img, err := readPicture(filepath.Join(path, "catalog", v.Image))
		if err != nil {
			return err
		}
		kind := v.Kind
		// A tablet base and the same-art unique do not identify a specific reward.
		if strings.HasSuffix(v.NameEn, " Tablet") && strings.Contains(v.Art, "Currency/PrecursorTablets") {
			kind = "currency"
		}
		z := Size{v.Width, v.Height}
		w, h := z.W*64, z.H*64
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < len(dst.Pix); i += 4 {
			dst.Pix[i] = 5
			dst.Pix[i+1] = 8
			dst.Pix[i+2] = 32
			dst.Pix[i+3] = 255
		}
		k := math.Min(float64(w)/float64(img.Bounds().Dx()), float64(h)/float64(img.Bounds().Dy()))
		iw, ih := int(math.Round(k*float64(img.Bounds().Dx()))), int(math.Round(k*float64(img.Bounds().Dy())))
		box := image.Rect(0, 0, iw, ih).Add(image.Pt((w-iw)/2, (h-ih)/2))
		draw.CatmullRom.Scale(dst, box, img, img.Bounds(), draw.Over, nil)
		data.List = append(data.List, Signature{v.NameEn, kind, z, pixels(dst).feature(0, 0, float64(w), float64(h), z)})
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	g := gzip.NewWriter(f)
	if err = gob.NewEncoder(g).Encode(data); err != nil {
		return err
	}
	return g.Close()
}
