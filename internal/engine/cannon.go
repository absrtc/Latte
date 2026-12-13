package engine

import "errors"

func (e *Engine) GotoCannon() error {
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			if err := e.Reset(); err != nil {
				return err
			}
		}
		if err := e.RunScript("paths/hive_to_cannon.lua"); err != nil {
			return err
		}
		ok, err := e.steady("cannon", 2000)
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
