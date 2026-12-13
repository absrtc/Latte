package engine

import (
	"fmt"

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
	if b.Unread && !e.warnedStacks {
		e.Log.Print("haste has a stack number Latte can't read yet, counting it as 1 stack")
		e.warnedStacks = true
	}
	return v
}

func (e *Engine) Walk(tiles float64, dirs ...string) error {
	if err := e.Hold(dirs...); err != nil {
		return err
	}
	err := e.Travel(tiles)
	e.Release(dirs...)
	return err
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
