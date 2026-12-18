package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// systemDLL loads a DLL strictly from Windows' System32 directory so a DLL
// planted next to the portable executable cannot hijack non-sysdll libraries
// such as pdh.dll, mfplat.dll or mfreadwrite.dll.
func systemDLL(name string) *syscall.LazyDLL {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	return syscall.NewLazyDLL(filepath.Join(root, "System32", name))
}

var (
	user32                    = systemDLL("user32.dll")
	getAsyncKeyState          = user32.NewProc("GetAsyncKeyState")
	getSystemMetrics          = user32.NewProc("GetSystemMetrics")
	registerWindowMessageW    = user32.NewProc("RegisterWindowMessageW")
	changeWindowMessageFilter = user32.NewProc("ChangeWindowMessageFilter")
	enumWindows               = user32.NewProc("EnumWindows")
	getWindowThreadProcessId  = user32.NewProc("GetWindowThreadProcessId")
	getWindowTextW            = user32.NewProc("GetWindowTextW")
	getWindowLongW            = user32.NewProc("GetWindowLongW")
	setWindowLongW            = user32.NewProc("SetWindowLongW")
	setWindowPos              = user32.NewProc("SetWindowPos")
)

func init() {
	// If the app is launched elevated, UIPI would otherwise block
	// Explorer's taskbar and drag messages across integrity levels.
	const msgfltAdd = 1
	for _, name := range []string{"TaskbarButtonCreated", "TaskbarCreated"} {
		if p, err := syscall.UTF16PtrFromString(name); err == nil {
			if msg, _, _ := registerWindowMessageW.Call(uintptr(unsafe.Pointer(p))); msg != 0 {
				changeWindowMessageFilter.Call(msg, msgfltAdd)
			}
		}
	}
	for _, msg := range []uintptr{0x0233 /* WM_DROPFILES */, 0x0049 /* WM_COPYGLOBALDATA */, 0x004A /* WM_COPYDATA */} {
		changeWindowMessageFilter.Call(msg, msgfltAdd)
	}
}

// markToolWindow gives this process's window with the given title
// WS_EX_TOOLWINDOW (and clears WS_EX_APPWINDOW), so Windows itself keeps it
// out of the taskbar and Alt+Tab regardless of elevation or Explorer timing.
func markToolWindow(title string) {
	const (
		gwlExStyle     = ^uintptr(20 - 1) // -20
		wsExToolWindow = 0x00000080
		wsExAppWindow  = 0x00040000
		swpNoSize      = 0x0001
		swpNoMove      = 0x0002
		swpNoZOrder    = 0x0004
		swpNoActivate  = 0x0010
		swpFrameChange = 0x0020
	)
	self := uint32(os.Getpid())
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != self {
			return 1
		}
		var buf [256]uint16
		n, _, _ := getWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 || syscall.UTF16ToString(buf[:n]) != title {
			return 1
		}
		ex, _, _ := getWindowLongW.Call(hwnd, gwlExStyle)
		want := (ex | wsExToolWindow) &^ wsExAppWindow
		if want != ex {
			setWindowLongW.Call(hwnd, gwlExStyle, want)
			setWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChange)
		}
		return 1
	})
	enumWindows.Call(cb, 0)
}

const (
	vkLButton    = 0x01
	vkRButton    = 0x02
	smSwapButton = 23
)

// mouseDown reports whether the primary mouse button is down.
func mouseDown() bool {
	vk := uintptr(vkLButton)
	if swapped, _, _ := getSystemMetrics.Call(smSwapButton); swapped != 0 {
		vk = vkRButton
	}
	r, _, _ := getAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}
