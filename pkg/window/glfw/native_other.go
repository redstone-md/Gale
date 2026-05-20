//go:build !windows && !linux && !darwin

package glfw

import "github.com/go-gl/glfw/v3.3/glfw"

func nativeHandles(w *glfw.Window) (NativeHandles, error) {
	_ = w
	return NativeHandles{}, ErrUnsupportedPlatform
}
