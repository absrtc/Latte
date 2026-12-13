package engine

import (
	"strconv"
	"time"
)

func (e *Engine) useHotbar(moment string) error {
	if e.hotbarUsed == nil {
		e.hotbarUsed = map[int]time.Time{}
	}
	for _, h := range e.cfg.Hotbar {
		if h.Use == "off" || (h.Use != "always" && h.Use != moment) {
			continue
		}
		if e.cfg.Sprinkler != "none" && h.Slot == e.cfg.SprinklerKey {
			continue
		}
		last, used := e.hotbarUsed[h.Slot]
		if used && e.now().Sub(last) < time.Duration(h.Every*float64(time.Minute)) {
			continue
		}
		if err := e.Tap(strconv.Itoa(h.Slot)); err != nil {
			return err
		}
		e.hotbarUsed[h.Slot] = e.now()
		name := h.Name
		if name == "" {
			name = "slot " + strconv.Itoa(h.Slot)
		}
		e.Log.Printf("used %s", name)
		if err := e.Sleep(150); err != nil {
			return err
		}
	}
	return nil
}
