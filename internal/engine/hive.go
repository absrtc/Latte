package engine

import (
	"errors"

	"latte/internal/win"
)

func (e *Engine) Reset() error {
	for attempt := 1; attempt <= 5; attempt++ {
		if err := e.Attach(); err != nil {
			return err
		}
		win.ReleaseAll()
		e.parkMouse()
		e.Log.Printf("resetting character (attempt %d)", attempt)

		for _, k := range []string{"esc", "r", "enter"} {
			if err := e.Tap(k); err != nil {
				return err
			}
			if err := e.Sleep(250 + keyDelay); err != nil {
				return err
			}
		}

		if err := e.Sleep(2500); err != nil {
			return err
		}
		ok, err := e.steady("hive", 10000)
		if err != nil {
			return err
		}
		if ok {
			e.Log.Print("at hive")
			return e.Camera("out", 5)
		}
		e.Log.Print("hive prompt never showed after respawning")
	}
	return errors.New("couldn't get back to the hive after 5 resets")
}

func (e *Engine) steady(name string, timeoutMs float64) (bool, error) {
	streak := 0
	for waited := 0.0; waited < timeoutMs; waited += 100 {
		ok, err := e.See(name)
		if err != nil {
			return false, err
		}
		if !ok {
			streak = 0
		} else if streak++; streak >= 5 {
			return true, nil
		}
		if err := e.Sleep(100); err != nil {
			return false, err
		}
	}
	return false, nil
}
