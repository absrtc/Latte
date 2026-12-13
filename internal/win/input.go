package win

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unsafe"
)

var (
	procSendInput    = user32.NewProc("SendInput")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procKeyState     = user32.NewProc("GetAsyncKeyState")
)

type key struct {
	sc  uint16
	ext bool
}

var keys = map[string]key{
	"w": {0x11, false}, "a": {0x1E, false}, "s": {0x1F, false}, "d": {0x20, false},
	"e": {0x12, false}, "r": {0x13, false}, "i": {0x17, false}, "o": {0x18, false},
	"f": {0x21, false}, "l": {0x26, false}, "esc": {0x01, false}, "enter": {0x1C, false},
	"space": {0x39, false}, "shift": {0x2A, false}, ",": {0x33, false}, ".": {0x34, false},
	"pgup": {0x49, true}, "pgdn": {0x51, true},
	"1": {0x02, false}, "2": {0x03, false}, "3": {0x04, false}, "4": {0x05, false},
	"5": {0x06, false}, "6": {0x07, false}, "7": {0x08, false},
}

type keyInput struct {
	typ      uint32
	_        uint32
	vk, scan uint16
	flags    uint32
	time     uint32
	extra    uintptr
	_        [8]byte
}

type mouseInput struct {
	typ               uint32
	_                 uint32
	dx, dy            int32
	data, flags, time uint32
	extra             uintptr
}

var (
	heldMu sync.Mutex
	held   = map[string]bool{}
)

func send(in unsafe.Pointer) {
	procSendInput.Call(1, uintptr(in), 40)
}

func sendKey(k key, up bool) {
	flags := uint32(0x8)
	if up {
		flags |= 0x2
	}
	if k.ext {
		flags |= 0x1
	}
	send(unsafe.Pointer(&keyInput{typ: 1, scan: k.sc, flags: flags}))
}

func tapVK(vk uint16) {
	send(unsafe.Pointer(&keyInput{typ: 1, vk: vk}))
	send(unsafe.Pointer(&keyInput{typ: 1, vk: vk, flags: 0x2}))
}

func lookup(name string) (key, error) {
	k, ok := keys[strings.ToLower(name)]
	if !ok {
		return key{}, fmt.Errorf("unknown key %q", name)
	}
	return k, nil
}

func KeyDown(name string) error {
	k, err := lookup(name)
	if err != nil {
		return err
	}
	sendKey(k, false)
	heldMu.Lock()
	held[strings.ToLower(name)] = true
	heldMu.Unlock()
	return nil
}

func KeyUp(name string) error {
	k, err := lookup(name)
	if err != nil {
		return err
	}
	sendKey(k, true)
	time.Sleep(15 * time.Millisecond)
	sendKey(k, true)
	heldMu.Lock()
	delete(held, strings.ToLower(name))
	heldMu.Unlock()
	return nil
}

func Held() ([]string, bool) {
	heldMu.Lock()
	defer heldMu.Unlock()
	names := make([]string, 0, len(held))
	for n := range held {
		names = append(names, n)
	}
	return names, mouseDown
}

func Repeat() {
	heldMu.Lock()
	names := make([]string, 0, len(held))
	for n := range held {
		names = append(names, n)
	}
	heldMu.Unlock()
	for _, n := range names {
		if k, err := lookup(n); err == nil {
			sendKey(k, false)
		}
	}
}

func ReleaseAll() {
	heldMu.Lock()
	names := make([]string, 0, len(held))
	for n := range held {
		names = append(names, n)
	}
	heldMu.Unlock()
	for _, n := range names {
		KeyUp(n)
	}
	MouseUp()
}

func MoveMouse(x, y int) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
	metric := func(i uintptr) int { v, _, _ := procSystemMetrics.Call(i); return int(int32(v)) }
	vx, vy, vw, vh := metric(76), metric(77), metric(78), metric(79)
	if vw < 2 || vh < 2 {
		return
	}
	send(unsafe.Pointer(&mouseInput{
		dx:    int32((x - vx) * 65535 / (vw - 1)),
		dy:    int32((y - vy) * 65535 / (vh - 1)),
		flags: 0x1 | 0x4000 | 0x8000,
	}))
}

var mouseDown bool

func MouseDown() {
	heldMu.Lock()
	mouseDown = true
	heldMu.Unlock()
	send(unsafe.Pointer(&mouseInput{typ: 0, flags: 0x2}))
}

func MouseUp() {
	heldMu.Lock()
	was := mouseDown
	mouseDown = false
	heldMu.Unlock()
	if was {
		send(unsafe.Pointer(&mouseInput{typ: 0, flags: 0x4}))
	}
}

func Click() {
	send(unsafe.Pointer(&mouseInput{typ: 0, flags: 0x2}))
	send(unsafe.Pointer(&mouseInput{typ: 0, flags: 0x4}))
}

func Pressed(vk int) bool {
	s, _, _ := procKeyState.Call(uintptr(vk))
	return s&0x8000 != 0
}
