package win

import (
	"syscall"
	"unsafe"
)

var (
	procGetWindowRect = user32.NewProc("GetWindowRect")
	procGetDpiForWin  = user32.NewProc("GetDpiForWindow")
)

const (
	swHide           = 0
	swShowNoActivate = 4
	swpNoSize        = 0x1
	swpNoMove        = 0x2
	swpNoActivate    = 0x10
	swpFrameChanged  = 0x20
)

var hwndTopmost = ^uintptr(0)

var (
	overlayOld  = map[uintptr]uintptr{}
	overlayProc = syscall.NewCallback(noActivateProc)
)

func noActivateProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	const mouseActivate, maNoActivate = 0x21, 3
	if msg == mouseActivate {
		return maNoActivate
	}
	r, _, _ := procCallWindowProcW.Call(overlayOld[hwnd], hwnd, msg, wparam, lparam)
	return r
}

func MakeOverlay(hwnd uintptr) {
	const gwlpWndProc = ^uintptr(3)
	old, _, _ := procSetWindowLongPtrW.Call(hwnd, gwlpWndProc, overlayProc)
	overlayOld[hwnd] = old
	procShowWindow.Call(hwnd, swHide)
	const gwlStyle, gwlExStyle = ^uintptr(15), ^uintptr(19)
	const popup, toolWindow, topmost, noActivate = 0x80000000, 0x80, 0x8, 0x08000000
	procSetWindowLongPtrW.Call(hwnd, gwlStyle, popup)
	procSetWindowLongPtrW.Call(hwnd, gwlExStyle, toolWindow|topmost|noActivate)
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoActivate|swpFrameChanged)
}

func Scale(hwnd uintptr) float64 {
	dpi, _, _ := procGetDpiForWin.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96
}

func PlaceWindow(hwnd uintptr, x, y, w, h int) {
	procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
}

func MoveWindowBy(hwnd uintptr, dx, dy int) (int, int) {
	x, y := WindowPos(hwnd)
	x, y = x+dx, y+dy
	procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate)
	return x, y
}

func WindowPos(hwnd uintptr) (int, int) {
	var r [4]int32
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r[0]), int(r[1])
}

func ShowNoActivate(hwnd uintptr, on bool) {
	if on {
		procShowWindow.Call(hwnd, swShowNoActivate)
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoActivate)
	} else {
		procShowWindow.Call(hwnd, swHide)
	}
}

func ScreenSize() (int, int) {
	w, _, _ := procGetSystemMetrics.Call(0)
	h, _, _ := procGetSystemMetrics.Call(1)
	return int(w), int(h)
}

var procFindWindowW = user32.NewProc("FindWindowW")

func FindRemoteDesktop() (Window, bool) {
	cls, _ := syscall.UTF16PtrFromString("TscShellContainerClass")
	h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), 0)
	if h == 0 || !visible(h) {
		return 0, false
	}
	return Window(h), true
}

func (w Window) Minimized() bool {
	ic, _, _ := procIsIconic.Call(uintptr(w))
	return ic != 0
}

func (w Window) Bounds() (Rect, bool) {
	var r [4]int32
	if ok, _, _ := procGetWindowRect.Call(uintptr(w), uintptr(unsafe.Pointer(&r))); ok == 0 {
		return Rect{}, false
	}
	return Rect{int(r[0]), int(r[1]), int(r[2] - r[0]), int(r[3] - r[1])}, true
}

func KeepOnTop(hwnd uintptr) {
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoActivate)
}
