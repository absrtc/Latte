package engine

import (
	"errors"
	"io/fs"
	"math"
	"strings"
	"time"

	"latte/internal/config"
)

type Progress struct {
	Status    string  `json:"status"`
	Index     int     `json:"index"`
	Spent     float64 `json:"spent"`
	Gathering bool    `json:"gathering"`
	Bag       float64 `json:"bag"`
}

type rotation struct {
	index  int
	spent  time.Duration
	warned map[string]bool
}

func (e *Engine) SetFields(fields []config.Field) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.Fields = append([]config.Field(nil), fields...)
}

func (e *Engine) fields() []config.Field {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cfg.Fields
}

func (e *Engine) report(status string, gathering bool) {
	e.mu.Lock()
	e.status, e.gathering = status, gathering
	bag := e.bag
	e.mu.Unlock()
	if e.OnProgress != nil {
		e.OnProgress(Progress{Status: status, Index: e.rot.index, Spent: e.rot.spent.Seconds(), Gathering: gathering, Bag: bag})
	}
}

func (e *Engine) reportBag(bag float64) {
	if bag < 0 {
		return
	}
	e.mu.Lock()
	changed := math.Abs(bag-e.bag) >= 0.01
	e.bag = bag
	status, gathering := e.status, e.gathering
	e.mu.Unlock()
	if changed {
		e.report(status, gathering)
	}
}

func (e *Engine) nextField() (config.Field, error) {
	fields := e.fields()
	n := len(fields)
	if n == 0 {
		return config.Field{}, errors.New("no fields to gather in: add one in the Gather tab")
	}
	r := &e.rot
	if r.index >= n {
		r.index, r.spent = 0, 0
	}
	problem := ""
	for tries := 0; tries < 2*n; tries++ {
		f := fields[r.index]
		if f.Minutes > 0 && r.spent >= fieldTime(f) {
			e.Log.Printf("done with %s for this rotation", fieldName(f.Field))
			r.index, r.spent = (r.index+1)%n, 0
			continue
		}
		if problem = e.missing(f); problem == "" {
			return f, nil
		}
		if !r.warned[problem] {
			r.warned[problem] = true
			e.Log.Printf("skipping %s: %s", fieldName(f.Field), problem)
		}
		r.index, r.spent = (r.index+1)%n, 0
	}
	return config.Field{}, errors.New("none of the fields can be gathered in: " + problem)
}

func (e *Engine) missing(f config.Field) string {
	switch {
	case !e.exists("paths/hive_to_" + f.Field + ".lua"):
		return "no route there yet (latte-tools record hive_to_" + f.Field + ")"
	case !e.exists("paths/" + f.Field + "_to_hive.lua"):
		return "no route back yet (stand in the field, latte-tools record " + f.Field + "_to_hive --no-reset)"
	case !e.exists("patterns/" + f.Pattern + ".lua"):
		return "no pattern called " + f.Pattern
	}
	return ""
}

func (e *Engine) exists(script string) bool {
	_, err := fs.Stat(e.fsys, "scripts/"+script)
	return err == nil
}

func fieldTime(f config.Field) time.Duration {
	return time.Duration(f.Minutes * float64(time.Minute))
}

func fieldName(id string) string {
	words := strings.Fields(strings.ReplaceAll(id, "_", " "))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
