package engine

import (
	"image"
	"time"

	"latte/internal/config"
	"latte/internal/win"
)

const (
	sprinklerTries = 3
	sprinklerStep  = 2
)

func (e *Engine) placeSprinkler(f config.Field, key string) error {
	dirs := config.Starts[f.Start]
	for try := 1; ; try++ {
		if err := e.Tap(key); err != nil {
			return err
		}
		warned, err := e.fieldWarned(900 * time.Millisecond)
		if err != nil || !warned {
			return err
		}
		if try >= sprinklerTries || len(dirs) == 0 {
			e.problem("Couldn't place the sprinkler in %s: not standing in the field", fieldName(f.Field))
			return nil
		}
		e.Log.Printf("not standing in the field, stepping %d tiles back towards the middle to place the sprinkler", sprinklerStep)
		for _, d := range dirs {
			if err := e.Walk(sprinklerStep, opposite[d]); err != nil {
				return err
			}
		}
		e.retreat += sprinklerStep
		for end := time.Now().Add(5 * time.Second); e.notInField() && time.Now().Before(end); {
			if err := e.Sleep(200); err != nil {
				return err
			}
		}
	}
}

func (e *Engine) fieldWarned(wait time.Duration) (bool, error) {
	for end := time.Now().Add(wait); time.Now().Before(end); {
		if err := e.Sleep(150); err != nil {
			return false, err
		}
		if e.notInField() {
			return true, nil
		}
	}
	return false, nil
}

func (e *Engine) notInField() bool {
	w, h := min(700, e.rect.W), min(140, e.rect.H)
	img, err := win.Capture(win.Rect{X: e.rect.X + e.rect.W - w, Y: e.rect.Y + e.rect.H - h, W: w, H: h})
	if err != nil {
		return false
	}
	return fieldWarning(img)
}

func fieldWarning(img *image.RGBA) bool {
	b := img.Bounds()
	rows := 0
	for y := b.Max.Y - 48; y <= b.Max.Y-38; y++ {
		if y < b.Min.Y {
			continue
		}
		run, best, end := 0, 0, 0
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl := pixel(img, x, y)
			if r > 90 && r-max(g, bl) > 45 {
				if run++; run > best {
					best, end = run, x
				}
			} else {
				run = 0
			}
		}
		if gap := b.Max.X - 1 - end; best >= 336 && best <= 342 && gap >= 13 && gap <= 19 {
			rows++
		}
	}
	return rows >= 3
}

func (e *Engine) blessed() bool {
	w, h := min(220, e.rect.W), min(420, e.rect.H)
	img, err := win.Capture(win.Rect{X: e.rect.X + e.rect.W - w, Y: e.rect.Y + e.rect.H - h, W: w, H: h})
	if err != nil {
		return false
	}
	return findBlessing(img)
}

func findBlessing(img *image.RGBA) bool {
	b := img.Bounds()
	nh, nw := len(blessingNeedle), len(blessingNeedle[0])
	for y := b.Min.Y; y+nh <= b.Max.Y; y++ {
	next:
		for x := b.Min.X; x+nw <= b.Max.X; x++ {
			for ny := 0; ny < nh; ny++ {
				for nx := 0; nx < nw; nx++ {
					if !near3(at(img, x+nx, y+ny), blessingNeedle[ny][nx], 40) {
						continue next
					}
				}
			}
			return true
		}
	}
	return false
}
