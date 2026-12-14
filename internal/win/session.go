package win

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	wtsapi32             = syscall.NewLazyDLL("wtsapi32.dll")
	procWTSEnumerate     = wtsapi32.NewProc("WTSEnumerateSessionsW")
	procWTSQuery         = wtsapi32.NewProc("WTSQuerySessionInformationW")
	procWTSFree          = wtsapi32.NewProc("WTSFreeMemory")
	procWTSLogoff        = wtsapi32.NewProc("WTSLogoffSession")
	procCredWrite        = advapi32.NewProc("CredWriteW")
	procCredRead         = advapi32.NewProc("CredReadW")
	procCredFree         = advapi32.NewProc("CredFree")
	procRegGetValue      = advapi32.NewProc("RegGetValueW")
	procGetUserName      = advapi32.NewProc("GetUserNameW")
	procNetUserGetInfo   = syscall.NewLazyDLL("netapi32.dll").NewProc("NetUserGetInfo")
	procNetApiFree       = syscall.NewLazyDLL("netapi32.dll").NewProc("NetApiBufferFree")
	procShellExecuteEx   = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW")
	procWaitForObject    = kernel32.NewProc("WaitForSingleObject")
	procGetExitCode      = kernel32.NewProc("GetExitCodeProcess")
	procGetTickCount64   = kernel32.NewProc("GetTickCount64")
	procProcessIDSession = kernel32.NewProc("ProcessIdToSessionId")
)

const (
	HKLM = 0x80000002
	HKCU = 0x80000001
)

type Session struct {
	ID      uint32
	Station string
	User    string
	Active  bool
}

type sessionInfo struct {
	id      uint32
	station *uint16
	state   uint32
}

func Sessions() ([]Session, error) {
	var list *sessionInfo
	var count uint32
	if r, _, err := procWTSEnumerate.Call(0, 0, 1, uintptr(unsafe.Pointer(&list)), uintptr(unsafe.Pointer(&count))); r == 0 {
		return nil, fmt.Errorf("listing sessions: %v", err)
	}
	defer procWTSFree.Call(uintptr(unsafe.Pointer(list)))
	var out []Session
	for _, it := range unsafe.Slice(list, count) {
		s := Session{ID: it.id, Station: utf16At(it.station), Active: it.state == 0}
		var buf *uint16
		var n uint32
		if r, _, _ := procWTSQuery.Call(0, uintptr(it.id), 5, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&n))); r != 0 {
			s.User = utf16At(buf)
			procWTSFree.Call(uintptr(unsafe.Pointer(buf)))
		}
		if s.User != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

func ThisSession() uint32 {
	var id uint32
	procProcessIDSession.Call(uintptr(syscall.Getpid()), uintptr(unsafe.Pointer(&id)))
	return id
}

func LogoffSession(id uint32) error {
	if r, _, err := procWTSLogoff.Call(0, uintptr(id), 1); r == 0 {
		return fmt.Errorf("signing out session %d: %v", id, err)
	}
	return nil
}

func UserName() string {
	buf := make([]uint16, 257)
	n := uint32(len(buf))
	procGetUserName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	return syscall.UTF16ToString(buf)
}

func LocalUserExists(name string) bool {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	var buf uintptr
	r, _, _ := procNetUserGetInfo.Call(0, uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&buf)))
	if buf != 0 {
		procNetApiFree.Call(buf)
	}
	return r == 0
}

type credential struct {
	flags       uint32
	typ         uint32
	target      *uint16
	comment     *uint16
	written     [2]uint32
	blobSize    uint32
	blob        *byte
	persist     uint32
	attrCount   uint32
	attrs       uintptr
	targetAlias *uint16
	user        *uint16
}

func SaveRDPLogin(host, user, password string) error {
	target, _ := syscall.UTF16PtrFromString("TERMSRV/" + host)
	u, err := syscall.UTF16PtrFromString(user)
	if err != nil {
		return err
	}
	pw := syscall.StringToUTF16(password)
	pw = pw[:len(pw)-1]
	blob := unsafe.Slice((*byte)(unsafe.Pointer(&pw[0])), len(pw)*2)
	for _, typ := range []uint32{1, 2} {
		c := credential{typ: typ, target: target, user: u, blobSize: uint32(len(blob)), blob: &blob[0], persist: 2}
		if r, _, err := procCredWrite.Call(uintptr(unsafe.Pointer(&c)), 0); r == 0 {
			return fmt.Errorf("saving the password in Windows Credential Manager: %v", err)
		}
	}
	return nil
}

func HasRDPLogin(host string) bool {
	target, _ := syscall.UTF16PtrFromString("TERMSRV/" + host)
	var c *credential
	r, _, _ := procCredRead.Call(uintptr(unsafe.Pointer(target)), 1, 0, uintptr(unsafe.Pointer(&c)))
	if r != 0 {
		procCredFree.Call(uintptr(unsafe.Pointer(c)))
	}
	return r != 0
}

func RegString(root uintptr, path, name string) string {
	p, _ := syscall.UTF16PtrFromString(path)
	n, _ := syscall.UTF16PtrFromString(name)
	const anyString, noExpand = 0x2 | 0x4, 0x10000000
	var size uint32
	if r, _, _ := procRegGetValue.Call(root, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(n)), anyString|noExpand, 0, 0, uintptr(unsafe.Pointer(&size))); r != 0 || size == 0 {
		return ""
	}
	buf := make([]uint16, size/2+1)
	if r, _, _ := procRegGetValue.Call(root, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(n)), anyString|noExpand, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func RegDWORD(root uintptr, path, name string) (uint32, bool) {
	p, _ := syscall.UTF16PtrFromString(path)
	n, _ := syscall.UTF16PtrFromString(name)
	var v uint32
	size := uint32(4)
	r, _, _ := procRegGetValue.Call(root, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(n)), 0x10, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size)))
	return v, r == 0
}

func Uptime() uint64 {
	v, _, _ := procGetTickCount64.Call()
	return uint64(v)
}

var ErrDeclined = errors.New("the admin prompt was declined")

func RunElevated(file, params, dir string) (int, error) {
	type info struct {
		size    uint32
		mask    uint32
		hwnd    uintptr
		verb    *uint16
		file    *uint16
		params  *uint16
		dir     *uint16
		show    int32
		inst    uintptr
		idList  uintptr
		class   *uint16
		keyCls  uintptr
		hotKey  uint32
		icon    uintptr
		process syscall.Handle
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	f, _ := syscall.UTF16PtrFromString(file)
	p, _ := syscall.UTF16PtrFromString(params)
	d, _ := syscall.UTF16PtrFromString(dir)
	const noCloseProcess, hidden = 0x40, 0
	e := info{mask: noCloseProcess, verb: verb, file: f, params: p, dir: d, show: hidden}
	e.size = uint32(unsafe.Sizeof(e))
	if r, _, err := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&e))); r == 0 {
		if errno, ok := err.(syscall.Errno); ok && errno == 1223 {
			return 0, ErrDeclined
		}
		return 0, fmt.Errorf("starting %s as admin: %v", file, err)
	}
	defer syscall.CloseHandle(e.process)
	procWaitForObject.Call(uintptr(e.process), 0xFFFFFFFF)
	var code uint32
	procGetExitCode.Call(uintptr(e.process), uintptr(unsafe.Pointer(&code)))
	return int(code), nil
}

func QuoteArg(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func utf16At(p *uint16) string {
	if p == nil {
		return ""
	}
	n := 0
	for ptr := unsafe.Pointer(p); *(*uint16)(ptr) != 0; ptr = unsafe.Add(ptr, 2) {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

var procCreateMutex = kernel32.NewProc("CreateMutexW")

func SingleInstance(name string) bool {
	n, _ := syscall.UTF16PtrFromString(name)
	h, _, err := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(n)))
	return h != 0 && err != syscall.Errno(183)
}

func WaitSingleInstance(name string, timeout time.Duration) bool {
	n, _ := syscall.UTF16PtrFromString(name)
	for end := time.Now().Add(timeout); ; {
		h, _, err := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(n)))
		if h != 0 && err != syscall.Errno(183) {
			return true
		}
		if h != 0 {
			syscall.CloseHandle(syscall.Handle(h))
		}
		if time.Now().After(end) {
			return false
		}
		time.Sleep(300 * time.Millisecond)
	}
}
