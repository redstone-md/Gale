//go:build linux

package glfw

import "github.com/go-gl/glfw/v3.3/glfw"

func nativeHandles(w *glfw.Window) (NativeHandles, error) {
	return NativeHandles{
		X11Window:  uintptr(w.GetX11Window()),
		X11Display: uintptr(glfw.GetX11Display()),
	}, nil
}
