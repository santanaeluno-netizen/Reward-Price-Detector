package main

import (
	"bytes"
	_ "embed"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/draw"
	"image/jpeg"
)

// The decorative art never participates in item recognition or screen capture.
//
//go:embed art/forge.jpg
var smithy []byte

//go:embed art/relics.jpg
var relics []byte

//go:embed art/Cinzel.ttf
var cinzel []byte

var titles, _ = opentype.Parse(cinzel)
var lettering = map[int]font.Face{}

func (c Canvas) heading(x, y, size, rgb int, s string, limit int) {
	for n := c.d(size); n > 0; n-- {
		f := lettering[n]
		if f == nil {
			var err error
			f, err = opentype.NewFace(titles, &opentype.FaceOptions{Size: float64(n), DPI: 72, Hinting: font.HintingNone})
			if err != nil {
				c.text(x, y, size, rgb, true, s, limit, 'l')
				return
			}
			lettering[n] = f
		}
		d := font.Drawer{Dst: c.m, Face: f}
		if d.MeasureString(s).Ceil() > c.d(limit) {
			continue
		}
		d.Src = image.NewUniform(col(0x080603, 255))
		d.Dot = fixed.P(c.d(x), c.d(y)+1)
		d.DrawString(s)
		d.Src = image.NewUniform(col(rgb, 255))
		d.Dot = fixed.P(c.d(x), c.d(y))
		d.DrawString(s)
		return
	}
}

func patina(a, b, t int) int {
	t = min(255, max(0, t))
	channel := func(shift int) int { return ((((a>>shift)&255)*(255-t) + ((b>>shift)&255)*t) / 255) << shift }
	return channel(16) | channel(8) | channel(0)
}

// A deterministic grain in the bevels and ironwork, including fractional DPI.
func (c Canvas) metal(x, y, w, h, top, bottom, grain int) {
	r := image.Rect(c.d(x), c.d(y), c.d(x+w), c.d(y+h)).Intersect(c.m.Bounds())
	seed := uint32(13 + x*19 + y*37)
	for j := r.Min.Y; j < r.Max.Y; j++ {
		clr := patina(top, bottom, (j-r.Min.Y)*255/max(1, r.Dy()-1))
		rr, gg, bb := clr>>16, (clr>>8)&255, clr&255
		i := c.m.PixOffset(r.Min.X, j)
		for k := r.Min.X; k < r.Max.X; k++ {
			seed = seed*1664525 + 1013904223
			d := (int(seed>>24) - 128) * grain / 128
			p := c.m.Pix[i : i+4]
			p[0], p[1], p[2], p[3] = uint8(rr+d), uint8(gg+d), uint8(bb+d), 255
			i += 4
		}
	}
}

func (c Canvas) jewel(x, y, r, rgb int) {
	for i := -r; i <= r; i++ {
		w := r - max(i, -i)
		c.box(x-w, y+i, w*2+1, 1, 0x23170c)
		if w > 0 {
			c.box(x-w+1, y+i, 2*w-1, 1, patina(0xffedad, rgb, (i+r)*200/r))
		}
	}
}

func (c Canvas) rim(x, y, w, h, top, base int) {
	// Preserve each side on small displays even when a logical pixel
	// falls between adjacent device pixels.
	x0, y0, x1, y1 := c.d(x), c.d(y), c.d(x+w), c.d(y+h)
	stroke := max(1, c.d(1))
	line := func(x, y, right, bottom, clr int) {
		draw.Draw(c.m, image.Rect(x, y, right, bottom), image.NewUniform(col(clr, 255)), image.Point{}, draw.Src)
	}
	line(x0, y0, x1, y0+stroke, top)
	line(x0, y0+stroke, x0+stroke, y1-stroke, top)
	line(x1-stroke, y0+stroke, x1, y1-stroke, base)
	line(x0, y1-stroke, x1, y1, base)
}

func (c Canvas) casing(x, y, w, h int) {
	c.rim(x, y, w, h, 0x806342, 0x493723)
	for _, dx := range []int{0, w - 1} {
		for _, dy := range []int{0, h - 1} {
			a, b := 1, 1
			if dx != 0 {
				a = -1
			}
			if dy != 0 {
				b = -1
			}
			for i := 0; i < 12; i++ {
				color := patina(0xf6d694, 0x91683c, i*21)
				c.box(x+dx+a*i, y+dy, 1, 1, color)
				c.box(x+dx, y+dy+b*i, 1, 1, color)
			}
			c.jewel(x+dx+a*3, y+dy+b*3, 2, 0xb4864c)
		}
	}
}
func (c Canvas) rule(x, y, w int) {
	c.box(x, y, w, 1, 0x614a32)
	c.box(x, y+1, w, 1, 0x080706)
	c.jewel(x+w/2, y, 5, 0xb78449)
	c.jewel(x+w/2-10, y, 2, 0xc79759)
	c.jewel(x+w/2+10, y, 2, 0xc79759)
}

func (c Canvas) socket(x, y, w, h int) {
	c.metal(x+1, y+1, w-2, h-2, 0x090909, 0x1e1d1b, 3)
	c.rim(x, y, w, h, 0x493821, 0x8a7049)
}
func (c Canvas) button(x, y, w, h int, str string, primary bool) {
	top, bottom, edge, base, fg := 0x443b30, 0x211e1c, 0xb59a6d, 0x736049, 0xf6e9d2
	if primary {
		top, bottom, edge, base, fg = 0x9f3726, 0x53110d, 0xffdc8e, 0xb17b39, 0xffebbc
	}
	c.box(x, y, w, h, 0x080705)
	c.metal(x+2, y+2, w-4, h-4, top, bottom, 6)
	c.rim(x+1, y+1, w-2, h-2, edge, base)
	c.rim(x+3, y+3, w-6, h-6, patina(top, edge, 85), 0x17100b)
	if w > 145 || primary {
		c.jewel(x+7, y+h/2, 2, base)
		c.jewel(x+w-8, y+h/2, 2, base)
	}
	c.text(x+w/2, y+h/2+5, 14, fg, true, str, w-10, 'c')
}
func (c Canvas) key(x, y, w int, str string) {
	c.socket(x, y, w, 31)
	c.keyText(x, y, w, str, 0xffdf9f)
}

// Cache only the current backing plate, never a screenshot, price or setting.
// Like the font cache it is only accessed by the window thread.
var plate Canvas
var editorPlate bool

func (c Canvas) backdrop(editor bool) {
	if plate.m == nil || plate.k != c.k || editorPlate != editor {
		p := create(homeW, homeH, c.k)
		p.metal(0, 0, homeW, homeH, 0x24201b, 0x111112, 5)
		p.metal(7, 7, homeW-14, 59, 0x332b21, 0x141211, 6)
		p.illustrate(7, 68, 630, 89, smithy, false)
		if !editor {
			for n, y := range []int{157, 270} {
				p.metal(30, y, 584, 103, []int{0x281917, 0x122326}[n], 0x111111, 4)
				p.illustrate(32, y+2, 102, 99, relics, n == 1)
				p.casing(30, y, 584, 103)
			}
			p.metal(30, 473, 584, 78, 0x242421, 0x141312, 4)
			p.casing(30, 473, 584, 78)
		}
		p.casing(2, 2, homeW-4, homeH-4)
		p.rim(6, 6, homeW-12, homeH-12, 0x5d482f, 0x5d482f)
		p.rule(7, 67, 630)
		plate, editorPlate = p, editor
	}
	draw.Draw(c.m, c.m.Bounds(), plate.m, image.Point{}, draw.Src)
}
func (c Canvas) illustrate(x, y, w, h int, raw []byte, right bool) {
	src, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return
	}
	box := src.Bounds()
	banner := w > h*2
	if !banner {
		if right {
			box.Min.X = box.Dx() / 2
		} else {
			box.Max.X = box.Dx() / 2
		}
	}
	r := image.Rect(c.d(x), c.d(y), c.d(x+w), c.d(y+h))
	// Cover the band without stretching the illustration.
	if banner {
		span := box.Dx() * r.Dy() / r.Dx()
		mid := box.Dy() / 2
		box.Min.Y, box.Max.Y = mid-span/2, mid+span/2
	}
	pic := image.NewRGBA(r)
	xdraw.CatmullRom.Scale(pic, r, src, box, draw.Src, nil)
	for j := r.Min.Y; j < r.Max.Y; j++ {
		for i := r.Min.X; i < r.Max.X; i++ {
			a := pic.RGBAAt(i, j)
			bg := c.m.RGBAAt(i, j)
			if banner {
				light := min(235, max(32, ((i-r.Min.X)*1000/r.Dx()-584)*2))
				light = min(light, (r.Max.Y-j)*430/r.Dy())
				clr := patina(0x100e0c, int(a.R)<<16|int(a.G)<<8|int(a.B), light)
				a = col(clr, 255)
			} else {
				// Screen the black ground over the coloured iron.
				add := func(f, b uint8) uint8 { return 255 - uint8((255-int(f))*(255-int(b))/255) }
				a.R, a.G, a.B = add(a.R, bg.R), add(a.G, bg.G), add(a.B, bg.B)
			}
			c.m.SetRGBA(i, j, a)
		}
	}
}
