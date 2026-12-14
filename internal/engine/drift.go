package engine

import (
	"image"
	"time"
)

const (
	satW, satH = 11, 13
	satTol     = 50
	satTop     = 75
	satShift   = satTop + 20
)

var satColors = [][3]int{{1, 216, 255}, {142, 255, 255}}

func near(img *image.RGBA, x, y int, c [3]int) bool {
	i := img.PixOffset(x, y)
	p := img.Pix[i : i+3 : i+3]
	return abs(int(p[0])-c[0]) <= satTol && abs(int(p[1])-c[1]) <= satTol && abs(int(p[2])-c[2]) <= satTol
}

func locateSaturator(img *image.RGBA) (image.Point, bool) {
	b := img.Bounds()
	cx, cy := b.Min.X+b.Dx()/2, b.Min.Y+satShift+(b.Dy()-satShift)/2
	best, bestD, found := image.Point{}, 0, false
	for y := b.Min.Y + satTop; y <= b.Max.Y-satH; y++ {
		for x := b.Min.X; x <= b.Max.X-satW; x++ {
			for _, c := range satColors {
				if !near(img, x, y, c) || !near(img, x+satW-1, y+satH-1, c) {
					continue
				}
				if !block(img, x, y, c) {
					continue
				}
				d := (x-cx)*(x-cx) + (y-cy)*(y-cy)
				if !found || d < bestD {
					best, bestD, found = image.Pt(x-b.Min.X, y-b.Min.Y), d, true
				}
				x += satW - 1
				break
			}
		}
	}
	return best, found
}

func block(img *image.RGBA, x0, y0 int, c [3]int) bool {
	for y := y0; y < y0+satH; y++ {
		for x := x0; x < x0+satW; x++ {
			if !near(img, x, y, c) {
				return false
			}
		}
	}
	return true
}

func (e *Engine) saturator() (image.Point, bool) {
	img, err := e.Capture()
	if err != nil {
		return image.Point{}, false
	}
	p, ok := locateSaturator(img)
	return image.Pt(p.X, p.Y-satShift), ok
}

func (e *Engine) driftCompensate() error {
	w, h := float64(e.rect.W), float64(e.rect.H)
	left, right := int(w/2.14), int(w/1.88)
	up, down := int(h/2.14), int(h/1.88)
	p, ok := e.saturator()
	if !ok || (p.X >= left && p.X <= right && p.Y >= up && p.Y <= down) {
		return nil
	}
	fb, lr := e.invertFB, e.invertLR
	e.invertFB, e.invertLR = false, false
	defer func() { e.invertFB, e.invertLR = fb, lr }()

	var hmove, vmove string
	switch {
	case p.X < left:
		hmove = "left"
	case p.X > right:
		hmove = "right"
	}
	switch {
	case p.Y < up:
		vmove = "fwd"
	case p.Y > down:
		vmove = "back"
	}
	hold := func() error {
		for _, k := range []string{hmove, vmove} {
			if k != "" {
				if err := e.Hold(k); err != nil {
					return err
				}
			}
		}
		return nil
	}
	defer e.Release("left", "right", "fwd", "back")
	if err := hold(); err != nil {
		return err
	}
	e.Log.Print("drifted from the sprinkler, walking back to it")
	deadline := time.Now().Add(6 * time.Second)
	for hmove != "" || vmove != "" {
		if (hmove == "left" && p.X >= left) || (hmove == "right" && p.X <= right) {
			e.Release(hmove)
			hmove = ""
		}
		if (vmove == "fwd" && p.Y >= up) || (vmove == "back" && p.Y <= down) {
			e.Release(vmove)
			vmove = ""
		}
		if hmove == "" && vmove == "" {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		if err := e.Sleep(20); err != nil {
			return err
		}
		if p, ok = e.saturator(); ok {
			continue
		}
		e.Release("left", "right", "fwd", "back")
		lost := true
		for i := 0; i < 25 && lost; i++ {
			if err := e.Sleep(20); err != nil {
				return err
			}
			if p, ok = e.saturator(); ok {
				lost = false
			}
		}
		if lost {
			break
		}
		if err := hold(); err != nil {
			return err
		}
	}
	return nil
}
