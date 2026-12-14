package report

import (
	"context"
	"errors"
	"log"
	"strings"

	"latte/internal/engine"
)

func Session(ctx context.Context, e *engine.Engine, where string, logger *log.Logger) func(error) {
	cfg := e.Config()
	r := New(cfg, where, logger)
	local := where == ""
	if r == nil {
		return func(error) {
			s := e.Stats()
			SaveStats(s)
			if local {
				AddSession(s, false)
			}
		}
	}
	e.OnProblem = r.Problem
	var names []string
	for _, f := range cfg.Fields {
		names = append(names, title(f.Field)+" ("+title(f.Pattern)+")")
	}
	r.Started(names)
	go r.Hourly(ctx, func() (engine.Stats, []byte) { return e.Stats(), e.Shot() })
	return func(err error) {
		reason := "Stopped by you."
		switch {
		case err == nil || errors.Is(err, engine.ErrStopped):
		case errors.Is(err, engine.ErrFocus):
			reason = "Stopped because Roblox stopped being the active window."
		default:
			reason = "Stopped on its own: " + err.Error()
		}
		s := e.Stats()
		SaveStats(s)
		if local {
			AddSession(s, false)
		}
		r.Stopped(reason, s, e.Shot())
	}
}

func title(id string) string {
	words := strings.Fields(strings.ReplaceAll(id, "_", " "))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
