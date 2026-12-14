package engine

import (
	"encoding/json"
	"os"
	"time"
)

const stateFile = "latte-state.json"

func (e *Engine) loadState() {
	if e.timers != nil {
		return
	}
	e.timers = map[string]time.Time{}
	if b, err := os.ReadFile(stateFile); err == nil {
		json.Unmarshal(b, &e.timers)
	}
	e.publishTimers()
}

func (e *Engine) publishTimers() {
	due := make(map[string]time.Time, len(e.timers))
	for k, v := range e.timers {
		due[k] = v
	}
	e.changeStats(func(s *Stats) { s.Due = due })
}

func (e *Engine) due(key string) bool {
	e.loadState()
	return !time.Now().Before(e.timers[key])
}

func (e *Engine) later(key string, d time.Duration) {
	e.loadState()
	e.timers[key] = time.Now().Add(d)
	if b, err := json.MarshalIndent(e.timers, "", "  "); err == nil {
		os.WriteFile(stateFile, b, 0o644)
	}
	e.publishTimers()
}
