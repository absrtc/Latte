package engine

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"strings"

	"latte/internal/config"
	"time"
)

const (
	maxEvents  = 30
	maxSamples = 720
)

type Sample struct {
	At    time.Time `json:"at"`
	Honey int64     `json:"honey"`
}

type Event struct {
	At      time.Time `json:"at"`
	Problem bool      `json:"problem"`
	Text    string    `json:"text"`
}

type Stats struct {
	Started    time.Time            `json:"started"`
	HoneyStart int64                `json:"honeyStart"`
	HoneyFrom  time.Time            `json:"honeyFrom"`
	Honey      int64                `json:"honey"`
	HoneyAt    time.Time            `json:"honeyAt"`
	Trips      int                  `json:"trips"`
	Failed     int                  `json:"failed"`
	Rejoins    int                  `json:"rejoins"`
	Fields     map[string]float64   `json:"fields"`
	Status     string               `json:"status"`
	Events     []Event              `json:"events"`
	History    []Sample             `json:"history"`
	Due        map[string]time.Time `json:"due"`
	Paused     float64              `json:"paused"`
}

func (s Stats) HoneyPerHour() float64 {
	h := s.HoneyAt.Sub(s.HoneyFrom).Hours() - s.Paused/3600
	if s.HoneyStart <= 0 || h < 1.0/60 {
		return 0
	}
	return float64(s.Honey-s.HoneyStart) / h
}

func (e *Engine) Stats() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.stats
	s.Status = e.status
	s.Paused = e.pausedFor.Seconds()
	s.Fields = make(map[string]float64, len(e.stats.Fields))
	for k, v := range e.stats.Fields {
		s.Fields[k] = v
	}
	s.Events = append([]Event(nil), e.stats.Events...)
	s.History = append([]Sample(nil), e.stats.History...)
	s.Due = make(map[string]time.Time, len(e.stats.Due))
	for k, v := range e.stats.Due {
		s.Due[k] = v
	}
	return s
}

func (e *Engine) changeStats(f func(s *Stats)) {
	e.mu.Lock()
	if e.stats.Fields == nil {
		e.stats.Fields = map[string]float64{}
	}
	f(&e.stats)
	e.mu.Unlock()
	if e.OnStats != nil {
		e.OnStats(e.Stats())
	}
}

func (e *Engine) addEvent(problem bool, text string) {
	e.changeStats(func(s *Stats) {
		s.Events = append(s.Events, Event{At: time.Now(), Problem: problem, Text: text})
		if n := len(s.Events); n > maxEvents {
			s.Events = s.Events[n-maxEvents:]
		}
	})
}

func (e *Engine) problem(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	e.Log.Print(text)
	e.addEvent(true, text)
	if e.OnProblem != nil {
		e.OnProblem(text, e.Shot())
	}
}

func (e *Engine) sampleHoney() {
	v, ok := e.Honey()
	if !ok {
		return
	}
	now := time.Now()
	e.changeStats(func(s *Stats) {
		switch {
		case s.HoneyStart == 0 || digits(v) > digits(s.Honey):
			s.HoneyStart, s.HoneyFrom, s.History = v, now, nil
		case digits(v) < digits(s.Honey) || v < s.Honey:
			return
		}
		s.Honey, s.HoneyAt = v, now
		s.History = append(s.History, Sample{At: now, Honey: v})
		if n := len(s.History); n > maxSamples {
			s.History = s.History[n-maxSamples:]
		}
	})
}

func digits(v int64) int {
	n := 0
	for ; v > 0; v /= 10 {
		n++
	}
	return n
}

func (e *Engine) Shot() []byte {
	img, err := e.Capture()
	if err != nil {
		return nil
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 75}); err != nil {
		return nil
	}
	return buf.Bytes()
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (e *Engine) Config() config.Config { return e.cfg }
