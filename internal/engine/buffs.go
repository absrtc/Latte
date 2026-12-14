package engine

import (
	"image"
	"io/fs"
	"math"
	"strconv"
	"time"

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
}

var bears = []string{"bear_brown", "bear_black", "bear_panda", "bear_polar", "bear_gummy", "bear_science", "bear_mother"}

func loadBuffs(fsys fs.FS) (map[string]*vision.Template, error) {
	return vision.Load(fsys, "assets/templates/buffs")
}

func (e *Engine) buffArea() win.Rect {
	return win.Rect{X: e.rect.X, Y: e.rect.Y + 40, W: e.rect.W, H: 80}
}

func (e *Engine) Speed() (float64, Buffs) {
	b := Buffs{}
	if img, err := win.Capture(e.buffArea()); err == nil {
		b = e.held.steady(readBuffs(img, e.buffs), time.Now())
	}
	return speed(e.cfg.MoveSpeed, b), b
}

const buffHold = 1500 * time.Millisecond

type buffMemo struct {
	b       Buffs
	at      [6]time.Time
	pending int
}

func (m *buffMemo) steady(read Buffs, now time.Time) Buffs {
	keep := func(i int, seen bool) bool {
		if seen {
			m.at[i] = now
			return true
		}
		return now.Sub(m.at[i]) < buffHold
	}
	if keep(0, read.Haste > 0) {
		if n := read.Haste; n > 0 && n != m.b.Haste {
			if m.b.Haste == 0 || n == m.b.Haste+1 || n == m.b.Haste+2 || n == m.pending {
				m.b.Haste, m.pending = n, 0
			} else {
				m.pending = n
			}
		} else if n == m.b.Haste {
			m.pending = 0
		}
	} else {
		m.b.Haste, m.pending = 0, 0
	}
	for i, f := range []struct {
		read bool
		held *bool
	}{{read.Coconut, &m.b.Coconut}, {read.HastePlus, &m.b.HastePlus}, {read.Oil, &m.b.Oil}, {read.Smoothie, &m.b.Smoothie}, {read.Bear, &m.b.Bear}} {
		*f.held = keep(i+1, f.read)
	}
	return m.b
}

func baseSpeed(stat float64) (base, guard, gifted float64) {
	is := func(f float64) bool {
		q := stat / f
		return math.Abs(q-math.Round(q)) < 0.006
	}
	switch {
	case is(1.265) && !is(1):
		return math.Round(stat / 1.265), 1.1, 1.15
	case is(1.1) && !is(1):
		return math.Round(stat / 1.1), 1.1, 1
	case is(1.15) && !is(1):
		return math.Round(stat / 1.15), 1, 1.15
	}
	return stat, 1, 1
}

func speed(stat float64, b Buffs) float64 {
	base, guard, gifted := baseSpeed(stat)
	v := base
	if b.Coconut {
		v += 10
	}
	if b.Bear {
		v += 4
	}
	v *= guard * gifted * (1 + 0.1*float64(b.Haste))
	if b.HastePlus {
		v *= 2
	}
	if b.Oil {
		v *= 1.2
	}
	if b.Smoothie {
		v *= 1.25
	}
	return v
}

type rgb [3]int

func at(img *image.RGBA, x, y int) rgb {
	p := img.Pix[img.PixOffset(x, y):]
	return rgb{int(p[0]), int(p[1]), int(p[2])}
}

func near3(a, b rgb, tol int) bool {
	return abs(a[0]-b[0]) <= tol && abs(a[1]-b[1]) <= tol && abs(a[2]-b[2]) <= tol
}

var buffTol = struct{ plus, strip, bear int }{6, 8, 14}

var hastePlusBand = rgb{237, 219, 76}

func findStrip(img *image.RGBA, needle []rgb, tol int) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
	next:
		for x := b.Min.X; x+len(needle) <= b.Max.X; x++ {
			for i, c := range needle {
				if !near3(at(img, x+i, y), c, tol) {
					continue next
				}
			}
			return true
		}
	}
	return false
}

func readBuffs(img *image.RGBA, tpl map[string]*vision.Template) Buffs {
	b := Buffs{}
	r := img.Bounds()
	row := img.SubImage(image.Rect(r.Min.X, r.Min.Y+10, r.Max.X, r.Min.Y+64)).(*image.RGBA)

	b.Oil = findStrip(row, stripNeedles["oil"], buffTol.strip)
	b.Smoothie = findStrip(row, stripNeedles["smoothie"], buffTol.strip)
	plus := make([]rgb, 20)
	for i := range plus {
		plus[i] = hastePlusBand
	}
	b.HastePlus = findStrip(row, plus, buffTol.plus)
	b.Bear = hasBear(row)

	icon, ok := tpl["haste"]
	if !ok {
		return b
	}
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
		xs, bottom := hasteIcons(row, icon.W)
		for _, x := range xs {
			hastes = append(hastes, image.Pt(x, bottom-icon.H+1))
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
		}
	}
	return b
}

func hasBear(img *image.RGBA) bool {
	for _, n := range bears {
		if findStrip(img, stripNeedles[n], buffTol.bear) {
			return true
		}
	}
	return false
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

var hasteBack = rgb{240, 240, 240}

func hasteIcons(img *image.RGBA, size int) ([]int, int) {
	b := img.Bounds()
	white := func(x, y int) bool { return near3(at(img, x, y), hasteBack, 6) }
	for y := b.Min.Y + size/2; y < b.Max.Y; y++ {
		var xs []int
		found := false
		for x := b.Min.X; x < b.Max.X; {
			if !white(x, y) {
				x++
				continue
			}
			s := x
			for x < b.Max.X && white(x, y) {
				x++
			}
			for c := s; x-c >= size-4; c += size {
				if !edge(img, c, y, size, white) {
					continue
				}
				found = true
				if hasteFigure(img, c, y, size) {
					xs = append(xs, c)
				}
			}
		}
		if found {
			return xs, y
		}
	}
	return nil, -1
}

func edge(img *image.RGBA, x0, y, size int, white func(x, y int) bool) bool {
	b := img.Bounds()
	if y+1 >= b.Max.Y {
		return false
	}
	above, below := 0, 0
	for x := x0; x < min(x0+size, b.Max.X); x++ {
		if white(x, y-1) {
			above++
		}
		if white(x, y+1) {
			below++
		}
	}
	return above >= size-6 && below*3 < size
}

func hasteFigure(img *image.RGBA, x0, y, size int) bool {
	b := img.Bounds()
	figure, dark := 0, 0
	for yy := max(b.Min.Y, y-size+1); yy < y-1; yy++ {
		for x := x0 + 2; x < min(x0+size-2, b.Max.X); x++ {
			p := at(img, x, yy)
			lo, hi := min(p[0], p[1], p[2]), max(p[0], p[1], p[2])
			switch {
			case hi-lo <= 12 && lo >= 95 && hi <= 135 && x < x0+size*2/3 && yy >= y-13:
				figure++
			case hi <= 48 && yy < y-14:
				dark++
			}
		}
	}
	return figure >= 4 && dark < 8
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
