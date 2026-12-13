package win

import (
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procEnumWindows        = user32.NewProc("EnumWindows")
	procGetWindowTextW     = user32.NewProc("GetWindowTextW")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
	procIsIconic           = user32.NewProc("IsIconic")
	procShowWindow         = user32.NewProc("ShowWindow")
	procSetForeground      = user32.NewProc("SetForegroundWindow")
	procGetForeground      = user32.NewProc("GetForegroundWindow")
	procGetClientRect      = user32.NewProc("GetClientRect")
	procClientToScreen     = user32.NewProc("ClientToScreen")
	procGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	procSetDpiAwareness    = user32.NewProc("SetProcessDpiAwarenessContext")
	procOpenProcess        = kernel32.NewProc("OpenProcess")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
	procQueryImageName     = kernel32.NewProc("QueryFullProcessImageNameW")
	procCurrentThreadID    = kernel32.NewProc("GetCurrentThreadId")
	procAttachThreadInput  = user32.NewProc("AttachThreadInput")
	procBringWindowToTop   = user32.NewProc("BringWindowToTop")
)

var ErrNoWindow = errors.New("roblox window not found")

type Rect struct{ X, Y, W, H int }

type Window uintptr

func Alert(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func Init() {
	procSetDpiAwareness.Call(^uintptr(3))
}

var (
	enumMu    sync.Mutex
	enumFound uintptr
	enumCB    = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if visible(h) && title(h) == "Roblox" && exeName(h) == "robloxplayerbeta.exe" {
			enumFound = h
			return 0
		}
		return 1
	})
)

func FindRoblox() (Window, error) {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumFound = 0
	procEnumWindows.Call(enumCB, 0)
	if enumFound == 0 {
		return 0, ErrNoWindow
	}
	return Window(enumFound), nil
}

func (w Window) ClientRect() (Rect, error) {
	var r struct{ L, T, R, B int32 }
	if ok, _, _ := procGetClientRect.Call(uintptr(w), uintptr(unsafe.Pointer(&r))); ok == 0 {
		return Rect{}, ErrNoWindow
	}
	pt := struct{ X, Y int32 }{}
	procClientToScreen.Call(uintptr(w), uintptr(unsafe.Pointer(&pt)))
	return Rect{int(pt.X), int(pt.Y), int(r.R - r.L), int(r.B - r.T)}, nil
}

func (w Window) Focused() bool {
	fg, _, _ := procGetForeground.Call()
	return fg == uintptr(w)
}

func (w Window) Activate() bool {
	if w.Focused() {
		return true
	}
	if ic, _, _ := procIsIconic.Call(uintptr(w)); ic != 0 {
		procShowWindow.Call(uintptr(w), 9)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	fg, _, _ := procGetForeground.Call()
	fgThread, _, _ := procGetWindowThreadPID.Call(fg, 0)
	me, _, _ := procCurrentThreadID.Call()
	procAttachThreadInput.Call(me, fgThread, 1)
	tapVK(0x12)
	procBringWindowToTop.Call(uintptr(w))
	procSetForeground.Call(uintptr(w))
	procAttachThreadInput.Call(me, fgThread, 0)

	for range 10 {
		if w.Focused() {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func visible(h uintptr) bool {
	v, _, _ := procIsWindowVisible.Call(h)
	return v != 0
}

func title(h uintptr) string {
	buf := make([]uint16, 64)
	n, _, _ := procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func exeName(h uintptr) string {
	var pid uint32
	procGetWindowThreadPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	p, _, _ := procOpenProcess.Call(0x1000, 0, uintptr(pid))
	if p == 0 {
		return ""
	}
	defer procCloseHandle.Call(p)
	buf := make([]uint16, 520)
	size := uint32(len(buf))
	if ok, _, _ := procQueryImageName.Call(p, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return ""
	}
	return strings.ToLower(filepath.Base(syscall.UTF16ToString(buf[:size])))
}

var (
	procSetWindowPos = user32.NewProc("SetWindowPos")
)

var (
	procReleaseCapture = user32.NewProc("ReleaseCapture")
	procSendMessageW   = user32.NewProc("SendMessageW")
)

func DragWindow(hwnd uintptr) {
	const ncLButtonDown, htCaption = 0xA1, 2
	procReleaseCapture.Call()
	procSendMessageW.Call(hwnd, ncLButtonDown, htCaption, 0)
}

func Minimize(hwnd uintptr) {
	const swMinimize = 6
	procShowWindow.Call(hwnd, swMinimize)
}

func SetTopmost(hwnd uintptr, on bool) {
	after := ^uintptr(1)
	if on {
		after = ^uintptr(0)
	}
	const noSize, noMove, noActivate = 0x1, 0x2, 0x10
	procSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, noSize|noMove|noActivate)
}

var (
	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procSetWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW     = user32.NewProc("CallWindowProcW")
	procGetCurrentThreadId  = kernel32.NewProc("GetCurrentThreadId")
	procRtlMoveMemory       = kernel32.NewProc("RtlMoveMemory")
	procDwmExtendFrame      = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmExtendFrameIntoClientArea")
	procFillRect            = user32.NewProc("FillRect")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
)

var background, _, _ = procCreateSolidBrush.Call(0x2a2727)

const createStyleOffset = 4*unsafe.Sizeof(uintptr(0)) + 16

var (
	oldProc  uintptr
	ownProc  = syscall.NewCallback(framelessProc)
	hookProc = syscall.NewCallback(cbtProc)
	cbtHook  uintptr
)

func framelessProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	const ncCalcSize, eraseBkgnd = 0x83, 0x14
	switch msg {
	case ncCalcSize:
		return 0
	case eraseBkgnd:
		var r [4]int32
		procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		procFillRect.Call(wparam, uintptr(unsafe.Pointer(&r)), background)
		return 1
	}
	r, _, _ := procCallWindowProcW.Call(oldProc, hwnd, msg, wparam, lparam)
	return r
}

func cbtProc(code, wparam, lparam uintptr) uintptr {
	const cbtCreateWnd = 3
	const child, thickFrame, maximizeBox = 0x40000000, 0x40000, 0x10000
	if int32(code) == cbtCreateWnd && oldProc == 0 {
		var cs uintptr
		procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&cs)), lparam, unsafe.Sizeof(cs))
		var parent uintptr
		procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&parent)), cs+3*unsafe.Sizeof(cs), unsafe.Sizeof(parent))
		var style uint32
		procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&style)), cs+createStyleOffset, 4)
		if parent == 0 && style&child == 0 {
			style &^= thickFrame | maximizeBox
			procRtlMoveMemory.Call(cs+createStyleOffset, uintptr(unsafe.Pointer(&style)), 4)
			const gwlpWndProc = ^uintptr(3)
			oldProc, _, _ = procSetWindowLongPtrW.Call(wparam, gwlpWndProc, ownProc)
		}
	}
	r, _, _ := procCallNextHookEx.Call(cbtHook, code, wparam, lparam)
	return r
}

func FramelessFromStart() (done func()) {
	tid, _, _ := procGetCurrentThreadId.Call()
	const whCBT = 5
	cbtHook, _, _ = procSetWindowsHookExW.Call(whCBT, hookProc, 0, tid)
	return func() { procUnhookWindowsHookEx.Call(cbtHook) }
}

func Shadow(hwnd uintptr) {
	margins := [4]int32{0, 0, 0, 1}
	procDwmExtendFrame.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
	const noSize, noMove, noZOrder, frameChanged = 0x1, 0x2, 0x4, 0x20
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, noSize|noMove|noZOrder|frameChanged)
}

var (
	procCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	procGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
)

func SetIcon(hwnd uintptr, ico []byte) {
	const wmSetIcon, iconSmall, iconBig = 0x80, 0, 1
	const smCxIcon, smCxSmIcon = 11, 49
	big, _, _ := procGetSystemMetrics.Call(smCxIcon)
	small, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	for _, s := range []struct{ kind, size uintptr }{{iconBig, big}, {iconSmall, small}} {
		if h := iconFromICO(ico, int(s.size)); h != 0 {
			procSendMessageW.Call(hwnd, wmSetIcon, s.kind, h)
		}
	}
}

func iconFromICO(ico []byte, want int) uintptr {
	if len(ico) < 6 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(ico[4:]))
	best, bestSize := -1, 0
	for i := range count {
		e := 6 + 16*i
		if e+16 > len(ico) {
			return 0
		}
		size := int(ico[e])
		if size == 0 {
			size = 256
		}
		better := best < 0 ||
			(size >= want && (bestSize < want || size < bestSize)) ||
			(bestSize < want && size > bestSize)
		if better {
			best, bestSize = e, size
		}
	}
	if best < 0 {
		return 0
	}
	n := binary.LittleEndian.Uint32(ico[best+8:])
	off := binary.LittleEndian.Uint32(ico[best+12:])
	if int(off)+int(n) > len(ico) {
		return 0
	}
	data := ico[off : off+n]
	h, _, _ := procCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(n), 1, 0x00030000, uintptr(want), uintptr(want), 0)
	return h
}

var procShellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

func Open(link string) error {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	const swShowNormal = 1
	r, _, _ := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, swShowNormal)
	if r <= 32 {
		return fmt.Errorf("couldn't open %s (error %d)", link, r)
	}
	return nil
}
