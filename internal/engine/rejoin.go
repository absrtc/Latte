package engine

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os/exec"

	"latte/internal/config"
	"latte/internal/win"
)

var errDisconnected = errors.New("disconnected from the game")

type screenState int

const (
	inGame screenState = iota
	disconnected
	loading
	closed
)

func (s screenState) String() string {
	return [...]string{"in game", "disconnected", "loading", "Roblox closed"}[s]
}

func (e *Engine) state() screenState {
	w, err := win.FindRoblox()
	if err != nil {
		return closed
	}
	r, err := w.ClientRect()
	if err != nil {
		return closed
	}
	img, err := win.Capture(r)
	if err != nil {
		return inGame
	}
	return readState(img)
}

func readState(img *image.RGBA) screenState {
	b := img.Bounds()
	if share(img, b, 34, 87, 167, 8) > 0.5 {
		return loading
	}
	mid := image.Rect(b.Min.X+b.Dx()*3/10, b.Min.Y+b.Dy()*3/10, b.Max.X-b.Dx()*3/10, b.Max.Y-b.Dy()*3/10)
	if rowsWithRun(img, mid, 57, 59, 61, 4, 200) >= 30 && rowsWithRun(img, mid, 255, 255, 255, 0, 60) >= 10 {
		return disconnected
	}
	return inGame
}

func rowsWithRun(img *image.RGBA, r image.Rectangle, cr, cg, cb, tol, min int) int {
	rows := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		run := 0
		for x := r.Min.X; x < r.Max.X; x++ {
			pr, pg, pb := pixel(img, x, y)
			if abs(pr-cr) <= tol && abs(pg-cg) <= tol && abs(pb-cb) <= tol {
				if run++; run >= min {
					rows++
					break
				}
			} else {
				run = 0
			}
		}
	}
	return rows
}

func share(img *image.RGBA, r image.Rectangle, cr, cg, cb, tol int) float64 {
	hit, n := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		for x := r.Min.X; x < r.Max.X; x += 2 {
			pr, pg, pb := pixel(img, x, y)
			if abs(pr-cr) <= tol && abs(pg-cg) <= tol && abs(pb-cb) <= tol {
				hit++
			}
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(hit) / float64(n)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (e *Engine) recover() (bool, error) {
	s := e.state()
	if s == loading {
		e.Log.Print("on the loading screen, giving it a minute")
		for i := 0; i < 60 && s == loading; i++ {
			if err := e.Sleep(1000); err != nil {
				return false, err
			}
			s = e.state()
		}
		if s == inGame {
			return true, nil
		}
	}
	if s == inGame {
		return false, nil
	}
	e.changeStats(func(st *Stats) { st.Rejoins++ })
	e.problem("%s, rejoining", capitalize(s.String()))
	for attempt := 1; attempt <= 5; attempt++ {
		err := e.rejoin(e.server(attempt))
		if err == nil {
			return true, nil
		}
		if errors.Is(err, ErrStopped) {
			return false, err
		}
		e.Log.Printf("rejoin attempt %d failed: %v", attempt, err)
	}
	e.problem("Couldn't rejoin after 5 tries")
	return false, errors.New("couldn't rejoin after 5 tries")
}

func (e *Engine) server(attempt int) string {
	var servers []string
	for _, s := range []string{e.cfg.Server, e.cfg.Fallback} {
		if s != "" {
			servers = append(servers, s)
		}
	}
	if len(servers) == 0 || !e.cfg.PrivateOnly {
		servers = append(servers, "")
	}
	return servers[(attempt-1)%len(servers)]
}

func (e *Engine) rejoin(server string) error {
	link, err := config.JoinLink(server)
	if err != nil {
		return err
	}
	win.ReleaseAll()
	exec.Command("taskkill", "/F", "/IM", "RobloxPlayerBeta.exe").Run()
	if err := e.Sleep(3000); err != nil {
		return err
	}
	switch {
	case server == "":
		e.Log.Print("joining a public server")
	case server == e.cfg.Server:
		e.Log.Print("joining your private server")
	default:
		e.Log.Print("joining your fallback server")
	}
	if err := win.Open(link); err != nil {
		return fmt.Errorf("opening the join link: %w", err)
	}
	if err := e.waitFor("Roblox to open", 90, func() bool { _, err := win.FindRoblox(); return err == nil }); err != nil {
		return err
	}
	if err := e.waitFor("the game to load", 180, func() bool {
		if e.Attach() != nil || e.state() != inGame {
			return false
		}
		return e.Bag() >= 0
	}); err != nil {
		return err
	}
	if err := e.Sleep(5000); err != nil {
		return err
	}
	return e.claimHive()
}

func (e *Engine) waitFor(what string, seconds int, done func() bool) error {
	for i := 0; i < seconds; i++ {
		if done() {
			return nil
		}
		if err := e.Sleep(1000); err != nil {
			return err
		}
	}
	return fmt.Errorf("waited %ds for %s", seconds, what)
}

func (e *Engine) claimHive() error {
	const route = "paths/join_to_hive1.lua"
	if _, err := fs.Stat(e.fsys, "scripts/"+route); err != nil {
		return errors.New("no route from the spawn to hive 1 yet: rejoin, then run latte-tools record join_to_hive1 --no-reset")
	}
	if err := e.Attach(); err != nil {
		return err
	}
	if err := e.RunScript(route); err != nil {
		return err
	}
	at := 1
	moveTo := func(slot int) error {
		defer func() { at = slot }()
		if slot > at {
			return e.Walk(hiveGap*float64(slot-at), "left")
		}
		if slot < at {
			return e.Walk(hiveGap*float64(at-slot), "right")
		}
		return nil
	}
	order := []int{e.preferredSlot}
	for slot := 1; slot <= 6; slot++ {
		if slot != e.preferredSlot {
			order = append(order, slot)
		}
	}
	for _, slot := range order {
		if err := moveTo(slot); err != nil {
			return err
		}
		free, err := e.steady("ekey", 1000)
		if err != nil {
			return err
		}
		if !free {
			continue
		}
		if err := e.Tap("e"); err != nil {
			return err
		}
		if ok, err := e.WaitFor("hive", true, 5000); err != nil || !ok {
			return errors.Join(err, fmt.Errorf("pressed E at hive %d but it didn't become mine", slot))
		}
		e.cfg.HiveSlot = slot
		if slot == e.preferredSlot {
			e.Log.Printf("claimed hive slot %d", slot)
		} else {
			e.Log.Printf("claimed hive slot %d (hive %d was taken); using it until Latte restarts", slot, e.preferredSlot)
		}
		return nil
	}
	return errors.New("checked all 6 hives without finding a free one")
}
