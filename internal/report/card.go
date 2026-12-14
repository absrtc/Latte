package report

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"latte/internal/engine"
)

var (
	bg      = color.RGBA{24, 24, 27, 255}
	panel   = color.RGBA{39, 39, 42, 255}
	grid    = color.RGBA{58, 58, 62, 255}
	text    = color.RGBA{244, 244, 245, 255}
	muted   = color.RGBA{161, 161, 170, 255}
	accent  = color.RGBA{14, 165, 233, 255}
	fill    = color.RGBA{14, 165, 233, 40}
	warning = color.RGBA{245, 158, 11, 255}
)

type faces struct{ title, big, body, small font.Face }

var (
	faceOnce sync.Once
	face     faces
)

func loadFaces() faces {
	faceOnce.Do(func() {
		fonts := filepath.Join(os.Getenv("WINDIR"), "Fonts")
		load := func(file string, size float64) font.Face {
			b, err := os.ReadFile(filepath.Join(fonts, file))
			if err != nil {
				return basicfont.Face7x13
			}
			f, err := opentype.Parse(b)
			if err != nil {
				return basicfont.Face7x13
			}
			fc, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
			if err != nil {
				return basicfont.Face7x13
			}
			return fc
		}
		face = faces{title: load("seguisb.ttf", 30), big: load("seguisb.ttf", 30), body: load("segoeui.ttf", 18), small: load("segoeui.ttf", 15)}
	})
	return face
}

type canvas struct{ *image.RGBA }

func (c canvas) rect(r image.Rectangle, col color.Color) {
	draw.Draw(c.RGBA, r, image.NewUniform(col), image.Point{}, draw.Over)
}

func (c canvas) round(r image.Rectangle, rad int, col color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dx, dy := 0, 0
			switch {
			case x < r.Min.X+rad:
				dx = r.Min.X + rad - x
			case x >= r.Max.X-rad:
				dx = x - (r.Max.X - rad - 1)
			}
			switch {
			case y < r.Min.Y+rad:
				dy = r.Min.Y + rad - y
			case y >= r.Max.Y-rad:
				dy = y - (r.Max.Y - rad - 1)
			}
			if dx*dx+dy*dy <= rad*rad {
				c.blend(x, y, col)
			}
		}
	}
}

func (c canvas) blend(x, y int, col color.RGBA) {
	if !(image.Point{x, y}).In(c.Bounds()) {
		return
	}
	i := c.PixOffset(x, y)
	a := float64(col.A) / 255
	for k, v := range []uint8{col.R, col.G, col.B} {
		c.Pix[i+k] = uint8(float64(c.Pix[i+k])*(1-a) + float64(v)*a)
	}
}

func (c canvas) line(x0, y0, x1, y1 float64, col color.RGBA, width float64) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))*2) + 1
	r := width / 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx, cy := x0+(x1-x0)*t, y0+(y1-y0)*t
		for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
			for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
				d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
				if d <= r {
					c.set(x, y, col)
				} else if d <= r+1 {
					c.blend(x, y, color.RGBA{col.R, col.G, col.B, uint8(float64(col.A) * (r + 1 - d))})
				}
			}
		}
	}
}

func (c canvas) set(x, y int, col color.RGBA) {
	if (image.Point{x, y}).In(c.Bounds()) {
		c.SetRGBA(x, y, col)
	}
}

func (c canvas) text(s string, x, y int, f font.Face, col color.Color) int {
	d := &font.Drawer{Dst: c.RGBA, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
	return d.Dot.X.Round() - x
}

func (c canvas) textRight(s string, x, y int, f font.Face, col color.Color) {
	w := font.MeasureString(f, s).Round()
	c.text(s, x-w, y, f, col)
}

func Card(heading string, s engine.Stats, until time.Time) ([]byte, error) {
	const W, H = 1100, 720
	f := loadFaces()
	c := canvas{image.NewRGBA(image.Rect(0, 0, W, H))}
	c.rect(c.Bounds(), bg)

	c.text("Latte", 32, 52, f.title, accent)
	c.text(heading, 32+font.MeasureString(f.title, "Latte  ").Round(), 52, f.title, text)
	c.textRight(until.Format("Mon 3:04 PM"), W-32, 50, f.body, muted)
	if s.Status != "" {
		c.text(s.Status, 32, 80, f.body, muted)
	}

	tiles := []struct{ label, value, hint string }{
		{"Honey per hour", dash(s.HoneyPerHour()), ""},
		{"Honey made", dashI(s.Honey-s.HoneyStart, s.Honey > 0), ""},
		{"Total honey", dashI(s.Honey, s.Honey > 0), ""},
		{"Running for", duration(until.Sub(s.Started)), ""},
		{"Trips", fmt.Sprint(s.Trips), fmt.Sprintf("%d failed, %s", s.Failed, plural(s.Rejoins, "rejoin"))},
	}
	tw := (W - 64 - 4*12) / 5
	for i, t := range tiles {
		x := 32 + i*(tw+12)
		r := image.Rect(x, 100, x+tw, 196)
		c.round(r, 10, panel)
		c.text(t.label, x+16, 128, f.small, muted)
		c.text(t.value, x+16, 166, f.big, text)
		if t.hint != "" {
			hc := muted
			if s.Failed > 0 || s.Rejoins > 0 {
				hc = warning
			}
			c.text(t.hint, x+16, 186, f.small, hc)
		}
	}

	honeyPanel := image.Rect(32, 212, W-32, 440)
	c.round(honeyPanel, 10, panel)
	c.text("Honey", 48, 242, f.body, text)
	c.honeyChart(image.Rect(110, 258, W-56, 412), s, f)

	left := image.Rect(32, 456, W/2-6, H-24)
	right := image.Rect(W/2+6, 456, W-32, H-24)
	c.round(left, 10, panel)
	c.round(right, 10, panel)
	c.text("Honey per hour", left.Min.X+16, left.Min.Y+30, f.body, text)
	c.rateChart(image.Rect(left.Min.X+78, left.Min.Y+48, left.Max.X-16, left.Max.Y-40), s, until, f)
	c.text("Gathering time", right.Min.X+16, right.Min.Y+30, f.body, text)
	c.fieldList(image.Rect(right.Min.X+16, right.Min.Y+48, right.Max.X-16, right.Max.Y-16), s, f)

	var buf bytes.Buffer
	if err := png.Encode(&buf, c.RGBA); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func dash(v float64) string {
	if v <= 0 {
		return "—"
	}
	return Short(int64(v))
}

func dashI(v int64, ok bool) string {
	if !ok {
		return "—"
	}
	return Short(v)
}

func (c canvas) honeyChart(r image.Rectangle, s engine.Stats, f faces) {
	h := s.History
	if len(h) < 2 {
		c.text("The graph starts after the first convert.", r.Min.X, r.Min.Y+r.Dy()/2, f.body, muted)
		return
	}
	lo, hi := h[0].Honey, h[0].Honey
	for _, p := range h {
		lo, hi = min(lo, p.Honey), max(hi, p.Honey)
	}
	span := float64(hi - lo)
	if span == 0 {
		span = math.Max(float64(hi)*0.001, 1)
	}
	mn, mx := float64(lo)-span*0.05, float64(hi)+span*0.05
	t0, t1 := h[0].At, h[len(h)-1].At
	tspan := math.Max(t1.Sub(t0).Seconds(), 1)
	x := func(t time.Time) float64 { return float64(r.Min.X) + t.Sub(t0).Seconds()/tspan*float64(r.Dx()) }
	y := func(v float64) float64 { return float64(r.Max.Y) - (v-mn)/(mx-mn)*float64(r.Dy()) }
	for _, v := range []float64{mn, (mn + mx) / 2, mx} {
		yy := int(y(v))
		c.rect(image.Rect(r.Min.X, yy, r.Max.X, yy+1), grid)
		c.textRight(Short(int64(v)), r.Min.X-10, yy+5, f.small, muted)
	}
	seg := 1
	for xx := int(x(t0)); xx <= int(x(t1)); xx++ {
		for seg < len(h)-1 && x(h[seg].At) < float64(xx) {
			seg++
		}
		x0, x1 := x(h[seg-1].At), x(h[seg].At)
		y0, y1 := y(float64(h[seg-1].Honey)), y(float64(h[seg].Honey))
		t := 0.0
		if x1 > x0 {
			t = math.Min(1, math.Max(0, (float64(xx)-x0)/(x1-x0)))
		}
		for yy := int(y0 + (y1-y0)*t); yy < r.Max.Y; yy++ {
			c.blend(xx, yy, fill)
		}
	}
	for i := 1; i < len(h); i++ {
		c.line(x(h[i-1].At), y(float64(h[i-1].Honey)), x(h[i].At), y(float64(h[i].Honey)), accent, 3)
	}
	c.text(t0.Format("3:04 PM"), r.Min.X, r.Max.Y+22, f.small, muted)
	c.textRight(t1.Format("3:04 PM"), r.Max.X, r.Max.Y+22, f.small, muted)
}

func (c canvas) rateChart(r image.Rectangle, s engine.Stats, until time.Time, f faces) {
	h := s.History
	if len(h) < 2 {
		c.text("Needs two converts.", r.Min.X-60, r.Min.Y+r.Dy()/2, f.body, muted)
		return
	}
	ran := until.Sub(s.Started)
	step := 15 * time.Minute
	switch {
	case ran > 12*time.Hour:
		step = time.Hour
	case ran > 3*time.Hour:
		step = 30 * time.Minute
	}
	n := max(1, int(math.Ceil(float64(ran)/float64(step))))
	made := make([]float64, n)
	for i := 1; i < len(h); i++ {
		b := min(n-1, max(0, int(h[i].At.Sub(s.Started)/step)))
		made[b] += float64(h[i].Honey - h[i-1].Honey)
	}
	per := float64(time.Hour) / float64(step)
	top := 0.0
	for i := range made {
		made[i] *= per
		top = math.Max(top, made[i])
	}
	top = nice(top)
	for _, v := range []float64{0, top / 2, top} {
		yy := r.Max.Y - int(v/top*float64(r.Dy()))
		c.rect(image.Rect(r.Min.X, yy, r.Max.X, yy+1), grid)
		c.textRight(Short(int64(v)), r.Min.X-10, yy+5, f.small, muted)
	}
	slot := float64(r.Dx()) / float64(n)
	bw := math.Max(2, math.Min(40, slot-3))
	for i, v := range made {
		if v <= 0 {
			continue
		}
		cx := float64(r.Min.X) + slot*(float64(i)+0.5)
		bh := int(v / top * float64(r.Dy()))
		c.round(image.Rect(int(cx-bw/2), r.Max.Y-bh, int(cx+bw/2), r.Max.Y+4), 4, accent)
	}
	c.rect(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+6), panel)
	c.text(s.Started.Format("3:04 PM"), r.Min.X, r.Max.Y+24, f.small, muted)
	c.textRight(until.Format("3:04 PM"), r.Max.X, r.Max.Y+24, f.small, muted)
}

func (c canvas) fieldList(r image.Rectangle, s engine.Stats, f faces) {
	if len(s.Fields) == 0 {
		c.text("Nothing gathered yet.", r.Min.X, r.Min.Y+40, f.body, muted)
		return
	}
	names := make([]string, 0, len(s.Fields))
	for n := range s.Fields {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return s.Fields[names[i]] > s.Fields[names[j]] })
	most := s.Fields[names[0]]
	y := r.Min.Y + 20
	for _, n := range names[:min(len(names), 5)] {
		c.text(n, r.Min.X, y+5, f.body, text)
		bx := r.Min.X + 150
		bw := r.Max.X - 70 - bx
		c.round(image.Rect(bx, y-6, bx+bw, y+6), 6, grid)
		c.round(image.Rect(bx, y-6, bx+max(12, int(float64(bw)*s.Fields[n]/most)), y+6), 6, accent)
		c.textRight(duration(time.Duration(s.Fields[n]*float64(time.Second))), r.Max.X, y+5, f.small, muted)
		y += 38
	}
	var problems []engine.Event
	for _, e := range s.Events {
		if e.Problem {
			problems = append(problems, e)
		}
	}
	if len(problems) > 0 && y < r.Max.Y-30 {
		y += 6
		c.text(plural(len(problems), "problem")+", latest:", r.Min.X, y, f.small, warning)
		last := problems[len(problems)-1]
		msg := last.At.Format("3:04 PM") + "  " + last.Text
		for font.MeasureString(f.small, msg).Round() > r.Dx() && len(msg) > 4 {
			msg = msg[:len(msg)-4] + "..."
		}
		c.text(msg, r.Min.X, y+22, f.small, muted)
	}
}

func nice(v float64) float64 {
	if v <= 0 {
		return 1
	}
	p := math.Pow(10, math.Floor(math.Log10(v)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*p >= v {
			return m * p
		}
	}
	return 10 * p
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
