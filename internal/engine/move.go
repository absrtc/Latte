package engine

import (
	"fmt"
	"math"

	"latte/internal/win"
)

var dirKeys = map[string]string{"fwd": "w", "back": "s", "left": "a", "right": "d"}

var camKeys = map[string]string{"left": ",", "right": ".", "up": "pgup", "down": "pgdn", "in": "i", "out": "o"}

var opposite = map[string]string{"fwd": "back", "back": "fwd", "left": "right", "right": "left"}

func (e *Engine) mirror(k string) string {
	if (e.invertFB && (k == "fwd" || k == "back")) || (e.invertLR && (k == "left" || k == "right")) {
		return opposite[k]
	}
	return k
}

func keyName(k string) string {
	if v, ok := dirKeys[k]; ok {
		return v
	}
	return k
}

func (e *Engine) Hold(keys ...string) error {
	if !e.win.Focused() {
		return ErrFocus
	}
	for _, k := range keys {
		if err := win.KeyDown(keyName(e.mirror(k))); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) Release(keys ...string) error {
	for _, k := range keys {
		if err := win.KeyUp(keyName(e.mirror(k))); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) Tap(k string) error {
	if err := e.Hold(k); err != nil {
		return err
	}
	err := e.Sleep(50 + keyDelay)
	e.Release(k)
	return err
}

func (e *Engine) QuickTaps(k string, n int) error {
	for range n {
		if err := e.Hold(k); err != nil {
			return err
		}
		err := e.Sleep(15)
		e.Release(k)
		if err != nil {
			return err
		}
		if err := e.Sleep(15); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) Travel(tiles float64) error {
	_, err := e.travel(tiles, nil)
	return err
}

func (e *Engine) WalkUntil(tiles float64, name string, dirs ...string) (bool, error) {
	if err := e.Hold(dirs...); err != nil {
		return false, err
	}
	defer e.Release(dirs...)
	return e.travel(tiles, func() bool {
		ok, _ := e.See(name)
		return ok
	})
}

func (e *Engine) travel(tiles float64, until func() bool) (bool, error) {
	left, last := tiles*4, e.now()
	speed := e.speedNow()
	for {
		now := e.now()
		left -= speed * now.Sub(last).Seconds()
		last = now
		if left <= 0 {
			return false, nil
		}
		if ms := left / speed * 1000; ms <= 120 {
			if ms > 40 {
				if err := e.Sleep(25); err != nil {
					return false, err
				}
				win.Repeat()
				ms -= 25
			}
			return false, e.Sleep(ms)
		}
		if err := e.Sleep(60); err != nil {
			return false, err
		}
		win.Repeat()
		if until != nil && until() {
			return true, nil
		}
		now = e.now()
		left -= speed * now.Sub(last).Seconds()
		last = now
		speed = e.speedNow()
	}
}

func (e *Engine) speedNow() float64 {
	v, b := e.Speed()
	if b != e.lastBuffs {
		e.Log.Printf("speed %.1f %+v", v, b)
		e.lastBuffs = b
	}
	return v
}

func (e *Engine) Walk(tiles float64, dirs ...string) error {
	if err := e.Hold(dirs...); err != nil {
		return err
	}
	err := e.Travel(tiles)
	e.Release(dirs...)
	if err == nil {
		e.track(tiles, dirs)
	}
	return err
}

var dirVec = map[string][2]float64{"fwd": {0, 1}, "back": {0, -1}, "left": {-1, 0}, "right": {1, 0}}

func (e *Engine) track(tiles float64, dirs []string) {
	var v [2]float64
	for _, d := range dirs {
		dv, ok := dirVec[e.mirror(d)]
		if !ok {
			return
		}
		v[0], v[1] = v[0]+dv[0], v[1]+dv[1]
	}
	n := math.Hypot(v[0], v[1])
	if n == 0 {
		return
	}
	w := turn(v, float64(e.yaw)*math.Pi/4)
	e.pos[0] += tiles * w[0] / n
	e.pos[1] += tiles * w[1] / n
}

func turn(v [2]float64, a float64) [2]float64 {
	s, c := math.Sincos(a)
	return [2]float64{v[0]*c - v[1]*s, v[0]*s + v[1]*c}
}

func (e *Engine) Home() error {
	fb, lr := e.invertFB, e.invertLR
	e.invertFB, e.invertLR = false, false
	defer func() { e.invertFB, e.invertLR = fb, lr }()

	c := turn([2]float64{-e.pos[0], -e.pos[1]}, -float64(e.yaw)*math.Pi/4)
	dx, dy := c[0], c[1]
	h, v := "right", "fwd"
	if dx < 0 {
		h, dx = "left", -dx
	}
	if dy < 0 {
		v, dy = "back", -dy
	}
	if diag := min(dx, dy); diag > 0.05 {
		if err := e.Walk(diag*math.Sqrt2, v, h); err != nil {
			return err
		}
	}
	if rest := dx - dy; rest > 0.05 {
		return e.Walk(rest, h)
	} else if rest < -0.05 {
		return e.Walk(-rest, v)
	}
	return nil
}

func (e *Engine) Camera(dir string, steps int) error {
	k, ok := camKeys[dir]
	if !ok {
		return fmt.Errorf("unknown camera direction %q", dir)
	}
	for range steps {
		if err := e.Tap(k); err != nil {
			return err
		}
		switch dir {
		case "left":
			e.yaw++
		case "right":
			e.yaw--
		}
		if err := e.Sleep(40 + keyDelay); err != nil {
			return err
		}
	}
	return nil
}

const keyDelay = 20

const hiveGap = 9.26

func (e *Engine) FromSlot(recorded int) error {
	diff := e.cfg.HiveSlot - recorded
	if diff == 0 {
		return nil
	}
	if diff > 0 {
		return e.Walk(hiveGap*float64(diff), "right")
	}
	return e.Walk(hiveGap*float64(-diff), "left")
}

func (e *Engine) ToSlot(recorded int) error {
	diff := e.cfg.HiveSlot - recorded
	if diff > 0 {
		return e.Walk(hiveGap*float64(diff), "left")
	}
	if diff < 0 {
		return e.Walk(hiveGap*float64(-diff), "right")
	}
	return nil
}
