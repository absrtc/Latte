package engine

import (
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"latte/internal/win"
)

const ShotsDir = "ai_shots"

var unsafeName = regexp.MustCompile(`[^a-z0-9]+`)

func (e *Engine) RecordShots(every time.Duration) {
	dir := filepath.Join(ShotsDir, time.Now().Format("2006-01-02"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		e.Log.Printf("can't save AI screenshots: %v", err)
		return
	}
	e.Log.Printf("saving a screenshot every %s to %s", every, dir)
	saved := 0
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-e.ctx.Done():
			if saved > 0 {
				e.Log.Printf("saved %d AI screenshots", saved)
			}
			return
		case <-tick.C:
		}
		e.mu.Lock()
		w, rect, status := e.win, e.rect, e.status
		e.mu.Unlock()
		if e.Paused() || rect.W == 0 || !w.Focused() {
			continue
		}
		img, err := win.Capture(rect)
		if err != nil {
			continue
		}
		label := strings.Trim(unsafeName.ReplaceAllString(strings.ToLower(status), "_"), "_")
		if label == "" {
			label = "running"
		}
		stamp := strings.Replace(time.Now().Format("150405.000"), ".", "-", 1)
		f, err := os.Create(filepath.Join(dir, stamp+"_"+label+".jpg"))
		if err != nil {
			continue
		}
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
		f.Close()
		if err == nil {
			saved++
		}
	}
}

func (e *Engine) ShotEvery() time.Duration {
	if !e.cfg.AIShots {
		return 0
	}
	return time.Duration(e.cfg.AIShotEvery * float64(time.Second))
}
