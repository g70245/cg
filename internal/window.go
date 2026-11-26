package internal

import (
	"fmt"
	"regexp"
	"syscall"
	"unsafe"

	"github.com/g70245/win"
)

var getWindowTextW = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowTextW")

// WindowTitle reads a title without activating or sending input to the window.
func WindowTitle(hWnd win.HWND) (string, error) {
	buffer := make([]uint16, 4096)
	n, _, err := getWindowTextW.Call(uintptr(hWnd), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if n == 0 {
		return "", fmt.Errorf("read window title: empty or unavailable title (%v)", err)
	}
	if n >= uintptr(len(buffer)-1) {
		return "", fmt.Errorf("read window title: truncated title")
	}
	return syscall.UTF16ToString(buffer[:n]), nil
}

var (
	CLASS_PATTERN = `^Blue$|^Sandbox:CG\d+:Blue$`
)

func FindWindows() map[string]win.HWND {
	handles := make(map[string]win.HWND)

	lpEnumFunc := syscall.NewCallback(func(h syscall.Handle, p uintptr) uintptr {

		maxCount := 260
		result := make([]uint16, maxCount)

		win.GetClassName(win.HWND(h), &result[0], maxCount)

		re := regexp.MustCompile(CLASS_PATTERN)

		if re.MatchString(syscall.UTF16ToString(result)) {
			handles[fmt.Sprint(h)] = win.HWND(h)
		}
		return 1 // continue
	})

	win.EnumChildWindows(0, lpEnumFunc, 0)

	return handles
}
