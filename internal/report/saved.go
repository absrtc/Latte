package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"latte/internal/engine"
)

func statsFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Latte", "last-session.json")
}

func LoadStats() (engine.Stats, bool) {
	var s engine.Stats
	b, err := os.ReadFile(statsFile())
	if err != nil || json.Unmarshal(b, &s) != nil || s.Started.IsZero() {
		return s, false
	}
	return s, true
}

func SaveStats(s engine.Stats) {
	path := statsFile()
	if path == "" {
		return
	}
	b, err := json.Marshal(s)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, path)
	}
}

type Saver struct {
	mu   sync.Mutex
	last time.Time
}

func (sv *Saver) Maybe(s engine.Stats) {
	sv.mu.Lock()
	due := time.Since(sv.last) >= 30*time.Second
	if due {
		sv.last = time.Now()
	}
	sv.mu.Unlock()
	if due {
		SaveStats(s)
	}
}

const maxSessions = 100

type Record struct {
	engine.Stats
	Ended  time.Time `json:"ended"`
	Remote bool      `json:"remote"`
}

var sessionsMu sync.Mutex

func sessionsFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Latte", "sessions.json")
}

func LoadSessions() []Record {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	var out []Record
	if b, err := os.ReadFile(sessionsFile()); err == nil {
		json.Unmarshal(b, &out)
	}
	return out
}

func AddSession(s engine.Stats, remote bool) {
	if s.Started.IsZero() || (s.Trips == 0 && s.Honey == 0) {
		return
	}
	h := s.History
	if n := len(h); n > 120 {
		thin := make([]engine.Sample, 0, 121)
		for i := 0; i < n; i += n / 120 {
			thin = append(thin, h[i])
		}
		s.History = append(thin, h[n-1])
	}
	s.Due = nil
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	var all []Record
	path := sessionsFile()
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &all)
	}
	if n := len(all); n > 0 && all[n-1].Started.Equal(s.Started) {
		all = all[:n-1]
	}
	all = append(all, Record{Stats: s, Ended: time.Now(), Remote: remote})
	if n := len(all); n > maxSessions {
		all = all[n-maxSessions:]
	}
	b, err := json.Marshal(all)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	tmp := path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, path)
	}
}
