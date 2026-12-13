package engine

import (
	"errors"
	"time"
)

func (e *Engine) GotoRamp() error {
	if err := e.Walk(5, "fwd"); err != nil {
		return err
	}
	return e.Walk(9.2*float64(e.cfg.HiveSlot)-4, "right")
}

func (e *Engine) GotoCannon() error {
	if err := e.GotoRamp(); err != nil {
		return err
	}
	return e.ClimbCannon()
}

func (e *Engine) ClimbCannon() error {
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			if err := e.Reset(); err != nil {
				return err
			}
			if err := e.GotoRamp(); err != nil {
				return err
			}
		}
		ok, err := e.climb()
		if err != nil {
			return err
		}
		if ok {
			e.Log.Print("at cannon")
			return nil
		}
		e.Log.Printf("cannon not found (attempt %d)", attempt)
	}
	return errors.New("couldn't reach the cannon")
}

func (e *Engine) climb() (bool, error) {
	if err := e.Hold("space", "right"); err != nil {
		return false, err
	}
	defer e.Release("space", "right", "fwd")
	if err := e.Sleep(100); err != nil {
		return false, err
	}
	e.Release("space")
	if err := e.Travel(2); err != nil {
		return false, err
	}
	if err := e.Hold("fwd"); err != nil {
		return false, err
	}
	if err := e.Travel(1.5); err != nil {
		return false, err
	}
	e.Release("fwd")
	ok, err := e.travel(30, func() bool { ok, _ := e.See("cannon"); return ok })
	e.Release("right")
	if err != nil || !ok {
		return false, err
	}
	return e.settleOn("cannon", "left")
}

func (e *Engine) settleOn(name, back string) (bool, error) {
	for range 9 {
		if err := e.Sleep(500); err != nil {
			return false, err
		}
		if ok, err := e.See(name); ok || err != nil {
			return ok, err
		}
		if err := e.Walk(1.5, back); err != nil {
			return false, err
		}
	}
	return false, nil
}

func (e *Engine) findHiveLeft() (bool, error) {
	if ok, err := e.See("hive"); ok || err != nil {
		return ok, err
	}
	if err := e.Hold("left"); err != nil {
		return false, err
	}
	ok, err := e.waitSee("hive", 15*time.Second)
	e.Release("left")
	if err != nil || !ok {
		return false, err
	}
	return e.settleOn("hive", "right")
}

func (e *Engine) waitSee(name string, limit time.Duration) (bool, error) {
	for end := time.Now().Add(limit); time.Now().Before(end); {
		if ok, err := e.See(name); ok || err != nil {
			return ok, err
		}
		if err := e.Sleep(50); err != nil {
			return false, err
		}
	}
	return false, nil
}

func (e *Engine) JumpWalk(steps [][]any) error {
	start := time.Now()
	if err := e.Hold("space"); err != nil {
		return err
	}
	if err := e.Sleep(100); err != nil {
		e.Release("space")
		return err
	}
	e.Release("space")
	for _, s := range steps {
		var dirs []string
		for _, d := range s[1:] {
			dirs = append(dirs, d.(string))
		}
		if err := e.Walk(s[0].(float64), dirs...); err != nil {
			return err
		}
	}
	if left := 1400*time.Millisecond - time.Since(start); left > 0 {
		return e.Sleep(float64(left.Milliseconds()))
	}
	return nil
}
