package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
)

var routines = map[string]func(*Engine) error{
	"hive":   (*Engine).Reset,
	"cannon": (*Engine).toCannon,
	"clock":  (*Engine).WealthClock,
	"gather": (*Engine).Gather,
	"rejoin": (*Engine).rejoin,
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
	for attempt := 1; attempt <= 2; attempt++ {
		if err := e.Reset(); err != nil {
			return err
		}
		e.Log.Printf("going to the wealth clock by %s", e.cfg.MoveMethod)
		if err := e.toClock(); err != nil {
			return err
		}
		ok, err := e.WaitFor("clock", true, 2000)
		if err != nil {
			return err
		}
		if ok {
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
		e.Log.Print("wealth clock is on cooldown")
		return nil
	}
	if err := e.Tap("e"); err != nil {
		return err
	}
	if used, err := e.WaitFor("ekey", false, 3000); err != nil || !used {
		return errors.Join(err, errors.New("pressed E but the wealth clock didn't react"))
	}
	e.Log.Print("collected wealth clock")
	return nil
}

func (e *Engine) toClock() error {
	if e.cfg.MoveMethod == "walk" {
		return e.RunScript("paths/hive_to_clock.lua")
	}
	if err := e.GotoCannon(); err != nil {
		return err
	}
	if locked, err := e.See("cannon_locked"); err != nil || locked {
		return errors.Join(err, errors.New("the red cannon is locked on this account, set move_method to walk"))
	}
	if _, err := fs.Stat(e.fsys, "scripts/paths/cannon_to_clock.lua"); err != nil {
		return errors.New("no cannon route to the clock yet: stand at the cannon and run latte-tools record cannon_to_clock --no-reset")
	}
	return e.RunScript("paths/cannon_to_clock.lua")
}
