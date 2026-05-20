//go:build windows

package glfw

import (
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func nativeHandles(w *glfw.Window) (NativeHandles, error) {
	hwnd := w.GetWin32Window()
	return NativeHandles{
		Win32HWND: uintptr(unsafe.Pointer(hwnd)), //nolint:gosec // GLFW returns a C HWND we forward to native APIs.
	}, nil
}
