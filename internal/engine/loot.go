package engine

import (
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"latte/internal/config"
	"latte/internal/win"
)

func (e *Engine) collectLoot() error {
	var names []string
	for name, on := range e.cfg.Loot {
		if on && !config.Seasonal[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		if !e.due("loot_" + name) {
			continue
		}
		e.later("loot_"+name, time.Duration(config.Collectables[name]*float64(time.Hour)))
		if err := e.collect(name); err != nil {
			if e.ctx.Err() != nil {
				return ErrStopped
			}
			e.Log.Printf("%s: %v", lootName(name), err)
		}
	}
	return nil
}

func (e *Engine) collect(name string) error {
	route := "paths/to_" + name + ".lua"
	if _, err := fs.Stat(e.fsys, "scripts/"+route); err != nil {
		if !e.rot.warned[route] {
			e.rot.warned[route] = true
			e.Log.Printf("skipping %s: no route yet (%s)", lootName(name), route)
		}
		return nil
	}
	gumdrops := 0
	if name == "glue_dispenser" {
		if gumdrops = e.hotbarSlot("Gumdrops"); gumdrops == 0 {
			if !e.rot.warned["gumdrops"] {
				e.rot.warned["gumdrops"] = true
				e.Log.Print("skipping Glue dispenser: put Gumdrops on your hotbar in Options so Latte can open the Gummy lair")
			}
			return nil
		}
	}
	tries := 1
	if gumdrops > 0 {
		tries = 2
	}
	for try := 1; try <= tries; try++ {
		e.report("Collecting "+lootName(name), false)
		if err := e.Reset(); err != nil {
			return err
		}
		if err := e.RunScript(route); err != nil {
			return err
		}
		if gumdrops > 0 {
			if err := e.openGummyLair(gumdrops); err != nil {
				return err
			}
		}
		ready, err := e.WaitFor("ekey", true, 2500)
		if err != nil {
			return err
		}
		if ready {
			if err := e.Tap("e"); err != nil {
				return err
			}
			e.Log.Printf("collected %s", lootName(name))
			return e.Sleep(1500)
		}
		if try < tries {
			e.Log.Printf("%s: no E prompt, trying the route again", lootName(name))
		}
	}
	e.Log.Printf("%s: no E prompt, probably on cooldown", lootName(name))
	return nil
}

func lootName(id string) string {
	return strings.ReplaceAll(fieldName(id), "Dispenser", "dispenser")
}

func (e *Engine) hotbarSlot(item string) int {
	for _, h := range e.cfg.Hotbar {
		if strings.EqualFold(h.Name, item) {
			return h.Slot
		}
	}
	return 0
}

func (e *Engine) openGummyLair(slot int) error {
	if err := e.Sleep(300); err != nil {
		return err
	}
	win.MoveMouse(e.rect.X+e.rect.W/2, e.rect.Y+e.rect.H/2)
	if err := e.Tap(strconv.Itoa(slot)); err != nil {
		return err
	}
	e.Log.Print("used Gumdrops on the Gummy lair door")
	if err := e.Sleep(1000); err != nil {
		return err
	}
	if err := e.Walk(6, "fwd"); err != nil {
		return err
	}
	return e.Sleep(500)
}
