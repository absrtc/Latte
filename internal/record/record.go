package record

import (
	"context"
	"time"

	"latte/internal/win"
)

type Event struct {
	Key  string
	Down bool
	At   time.Duration
}

var watched = map[string]int{
	"fwd": 0x57, "left": 0x41, "back": 0x53, "right": 0x44,
	"space": 0x20, "e": 0x45,
	"cam_left": 0xBC, "cam_right": 0xBE, "cam_up": 0x21, "cam_down": 0x22,
	"zoom_in": 0x49, "zoom_out": 0x4F,
	"land": 0x73,
}

func Record(ctx context.Context) []Event {
	var events []Event
	state := map[string]bool{}
	start := time.Now()
	for ctx.Err() == nil {
		for name, vk := range watched {
			if down := win.Pressed(vk); down != state[name] {
				state[name] = down
				events = append(events, Event{name, down, time.Since(start)})
			}
		}
		time.Sleep(4 * time.Millisecond)
	}
	for name, down := range state {
		if down {
			events = append(events, Event{name, false, time.Since(start)})
		}
	}
	return events
}
