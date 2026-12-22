package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClass    = user32.NewProc("RegisterClassW")
	pCreateWindowEx   = user32.NewProc("CreateWindowExW")
	pDefWindowProc    = user32.NewProc("DefWindowProcW")
	pSetLayeredAttr   = user32.NewProc("SetLayeredWindowAttributes")
	pShowWindow       = user32.NewProc("ShowWindow")
	pGetMessage       = user32.NewProc("GetMessageW")
	pDispatch         = user32.NewProc("DispatchMessageW")
	pPostQuit         = user32.NewProc("PostQuitMessage")
	pBeginPaint       = user32.NewProc("BeginPaint")
	pEndPaint         = user32.NewProc("EndPaint")
	pFillRect         = user32.NewProc("FillRect")
	pGetMetrics       = user32.NewProc("GetSystemMetrics")
	pSetDPIAware      = user32.NewProc("SetProcessDPIAware")
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pSetTimer         = user32.NewProc("SetTimer")
	pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")

	pCreateBrush = gdi32.NewProc("CreateSolidBrush")
	pDeleteObj   = gdi32.NewProc("DeleteObject")
	pSelectObj   = gdi32.NewProc("SelectObject")
	pStockObj    = gdi32.NewProc("GetStockObject")
	pEllipse     = gdi32.NewProc("Ellipse")

	pModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex   = kernel32.NewProc("CreateMutexW")
	pAttachConsole = kernel32.NewProc("AttachConsole")
)

const keyColor = 0x00FF00FF // magenta, treated as transparent

var (
	size       int32 = 4
	color      uintptr
	tick       int
	visible    bool = true
	hideOnHold bool
)

var colors = map[string]string{
	"red":    "FF0000",
	"blue":   "0000FF",
	"green":  "00FF00",
	"cyan":   "00FFFF",
	"black":  "000000",
	"white":  "FFFFFF",
	"yellow": "FFFF00",
}

type wndClass struct {
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
}
type point struct{ x, y int32 }
type rect struct{ l, t, r, b int32 }
type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}
type paintStruct struct {
	hdc       uintptr
	erase     int32
	rc        rect
	restore   int32
	incUpdate int32
	rgb       [32]byte
}

func wndProc(hwnd, m, w, l uintptr) uintptr {
	switch m {
	case 0x000F: // WM_PAINT
		var ps paintStruct
		dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		bg, _, _ := pCreateBrush.Call(keyColor)
		fg, _, _ := pCreateBrush.Call(color)
		r := rect{0, 0, size, size}
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), bg)
		if size < 3 {
			// size < 3 is too small for GDI's ellipse rasterizer. drawing filled square instead.
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), fg)
		} else {
			ob, _, _ := pSelectObj.Call(dc, fg)
			nullPen, _, _ := pStockObj.Call(8) // NULL_PEN
			op, _, _ := pSelectObj.Call(dc, nullPen)
			pEllipse.Call(dc, 0, 0, uintptr(size+1), uintptr(size+1))
			pSelectObj.Call(dc, ob)
			pSelectObj.Call(dc, op)
		}

		pDeleteObj.Call(fg)
		pDeleteObj.Call(bg)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0312, 0x0002: // WM_HOTKEY, WM_DESTROY
		pPostQuit.Call(0)
		return 0
	case 0x0113: // WM_TIMER
		// 0x02 = right mouse button; high bit set means currently held
		st, _, _ := pGetAsyncKeyState.Call(0x02)
		held := st&0x8000 != 0

		if held && visible && hideOnHold {
			pShowWindow.Call(hwnd, 0) // SW_HIDE
			visible = false
		} else if !held && !visible {
			pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
			visible = true
		}

		// re-assert topmost about every 500 ms (31 ticks * 16 ms)
		tick++
		if visible && tick%31 == 0 {
			// HWND_TOPMOST = -1; NOSIZE|NOMOVE|NOACTIVATE|SHOWWINDOW
			pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0010|0x0040)
		}
		return 0
	}

	r, _, _ := pDefWindowProc.Call(hwnd, m, w, l)
	return r
}

func main() {
	runtime.LockOSThread() // window and message loop must stay on one thread

	if r, _, _ := pAttachConsole.Call(^uintptr(0)); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = f
			os.Stderr = f
			flag.CommandLine.SetOutput(f)
		}
	}

	sz := flag.Int("size", 4, "dot size in pixels")

	names := strings.Join(slices.Sorted(maps.Keys(colors)), ", ")
	desc := fmt.Sprintf("crosshair color (%s) or RRGGBB hex with optional #/0x prefix", names)
	col := flag.String("color", colors["red"], desc)

	flag.BoolVar(&hideOnHold, "hide", false, "hide the crosshair when right click is held")
	flag.Parse()

	name, _ := syscall.UTF16PtrFromString(`Local\crosshair-overlay`)
	_, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if errno, ok := err.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		os.Exit(1)
	}

	size = 1
	if *sz > 0 {
		size = int32(*sz)
	}

	c := strings.ToLower(strings.TrimSpace(*col))
	if val, ok := colors[c]; ok {
		c = val
	}
	c = strings.TrimPrefix(strings.TrimPrefix(c, "#"), "0x")

	color = 0x0000FF // fallback to red in COLORREF (BGR) order
	if v, err := strconv.ParseUint(c, 16, 32); err == nil {
		r, g, b := (v>>16)&255, (v>>8)&255, v&255
		color = uintptr(r | g<<8 | b<<16)
	}

	pSetDPIAware.Call()
	hInst, _, _ := pModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("xhair")
	empty, _ := syscall.UTF16PtrFromString("")

	wc := wndClass{
		wndProc:   syscall.NewCallback(wndProc),
		instance:  hInst,
		className: cls,
	}
	pRegisterClass.Call(uintptr(unsafe.Pointer(&wc)))

	sw, _, _ := pGetMetrics.Call(0) // SM_CXSCREEN
	sh, _, _ := pGetMetrics.Call(1) // SM_CYSCREEN
	x := (int32(sw) - size) / 2
	y := (int32(sh) - size) / 2

	const (
		wsExLayered     = 0x00080000
		wsExTransparent = 0x00000020
		wsExTopmost     = 0x00000008
		wsExToolWindow  = 0x00000080
		wsExNoActivate  = 0x08000000
		wsPopup         = 0x80000000
	)
	hwnd, _, _ := pCreateWindowEx.Call(
		wsExLayered|wsExTransparent|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(empty)),
		wsPopup,
		uintptr(x), uintptr(y), uintptr(size), uintptr(size),
		0, 0, hInst, 0,
	)

	if hwnd == 0 {
		return
	}

	pSetLayeredAttr.Call(hwnd, keyColor, 0, 1)        // LWA_COLORKEY
	pShowWindow.Call(hwnd, 4)                         // SW_SHOWNOACTIVATE
	pSetTimer.Call(hwnd, 1, 16, 0)                    // ~60 Hz polling
	pRegisterHotKey.Call(hwnd, 1, 0x0002|0x0001, 'Q') // Ctrl+Alt+Q

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
