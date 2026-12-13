package win

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	advapi32          = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKey  = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValue   = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey   = advapi32.NewProc("RegCloseKey")
	procSystemMetrics = user32.NewProc("GetSystemMetrics")
)

func RemoteSession() bool {
	v, _, _ := procSystemMetrics.Call(0x1000)
	return v != 0
}

func KeepRDPDrawing() error {
	path, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Terminal Server Client`)
	name, _ := syscall.UTF16PtrFromString("RemoteDesktop_SuppressWhenMinimized")
	var key syscall.Handle
	const hkcu, write = 0x80000001, 0x20006
	if r, _, _ := procRegCreateKey.Call(hkcu, uintptr(unsafe.Pointer(path)), 0, 0, 0, write, 0, uintptr(unsafe.Pointer(&key)), 0); r != 0 {
		return fmt.Errorf("opening the Remote Desktop settings: error %d", r)
	}
	defer procRegCloseKey.Call(uintptr(key))
	val := uint32(2)
	if r, _, _ := procRegSetValue.Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, 4, uintptr(unsafe.Pointer(&val)), 4); r != 0 {
		return fmt.Errorf("saving the Remote Desktop setting: error %d", r)
	}
	return nil
}
