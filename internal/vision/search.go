package vision

import "image"

var budget = [4]int{isWhite: 50, notWhite: 25, isGrey: 20, notGrey: 20}

func check(class int, r, g, b uint8) bool {
	lo, hi := min(r, g, b), max(r, g, b)
	switch class {
	case isWhite:
		return lo >= 200
	case notWhite:
		return lo < 200
	case isGrey:
		avg := (int(r) + int(g) + int(b)) / 3
		return hi-lo <= 70 && avg >= 70 && avg <= 200
	default:
		return !check(isGrey, r, g, b)
	}
}

func Find(src *image.RGBA, t *Template) (image.Point, bool) {
	all := scan(src, t, 1)
	if len(all) == 0 {
		return image.Point{}, false
	}
	return all[0], true
}

func FindAll(src *image.RGBA, t *Template) []image.Point {
	return scan(src, t, -1)
}

func scan(src *image.RGBA, t *Template, limit int) []image.Point {
	b := src.Bounds()
	var out []image.Point
	if t.W > b.Dx() || t.H > b.Dy() {
		return nil
	}
	for y := 0; y <= b.Dy()-t.H; y++ {
	next:
		for x := 0; x <= b.Dx()-t.W; x++ {
			for _, p := range out {
				if x < p.X+t.W && x+t.W > p.X && y < p.Y+t.H && y+t.H > p.Y {
					continue next
				}
			}
			if matchAt(src, t, x, y) {
				if out = append(out, image.Pt(x, y)); len(out) == limit {
					return out
				}
			}
		}
	}
	return out
}

const colorTol = 40

func matchAt(src *image.RGBA, t *Template, ox, oy int) bool {
	if len(t.colors[0]) > 0 {
		return colorsAt(src, t.colors[0], ox, oy) && colorsAt(src, t.colors[1], ox, oy)
	}
	for class, pts := range t.classes {
		misses, allowed := 0, len(pts)/budget[class]
		for _, p := range pts {
			i := (oy+p.Y)*src.Stride + (ox+p.X)*4
			if !check(class, src.Pix[i], src.Pix[i+1], src.Pix[i+2]) {
				if misses++; misses > allowed {
					return false
				}
			}
		}
	}
	return true
}

func colorsAt(src *image.RGBA, pts []colorPoint, ox, oy int) bool {
	misses, allowed := 0, len(pts)/5
	for n, c := range pts {
		i := (oy+c.Y)*src.Stride + (ox+c.X)*4
		if diff(src.Pix[i], c.r) > colorTol || diff(src.Pix[i+1], c.g) > colorTol || diff(src.Pix[i+2], c.b) > colorTol {
			misses++
			if misses > allowed || (n < 30 && misses > 10) {
				return false
			}
		}
	}
	return true
}

func diff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func Best(src *image.RGBA, t *Template) float64 {
	b, best := src.Bounds(), 1.0
	for y := 0; y <= b.Dy()-t.H; y++ {
		for x := 0; x <= b.Dx()-t.W; x++ {
			worst := 0.0
			for class, pts := range t.classes {
				misses := 0
				for _, p := range pts {
					i := (y+p.Y)*src.Stride + (x+p.X)*4
					if !check(class, src.Pix[i], src.Pix[i+1], src.Pix[i+2]) {
						misses++
					}
				}
				if len(pts) > 0 {
					worst = max(worst, float64(misses)/float64(len(pts)))
				}
			}
			best = min(best, worst)
		}
	}
	return best
}
