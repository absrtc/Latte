package engine

import (
	"image"
	"time"

	"latte/internal/win"
)

type bug struct {
	id     string
	name   string
	every  time.Duration
	fields []string
}

var bugRuns = []bug{
	{"spider", "Spider", 30 * time.Minute, []string{"spider"}},
	{"ladybugs", "Ladybugs", 5 * time.Minute, []string{"strawberry", "mushroom", "clover"}},
	{"rhino_beetles", "Rhino Beetles", 5 * time.Minute, []string{"blue_flower", "clover", "bamboo", "pineapple"}},
	{"mantis", "Mantis", 20 * time.Minute, []string{"pineapple", "pine_tree"}},
	{"scorpions", "Scorpions", 20 * time.Minute, []string{"rose"}},
	{"werewolf", "Werewolf", time.Hour, []string{"pumpkin"}},
}

var fieldBees = map[string]int{
	"spider": 5, "bamboo": 5, "strawberry": 5, "pineapple": 10, "stump": 10,
	"cactus": 15, "pumpkin": 15, "pine_tree": 15, "rose": 15, "mountain_top": 25, "pepper": 35, "coconut": 35,
}

func (e *Engine) killBugs() error {
	if e.bugAt == nil {
		e.bugAt = map[string]time.Time{}
	}
	cut := 1 - e.cfg.RespawnCut/100
	for _, b := range bugRuns {
		if !e.cfg.Kill[b.id] {
			continue
		}
		if last, ok := e.bugAt[b.id]; ok && time.Since(last) < time.Duration(float64(b.every)*cut) {
			continue
		}
		e.bugAt[b.id] = time.Now()
		for _, f := range b.fields {
			if e.cfg.HiveBees < fieldBees[f] || !e.exists("paths/hive_to_"+f+".lua") {
				continue
			}
			if err := e.killIn(b, f); err != nil {
				if e.ctx.Err() != nil {
					return ErrStopped
				}
				e.Log.Printf("%s in %s: %v", b.name, fieldName(f), err)
			}
		}
	}
	return nil
}

func (e *Engine) killIn(b bug, field string) error {
	e.report("Travelling to "+fieldName(field), false)
	if err := e.Reset(); err != nil {
		return err
	}
	if err := e.RunScript("paths/hive_to_" + field + ".lua"); err != nil {
		return err
	}
	if err := e.Camera("up", 4); err != nil {
		return err
	}
	defer e.Camera("down", 4)
	found := false
	for i := 0; i < 20 && !found; i++ {
		found = e.healthBars() > 0
		if err := e.Sleep(150); err != nil {
			return err
		}
	}
	if !found {
		e.Log.Printf("no %s in %s", b.name, fieldName(field))
		return nil
	}
	e.report("Killing "+b.name, false)
	win.MouseDown()
	defer win.MouseUp()
	clear := 0
	for start := time.Now(); time.Since(start) < 45*time.Second && clear < 20; {
		if e.healthBars() > 0 {
			clear = 0
		} else {
			clear++
		}
		if err := e.Sleep(100); err != nil {
			return err
		}
	}
	e.Log.Printf("killed %s in %s", b.name, fieldName(field))
	if !e.cfg.KillLoot {
		return nil
	}
	e.report("Looting "+b.name, false)
	if err := e.Walk(3, "right"); err != nil {
		return err
	}
	for range 3 {
		for _, w := range [][2]any{{9.0, "fwd"}, {1.5, "left"}, {9.0, "back"}, {1.5, "left"}} {
			if err := e.Walk(w[0].(float64), w[1].(string)); err != nil {
				return err
			}
		}
	}
	return e.Walk(6, "back")
}

func (e *Engine) healthBars() int {
	img, err := e.Capture()
	if err != nil {
		return 0
	}
	return countBars(img)
}

func countBars(img *image.RGBA) int {
	b := img.Bounds()
	is := func(x, y int) bool {
		i := img.PixOffset(x, y)
		p := img.Pix[i : i+3 : i+3]
		return (p[0] == 0x1f && p[1] == 0xe7 && p[2] == 0x44) || (p[0] == 0x6b && p[1] == 0x13 && p[2] == 0x1a)
	}
	bars := 0
	for y := b.Min.Y; y < b.Max.Y-3; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !is(x, y) || !is(x, y+1) || !is(x, y+2) || !is(x, y+3) {
				continue
			}
			if y > b.Min.Y && is(x, y-1) {
				continue
			}
			if x > b.Min.X && is(x-1, y) {
				continue
			}
			bars++
		}
	}
	return bars
}
