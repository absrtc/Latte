package record

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

var moveKeys = []string{"fwd", "back", "left", "right"}

type op struct {
	kind string
	keys []string
	held []string
	n    float64
}

func ToLua(events []Event, speed float64, slot int, timed bool) string {
	sort.SliceStable(events, func(i, j int) bool { return events[i].At < events[j].At })
	var ops []op
	held := map[string]bool{}
	var last time.Duration
	for _, ev := range events {
		if ev.Key == "land" {
			if ev.Down {
				timed = false
			}
			continue
		}
		camera := strings.HasPrefix(ev.Key, "cam_") || strings.HasPrefix(ev.Key, "zoom_")
		if camera && !ev.Down {
			continue
		}
		if gap := ev.At - last; gap >= 15*time.Millisecond {
			ops = append(ops, pause(gap, held, speed, timed))
			last = ev.At
		}
		switch {
		case strings.HasPrefix(ev.Key, "cam_") && ev.Down:
			ops = append(ops, op{kind: "rotate", keys: []string{strings.TrimPrefix(ev.Key, "cam_")}, n: 1})
		case strings.HasPrefix(ev.Key, "zoom_") && ev.Down:
			ops = append(ops, op{kind: "zoom", keys: []string{strings.TrimPrefix(ev.Key, "zoom_")}, n: 1})
		case ev.Down:
			held[ev.Key] = true
			ops = append(ops, op{kind: "hold", keys: []string{ev.Key}})
		default:
			delete(held, ev.Key)
			ops = append(ops, op{kind: "release", keys: []string{ev.Key}})
		}
	}
	for len(ops) > 0 && ops[0].kind == "sleep" {
		ops = ops[1:]
	}
	return render(simplify(ops), slot)
}

func pause(gap time.Duration, held map[string]bool, speed float64, timed bool) op {
	for _, k := range moveKeys {
		if timed {
			break
		}
		if held[k] {
			var keys []string
			for h := range held {
				keys = append(keys, h)
			}
			return op{kind: "move", held: keys, n: gap.Seconds() * speed / 4}
		}
	}
	return op{kind: "sleep", n: float64(gap.Milliseconds())}
}

func simplify(ops []op) []op {
	var out []op
	for _, o := range ops {
		if n := len(out); n > 0 && out[n-1].kind == o.kind && (o.kind == "hold" || o.kind == "release") {
			out[n-1].keys = append(out[n-1].keys, o.keys...)
			continue
		}
		if n := len(out); n > 0 && (o.kind == "rotate" || o.kind == "zoom") {
			prev := n - 1
			if out[prev].kind == "sleep" && out[prev].n < 300 && n > 1 {
				prev = n - 2
			}
			if out[prev].kind == o.kind && out[prev].keys[0] == o.keys[0] {
				out[prev].n++
				out = out[:prev+1]
				continue
			}
		}
		out = append(out, o)
	}
	var merged []op
	for i := 0; i < len(out); i++ {
		if i+2 < len(out) && out[i].kind == "hold" && out[i+2].kind == "release" && sameKeys(out[i].keys, out[i+2].keys) {
			switch mid := out[i+1]; {
			case mid.kind == "move" && sameKeys(mid.held, out[i].keys):
				merged = append(merged, op{kind: "walk", keys: out[i].keys, n: mid.n})
				i += 2
				continue
			case mid.kind == "sleep" && mid.n < 250 && len(out[i].keys) == 1:
				merged = append(merged, op{kind: "tap", keys: out[i].keys})
				i += 2
				continue
			}
		}
		merged = append(merged, out[i])
	}
	return merged
}

func sameKeys(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func render(ops []op, slot int) string {
	var b strings.Builder
	if slot != 0 {
		fmt.Fprintf(&b, "from_slot(%d)\n", slot)
	}
	for _, o := range ops {
		switch o.kind {
		case "walk":
			fmt.Fprintf(&b, "walk(%.2f, %s)\n", o.n, quote(o.keys))
		case "move":
			fmt.Fprintf(&b, "move(%.2f)\n", o.n)
		case "sleep":
			fmt.Fprintf(&b, "sleep(%.0f)\n", o.n)
		case "tap":
			fmt.Fprintf(&b, "tap(%s)\n", quote(o.keys))
		case "rotate", "zoom":
			fmt.Fprintf(&b, "%s(%s, %.0f)\n", o.kind, quote(o.keys), o.n)
		default:
			fmt.Fprintf(&b, "%s(%s)\n", o.kind, quote(o.keys))
		}
	}
	return b.String()
}

func quote(keys []string) string {
	q := make([]string, len(keys))
	for i, k := range keys {
		q[i] = fmt.Sprintf("%q", k)
	}
	return strings.Join(q, ", ")
}
