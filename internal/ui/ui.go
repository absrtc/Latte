package ui

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	webview2 "github.com/jchv/go-webview2"

	"latte/frontend"
	"latte/internal/config"
	"latte/internal/engine"
	"latte/internal/link"
	"latte/internal/report"
	"latte/internal/win"
)

type Options struct {
	Config string
	Files  fs.FS
	Out    io.Writer
}

type app struct {
	w      webview2.WebView
	opts   Options
	logger *log.Logger

	mu      sync.Mutex
	eng     *engine.Engine
	cancel  context.CancelFunc
	running bool

	rdp    rdpState
	remote remoteState
	ov     *overlay
}

func Run(opts Options) error {
	runtime.LockOSThread()
	dataDir, _ := os.UserCacheDir()
	framed := win.FramelessFromStart()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(dataDir, "Latte", "webview"),
		WindowOptions: webview2.WindowOptions{Title: "Latte", Width: 760, Height: 456, Center: true, IconId: 1},
	})
	framed()
	if w == nil {
		return errors.New("couldn't open the window: is the Microsoft Edge WebView2 runtime installed?")
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	win.Shadow(hwnd)
	if ico, err := fs.ReadFile(opts.Files, "assets/icon/app.ico"); err == nil {
		win.SetIcon(hwnd, ico)
	}

	a := &app{w: w, opts: opts}
	a.logger = log.New(io.MultiWriter(opts.Out, lineWriter(a.addLog)), "", log.Ldate|log.Ltime)
	w.Bind("goDrag", func() { w.Dispatch(func() { win.DragWindow(hwnd) }) })
	w.Bind("goMinimize", func() { win.Minimize(hwnd) })
	w.Bind("goClose", func() { w.Dispatch(w.Terminate) })
	w.Bind("goTopmost", func(on bool) { win.SetTopmost(hwnd, on) })
	w.Bind("goSettings", a.settings)
	w.Bind("goSaveFields", a.saveFields)
	w.Bind("goSaveOptions", a.saveOptions)
	w.Bind("goTestWebhook", func(link string) {
		go func() {
			err := report.Test(link)
			msg := ""
			if err != nil {
				msg = err.Error()
			}
			a.send(map[string]any{"kind": "webhook", "ok": err == nil, "error": msg})
		}()
	})
	w.Bind("goLastStats", a.lastStats)
	w.Bind("goSessions", report.LoadSessions)
	w.Bind("goResetOverlay", a.resetOverlay)
	w.Bind("goStart", a.startAny)
	w.Bind("goPause", a.pauseAny)
	w.Bind("goStop", a.stopAny)
	a.bindRDP()
	a.bindRemote()
	go a.hotkeys()
	page, err := pageURL(dataDir)
	if err != nil {
		return err
	}
	w.Navigate(page)
	a.openOverlay(dataDir, hwnd, page)
	win.Window(hwnd).Activate()
	w.Run()
	a.stop()
	if a.remote.hub != nil {
		a.remote.hub.Close()
	}
	return nil
}

func (a *app) start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	e, err := a.newEngine(ctx)
	if err != nil {
		cancel()
		a.logger.Print(err)
		return err
	}
	a.eng, a.cancel, a.running = e, cancel, true
	a.setState("Running")
	a.send(map[string]any{"kind": "stats", "stats": e.Stats()})
	finish := report.Session(ctx, e, "", a.logger)
	go func() {
		a.logger.Print("running gather (F1 pauses, F2 stops)")
		if every := e.ShotEvery(); every > 0 {
			go e.RecordShots(every)
		}
		err := e.Run("gather")
		win.ReleaseAll()
		if err != nil && !errors.Is(err, engine.ErrStopped) {
			a.logger.Print(err)
		}
		finish(err)
		a.logger.Print("stopped")
		a.mu.Lock()
		a.running = false
		a.mu.Unlock()
		cancel()
		a.setState("Stopped")
	}()
	return nil
}

func (a *app) newEngine(ctx context.Context) (*engine.Engine, error) {
	cfg, err := config.Load(a.opts.Config)
	if err != nil {
		return nil, err
	}
	e, err := engine.New(ctx, cfg, a.opts.Files, a.logger)
	if err != nil {
		return nil, err
	}
	e.OnProgress = func(p engine.Progress) {
		a.send(map[string]any{"kind": "progress", "progress": p})
	}
	var saver report.Saver
	e.OnStats = func(s engine.Stats) {
		a.send(map[string]any{"kind": "stats", "stats": s})
		saver.Maybe(s)
	}
	return e, nil
}

type settings struct {
	Options  config.Options `json:"options"`
	Fields   []config.Field `json:"fields"`
	Patterns []string       `json:"patterns"`
	Paths    []string       `json:"paths"`
}

func (a *app) settings() (settings, error) {
	cfg, err := config.Load(a.opts.Config)
	if err != nil {
		return settings{}, err
	}
	return settings{
		Options:  cfg.Options(),
		Fields:   append([]config.Field{}, cfg.Fields...),
		Patterns: a.scripts("scripts/patterns"),
		Paths:    a.scripts("scripts/paths"),
	}, nil
}

func (a *app) scripts(dir string) []string {
	entries, _ := fs.ReadDir(a.opts.Files, dir)
	names := []string{}
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".lua"); ok {
			names = append(names, name)
		}
	}
	return names
}

func (a *app) saveFields(fields []config.Field) error {
	if err := config.SaveFields(a.opts.Config, fields); err != nil {
		return err
	}
	a.mu.Lock()
	if a.running {
		a.eng.SetFields(fields)
	}
	a.mu.Unlock()
	go a.pushOverlay()
	return nil
}

func (a *app) saveOptions(o config.Options) error {
	if err := config.SaveOptions(a.opts.Config, o); err != nil {
		return err
	}
	a.setOverlay(o.Overlay, o.Panels)
	go a.pushOverlay()
	return nil
}

func (a *app) togglePause() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.running {
		return
	}
	if a.eng.Paused() {
		a.eng.Resume()
		a.setState("Running")
	} else {
		a.eng.Pause()
		a.setState("Paused")
	}
}

func (a *app) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *app) setState(s string) {
	a.send(map[string]string{"kind": "state", "state": s})
}

func (a *app) addLog(line string) {
	a.send(map[string]string{"kind": "log", "line": line})
}

func (a *app) send(detail any) {
	b, _ := json.Marshal(detail)
	js := `window.dispatchEvent(new CustomEvent("latte", {detail: ` + string(b) + `}))`
	a.w.Dispatch(func() {
		a.w.Eval(js)
		a.evalOverlay(js)
	})
}

func (a *app) hotkeys() {
	keys := map[int]func(){0x70: a.primary, 0x71: func() { a.stopAny() }}
	down := map[int]bool{}
	for {
		for vk, action := range keys {
			pressed := win.Pressed(vk)
			if pressed && !down[vk] {
				action()
			}
			down[vk] = pressed
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func (a *app) primary() {
	a.mu.Lock()
	running := a.running
	a.mu.Unlock()
	switch {
	case running:
		a.togglePause()
	case a.useRemote():
		if a.remoteStatus().State == "Stopped" {
			a.report(a.remoteStart())
		} else {
			a.report(a.remoteSend(link.Msg{Type: "pause"}))
		}
	default:
		a.start()
	}
}

func (a *app) report(err error) {
	if err != nil {
		a.logger.Print(err)
	}
}

func (a *app) startAny() error {
	if a.useRemote() {
		return a.remoteStart()
	}
	return a.start()
}

func (a *app) pauseAny() error {
	if a.useRemote() {
		return a.remoteSend(link.Msg{Type: "pause"})
	}
	a.togglePause()
	return nil
}

func (a *app) stopAny() error {
	if a.useRemote() {
		return a.remoteSend(link.Msg{Type: "stop"})
	}
	a.stop()
	return nil
}

type lineWriter func(string)

func (f lineWriter) Write(p []byte) (int, error) {
	f(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func (a *app) lastStats() *engine.Stats {
	if s, ok := report.LoadStats(); ok {
		return &s
	}
	return nil
}

func pageURL(dataDir string) (string, error) {
	if url := os.Getenv("LATTE_DEV"); url != "" {
		return url, nil
	}
	path := filepath.Join(dataDir, "Latte", "ui", "index.html")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if old, err := os.ReadFile(path); err != nil || string(old) != frontend.Page {
		if err := os.WriteFile(path, []byte(frontend.Page), 0o644); err != nil {
			return "", err
		}
	}
	return "file:///" + filepath.ToSlash(path), nil
}
