package engine

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	lua "github.com/yuin/gopher-lua"

	"latte/internal/config"
	"latte/internal/win"
)

const (
	maxGather   = 15 * time.Minute
	maxConvert  = 10 * time.Minute
	missingBags = 5
	stuckRuns   = 4
	maxFails    = 5
)

func (e *Engine) Gather() error {
	if _, err := e.nextField(); err != nil {
		return err
	}
	e.loadState()
	e.sampleHoney()
	fails := 0
	for trip := 1; ; trip++ {
		if e.cfg.Clock && e.due("clock") {
			e.report("Collecting Wealth Clock", false)
			if err := e.WealthClock(); err != nil {
				if e.ctx.Err() != nil {
					return ErrStopped
				}
				e.Log.Printf("wealth clock run failed: %v", err)
				e.later("clock", 15*time.Minute)
			}
		}
		if err := e.collectLoot(); err != nil {
			return err
		}
		if err := e.killBugs(); err != nil {
			return err
		}

		f, err := e.nextField()
		if err != nil {
			return err
		}
		e.Log.Printf("trip %d: going to %s (%s)", trip, fieldName(f.Field), f.Pattern)
		start := time.Now()
		err = e.trip(f)
		if e.ctx.Err() != nil {
			return ErrStopped
		}
		if err == nil {
			fails = 0
			e.Log.Printf("trip %d done in %s", trip, time.Since(start).Round(time.Second))
			e.changeStats(func(s *Stats) { s.Trips++ })
			continue
		}
		e.changeStats(func(s *Stats) { s.Failed++ })
		e.problem("Trip %d to %s failed: %v", trip, fieldName(f.Field), err)
		win.ReleaseAll()
		e.report("Recovering", false)
		if ok, rerr := e.recover(); rerr != nil {
			return errors.Join(err, rerr)
		} else if ok {
			fails = 0
			continue
		}
		if fails++; fails >= maxFails {
			return fmt.Errorf("%d trips in a row failed, stopping: %w", fails, err)
		}
		if err := e.Sleep(3000); err != nil {
			return err
		}
	}
}

func (e *Engine) trip(f config.Field) error {
	f = f.Locked()
	name := fieldName(f.Field)
	e.report("Resetting", false)
	if err := e.Reset(); err != nil {
		return err
	}
	if err := e.convert(); err != nil {
		return err
	}
	e.report("Travelling to "+name, false)
	if err := e.RunScript("paths/hive_to_" + f.Field + ".lua"); err != nil {
		return err
	}
	if err := e.toSpot(f, false); err != nil {
		return err
	}
	if err := e.placeSprinklers(f); err != nil {
		return err
	}
	if err := e.turnCamera(f, false); err != nil {
		return err
	}
	if err := e.useHotbar("start"); err != nil {
		return err
	}
	if err := e.gatherUntilFull(f); err != nil {
		return err
	}
	e.report("Travelling home", false)
	if err := e.turnCamera(f, true); err != nil {
		return err
	}
	if err := e.toSpot(f, true); err != nil {
		return err
	}
	return e.walkHome(f.Field)
}

func (e *Engine) walkHome(field string) error {
	if err := e.RunScript("paths/" + field + "_to_hive.lua"); err != nil {
		return err
	}
	ok, err := e.findHiveLeft()
	if err == nil && !ok {
		e.Log.Print("walked back but the hive isn't in front of me, looking for it")
		ok, err = e.findHive()
	}
	if err != nil {
		return err
	}
	if !ok {
		e.problem("Couldn't find the hive after walking back from %s; resetting, which loses this bag's pollen", fieldName(field))
		return nil
	}
	return e.convert()
}

func (e *Engine) findHive() (bool, error) {
	if ok, err := e.WalkUntil(2, "hive_make", "fwd"); ok || err != nil {
		return ok, err
	}
	const step = 2.5
	for i := 1; i <= 6; i++ {
		dir := "right"
		if i%2 == 0 {
			dir = "left"
		}
		if ok, err := e.WalkUntil(step*float64(i), "hive_make", dir); ok || err != nil {
			if ok {
				e.Log.Print("found the hive")
			}
			return ok, err
		}
	}
	return false, nil
}

func (e *Engine) gatherUntilFull(f config.Field) error {
	if !e.win.Focused() {
		return ErrFocus
	}
	pattern := "patterns/" + f.Pattern + ".lua"
	if f.AI && !e.rot.warned["ai_gather"] {
		e.rot.warned["ai_gather"] = true
		e.Log.Printf("AI Gather isn't ready yet, gathering %s with %s", fieldName(f.Field), f.Pattern)
	}
	globals := map[string]lua.LValue{"length": lua.LNumber(f.Length), "width": lua.LNumber(f.Width)}
	full := f.Backpack / 100
	limit := maxGather
	if f.Minutes > 0 {
		limit = min(limit, fieldTime(f)-e.rot.spent)
	}
	e.gatherMouse()
	if f.Shift {
		if err := e.Tap("shift"); err != nil {
			return err
		}
		e.Log.Print("shift lock on")
	}
	win.MouseDown()
	e.invertFB, e.invertLR = f.InvertFB, f.InvertLR
	defer func() {
		win.MouseUp()
		e.invertFB, e.invertLR = false, false
		if f.Shift {
			e.Tap("shift")
			e.Log.Print("shift lock off")
		}
	}()

	began, spentBefore := e.now(), e.rot.spent
	e.report("Gathering: "+fieldName(f.Field), true)
	defer func() {
		took := e.now().Sub(began)
		e.changeStats(func(s *Stats) { s.Fields[fieldName(f.Field)] += took.Seconds() })
		e.rot.spent = spentBefore + took
		if f.Minutes > 0 && e.rot.spent >= fieldTime(f) {
			e.report("Gathering Complete", false)
		} else {
			e.report("Gathering: "+fieldName(f.Field), false)
		}
	}()

	start, blind := time.Now(), 0
	var history []float64
	for {
		if err := e.useHotbar("gathering"); err != nil {
			return err
		}
		e.pos, e.yaw = [2]float64{}, 0
		if err := e.runScript(pattern, globals); err != nil {
			return err
		}
		if e.state() != inGame {
			return errDisconnected
		}
		if f.Drift && e.cfg.Sprinkler == "supreme" && f.Pattern != "stationary" {
			if err := e.driftCompensate(); err != nil {
				return err
			}
		}
		bag := e.Bag()
		e.reportBag(bag)
		switch {
		case bag < 0:
			if _, err := e.Capture(); errors.Is(err, win.ErrNoScreen) {
				return err
			}
			if blind++; blind >= missingBags {
				return errors.New("can't see the pollen bar at the top of the screen")
			}
		case bag >= full:
			e.Log.Printf("bag full after %s", time.Since(start).Round(time.Second))
			return nil
		default:
			blind = 0
			history = append(history, bag)
			if n := len(history); n > stuckRuns && bag-history[n-1-stuckRuns] < 0.005 {
				e.Log.Printf("bag hasn't grown in %d pattern runs (%.0f%%), probably out of the field; heading home", stuckRuns, bag*100)
				return nil
			}
		}
		if e.now().Sub(began) >= limit {
			if limit < maxGather {
				e.Log.Printf("time's up in %s, going to convert at %.0f%%", fieldName(f.Field), bag*100)
			} else {
				e.Log.Printf("gathered for %s, going to convert at %.0f%%", maxGather, bag*100)
			}
			return nil
		}
	}
}

var fieldSize = map[string][2]float64{
	"sunflower": {1250, 2000}, "dandelion": {2500, 1000}, "mushroom": {1250, 1750}, "blue_flower": {2750, 750},
	"clover": {2000, 1500}, "spider": {2000, 2000}, "strawberry": {1500, 2000}, "bamboo": {3000, 1250},
	"pineapple": {1750, 3000}, "stump": {1500, 1500}, "cactus": {1500, 2500}, "pumpkin": {1500, 2500},
	"pine_tree": {2500, 1750}, "rose": {2500, 1500}, "mountain_top": {2250, 1500}, "pepper": {1500, 2250},
	"coconut": {1500, 2250},
}

func spotWalks(f config.Field, moveSpeed float64) [][2]any {
	size, ok := fieldSize[f.Field]
	if !ok {
		size = [2]float64{2000, 2000}
	}
	factor := math.Round(18/moveSpeed*100) / 100
	tiles := func(ms float64) float64 { return ms * f.Distance / 10 * factor / 1000 * moveSpeed / 4 }
	var walks [][2]any
	for _, k := range config.Starts[f.Start] {
		if k == "fwd" || k == "back" {
			walks = append(walks, [2]any{tiles(size[0]), k})
		}
	}
	for _, k := range config.Starts[f.Start] {
		if k == "left" || k == "right" {
			walks = append(walks, [2]any{tiles(size[1]), k})
		}
	}
	return walks
}

func (e *Engine) turnCamera(f config.Field, back bool) error {
	turn, turnBy := "right", f.Rotate
	if turnBy < 0 {
		turn, turnBy = "left", -turnBy
	}
	if back {
		turn = opposite[turn]
	}
	return e.Camera(turn, turnBy)
}

func (e *Engine) toSpot(f config.Field, back bool) error {
	walks := spotWalks(f, e.cfg.MoveSpeed)
	if !back {
		for _, w := range walks {
			if err := e.Walk(w[0].(float64), w[1].(string)); err != nil {
				return err
			}
		}
		return nil
	}
	for i := len(walks) - 1; i >= 0; i-- {
		if err := e.Walk(max(0, walks[i][0].(float64)-e.retreat), opposite[walks[i][1].(string)]); err != nil {
			return err
		}
	}
	return nil
}

var sprinklerSpots = map[int][][2]float64{
	1: {{0, 0}},
	2: {{-3, 0}, {3, 0}},
	3: {{0, 3}, {-3, -2}, {3, -2}},
	4: {{-3, 3}, {3, 3}, {3, -3}, {-3, -3}},
}

func (e *Engine) placeSprinklers(f config.Field) error {
	e.retreat = 0
	n := config.Sprinklers[e.cfg.Sprinkler]
	if n == 0 {
		return nil
	}
	e.report("Placing sprinklers", false)
	if err := e.Sleep(250); err != nil {
		return err
	}
	key := strconv.Itoa(e.cfg.SprinklerKey)
	x, y := 0.0, 0.0
	for _, p := range sprinklerSpots[n] {
		if err := e.walkBy(p[0]-x, p[1]-y); err != nil {
			return err
		}
		x, y = p[0], p[1]
		if err := e.placeSprinkler(f, key); err != nil {
			return err
		}
	}
	return e.walkBy(-x, -y)
}

func (e *Engine) walkBy(dx, dy float64) error {
	for _, step := range []struct {
		d        float64
		pos, neg string
	}{{dx, "right", "left"}, {dy, "fwd", "back"}} {
		if step.d == 0 {
			continue
		}
		dir := step.pos
		if step.d < 0 {
			dir = step.neg
		}
		if err := e.Walk(math.Abs(step.d), dir); err != nil {
			return err
		}
	}
	return nil
}

const maxBalloon = 10 * time.Minute

func (e *Engine) convert() error {
	if empty, err := e.bagEmpty(); err != nil || empty {
		return err
	}
	if ok, err := e.WaitFor("hive_make", true, 3000); err != nil || !ok {
		return errors.Join(err, fmt.Errorf(`at the hive but there's no "Make Honey" prompt (bag reads %.0f%%)`, e.Bag()*100))
	}
	if err := e.Tap("e"); err != nil {
		return err
	}
	e.Log.Printf("converting (bag %.0f%%)", e.Bag()*100)
	e.report("Converting", false)
	start, empty, idle := time.Now(), 0, 0
	for time.Since(start) < maxConvert {
		if err := e.Sleep(1000); err != nil {
			return err
		}
		if err := e.useHotbar("hive"); err != nil {
			return err
		}
		if done, err := e.See("hive_collect"); err != nil {
			return err
		} else if done {
			return e.converted(start, false)
		}
		stalled, err := e.See("hive_make")
		if err != nil {
			return err
		}
		bag := e.Bag()
		e.reportBag(bag)
		if !stalled {
			idle = 0
		}
		switch {
		case stalled:
			if idle++; idle >= 2 {
				e.Log.Printf("honey making stopped at %.0f%%, starting it again", bag*100)
				if err := e.Tap("e"); err != nil {
					return err
				}
				idle = 0
			}
			empty = 0
		case bag >= 0 && bag < 0.01:
			if empty++; empty >= 3 {
				return e.converted(start, true)
			}
		default:
			empty = 0
		}
	}
	return fmt.Errorf("bag still not empty after converting for %s (reads %.0f%%)", maxConvert, e.Bag()*100)
}

func (e *Engine) converted(start time.Time, balloon bool) error {
	e.Log.Printf("converted the bag in %s", time.Since(start).Round(time.Second))
	if balloon && e.balloonDue() {
		return e.convertBalloon()
	}
	e.report("Finishing converting", false)
	if err := e.Sleep(e.cfg.ConvertWait * 1000); err != nil {
		return err
	}
	e.sampleHoney()
	return nil
}

func (e *Engine) balloonDue() bool {
	switch e.cfg.Balloon {
	case "always":
		return true
	case "every":
		return e.due("balloon")
	}
	return false
}

func (e *Engine) convertBalloon() error {
	e.report("Converting balloon", false)
	start, away := time.Now(), 0
	finish := func(how string) error {
		e.Log.Printf("balloon %s after %s", how, time.Since(start).Round(time.Second))
		e.later("balloon", time.Duration(e.cfg.BalloonEvery*float64(time.Minute)))
		e.sampleHoney()
		return nil
	}
	for time.Since(start) < maxBalloon {
		if err := e.Sleep(1000); err != nil {
			return err
		}
		if err := e.useHotbar("hive"); err != nil {
			return err
		}
		if e.blessed() {
			return finish("converted (Balloon Blessing)")
		}
		if empty, err := e.See("hive_collect"); err != nil {
			return err
		} else if empty {
			return finish("empty")
		}
		stalled, err := e.See("hive_make")
		if err != nil {
			return err
		}
		if stalled {
			if err := e.Tap("e"); err != nil {
				return err
			}
			away = 0
			continue
		}
		if prompt, err := e.See("ekey"); err != nil {
			return err
		} else if prompt {
			away = 0
		} else if away++; away >= 3 {
			e.Log.Print("not at the hive any more, leaving the balloon")
			return nil
		}
	}
	return finish("still converting, giving up")
}

func (e *Engine) bagEmpty() (bool, error) {
	if collect, err := e.See("hive_collect"); err != nil || collect {
		return collect, err
	}
	bag := e.Bag()
	if bag < 0 || bag >= 0.01 {
		return false, nil
	}
	offer, err := e.See("hive_make")
	return !offer, err
}

func (e *Engine) gatherMouse() {
	win.MoveMouse(e.rect.X+e.rect.W/2, e.rect.Y+e.rect.H*3/4)
}
