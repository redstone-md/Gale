//go:build darwin

package glfw

import "github.com/go-gl/glfw/v3.3/glfw"

func nativeHandles(w *glfw.Window) (NativeHandles, error) {
	return NativeHandles{
		CocoaWindow: uintptr(w.GetCocoaWindow()),
	}, nil
}
