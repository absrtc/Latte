package engine

import (
	"image"
	"io/fs"
	"maps"
	"slices"
	"strconv"

	"latte/internal/vision"
	"latte/internal/win"
)

type Buffs struct {
	Haste     int
	Coconut   bool
	HastePlus bool
	Oil       bool
	Smoothie  bool
	Bear      bool
	Unread    bool
}

var bears = []string{"bear_black", "bear_brown", "bear_panda", "bear_polar", "bear_mother", "bear_science"}

func loadBuffs(fsys fs.FS) (map[string]*vision.Template, error) {
	tpl, err := vision.Load(fsys, "assets/templates/buffs")
	if err != nil {
		return nil, err
	}
	color, err := vision.LoadColor(fsys, "assets/templates/buffs/color")
	if err != nil {
		return nil, err
	}
	maps.Copy(tpl, color)
	return tpl, nil
}

func (e *Engine) buffArea() win.Rect {
	return win.Rect{X: e.rect.X, Y: e.rect.Y + 40, W: e.rect.W, H: 80}
}

func (e *Engine) Speed() (float64, Buffs) {
	b := Buffs{}
	if img, err := win.Capture(e.buffArea()); err == nil {
		b = readBuffs(img, e.buffs)
	}
	return speed(e.cfg.MoveSpeed, b), b
}

func speed(stat float64, b Buffs) float64 {
	v := stat
	if b.Coconut {
		v += 10
	}
	if b.Bear {
		v += 4
	}
	for _, f := range []struct {
		on bool
		x  float64
	}{{b.HastePlus, 2}, {b.Oil, 1.2}, {b.Smoothie, 1.25}} {
		if f.on {
			v *= f.x
		}
	}
	return v * (1 + 0.1*float64(b.Haste))
}

func readBuffs(img *image.RGBA, tpl map[string]*vision.Template) Buffs {
	b := Buffs{}
	r := img.Bounds()
	row := img.SubImage(image.Rect(r.Min.X, r.Min.Y+10, r.Max.X, r.Min.Y+64)).(*image.RGBA)
	seen := func(name string) bool {
		t, ok := tpl[name]
		if !ok {
			return false
		}
		_, ok = vision.Find(row, t)
		return ok
	}
	b.Oil, b.Smoothie = seen("oil"), seen("smoothie")
	b.Bear = slices.ContainsFunc(bears, seen)

	icon := tpl["haste"]
	var hastes []image.Point
	for _, p := range vision.FindAll(row, icon) {
		p = p.Add(row.Bounds().Min)
		if yellowBack(img, p, icon) {
			b.HastePlus = true
		} else {
			hastes = append(hastes, p)
		}
	}
	if len(hastes) == 0 {
		return b
	}
	b.Coconut = len(hastes) >= 2
	p := hastes[0]
	b.Haste = 1
	if hasLabel(img.SubImage(image.Rect(p.X+10, p.Y+18, p.X+icon.W-1, p.Y+icon.H).Intersect(r)).(*image.RGBA)) {
		label := img.SubImage(image.Rect(p.X+10, p.Y+16, p.X+icon.W+4, p.Y+icon.H+4).Intersect(r)).(*image.RGBA)
		if n := readStacks(label, tpl); n > 0 {
			b.Haste = n
		} else {
			b.Unread = true
		}
	}
	return b
}

func yellowBack(img *image.RGBA, p image.Point, icon *vision.Template) bool {
	yellow, n := 0, 0
	for y := p.Y + icon.H - 6; y < p.Y+icon.H-1; y++ {
		for x := p.X + 1; x < p.X+6; x++ {
			if !(image.Point{x, y}).In(img.Bounds()) {
				continue
			}
			c := img.Pix[img.PixOffset(x, y):]
			if c[0] > 180 && c[1] > 150 && int(c[0])-int(c[2]) > 80 {
				yellow++
			}
			n++
		}
	}
	return n > 0 && yellow*2 > n
}

func readStacks(label *image.RGBA, tpl map[string]*vision.Template) int {
	read, best := 0, 0.2
	for n := 2; n <= 10; n++ {
		if t, ok := tpl["x"+strconv.Itoa(n)]; ok && t.W <= label.Bounds().Dx() && t.H <= label.Bounds().Dy() {
			if miss := vision.Best(label, t); miss < best {
				read, best = n, miss
			}
		}
	}
	return read
}

func hasLabel(img *image.RGBA) bool {
	b, edges := img.Bounds(), 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X-1; x++ {
			i := img.PixOffset(x, y)
			l, r := img.Pix[i:i+3], img.Pix[i+4:i+7]
			if (min(l[0], l[1], l[2]) >= 200 && max(r[0], r[1], r[2]) <= 90) ||
				(min(r[0], r[1], r[2]) >= 200 && max(l[0], l[1], l[2]) <= 90) {
				edges++
			}
		}
	}
	return edges >= 12
}
