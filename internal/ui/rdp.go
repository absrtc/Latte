package ui

import (
	"errors"
	"os/exec"
	"sync"
	"time"

	"latte/internal/config"
	"latte/internal/rdp"
	"latte/internal/win"
)

type rdpState struct {
	mu       sync.Mutex
	window   *exec.Cmd
	busy     bool
	last     *rdp.Status
	checking bool
}

type rdpStatus struct {
	rdp.Status
	Window bool `json:"window"`
	Busy   bool `json:"busy"`
}

func (a *app) bindRDP() {
	a.w.Bind("goRdpStatus", a.rdpStatus)
	a.w.Bind("goRdpConnect", a.rdpConnect)
	a.w.Bind("goRdpEnd", a.rdpEnd)
	a.w.Bind("goRdpSetup", a.rdpSetup)
	a.w.Bind("goRdpRemove", a.rdpRemove)
	a.w.Bind("goRestart", rdp.Restart)
}

func (a *app) rdpAccount() string {
	cfg, err := config.Load(a.opts.Config)
	if err != nil {
		return ""
	}
	return cfg.RDPAccount
}

func (a *app) saveRDPAccount(account string) error {
	cfg, err := config.Load(a.opts.Config)
	if err != nil {
		return err
	}
	o := cfg.Options()
	o.RDPAccount = account
	return a.saveOptions(o)
}

func (a *app) rdpStatus() rdpStatus {
	a.rdp.mu.Lock()
	window, busy, last := a.rdp.window != nil, a.rdp.busy, a.rdp.last
	start := last != nil && !a.rdp.checking
	if start {
		a.rdp.checking = true
	}
	a.rdp.mu.Unlock()
	if last == nil {
		s := a.checkRDP()
		last = &s
	} else if start {
		go a.checkRDP()
	}
	return rdpStatus{Status: *last, Window: window, Busy: busy}
}

func (a *app) checkRDP() rdp.Status {
	s := rdp.Check(a.rdpAccount())
	a.rdp.mu.Lock()
	a.rdp.last, a.rdp.checking = &s, false
	a.rdp.mu.Unlock()
	return s
}

func (a *app) rdpEvent(event string, detail map[string]any) {
	if detail == nil {
		detail = map[string]any{}
	}
	detail["kind"], detail["event"] = "rdp", event
	a.send(detail)
}

func (a *app) claim() error {
	a.rdp.mu.Lock()
	defer a.rdp.mu.Unlock()
	if a.rdp.busy {
		return errors.New("Latte is already doing something with Remote Desktop")
	}
	a.rdp.busy = true
	return nil
}

func (a *app) release() {
	a.rdp.mu.Lock()
	a.rdp.busy = false
	a.rdp.mu.Unlock()
}

func (a *app) rdpConnect(account, password string) error {
	account = rdp.Account(account)
	if s, ok := rdp.FindSession(account); ok && s.Active {
		a.rdp.mu.Lock()
		open := a.rdp.window != nil
		a.rdp.mu.Unlock()
		if open {
			return errors.New("the macro account's Remote Desktop is already open")
		}
	}
	if err := a.claim(); err != nil {
		return err
	}
	cmd, err := rdp.Connect(account, password)
	if err != nil {
		a.release()
		return err
	}
	if err := a.saveRDPAccount(account); err != nil {
		a.logger.Printf("couldn't save the Remote Desktop account: %v", err)
	}
	a.logger.Printf("opening Remote Desktop for %s", account)
	a.rdp.mu.Lock()
	a.rdp.window = cmd
	a.rdp.mu.Unlock()
	closed := make(chan struct{})
	go func() {
		cmd.Wait()
		close(closed)
		a.rdp.mu.Lock()
		if a.rdp.window == cmd {
			a.rdp.window = nil
		}
		a.rdp.mu.Unlock()
	}()
	go func() {
		defer a.release()
		deadline := time.After(45 * time.Second)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-closed:
				if s, ok := rdp.FindSession(account); ok && s.Active {
					a.rdpEvent("closed", nil)
					return
				}
				a.logger.Print("Remote Desktop closed before the session started")
				a.rdpEvent("failed", map[string]any{"reason": "closed"})
				return
			case <-deadline:
				a.logger.Print("Remote Desktop didn't sign in within 45 seconds")
				a.rdpEvent("failed", map[string]any{"reason": "timeout"})
				a.watchWindow(account, closed)
				return
			case <-tick.C:
				if s, ok := rdp.FindSession(account); ok && s.Active {
					a.logger.Printf("Remote Desktop session %d is running", s.ID)
					a.rdpEvent("connected", nil)
					a.watchWindow(account, closed)
					return
				}
			}
		}
	}()
	return nil
}

func (a *app) watchWindow(account string, closed chan struct{}) {
	go func() {
		<-closed
		if _, ok := rdp.FindSession(account); ok {
			a.logger.Print("the Remote Desktop window was closed; the session is still signed in but Roblox stops drawing")
			a.rdpEvent("closed", nil)
		}
	}()
}

func (a *app) rdpEnd() error {
	account := a.rdpAccount()
	if _, ok := rdp.FindSession(rdp.Account(account)); !ok {
		return errors.New("the macro account isn't signed in")
	}
	if err := a.claim(); err != nil {
		return err
	}
	go func() {
		defer a.release()
		if err := rdp.End(account); err != nil {
			a.logger.Printf("couldn't end the Remote Desktop session: %v", err)
			a.rdpEvent("endFailed", map[string]any{"error": err.Error(), "declined": errors.Is(err, win.ErrDeclined)})
			return
		}
		a.logger.Print("signed the macro account out")
		a.rdpEvent("ended", nil)
	}()
	return nil
}

func (a *app) rdpSetup(req rdp.Request) error {
	if err := a.claim(); err != nil {
		return err
	}
	go func() {
		defer a.release()
		a.logger.Printf("setting up Remote Desktop for %s", rdp.Account(req.Account))
		reboot, err := rdp.Setup(req, func(s rdp.Step) { a.rdpEvent("step", map[string]any{"step": s}) })
		if err != nil {
			a.logger.Printf("Remote Desktop setup failed: %v", err)
			detail := map[string]any{"error": err.Error(), "declined": errors.Is(err, win.ErrDeclined)}
			var se *rdp.StepError
			if errors.As(err, &se) {
				detail["step"] = se.Step.Step
			}
			a.rdpEvent("setupFailed", detail)
			return
		}
		if err := a.saveRDPAccount(rdp.Account(req.Account)); err != nil {
			a.logger.Printf("couldn't save the Remote Desktop account: %v", err)
		}
		if req.Password != "" {
			if err := win.SaveRDPLogin(rdp.Host, rdp.Account(req.Account), req.Password); err != nil {
				a.logger.Print(err)
			}
		}
		a.logger.Print("Remote Desktop setup finished")
		a.rdpEvent("setupDone", map[string]any{"reboot": reboot})
	}()
	return nil
}

func (a *app) rdpRemove() error {
	if err := a.claim(); err != nil {
		return err
	}
	go func() {
		defer a.release()
		if _, err := rdp.Remove(func(s rdp.Step) { a.rdpEvent("step", map[string]any{"step": s}) }); err != nil {
			a.logger.Printf("removing TermWrap failed: %v", err)
			a.rdpEvent("removeFailed", map[string]any{"error": err.Error(), "declined": errors.Is(err, win.ErrDeclined)})
			return
		}
		a.logger.Print("TermWrap removed; restart to finish")
		a.rdpEvent("removed", nil)
	}()
	return nil
}
