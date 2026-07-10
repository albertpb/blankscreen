package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/zzl/go-win32api/v2/win32"
)

var isBlankScreenActive bool = false
var hwndMain win32.HWND

type Config struct {
	HotKey struct {
		Key         string   `json:"key"`
		Modifiers   []string `json:"modifiers"`
	} `json:"hotkey"`
	Monitor struct {
		Name     string `json:"name"`
		Width    int32  `json:"width"`
		Height   int32  `json:"height"`
	} `json:"monitor"`
}

func main() {
	config, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to load config: %v\n", err)
		config = getDefaultConfig()
	}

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

	_, _ = win32.RegisterClassEx(&wc)

	var monRect win32.RECT
	if config.Monitor.Width > 0 && config.Monitor.Height > 0 {
		monRect = findMonitorByResolution(config.Monitor.Width, config.Monitor.Height)
		fmt.Printf("Selected monitor by resolution: %dx%d\n", config.Monitor.Width, config.Monitor.Height)
	} else if config.Monitor.Name != "" {
		allInfos := getMonitorInfo()
		for _, info := range allInfos {
			if info.Name == config.Monitor.Name {
				monRect = info.Rect
				break
			}
		}
		if monRect.Right == 0 && monRect.Left == 0 {
			fmt.Printf("Monitor name '%s' not found, using first monitor\n", config.Monitor.Name)
			allInfos := getMonitorInfo()
			if len(allInfos) > 0 {
				monRect = allInfos[0].Rect
			}
		}
	} else {
		allInfos := getMonitorInfo()
		fmt.Printf("Found %d monitor(s)\n", len(allInfos))
		for i, info := range allInfos {
			orientation := "landscape"
			if info.IsPortrait {
				orientation = "portrait"
			}
			fmt.Printf("Monitor %d: Resolution=%dx%d (%s), Left=%d, Top=%d\n", i+1, info.Width, info.Height, orientation, info.Rect.Left, info.Rect.Top)
		}
		if len(allInfos) > 0 {
			monRect = allInfos[0].Rect
		}
	}

	hwndMain, _ = win32.CreateWindowEx(
		win32.WS_EX_TOPMOST|win32.WS_EX_LAYERED|win32.WS_EX_TOOLWINDOW,
		className,
		windowTitle,
		win32.WS_POPUP,
		int32(monRect.Left),
		int32(monRect.Top),
		int32(monRect.Right-monRect.Left),
		int32(monRect.Bottom-monRect.Top),
		0,
		0,
		hInstance,
		nil,
	)

	if hwndMain == 0 {
		panic("CreateWindowEx failed")
	}

	registerHotKey(hwndMain, config)

	var msg win32.MSG

	for {
		result, _ := win32.GetMessage(&msg, 0, 0, 0)
		if result == 0 {
			break
		}
		win32.TranslateMessage(&msg)
		win32.DispatchMessage(&msg)
	}
}

func loadConfig() (*Config, error) {
	configPath := getConfigPath()
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func getDefaultConfig() *Config {
	return &Config{
		HotKey: struct {
			Key         string   `json:"key"`
			Modifiers   []string `json:"modifiers"`
		}{
			Key:         "F",
			Modifiers:   []string{"Control", "Alt"},
		},
		Monitor: struct {
			Name     string `json:"name"`
			Width    int32  `json:"width"`
			Height   int32  `json:"height"`
		}{
			Name:     "",
			Width:    0,
			Height:   0,
		},
	}
}

func getConfigPath() string {
	exePath, err := os.Executable()
	if err != nil {
		return ""
	}
	exeDir := filepath.Dir(exePath)
	return filepath.Join(exeDir, "blankscreen.json")
}

func getMonitorRect(index int) (win32.RECT, bool) {
	var rect win32.RECT
	found := false
	currentIndex := 0

	callback := syscall.NewCallback(func(hmon uintptr, hdc win32.HDC, prect *win32.RECT, lParam win32.LPARAM) uintptr {
		if currentIndex == index {
			rect = *prect
			found = true
			return 0
		}
		currentIndex++
		return 1
	})

	win32.EnumDisplayMonitors(0, nil, callback, 0)

	return rect, found
}

func getMonitorCount() int {
	count := 0

	callback := syscall.NewCallback(func(hmon uintptr, hdc win32.HDC, prect *win32.RECT, lParam win32.LPARAM) uintptr {
		count++
		return 1
	})

	win32.EnumDisplayMonitors(0, nil, callback, 0)

	return count
}

func getMonitorRects() []win32.RECT {
	var rects []win32.RECT

	callback := syscall.NewCallback(func(hmon uintptr, hdc win32.HDC, prect *win32.RECT, lParam win32.LPARAM) uintptr {
		rects = append(rects, *prect)
		return 1
	})

	win32.EnumDisplayMonitors(0, nil, callback, 0)

	return rects
}

func findMonitorByResolution(width int32, height int32) win32.RECT {
	allInfos := getMonitorInfo()
	for _, info := range allInfos {
		if info.Width == width && info.Height == height {
			return info.Rect
		}
	}
	if len(allInfos) > 0 {
		return allInfos[0].Rect
	}
	return win32.RECT{}
}

func getMonitorInfo() []struct {
	Name     string
	Rect     win32.RECT
	Width    int32
	Height   int32
	IsPortrait bool
} {
	var infos []struct {
		Name     string
		Rect     win32.RECT
		Width    int32
		Height   int32
		IsPortrait bool
	}

	callback := syscall.NewCallback(func(hmon uintptr, hdc win32.HDC, prect *win32.RECT, lParam win32.LPARAM) uintptr {
		width := prect.Right - prect.Left
		height := prect.Bottom - prect.Top
		isPortrait := width < height

		name := fmt.Sprintf("%dx%d", width, height)
		if isPortrait {
			name = name + " (portrait)"
		}

		infos = append(infos, struct {
			Name     string
			Rect     win32.RECT
			Width    int32
			Height   int32
			IsPortrait bool
		}{
			Name:     name,
			Rect:     *prect,
			Width:    width,
			Height:   height,
			IsPortrait: isPortrait,
		})
		return 1
	})

	win32.EnumDisplayMonitors(0, nil, callback, 0)

	if len(infos) > 1 {
		for i, j := 0, len(infos)-1; i < j; i, j = i+1, j-1 {
			infos[i], infos[j] = infos[j], infos[i]
		}
	}

	return infos
}

func clampMonitor(monitor int, max int) int {
	if monitor < 0 {
		return 0
	}
	if monitor >= max {
		return max - 1
	}
	return monitor
}

func registerHotKey(hwnd win32.HWND, config *Config) {
	vk, err := getKeyCode(config.HotKey.Key)
	if err != nil {
		panic("Invalid key in config: " + err.Error())
	}

	modifiers := parseModifiers(config.HotKey.Modifiers)

	ok, _ := win32.RegisterHotKey(hwnd, 0, modifiers, vk)
	if ok == 0 {
		panic("RegisterHotKey failed")
	}
}

func getKeyCode(key string) (uint32, error) {
	keyUpper := strings.ToUpper(key)
	switch keyUpper {
	case "F1":
		return uint32(win32.VK_F1), nil
	case "F2":
		return uint32(win32.VK_F2), nil
	case "F3":
		return uint32(win32.VK_F3), nil
	case "F4":
		return uint32(win32.VK_F4), nil
	case "F5":
		return uint32(win32.VK_F5), nil
	case "F6":
		return uint32(win32.VK_F6), nil
	case "F7":
		return uint32(win32.VK_F7), nil
	case "F8":
		return uint32(win32.VK_F8), nil
	case "F9":
		return uint32(win32.VK_F9), nil
	case "F10":
		return uint32(win32.VK_F10), nil
	case "F11":
		return uint32(win32.VK_F11), nil
	case "F12":
		return uint32(win32.VK_F12), nil
	case "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
		"N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z":
		runeValue := []rune(key)[0]
		vk := win32.VkKeyScan(uint16(runeValue))
		return uint32(vk & 0xFF), nil
	default:
		return 0, fmt.Errorf("unknown key: %s", key)
	}
}

func parseModifiers(mods []string) win32.HOT_KEY_MODIFIERS {
	var result win32.HOT_KEY_MODIFIERS = win32.MOD_NOREPEAT
	for _, mod := range mods {
		switch strings.ToUpper(mod) {
		case "CONTROL":
			result |= win32.MOD_CONTROL
		case "ALT":
			result |= win32.MOD_ALT
		case "SHIFT":
			result |= win32.MOD_SHIFT
		case "WIN":
			result |= win32.MOD_WIN
		}
	}
	return result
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
