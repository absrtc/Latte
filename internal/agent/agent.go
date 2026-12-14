package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"latte/internal/config"
	"latte/internal/engine"
	"latte/internal/link"
	"latte/internal/report"
	"latte/internal/win"
)

type agent struct {
	files fs.FS

	mu       sync.Mutex
	conn     *link.Conn
	eng      *engine.Engine
	cancel   context.CancelFunc
	running  bool
	state    string
	progress json.RawMessage
	stats    json.RawMessage
	logger   *log.Logger
}

func Run(files fs.FS) {
	a := &agent{files: files, state: "Stopped"}
	if s, ok := report.LoadStats(); ok {
		a.stats, _ = json.Marshal(s)
	}
	a.logger = log.New(lineWriter(a.log), "", 0)
	for {
		c, err := link.Dial(win.ThisSession(), win.UserName())
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		a.mu.Lock()
		a.conn = c
		state, progress, stats := a.state, a.progress, a.stats
		a.mu.Unlock()
		a.send(link.Msg{Type: "state", State: state})
		if state != "Stopped" && progress != nil {
			a.send(link.Msg{Type: "progress", Progress: progress})
		}
		if stats != nil {
			a.send(link.Msg{Type: "stats", Stats: stats})
		}
		a.serve(c)
		a.mu.Lock()
		a.conn = nil
		a.mu.Unlock()
		c.Close()
		time.Sleep(time.Second)
	}
}

func (a *agent) serve(c *link.Conn) {
	for {
		m, err := c.Read()
		if err != nil {
			return
		}
		switch m.Type {
		case "start":
			if err := a.start(m.Config); err != nil {
				a.logger.Print(err)
			}
		case "pause":
			a.togglePause()
		case "stop":
			a.stop()
		}
	}
}

func (a *agent) send(m link.Msg) {
	a.mu.Lock()
	c := a.conn
	a.mu.Unlock()
	if c != nil {
		c.Send(m)
	}
}

func (a *agent) log(line string) { a.send(link.Msg{Type: "log", Line: line}) }

func (a *agent) setState(s string) {
	a.mu.Lock()
	a.state = s
	a.mu.Unlock()
	a.send(link.Msg{Type: "state", State: s})
}

func configPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "Latte")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "session.yml"), nil
}

func (a *agent) start(raw []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running {
		return nil
	}
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e, err := engine.New(ctx, cfg, a.files, a.logger)
	if err != nil {
		cancel()
		return err
	}
	e.OnProgress = func(p engine.Progress) {
		b, _ := json.Marshal(p)
		a.mu.Lock()
		a.progress = b
		a.mu.Unlock()
		a.send(link.Msg{Type: "progress", Progress: b})
	}
	var saver report.Saver
	e.OnStats = func(s engine.Stats) {
		saver.Maybe(s)
		b, _ := json.Marshal(s)
		a.mu.Lock()
		a.stats = b
		a.mu.Unlock()
		a.send(link.Msg{Type: "stats", Stats: b})
	}
	a.eng, a.cancel, a.running = e, cancel, true
	finish := report.Session(ctx, e, " · Remote Desktop", a.logger)
	go func() {
		a.setState("Running")
		e.OnStats(e.Stats())
		a.logger.Print("running gather")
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

func (a *agent) togglePause() {
	a.mu.Lock()
	if !a.running {
		a.mu.Unlock()
		return
	}
	e := a.eng
	a.mu.Unlock()
	if e.Paused() {
		e.Resume()
		a.setState("Running")
	} else {
		e.Pause()
		a.setState("Paused")
	}
}

func (a *agent) stop() {
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
	for end := time.Now().Add(25 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		a.mu.Lock()
		running := a.running
		a.mu.Unlock()
		if !running {
			break
		}
	}
	a.restart()
}

func (a *agent) restart() {
	exe, err := os.Executable()
	if err != nil {
		a.logger.Printf("can't restart: %v", err)
		return
	}
	exe = filepath.Join(filepath.Dir(exe), "latte.exe")
	cmd := exec.Command(exe, "--agent-restart")
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		a.logger.Printf("can't restart: %v", err)
		return
	}
	a.logger.Print("restarting so the next run uses the latest Latte")
	time.Sleep(300 * time.Millisecond)
	os.Exit(0)
}

type lineWriter func(string)

func (f lineWriter) Write(p []byte) (int, error) {
	f(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}
