package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"

	"latte/internal/config"
	"latte/internal/engine"
)

const (
	colorStart   = 0x57f287
	colorStop    = 0x99aab5
	colorProblem = 0xed4245
	colorHourly  = 0xc8a27a
)

type field struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type embed struct {
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Color       int      `json:"color"`
	Fields      []field  `json:"fields,omitempty"`
	Image       *picture `json:"image,omitempty"`
	Timestamp   string   `json:"timestamp"`
	Footer      footer   `json:"footer"`
}

type picture struct {
	URL string `json:"url"`
}

type footer struct {
	Text string `json:"text"`
}

type attachment struct {
	name string
	data []byte
}

type message struct {
	embeds []embed
	files  []attachment
}

type Reporter struct {
	mu                    sync.Mutex
	closed                bool
	url                   string
	hourly, issues, start bool
	where                 string
	log                   *log.Logger
	queue                 chan message
	done                  chan struct{}
	client                *http.Client
}

func New(cfg config.Config, where string, logger *log.Logger) *Reporter {
	if cfg.Webhook == "" {
		return nil
	}
	r := &Reporter{
		url: cfg.Webhook, hourly: cfg.ReportHourly, issues: cfg.ReportIssues, start: cfg.ReportStarts,
		where: where, log: logger, queue: make(chan message, 32), done: make(chan struct{}),
		client: &http.Client{Timeout: 20 * time.Second},
	}
	go r.work()
	return r
}

func (r *Reporter) work() {
	defer close(r.done)
	for m := range r.queue {
		if err := send(r.client, r.url, m); err != nil {
			r.log.Printf("couldn't post to Discord: %v", err)
		}
	}
}

func (r *Reporter) post(e embed, shot []byte, card []byte) {
	e.Timestamp = time.Now().UTC().Format(time.RFC3339)
	e.Footer = footer{Text: "Latte" + r.where}
	m := message{embeds: []embed{e}}
	if card != nil {
		m.files = append(m.files, attachment{"report.png", card})
		m.embeds[0].Image = &picture{URL: "attachment://report.png"}
	}
	if shot != nil {
		m.files = append(m.files, attachment{"screen.jpg", shot})
		if card == nil {
			m.embeds[0].Image = &picture{URL: "attachment://screen.jpg"}
		} else {
			m.embeds = append(m.embeds, embed{Title: "Screen", Color: e.Color, Image: &picture{URL: "attachment://screen.jpg"}, Timestamp: e.Timestamp, Footer: e.Footer})
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	select {
	case r.queue <- m:
	default:
		r.log.Print("too many Discord reports waiting, skipping one")
	}
}

func (r *Reporter) Started(fields []string) {
	if r == nil || !r.start {
		return
	}
	r.post(embed{Title: "Started", Description: "Gathering " + strings.Join(fields, ", "), Color: colorStart}, nil, nil)
}

func (r *Reporter) Problem(text string, shot []byte) {
	if r == nil || !r.issues {
		return
	}
	r.post(embed{Title: "Problem", Description: text, Color: colorProblem}, shot, nil)
}

func (r *Reporter) Stopped(reason string, s engine.Stats, shot []byte) {
	if r == nil {
		return
	}
	if r.start {
		card, _ := Card("Session report", s, time.Now())
		r.post(embed{Title: "Stopped", Description: reason, Color: colorStop}, shot, card)
	}
	r.mu.Lock()
	r.closed = true
	close(r.queue)
	r.mu.Unlock()
	select {
	case <-r.done:
	case <-time.After(15 * time.Second):
	}
}

func (r *Reporter) Hourly(ctx context.Context, snap func() (engine.Stats, []byte)) {
	if r == nil || !r.hourly {
		return
	}
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s, shot := snap()
			card, _ := Card("Hourly report", s, time.Now())
			desc := s.Status
			if ph := s.HoneyPerHour(); ph > 0 {
				desc = fmt.Sprintf("%s/hr · %s made · %s", Short(int64(ph)), Short(s.Honey-s.HoneyStart), s.Status)
			}
			r.post(embed{Title: "Hourly report", Description: desc, Color: colorHourly}, shot, card)
		}
	}
}

func duration(d time.Duration) string {
	d = d.Round(time.Minute)
	h, m := int(d.Hours()), int(d.Minutes())%60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

func Short(v int64) string {
	f := float64(v)
	for _, u := range []struct {
		div    float64
		suffix string
	}{{1e15, "Qa"}, {1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "K"}} {
		if f >= u.div {
			return fmt.Sprintf("%.2f%s", f/u.div, u.suffix)
		}
	}
	return fmt.Sprint(v)
}

func Test(link string) error {
	if !config.IsWebhook(link) {
		return fmt.Errorf("that isn't a Discord webhook link")
	}
	e := embed{Title: "Latte is connected", Description: "Reports will show up here.", Color: colorHourly,
		Timestamp: time.Now().UTC().Format(time.RFC3339), Footer: footer{Text: "Latte"}}
	return send(&http.Client{Timeout: 20 * time.Second}, link, message{embeds: []embed{e}})
}

func send(client *http.Client, link string, m message) error {
	payload, err := json.Marshal(map[string]any{"embeds": m.embeds})
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		w.WriteField("payload_json", string(payload))
		for i, f := range m.files {
			part, err := w.CreateFormFile(fmt.Sprintf("files[%d]", i), f.name)
			if err != nil {
				return err
			}
			part.Write(f.data)
		}
		w.Close()
		req, err := http.NewRequest(http.MethodPost, link, &body)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", w.FormDataContentType())
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		reply, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		switch {
		case resp.StatusCode < 300:
			return nil
		case resp.StatusCode == http.StatusTooManyRequests:
			var wait struct {
				RetryAfter float64 `json:"retry_after"`
			}
			json.Unmarshal(reply, &wait)
			time.Sleep(time.Duration(max(wait.RetryAfter, 1) * float64(time.Second)))
		case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized:
			return fmt.Errorf("Discord says the webhook doesn't exist (it may have been deleted)")
		default:
			return fmt.Errorf("Discord replied %s", resp.Status)
		}
	}
	return fmt.Errorf("Discord kept rate limiting")
}
