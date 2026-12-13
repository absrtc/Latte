package engine

import (
	"image"

	"latte/internal/win"
)

func (e *Engine) bagArea() win.Rect {
	return win.Rect{X: e.rect.X, Y: e.rect.Y, W: e.rect.W, H: min(100, e.rect.H)}
}

func (e *Engine) Bag() float64 {
	img, err := win.Capture(e.bagArea())
	if err != nil {
		return -1
	}
	return readBag(img)
}

func readBag(img *image.RGBA) float64 {
	b := img.Bounds()
	for y := b.Min.Y + 1; y < b.Max.Y-3; y++ {
		start, n := framedRun(img, y)
		if n == 0 {
			continue
		}
		filled := 0
		for x := start; x < start+n; x++ {
			if colored(img, x, y+2) {
				filled++
			}
		}
		return float64(filled) / float64(n)
	}
	return -1
}

func framedRun(img *image.RGBA, y int) (start, length int) {
	b := img.Bounds()
	run := 0
	for x := b.Min.X + 1; x < b.Max.X; x++ {
		if colored(img, x, y) || emptyGrey(img, x, y) {
			run++
			continue
		}
		if run >= 150 && light(img, x, y) && light(img, x-run-1, y) {
			start, length = x-run, run
		}
		run = 0
	}
	return start, length
}

func pixel(img *image.RGBA, x, y int) (int, int, int) {
	p := img.Pix[img.PixOffset(x, y):]
	return int(p[0]), int(p[1]), int(p[2])
}

func light(img *image.RGBA, x, y int) bool {
	r, g, b := pixel(img, x, y)
	return min(r, g, b) >= 200
}

func colored(img *image.RGBA, x, y int) bool {
	r, g, b := pixel(img, x, y)
	return max(r, g, b)-min(r, g, b) > 60
}

func emptyGrey(img *image.RGBA, x, y int) bool {
	r, g, b := pixel(img, x, y)
	avg := (r + g + b) / 3
	return max(r, g, b)-min(r, g, b) < 15 && avg > 80 && avg < 140
}
