package engine

import (
	"io/fs"
	"sort"
	"strings"
	"time"

	"latte/internal/config"
)

func (e *Engine) collectLoot() error {
	if e.lootAt == nil {
		e.lootAt = map[string]time.Time{}
	}
	var names []string
	for name, on := range e.cfg.Loot {
		if on && !config.Seasonal[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		cooldown := time.Duration(config.Collectables[name] * float64(time.Hour))
		if last, ok := e.lootAt[name]; ok && time.Since(last) < cooldown {
			continue
		}
		e.lootAt[name] = time.Now()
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
	e.report("Collecting "+lootName(name), false)
	if err := e.Reset(); err != nil {
		return err
	}
	if err := e.RunScript(route); err != nil {
		return err
	}
	ready, err := e.WaitFor("ekey", true, 2500)
	if err != nil {
		return err
	}
	if !ready {
		e.Log.Printf("%s: no E prompt, probably on cooldown", lootName(name))
		return nil
	}
	if err := e.Tap("e"); err != nil {
		return err
	}
	e.Log.Printf("collected %s", lootName(name))
	return e.Sleep(1500)
}

func lootName(id string) string {
	return strings.ReplaceAll(fieldName(id), "Dispenser", "dispenser")
}
