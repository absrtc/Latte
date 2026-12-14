package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	webview2 "github.com/jchv/go-webview2"

	"latte/internal/config"
	"latte/internal/win"
)

var panelSize = map[string][2]int{
	"status":  {340, 132},
	"stats":   {300, 156},
	"collect": {260, 250},
}

var panelStart = map[string]overlaySpot{
	"status":  {Right: 16, Top: 64},
	"stats":   {Right: 16, Top: 208},
	"collect": {Right: 16, Top: 376},
}

type panel struct {
	id    string
	w     webview2.WebView
	hwnd  uintptr
	shown bool
	last  win.Rect
}

type overlay struct {
	file   string
	panels []*panel

	mu       sync.Mutex
	on       bool
	enabled  []string
	dragging string
	spots    map[string]overlaySpot
	target   win.Rect
}

type overlaySpot struct {
	Right     int  `json:"right"`
	Top       int  `json:"top"`
	Collapsed bool `json:"collapsed,omitempty"`
}

const collapsedH = 46

func (o *overlay) spot(id string) overlaySpot {
	if s, ok := o.spots[id]; ok {
		return s
	}
	return panelStart[id]
}

func (o *overlay) save() {
	if b, err := json.Marshal(o.spots); err == nil {
		os.WriteFile(o.file, b, 0o644)
	}
}

func (a *app) openOverlay(dataDir string, main uintptr, page string) {
	o := &overlay{file: filepath.Join(dataDir, "Latte", "overlay.json"), spots: map[string]overlaySpot{}}
	if b, err := os.ReadFile(o.file); err == nil {
		json.Unmarshal(b, &o.spots)
	}
	for _, id := range config.OverlayPanels {
		size := panelSize[id]
		ov := webview2.NewWithOptions(webview2.WebViewOptions{
			DataPath:      filepath.Join(dataDir, "Latte", "webview"),
			WindowOptions: webview2.WindowOptions{Title: "Latte " + id, Width: uint(size[0]), Height: uint(size[1])},
		})
		if ov == nil {
			a.logger.Print("couldn't open the overlay")
			continue
		}
		p := &panel{id: id, w: ov, hwnd: uintptr(ov.Window())}
		win.MakeOverlay(p.hwnd)
		a.bindPanel(o, p, main)
		ov.Init(`window.__latteOverlay = "` + id + `";`)
		ov.Navigate(page)
		o.panels = append(o.panels, p)
	}
	a.ov = o
	if cfg, err := config.Load(a.opts.Config); err == nil {
		o.on, o.enabled = cfg.Overlay, cfg.Panels
	}
	go a.followTarget()
}

func (a *app) bindPanel(o *overlay, p *panel, main uintptr) {
	ov := p.w
	ov.Bind("goSettings", a.settings)
	ov.Bind("goStart", a.startAny)
	ov.Bind("goPause", a.pauseAny)
	ov.Bind("goStop", a.stopAny)
	ov.Bind("goRemoteStatus", a.remoteStatus)
	ov.Bind("goLastStats", a.lastStats)
	ov.Bind("goOverlayMove", func(dx, dy int) {
		o.mu.Lock()
		o.dragging = p.id
		o.mu.Unlock()
		win.MoveWindowBy(p.hwnd, dx, dy)
	})
	ov.Bind("goOverlayDrop", func() {
		x, y := win.WindowPos(p.hwnd)
		o.mu.Lock()
		o.dragging = ""
		if t := o.target; t.W > 0 {
			sp := o.spot(p.id)
			sp.Right, sp.Top = t.X+t.W-(x+p.last.W), y-t.Y
			o.spots[p.id] = sp
		}
		o.save()
		o.mu.Unlock()
	})
	ov.Bind("goOverlayCollapse", func(collapsed bool) {
		o.mu.Lock()
		sp := o.spot(p.id)
		sp.Collapsed = collapsed
		o.spots[p.id] = sp
		o.save()
		o.mu.Unlock()
		if p.shown {
			w, h := panelPixels(p, collapsed)
			win.PlaceWindow(p.hwnd, p.last.X, p.last.Y, w, h)
			p.last.W, p.last.H = w, h
		}
	})
	ov.Bind("goOpenLatte", func() { win.Window(main).Activate() })
	ov.Bind("goOverlayReady", func() { go a.pushOverlay() })
}

func (a *app) setOverlay(on bool, enabled []string) {
	o := a.ov
	if o == nil {
		return
	}
	o.mu.Lock()
	o.on, o.enabled = on, slices.Clone(enabled)
	o.mu.Unlock()
	for _, p := range o.panels {
		if p.shown && (!on || !slices.Contains(enabled, p.id)) {
			p.shown = false
			win.ShowNoActivate(p.hwnd, false)
		}
	}
}

func (a *app) resetOverlay() {
	o := a.ov
	if o == nil {
		return
	}
	o.mu.Lock()
	o.spots = map[string]overlaySpot{}
	for _, p := range o.panels {
		p.last = win.Rect{}
	}
	o.mu.Unlock()
	os.Remove(o.file)
}

func (a *app) overlayTarget() (win.Rect, bool) {
	if a.remoteStatus().Connected {
		if w, ok := win.FindRemoteDesktop(); ok && !w.Minimized() {
			return w.Bounds()
		}
	}
	w, err := win.FindRoblox()
	if err != nil || w.Minimized() {
		return win.Rect{}, false
	}
	r, err := w.ClientRect()
	return r, err == nil
}

func (a *app) followTarget() {
	o := a.ov
	for range time.Tick(300 * time.Millisecond) {
		o.mu.Lock()
		on, enabled, dragging := o.on, slices.Clone(o.enabled), o.dragging
		spots := make(map[string]overlaySpot, len(o.spots))
		for k, v := range o.spots {
			spots[k] = v
		}
		o.mu.Unlock()
		if !on || len(enabled) == 0 {
			continue
		}
		t, ok := a.overlayTarget()
		a.w.Dispatch(func() {
			o.mu.Lock()
			o.target = t
			o.mu.Unlock()
			for _, p := range o.panels {
				want := ok && slices.Contains(enabled, p.id)
				if !want {
					if p.shown {
						win.ShowNoActivate(p.hwnd, false)
						p.shown = false
					}
					continue
				}
				if p.id == dragging {
					continue
				}
				spot, ok := spots[p.id]
				if !ok {
					spot = panelStart[p.id]
				}
				w, h := panelPixels(p, spot.Collapsed)
				x := max(t.X, min(t.X+t.W-w-spot.Right, t.X+t.W-w))
				y := max(t.Y, min(t.Y+spot.Top, t.Y+t.H-h))
				r := win.Rect{X: x, Y: y, W: w, H: h}
				if r != p.last || !p.shown {
					win.PlaceWindow(p.hwnd, x, y, w, h)
					p.last = r
				}
				if !p.shown {
					win.ShowNoActivate(p.hwnd, true)
					p.shown = true
				} else {
					win.KeepOnTop(p.hwnd)
				}
			}
		})
	}
}

func (a *app) pushOverlay() {
	o := a.ov
	if o == nil {
		return
	}
	o.mu.Lock()
	collapsed := map[string]bool{}
	for _, p := range o.panels {
		collapsed[p.id] = o.spot(p.id).Collapsed
	}
	o.mu.Unlock()
	events := []map[string]any{{"kind": "remote", "status": a.remoteStatus()}, {"kind": "overlayCollapsed", "panels": collapsed}}
	if s, err := a.settings(); err == nil {
		events = append(events, map[string]any{"kind": "overlaySettings", "settings": s})
	}
	a.mu.Lock()
	e := a.eng
	a.mu.Unlock()
	if e != nil {
		events = append(events, map[string]any{"kind": "stats", "stats": e.Stats()})
	} else if s := a.lastStats(); s != nil {
		events = append(events, map[string]any{"kind": "stats", "stats": s})
	}
	var js strings.Builder
	for _, ev := range events {
		if b, err := json.Marshal(ev); err == nil {
			js.WriteString(`window.dispatchEvent(new CustomEvent("latte", {detail: ` + string(b) + `}));`)
		}
	}
	script := js.String()
	a.w.Dispatch(func() {
		for _, p := range o.panels {
			p.w.Eval(script)
		}
	})
}

func (a *app) evalOverlay(js string) {
	if a.ov == nil {
		return
	}
	for _, p := range a.ov.panels {
		p.w.Eval(js)
	}
}

func panelPixels(p *panel, collapsed bool) (int, int) {
	scale := win.Scale(p.hwnd)
	size := panelSize[p.id]
	h := size[1]
	if collapsed {
		h = collapsedH
	}
	return int(float64(size[0]) * scale), int(float64(h) * scale)
}
