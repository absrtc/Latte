package ui

import (
	"encoding/json"
	"os"
	"sync"

	"latte/internal/engine"
	"latte/internal/link"
	"latte/internal/report"
	"latte/internal/win"
)

type remoteState struct {
	mu    sync.Mutex
	hub   *link.Hub
	state string
	stats json.RawMessage
}

type remoteStatus struct {
	Available bool   `json:"available"`
	Connected bool   `json:"connected"`
	User      string `json:"user"`
	Session   uint32 `json:"session"`
	State     string `json:"state"`
}

func (a *app) bindRemote() {
	a.w.Bind("goRemoteStatus", a.remoteStatus)
	a.w.Bind("goRemoteStart", a.remoteStart)
	a.w.Bind("goRemotePause", func() error { return a.remoteSend(link.Msg{Type: "pause"}) })
	a.w.Bind("goRemoteStop", func() error { return a.remoteSend(link.Msg{Type: "stop"}) })

	hub, err := link.Listen(win.ThisSession())
	if err != nil {
		a.logger.Printf("can't talk to Latte in Remote Desktop sessions: %v", err)
		return
	}
	a.remote.state = "Stopped"
	hub.OnChange = func(ag link.Agent, connected bool) {
		if connected {
			a.logger.Printf("Latte in %s's Remote Desktop session is connected", ag.User)
		} else {
			a.logger.Printf("lost Latte in %s's Remote Desktop session", ag.User)
			a.remote.mu.Lock()
			a.remote.state = "Stopped"
			a.remote.mu.Unlock()
		}
		a.remoteEvent()
	}
	hub.OnMsg = func(m link.Msg) {
		switch m.Type {
		case "log":
			a.logger.Print("[Remote] " + m.Line)
		case "state":
			a.remote.mu.Lock()
			was, last := a.remote.state, a.remote.stats
			a.remote.state = m.State
			a.remote.mu.Unlock()
			if m.State == "Stopped" && was != "Stopped" && was != "" && last != nil {
				var s engine.Stats
				if json.Unmarshal(last, &s) == nil {
					go report.AddSession(s, true)
				}
			}
			a.remoteEvent()
		case "progress":
			a.send(map[string]any{"kind": "remote", "progress": json.RawMessage(m.Progress)})
		case "stats":
			a.remote.mu.Lock()
			a.remote.stats = m.Stats
			a.remote.mu.Unlock()
			a.send(map[string]any{"kind": "remote", "stats": json.RawMessage(m.Stats)})
		}
	}
	a.remote.hub = hub
	go hub.Serve()
}

func (a *app) remoteStatus() remoteStatus {
	a.remote.mu.Lock()
	hub, state := a.remote.hub, a.remote.state
	a.remote.mu.Unlock()
	if hub == nil {
		return remoteStatus{State: "Stopped"}
	}
	ag, ok := hub.Agent()
	if !ok {
		state = "Stopped"
	}
	return remoteStatus{Available: true, Connected: ok, User: ag.User, Session: ag.Session, State: state}
}

func (a *app) remoteEvent() {
	a.send(map[string]any{"kind": "remote", "status": a.remoteStatus()})
}

func (a *app) remoteSend(m link.Msg) error {
	a.remote.mu.Lock()
	hub := a.remote.hub
	a.remote.mu.Unlock()
	if hub == nil {
		return os.ErrClosed
	}
	return hub.Send(m)
}

func (a *app) remoteStart() error {
	raw, err := os.ReadFile(a.opts.Config)
	if err != nil {
		return err
	}
	return a.remoteSend(link.Msg{Type: "start", Config: raw})
}

func (a *app) useRemote() bool {
	a.mu.Lock()
	running := a.running
	a.mu.Unlock()
	return !running && a.remoteStatus().Connected
}
