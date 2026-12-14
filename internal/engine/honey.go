package engine

import (
	"image"

	"latte/internal/win"
)

type honeyGlyph struct {
	d    int
	rows [12]uint16
}

type honeyItem struct {
	comma bool
	x0    int
	x1    int
	top   int
	rows  [12]uint16
}

func (e *Engine) Honey() (int64, bool) {
	if e.rect.W < 500 {
		return 0, false
	}
	img, err := win.Capture(win.Rect{X: e.rect.X + e.rect.W/2 - 420, Y: e.rect.Y + 30, W: 480, H: 23})
	if err != nil {
		return 0, false
	}
	return readHoney(img)
}

func gold(img *image.RGBA, x, y int) bool {
	r, g, b := pixel(img, x, y)
	return r > 180 && g > 160 && r-b > 45
}

func readHoney(img *image.RGBA) (int64, bool) {
	b := img.Bounds()
	var items []honeyItem
	for x := b.Min.X; x < b.Max.X; {
		if !goldColumn(img, x) {
			x++
			continue
		}
		s := x
		for x < b.Max.X && goldColumn(img, x) {
			x++
		}
		top, bottom := b.Max.Y, -1
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for c := s; c < x; c++ {
				if gold(img, c, y) {
					top, bottom = min(top, y), max(bottom, y)
					break
				}
			}
		}
		h, w := bottom-top+1, x-s
		switch {
		case h >= 11 && h <= 13 && w >= 3 && w <= 10:
			it := honeyItem{x0: s, x1: x, top: top}
			for r := 0; r < 12 && top+r < b.Max.Y; r++ {
				for c := 0; c < 10 && s+c < x; c++ {
					if gold(img, s+c, top+r) {
						it.rows[r] |= 1 << (9 - c)
					}
				}
			}
			items = append(items, it)
		case h >= 4 && h <= 7 && w >= 2 && w <= 5:
			items = append(items, honeyItem{comma: true, x0: s, x1: x, top: top})
		}
	}

	var best, cur []honeyItem
	digits := func(g []honeyItem) int {
		n := 0
		for _, it := range g {
			if !it.comma {
				n++
			}
		}
		return n
	}
	for _, it := range items {
		if len(cur) > 0 && it.x0-cur[len(cur)-1].x1 > 6 {
			if digits(cur) > digits(best) {
				best = cur
			}
			cur = nil
		}
		cur = append(cur, it)
	}
	if digits(cur) > digits(best) {
		best = cur
	}
	for len(best) > 0 && best[0].comma {
		best = best[1:]
	}
	for len(best) > 0 && best[len(best)-1].comma {
		best = best[:len(best)-1]
	}
	if len(best) == 0 {
		return 0, false
	}
	minTop := 1 << 30
	for _, it := range best {
		if !it.comma {
			minTop = min(minTop, it.top)
		}
	}
	var v int64
	run, groups := 0, []int{}
	for _, it := range best {
		if it.comma {
			if it.top < minTop+7 {
				continue
			}
			groups = append(groups, run)
			run = 0
			continue
		}
		v = v*10 + int64(matchDigit(it.rows))
		run++
	}
	groups = append(groups, run)
	if groups[0] < 1 || groups[0] > 3 {
		return 0, false
	}
	for _, g := range groups[1:] {
		if g != 3 {
			return 0, false
		}
	}
	return v, true
}

func goldColumn(img *image.RGBA, x int) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if gold(img, x, y) {
			return true
		}
	}
	return false
}

func matchDigit(rows [12]uint16) int {
	best, bestD := 0, 1<<30
	for _, g := range honeyGlyphs {
		if d := shiftedDistance(rows, g.rows); d < bestD {
			best, bestD = g.d, d
		}
	}
	return best
}

func shiftedDistance(a, b [12]uint16) int {
	best := 1 << 30
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			d := 0
			for r := 0; r < 12; r++ {
				var row uint16
				if src := r - dy; src >= 0 && src < 12 {
					row = b[src]
				}
				switch dx {
				case 1:
					row >>= 1
				case -1:
					row = (row << 1) & 0x3ff
				}
				d += popcount(a[r] ^ row)
			}
			best = min(best, d)
		}
	}
	return best
}

func popcount(v uint16) int {
	n := 0
	for ; v != 0; v &= v - 1 {
		n++
	}
	return n
}
