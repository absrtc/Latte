package vision

import (
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"path"
	"strings"
)

type Template struct {
	Name    string
	W, H    int
	classes [4][]image.Point
	colors  [2][]colorPoint
}

type colorPoint struct {
	image.Point
	r, g, b uint8
}

const (
	isWhite = iota
	notWhite
	isGrey
	notGrey
)

func Load(fsys fs.FS, dir string) (map[string]*Template, error) {
	return loadAll(fsys, dir, FromMask)
}

func LoadColor(fsys fs.FS, dir string) (map[string]*Template, error) {
	return loadAll(fsys, dir, FromColor)
}

func loadAll(fsys fs.FS, dir string, from func(string, image.Image) *Template) (map[string]*Template, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	out := map[string]*Template{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		f, err := fsys.Open(path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		out[name] = from(name, img)
	}
	return out, nil
}

func FromMask(name string, img image.Image) *Template {
	b := img.Bounds()
	t := &Template{Name: name, W: b.Dx(), H: b.Dy()}
	for y := 0; y < t.H; y++ {
		for x := 0; x < t.W; x++ {
			r, _, _, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if a < 0x8000 {
				continue
			}
			c := notWhite
			switch {
			case r >= 0xC000:
				c = isWhite
			case r >= 0x6000:
				c = isGrey
			case r >= 0x2000:
				c = notGrey
			}
			t.classes[c] = append(t.classes[c], image.Pt(x, y))
		}
	}
	return t
}

func FromColor(name string, img image.Image) *Template {
	b := img.Bounds()
	t := &Template{Name: name, W: b.Dx(), H: b.Dy()}
	for y := 0; y < t.H; y++ {
		for x := 0; x < t.W; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			if c.A >= 0x40 {
				k := 0
				if c.A < 0xC0 {
					k = 1
				}
				t.colors[k] = append(t.colors[k], colorPoint{image.Pt(x, y), c.R, c.G, c.B})
			}
		}
	}
	for k, pts := range t.colors {
		spread := make([]colorPoint, 0, len(pts))
		for start := 0; start < 13; start++ {
			for i := start; i < len(pts); i += 13 {
				spread = append(spread, pts[i])
			}
		}
		t.colors[k] = spread
	}
	return t
}

func MakeMask(src image.Image) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	white := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			white[y*w+x] = darkest(src.At(b.Min.X+x, b.Min.Y+y)) >= 215
		}
	}
	near := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if nx, ny := x+dx, y+dy; nx >= 0 && ny >= 0 && nx < w && ny < h && white[ny*w+nx] {
					return true
				}
			}
		}
		return false
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			switch {
			case white[y*w+x]:
				out.Set(x, y, color.White)
			case !near(x, y) && darkest(src.At(b.Min.X+x, b.Min.Y+y)) < 150:
				out.Set(x, y, color.Black)
			}
		}
	}
	return out
}

func darkest(c color.Color) uint8 {
	r, g, b, _ := c.RGBA()
	return uint8(min(r, g, b) >> 8)
}
