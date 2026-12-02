package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/vivaui/viva/gfx"
	"golang.org/x/sys/windows"
)

var (
	shell32         = windows.NewLazySystemDLL("shell32.dll")
	gdi32           = windows.NewLazySystemDLL("gdi32.dll")
	createShellItem = shell32.NewProc("SHCreateItemFromParsingName")
	getBitmapObject = gdi32.NewProc("GetObjectW")
	getBitmapBits   = gdi32.NewProc("GetDIBits")
	createBitmapDC  = gdi32.NewProc("CreateCompatibleDC")
	deleteBitmapDC  = gdi32.NewProc("DeleteDC")
	deleteGDIObject = gdi32.NewProc("DeleteObject")
	imageFactoryIID = windows.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}
)

type shellBitmap struct {
	kind, width, height, rowBytes int32
	planes, bits                  uint16
	pixels                        uintptr
}

type dibHeader struct {
	size                             uint32
	width, height                    int32
	planes, bits                     uint16
	compression, sizeImage           uint32
	xPixelsPerMeter, yPixelsPerMeter int32
	colorsUsed, colorsImportant      uint32
}

func videoThumbnail(path string, limit int) (gfx.Bitmap, error) {
	wide, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return gfx.Bitmap{}, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	status, _, _ := coInitialize.Call(0, 2)
	if err := checkHRESULT("CoInitializeEx", status); err != nil {
		return gfx.Bitmap{}, err
	}
	defer coUninitialize.Call()

	var factory *struct{ vtable *[4]uintptr }
	status, _, _ = createShellItem.Call(uintptr(unsafe.Pointer(wide)), 0,
		uintptr(unsafe.Pointer(&imageFactoryIID)), uintptr(unsafe.Pointer(&factory)))
	if err := checkHRESULT("SHCreateItemFromParsingName", status); err != nil {
		return gfx.Bitmap{}, err
	}
	defer syscall.SyscallN(factory.vtable[2], uintptr(unsafe.Pointer(factory)))
	var bitmap uintptr
	// Windows x64 将包含两个 int32 的 SIZE 按值传入一个寄存器。
	size := uintptr(uint64(uint32(limit)) | uint64(uint32(limit))<<32)
	status, _, _ = syscall.SyscallN(factory.vtable[3], uintptr(unsafe.Pointer(factory)), size, 8, uintptr(unsafe.Pointer(&bitmap)))
	if err := checkHRESULT("IShellItemImageFactory.GetImage", status); err != nil {
		return gfx.Bitmap{}, err
	}
	defer deleteGDIObject.Call(bitmap)
	var object shellBitmap
	if n, _, err := getBitmapObject.Call(bitmap, unsafe.Sizeof(object), uintptr(unsafe.Pointer(&object))); n == 0 {
		return gfx.Bitmap{}, fmt.Errorf("GetObjectW: %w", err)
	}
	w, h := int(object.width), int(object.height)
	if w <= 0 || h <= 0 || w > limit || h > limit {
		return gfx.Bitmap{}, fmt.Errorf("invalid thumbnail dimensions: %dx%d", w, h)
	}
	dc, _, err := createBitmapDC.Call(0)
	if dc == 0 {
		return gfx.Bitmap{}, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	defer deleteBitmapDC.Call(dc)
	header := dibHeader{size: uint32(unsafe.Sizeof(dibHeader{})), width: int32(w), height: -int32(h), planes: 1, bits: 32}
	pixels := make([]byte, w*h*4)
	if rows, _, err := getBitmapBits.Call(dc, bitmap, 0, uintptr(h), uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(unsafe.Pointer(&header)), 0); int(rows) != h {
		return gfx.Bitmap{}, fmt.Errorf("GetDIBits: %w", err)
	}
	for i := 3; i < len(pixels); i += 4 {
		pixels[i] = 255
	}
	return gfx.Bitmap{Pix: pixels, Width: w, Height: h, Stride: w * 4, ID: bitmapID.Add(1)}, nil
}
