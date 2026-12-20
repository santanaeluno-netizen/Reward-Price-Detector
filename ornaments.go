package main

// Some Favours layouts replace the lower badge with a shorter Defer Item
// button. Only consider this alternate signature after locating repeated
// horizontal AND vertical dividers. A gold nameplate alone is also present
// on the inventory. Require separate flames on both sides, well below it.
func (im Pixels) favoursFrame(g Grid) float64 {
	if !g.valid(im.Width, im.Height) || g.Y < 2.42*g.Step || g.Y+10.8*g.Step > float64(im.Height) || g.X < .91*g.Step || g.X+12.91*g.Step > float64(im.Width) {
		return 0
	}
	density := func(x, y, w, h float64, gold bool) float64 {
		n := 0
		for i := 0; i < 16; i++ {
			for j := 0; j < 8; j++ {
				r, k, b := im.rgb(ir(g.X+g.Step*(x+w*(float64(i)+.5)/16)), ir(g.Y+g.Step*(y+h*(float64(j)+.5)/8)))
				match := r > 162 && r*100 > 113*k && k > 46 && r > b+60
				if gold {
					match = r > 167 && k > 121 && r-b >= 36 && r*10 < k*16
				}
				if match {
					n++
				}
			}
		}
		return float64(n) / 128
	}
	header := density(4.4, -2.37, 3.2, .48, true)
	if header < .42 || density(2.3, -2.37, 1, .48, true) > .18 || density(8.7, -2.37, 1, .48, true) > .18 {
		return 0
	}
	left, right := density(-.9, 9.8, 1, 1, false), density(11.9, 9.8, 1, 1, false)
	if min(left, right) < .21 || max(left, right) < .32 {
		return 0
	}
	return .7 + .08*header + .07*min(left, right)
}
