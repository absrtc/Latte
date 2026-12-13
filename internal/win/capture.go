package win

import (
	"errors"
	"image"
	"unsafe"
)

var (
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
)

type bitmapInfo struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, SizeImage       uint32
	XPels, YPels, Used, Required int32
	Colors                       [4]uint32
}

var ErrNoScreen = errors.New("the screen isn't being drawn (locked PC, or a Remote Desktop window that's minimised or disconnected; see latte-tools rdp)")

func Capture(r Rect) (*image.RGBA, error) {
	if r.W <= 0 || r.H <= 0 {
		return nil, errors.New("empty capture area")
	}
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	mem, _, _ := procCreateCompatibleDC.Call(screen)
	defer procDeleteDC.Call(mem)

	bi := bitmapInfo{Size: 40, Width: int32(r.W), Height: -int32(r.H), Planes: 1, BitCount: 32}
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return nil, errors.New("creating capture bitmap failed")
	}
	defer procDeleteObject.Call(bmp)

	old, _, _ := procSelectObject.Call(mem, bmp)
	defer procSelectObject.Call(mem, old)
	if ok, _, _ := procBitBlt.Call(mem, 0, 0, uintptr(r.W), uintptr(r.H), screen, uintptr(r.X), uintptr(r.Y), 0x00CC0020); ok == 0 {
		return nil, ErrNoScreen
	}

	img := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
	copy(img.Pix, unsafe.Slice((*byte)(bits), len(img.Pix)))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2], img.Pix[i+3] = img.Pix[i+2], img.Pix[i], 255
	}
	if allBlack(img) {
		return nil, ErrNoScreen
	}
	return img, nil
}

func allBlack(img *image.RGBA) bool {
	for i := 0; i < len(img.Pix); i += 4 * 97 {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] != 0 {
			return false
		}
	}
	return true
}
