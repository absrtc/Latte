package engine

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"log"
	"strings"
	"sync"
	"time"

	"latte/internal/config"
	"latte/internal/vision"
	"latte/internal/win"
)

var (
	ErrStopped = errors.New("stopped")
	ErrFocus   = errors.New("Roblox isn't the active window, stopped so keys don't go elsewhere")
)

type Engine struct {
	cfg   config.Config
	fsys  fs.FS
	tpl   map[string]*vision.Template
	buffs map[string]*vision.Template

	pause         pauser
	pausedFor     time.Duration
	preferredSlot int
	lastBuffs     Buffs
	held          buffMemo
	rot           rotation
	pos           [2]float64
	status        string
	gathering     bool
	bag           float64
	retreat       float64
	yaw           int
	hotbarUsed    map[int]time.Time
	timers        map[string]time.Time
	bugAt         map[string]time.Time
	invertFB      bool
	invertLR      bool
	ctx           context.Context
	win           win.Window
	rect          win.Rect
	Log           *log.Logger
	OnProgress    func(Progress)
	OnStats       func(Stats)
	OnProblem     func(text string, shot []byte)
	stats         Stats

	mu sync.Mutex
}

func New(ctx context.Context, cfg config.Config, fsys fs.FS, logger *log.Logger) (*Engine, error) {
	tpl, err := vision.Load(fsys, "assets/templates")
	if err != nil {
		return nil, fmt.Errorf("loading templates: %w", err)
	}
	buffs, err := loadBuffs(fsys)
	if err != nil {
		return nil, fmt.Errorf("loading buff templates: %w", err)
	}
	e := &Engine{cfg: cfg, fsys: fsys, tpl: tpl, buffs: buffs, ctx: ctx, Log: logger, preferredSlot: cfg.HiveSlot, bag: -1, stats: Stats{Started: time.Now(), Fields: map[string]float64{}}}
	e.pause.init()
	e.rot.warned = map[string]bool{}
	return e, nil
}

func (e *Engine) Attach() error {
	w, err := win.FindRoblox()
	if err != nil {
		return err
	}
	if !w.Activate() {
		return ErrFocus
	}
	r, err := w.ClientRect()
	if err != nil {
		return err
	}
	e.mu.Lock()
	e.win, e.rect = w, r
	e.mu.Unlock()
	return nil
}

func (e *Engine) Sleep(ms float64) error {
	deadline := time.Now().Add(time.Duration(ms * float64(time.Millisecond)))
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil
		}
		t := time.NewTimer(left)
		select {
		case <-e.ctx.Done():
			t.Stop()
			return ErrStopped
		case <-t.C:
			return nil
		case <-e.pause.requested():
			t.Stop()
			waited, err := e.waitPaused()
			if err != nil {
				return err
			}
			deadline = deadline.Add(waited)
		}
	}
}

func (e *Engine) now() time.Time {
	return time.Now().Add(-e.pausedFor)
}

func (e *Engine) waitPaused() (time.Duration, error) {
	start := time.Now()
	held, mouse := win.Held()
	win.ReleaseAll()
	e.Log.Print("paused")
	select {
	case <-e.ctx.Done():
		return 0, ErrStopped
	case <-e.pause.resumed():
	}
	if err := e.Attach(); err != nil {
		return 0, err
	}
	for _, k := range held {
		win.KeyDown(k)
	}
	if mouse {
		win.MouseDown()
	}
	waited := time.Since(start)
	e.pausedFor += waited
	e.Log.Print("resumed")
	return waited, nil
}

func (e *Engine) Pause()       { e.pause.set(true) }
func (e *Engine) Resume()      { e.pause.set(false) }
func (e *Engine) Paused() bool { return e.pause.get() }

type pauser struct {
	mu     sync.Mutex
	on     bool
	req    chan struct{}
	resume chan struct{}
}

func (p *pauser) init() {
	p.req, p.resume = make(chan struct{}), make(chan struct{})
	close(p.resume)
}

func (p *pauser) set(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if on == p.on {
		return
	}
	p.on = on
	if on {
		close(p.req)
		p.resume = make(chan struct{})
	} else {
		close(p.resume)
		p.req = make(chan struct{})
	}
}

func (p *pauser) get() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.on
}

func (p *pauser) requested() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.req
}

func (p *pauser) resumed() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.resume
}

func (e *Engine) promptArea() win.Rect {
	w := min(700, e.rect.W)
	return win.Rect{X: e.rect.X + (e.rect.W-w)/2, Y: e.rect.Y, W: w, H: min(260, e.rect.H/3)}
}

func (e *Engine) Capture() (*image.RGBA, error) {
	return win.Capture(e.rect)
}

func (e *Engine) See(name string) (bool, error) {
	var group []*vision.Template
	for n, t := range e.tpl {
		if n == name || strings.HasPrefix(n, name+"_") {
			group = append(group, t)
		}
	}
	if len(group) == 0 {
		return false, fmt.Errorf("missing template assets/templates/%s.png", name)
	}
	img, err := win.Capture(e.promptArea())
	if err != nil {
		return false, err
	}
	for _, t := range group {
		if _, ok := vision.Find(img, t); ok {
			return true, nil
		}
	}
	return false, nil
}

func (e *Engine) waitAny(timeoutMs float64, names ...string) (string, error) {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for {
		for _, n := range names {
			seen, err := e.See(n)
			if err != nil {
				return "", err
			}
			if seen {
				return n, nil
			}
		}
		if time.Now().After(deadline) {
			return "", nil
		}
		if err := e.Sleep(100); err != nil {
			return "", err
		}
	}
}

func (e *Engine) WaitFor(name string, want bool, timeoutMs float64) (bool, error) {
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	for {
		seen, err := e.See(name)
		if err != nil {
			return false, err
		}
		if seen == want {
			return true, nil
		}
		if time.Now().After(deadline) {
			return false, nil
		}
		if err := e.Sleep(100); err != nil {
			return false, err
		}
	}
}

func (e *Engine) parkMouse() {
	win.MoveMouse(e.rect.X+350, e.rect.Y+100)
}
