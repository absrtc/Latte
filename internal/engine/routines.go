package engine

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var routines = map[string]func(*Engine) error{
	"hive":   (*Engine).Reset,
	"cannon": (*Engine).toCannon,
	"clock":  (*Engine).WealthClock,
	"gather": (*Engine).Gather,
	"rejoin": func(e *Engine) error { return e.rejoin(e.server(1)) },
}

func Routines() []string {
	names := make([]string, 0, len(routines))
	for n := range routines {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (e *Engine) Run(name string) error {
	r, ok := routines[name]
	if !ok {
		return fmt.Errorf("unknown routine %q (have %v)", name, Routines())
	}
	return r(e)
}

func (e *Engine) toCannon() error {
	if err := e.Reset(); err != nil {
		return err
	}
	return e.GotoCannon()
}

func (e *Engine) WealthClock() error {
	for attempt := 1; attempt <= 3; attempt++ {
		if err := e.Reset(); err != nil {
			return err
		}
		e.Log.Printf("going to the wealth clock by %s", e.cfg.MoveMethod)
		if err := e.toClock(); err != nil {
			return err
		}
		seen, err := e.waitAny(2000, "clock", "clock_cooldown")
		if err != nil {
			return err
		}
		if seen == "clock_cooldown" {
			e.Log.Print("wealth clock is on cooldown, checking again in 10 minutes")
			e.later("clock", 10*time.Minute)
			return nil
		}
		if seen == "clock" {
			return e.useClock()
		}
		e.Log.Printf("wealth clock prompt not found (attempt %d)", attempt)
	}
	return errors.New("couldn't reach the wealth clock")
}

func (e *Engine) useClock() error {
	ready, err := e.See("ekey")
	if err != nil {
		return err
	}
	if !ready {
		e.Log.Print("wealth clock is on cooldown, checking again in 10 minutes")
		e.later("clock", 10*time.Minute)
		return nil
	}
	if err := e.Tap("e"); err != nil {
		return err
	}
	if used, err := e.WaitFor("ekey", false, 3000); err != nil || !used {
		return errors.Join(err, errors.New("pressed E but the wealth clock didn't react"))
	}
	e.Log.Print("collected wealth clock")
	e.later("clock", time.Hour)
	return nil
}

func (e *Engine) toClock() error {
	return e.RunScript("paths/to_clock.lua")
}
