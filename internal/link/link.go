package link

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Msg struct {
	Type     string          `json:"type"`
	Token    string          `json:"token,omitempty"`
	Session  uint32          `json:"session,omitempty"`
	User     string          `json:"user,omitempty"`
	Line     string          `json:"line,omitempty"`
	State    string          `json:"state,omitempty"`
	Progress json.RawMessage `json:"progress,omitempty"`
	Stats    json.RawMessage `json:"stats,omitempty"`
	Config   []byte          `json:"config,omitempty"`
}

type address struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func addressFile() string {
	return filepath.Join(os.Getenv("ProgramData"), "Latte", "link.json")
}

type Conn struct {
	c  net.Conn
	mu sync.Mutex
	r  *bufio.Scanner
}

func wrap(c net.Conn) *Conn {
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	return &Conn{c: c, r: sc}
}

func (c *Conn) Send(m Msg) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = c.c.Write(append(b, '\n'))
	return err
}

func (c *Conn) Read() (Msg, error) {
	if !c.r.Scan() {
		if err := c.r.Err(); err != nil {
			return Msg{}, err
		}
		return Msg{}, errors.New("closed")
	}
	var m Msg
	err := json.Unmarshal(c.r.Bytes(), &m)
	return m, err
}

func (c *Conn) Close() error { return c.c.Close() }

type Agent struct {
	Session uint32
	User    string
}

type Hub struct {
	ln    net.Listener
	token string
	own   uint32

	mu    sync.Mutex
	conn  *Conn
	agent Agent

	OnMsg    func(Msg)
	OnChange func(a Agent, connected bool)
}

func Listen(own uint32) (*Hub, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	raw := make([]byte, 24)
	rand.Read(raw)
	h := &Hub{ln: ln, token: hex.EncodeToString(raw), own: own}
	b, _ := json.Marshal(address{Port: ln.Addr().(*net.TCPAddr).Port, Token: h.token})
	if err := os.MkdirAll(filepath.Dir(addressFile()), 0o755); err != nil {
		ln.Close()
		return nil, err
	}
	if err := os.WriteFile(addressFile(), b, 0o644); err != nil {
		ln.Close()
		return nil, fmt.Errorf("writing %s: %w", addressFile(), err)
	}
	return h, nil
}

func (h *Hub) Serve() {
	for {
		c, err := h.ln.Accept()
		if err != nil {
			return
		}
		go h.handle(wrap(c))
	}
}

func (h *Hub) Close() {
	h.ln.Close()
	h.mu.Lock()
	if h.conn != nil {
		h.conn.Close()
	}
	h.mu.Unlock()
}

func (h *Hub) handle(c *Conn) {
	c.c.SetReadDeadline(time.Now().Add(5 * time.Second))
	hello, err := c.Read()
	if err != nil || hello.Type != "hello" || hello.Token != h.token || hello.Session == h.own {
		c.Close()
		return
	}
	c.c.SetReadDeadline(time.Time{})
	a := Agent{Session: hello.Session, User: hello.User}
	h.mu.Lock()
	old := h.conn
	h.conn, h.agent = c, a
	h.mu.Unlock()
	if old != nil {
		old.Close()
	}
	if h.OnChange != nil {
		h.OnChange(a, true)
	}
	for {
		m, err := c.Read()
		if err != nil {
			break
		}
		if h.OnMsg != nil {
			h.OnMsg(m)
		}
	}
	c.Close()
	h.mu.Lock()
	current := h.conn == c
	if current {
		h.conn = nil
	}
	h.mu.Unlock()
	if current && h.OnChange != nil {
		h.OnChange(a, false)
	}
}

func (h *Hub) Agent() (Agent, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.agent, h.conn != nil
}

func (h *Hub) Send(m Msg) error {
	h.mu.Lock()
	c := h.conn
	h.mu.Unlock()
	if c == nil {
		return errors.New("Latte isn't running in the Remote Desktop session")
	}
	return c.Send(m)
}

func Dial(session uint32, user string) (*Conn, error) {
	b, err := os.ReadFile(addressFile())
	if err != nil {
		return nil, err
	}
	var a address
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	nc, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", a.Port), 3*time.Second)
	if err != nil {
		return nil, err
	}
	c := wrap(nc)
	if err := c.Send(Msg{Type: "hello", Token: a.Token, Session: session, User: user}); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}
