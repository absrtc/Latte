package engine

import (
	"image"

	lua "github.com/yuin/gopher-lua"
)

const preciseTol = 6

var preciseMarks = []struct {
	c    rgb
	size int
}{{rgb{255, 205, 107}, 14}, {rgb{205, 102, 255}, 7}}

func findPrecise(img *image.RGBA) []image.Point {
	b := img.Bounds()
	var out []image.Point
	for _, m := range preciseMarks {
		for y := b.Min.Y; y+m.size <= b.Max.Y; y++ {
			for x := b.Min.X; x+m.size <= b.Max.X; x++ {
				if near3(at(img, x, y), m.c, preciseTol) && solidBlock(img, x, y, m.size, m.c) {
					out = append(out, image.Pt(x-b.Min.X, y-b.Min.Y))
					x += m.size - 1
				}
			}
		}
	}
	return out
}

func solidBlock(img *image.RGBA, x0, y0, n int, c rgb) bool {
	for y := y0; y < y0+n; y++ {
		for x := x0; x < x0+n; x++ {
			if !near3(at(img, x, y), c, preciseTol) {
				return false
			}
		}
	}
	return true
}

func (e *Engine) luaTargets(L *lua.LState) int {
	t := L.NewTable()
	img, err := e.Capture()
	if err != nil {
		L.Push(t)
		return 1
	}
	w, h := float64(e.rect.W), float64(e.rect.H)
	scale := 1080 / h
	for _, p := range findPrecise(img) {
		pt := L.NewTable()
		pt.Append(lua.LNumber(960 + (float64(p.X)-w/2)*scale))
		pt.Append(lua.LNumber(540 + (float64(p.Y)-h/2)*scale))
		t.Append(pt)
	}
	L.Push(t)
	return 1
}
