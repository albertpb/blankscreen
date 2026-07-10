package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/zzl/go-win32api/v2/win32"
)

var isBlankScreenActive bool = false
var hwndMain win32.HWND

func main() {
	hInstance, _ := win32.GetModuleHandle(nil)

	className, _ := syscall.UTF16PtrFromString("BlankScreenClass")
	windowTitle, _ := syscall.UTF16PtrFromString("Blank Screen")

	var wc win32.WNDCLASSEX

	wc.CbSize = uint32(unsafe.Sizeof(win32.WNDCLASSEX{}))
	wc.LpszClassName = className
	wc.HInstance = hInstance
	wc.LpfnWndProc = syscall.NewCallback(WndProc)
	wc.HbrBackground = win32.GetStockObject(win32.BLACK_BRUSH)
	wc.HCursor, _ = win32.LoadCursor(0, win32.IDC_ARROW)

	_, err := win32.RegisterClassEx(&wc)
	if err != 0 {
		panic("RegisterClassEx failed")
	}

	hwndMain, _ = win32.CreateWindowEx(
		win32.WS_EX_TOPMOST|win32.WS_EX_LAYERED|win32.WS_EX_TOOLWINDOW,
		className,
		windowTitle,
		win32.WS_POPUP,
		0,
		0,
		getScreenWidth(),
		getScreenHeight(),
		0,
		0,
		hInstance,
		nil,
	)

	if hwndMain == 0 {
		panic("CreateWindowEx failed")
	}

	registerHotKey(hwndMain)

	var msg win32.MSG

	for {
		result, err := win32.GetMessage(&msg, 0, 0, 0)
		if err != 0 {
			break
		}
		if result == 0 {
			break
		}
		win32.TranslateMessage(&msg)
		win32.DispatchMessage(&msg)
	}
}

func getScreenWidth() int32 {
	return win32.GetSystemMetrics(win32.SM_CXSCREEN)
}

func getScreenHeight() int32 {
	return win32.GetSystemMetrics(win32.SM_CYSCREEN)
}

func registerHotKey(hwnd win32.HWND) {
	keyID := int32(0)
	modifiers := win32.MOD_NOREPEAT | win32.MOD_CONTROL | win32.MOD_ALT
	vk := uint32(win32.VK_F)

	_, err := win32.RegisterHotKey(hwnd, keyID, modifiers, vk)
	if err != 0 {
		panic("RegisterHotKey failed: " + err.Error())
	}
}

func WndProc(hwnd win32.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win32.WM_HOTKEY:
		toggleBlankScreen(hwnd)
		return 0
	case win32.WM_DESTROY:
		win32.UnregisterHotKey(hwnd, 0)
		win32.PostQuitMessage(0)
		return 0
	case win32.WM_PAINT:
		if isBlankScreenActive {
			fillBlack(hwnd)
		}
	}
	return win32.DefWindowProc(hwnd, msg, wParam, lParam)
}

func toggleBlankScreen(hwnd win32.HWND) {
	isBlankScreenActive = !isBlankScreenActive

	if isBlankScreenActive {
		go animateFadeIn(hwnd)
	} else {
		go animateFadeOut(hwnd)
	}
}

func animateFadeIn(hwnd win32.HWND) {
	updateAlpha(0)
	win32.ShowWindow(hwnd, win32.SW_SHOWMAXIMIZED)

	for alpha := uint8(0); alpha < 255; alpha += 5 {
		time.Sleep(10 * time.Millisecond)
		updateAlpha(alpha)
	}
}

func animateFadeOut(hwnd win32.HWND) {
	for alpha := uint8(255); alpha > 0; alpha -= 5 {
		time.Sleep(10 * time.Millisecond)
		updateAlpha(alpha)
	}
	time.Sleep(10 * time.Millisecond)
	updateAlpha(0)
	win32.ShowWindow(hwnd, win32.SW_HIDE)
}

func updateAlpha(alpha uint8) {
	win32.SetLayeredWindowAttributes(hwndMain, 0x000000, alpha, win32.LWA_ALPHA)
}

func fillBlack(hwnd win32.HWND) {
	hdc := win32.GetDC(hwnd)
	if hdc == 0 {
		return
	}
	defer win32.ReleaseDC(hwnd, hdc)

	var rect win32.RECT
	win32.GetClientRect(hwnd, &rect)

	brush := win32.CreateSolidBrush(0x000000)
	if brush == 0 {
		return
	}
	defer win32.DeleteObject(win32.HGDIOBJ(brush))

	win32.FillRect(hdc, &rect, brush)
}
