// Package glfw provides a [github.com/redstone-md/Gale/pkg/window]
// backend implemented on top of GLFW 3.3 through go-gl bindings. Import
// this package for side effects:
//
//	import _ "github.com/redstone-md/Gale/pkg/window/glfw"
//
// The init function registers the backend so a subsequent
// [window.Open] picks it up.
//
// GLFW is a cgo dependency that bundles its C sources inside the
// go-gl module, so no system glfw library is required on Linux,
// macOS, or Windows. A C toolchain (gcc/clang) is required at build
// time. The backend must run on the main OS thread; programs using
// this backend should call [runtime.LockOSThread] from their main
// goroutine.
package glfw

import (
	"errors"
	"fmt"
	"sync"
	"time"
	"unsafe"

	"github.com/go-gl/glfw/v3.3/glfw"

	"github.com/redstone-md/Gale/pkg/window"
)

func init() {
	window.Register(open)
}

var (
	initOnce sync.Once
	initErr  error
)

func ensureInit() error {
	initOnce.Do(func() {
		if err := glfw.Init(); err != nil {
			initErr = fmt.Errorf("glfw init: %w", err)
		}
	})
	return initErr
}

type glfwWindow struct {
	win *glfw.Window

	mu       sync.Mutex
	onEvent  []func(window.Event)
	onResize []func(int, int)
	closed   bool
	doneChan chan struct{}
}

func open(cfg window.Config) (window.Window, error) {
	if err := ensureInit(); err != nil {
		return nil, err
	}

	// We do not own any OpenGL context here; the GPU renderer attaches
	// its own surface via the native handle. Asking for NoAPI keeps
	// GLFW from creating a context.
	glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	glfw.WindowHint(glfw.Resizable, boolHint(cfg.Resizable))
	glfw.WindowHint(glfw.Decorated, boolHint(!cfg.Borderless))
	glfw.WindowHint(glfw.TransparentFramebuffer, boolHint(cfg.Transparent))

	w, err := glfw.CreateWindow(cfg.Width, cfg.Height, cfg.Title, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("glfw create window: %w", err)
	}
	if cfg.MinWidth > 0 || cfg.MinHeight > 0 {
		w.SetSizeLimits(cfg.MinWidth, cfg.MinHeight, glfw.DontCare, glfw.DontCare)
	}

	gw := &glfwWindow{
		win:      w,
		doneChan: make(chan struct{}),
	}
	gw.installCallbacks()
	return gw, nil
}

func boolHint(b bool) int {
	if b {
		return glfw.True
	}
	return glfw.False
}

func (g *glfwWindow) installCallbacks() {
	g.win.SetCursorPosCallback(func(_ *glfw.Window, x, y float64) {
		g.dispatch(window.Event{
			Kind:     window.EventPointerMove,
			PointerX: float32(x),
			PointerY: float32(y),
		})
	})
	g.win.SetMouseButtonCallback(func(_ *glfw.Window, btn glfw.MouseButton, action glfw.Action, mods glfw.ModifierKey) {
		x, y := g.win.GetCursorPos()
		kind := window.EventPointerUp
		if action == glfw.Press {
			kind = window.EventPointerDown
		}
		g.dispatch(window.Event{
			Kind:      kind,
			PointerX:  float32(x),
			PointerY:  float32(y),
			Button:    toButton(btn),
			Modifiers: toModifiers(mods),
		})
	})
	g.win.SetScrollCallback(func(_ *glfw.Window, dx, dy float64) {
		x, y := g.win.GetCursorPos()
		g.dispatch(window.Event{
			Kind:     window.EventScroll,
			PointerX: float32(x),
			PointerY: float32(y),
			ScrollDX: float32(dx),
			ScrollDY: float32(dy),
		})
	})
	g.win.SetKeyCallback(func(_ *glfw.Window, k glfw.Key, _ int, action glfw.Action, mods glfw.ModifierKey) {
		kind := window.EventKeyUp
		if action == glfw.Press || action == glfw.Repeat {
			kind = window.EventKeyDown
		}
		g.dispatch(window.Event{
			Kind:      kind,
			Key:       window.KeyCode(k),
			Modifiers: toModifiers(mods),
		})
	})
	g.win.SetCharCallback(func(_ *glfw.Window, r rune) {
		g.dispatch(window.Event{Kind: window.EventChar, Char: r})
	})
	g.win.SetSizeCallback(func(_ *glfw.Window, w, h int) {
		g.mu.Lock()
		listeners := append([]func(int, int){}, g.onResize...)
		g.mu.Unlock()
		for _, fn := range listeners {
			fn(w, h)
		}
	})
	g.win.SetFocusCallback(func(_ *glfw.Window, focused bool) {
		kind := window.EventBlur
		if focused {
			kind = window.EventFocus
		}
		g.dispatch(window.Event{Kind: kind})
	})
	g.win.SetCloseCallback(func(_ *glfw.Window) {
		g.dispatch(window.Event{Kind: window.EventClose})
	})
}

func toButton(b glfw.MouseButton) window.PointerButton {
	switch b {
	case glfw.MouseButtonLeft:
		return window.ButtonLeft
	case glfw.MouseButtonRight:
		return window.ButtonRight
	case glfw.MouseButtonMiddle:
		return window.ButtonMiddle
	default:
		return 0
	}
}

func toModifiers(m glfw.ModifierKey) window.Modifiers {
	var out window.Modifiers
	if m&glfw.ModShift != 0 {
		out |= window.ModShift
	}
	if m&glfw.ModControl != 0 {
		out |= window.ModControl
	}
	if m&glfw.ModAlt != 0 {
		out |= window.ModAlt
	}
	if m&glfw.ModSuper != 0 {
		out |= window.ModSuper
	}
	return out
}

func (g *glfwWindow) dispatch(ev window.Event) {
	g.mu.Lock()
	listeners := append([]func(window.Event){}, g.onEvent...)
	g.mu.Unlock()
	for _, fn := range listeners {
		fn(ev)
	}
}

func (g *glfwWindow) SetTitle(title string) {
	g.win.SetTitle(title)
}

func (g *glfwWindow) Size() (int, int) {
	return g.win.GetSize()
}

func (g *glfwWindow) SetSize(w, h int) {
	g.win.SetSize(w, h)
}

var (
	activeWindows   = make(map[*glfwWindow]func())
	activeWindowsMu sync.Mutex
	loopStarted     bool
)

func (g *glfwWindow) Close() {
	g.mu.Lock()
	if !g.closed {
		g.closed = true
		select {
		case <-g.doneChan:
		default:
			close(g.doneChan)
		}
	}
	g.mu.Unlock()
	g.win.SetShouldClose(true)
}

func (g *glfwWindow) Run(draw func()) error {
	activeWindowsMu.Lock()
	activeWindows[g] = draw
	isMain := !loopStarted
	if isMain {
		loopStarted = true
	}
	activeWindowsMu.Unlock()

	if isMain {
		defer func() {
			activeWindowsMu.Lock()
			loopStarted = false
			activeWindowsMu.Unlock()
		}()

		for {
			glfw.WaitEventsTimeout(frameInterval.Seconds())

			activeWindowsMu.Lock()
			if len(activeWindows) == 0 {
				activeWindowsMu.Unlock()
				break
			}

			// Copy keys to avoid concurrent modification
			windowsToDraw := make(map[*glfwWindow]func())
			for w, d := range activeWindows {
				windowsToDraw[w] = d
			}
			activeWindowsMu.Unlock()

			for w, d := range windowsToDraw {
				if w.win.ShouldClose() {
					w.cleanup()

					activeWindowsMu.Lock()
					delete(activeWindows, w)
					activeWindowsMu.Unlock()

					select {
					case <-w.doneChan:
					default:
						close(w.doneChan)
					}
					continue
				}

				if d != nil {
					d()
				}
			}
		}
	} else {
		<-g.doneChan
	}
	return nil
}

const targetFrameRate = 30

var frameInterval = time.Second / targetFrameRate

func (g *glfwWindow) cleanup() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.win != nil {
		g.win.Destroy()
		g.win = nil
	}
}

func (g *glfwWindow) OnEvent(fn func(window.Event)) {
	g.mu.Lock()
	g.onEvent = append(g.onEvent, fn)
	g.mu.Unlock()
}

func (g *glfwWindow) OnResize(fn func(w, h int)) {
	g.mu.Lock()
	g.onResize = append(g.onResize, fn)
	g.mu.Unlock()
}

// NativeHandles returns the platform-specific handles needed by GPU
// backends to attach a surface to the window. Callers are expected to
// type-assert the returned struct based on runtime.GOOS.
//
// The returned values are stable for the lifetime of the window.
func (g *glfwWindow) NativeHandles() (NativeHandles, error) {
	return nativeHandles(g.win)
}

// NativeHandles carries platform-specific window handles. Only the
// fields relevant to the current OS are populated; the rest are zero.
type NativeHandles struct {
	// Win32HWND is the HWND on Windows.
	Win32HWND unsafe.Pointer
	// Win32HINSTANCE is the HINSTANCE on Windows.
	Win32HINSTANCE unsafe.Pointer
	// X11Window is the X11 window id on Linux.
	X11Window uintptr
	// X11Display is the X11 display pointer on Linux.
	X11Display unsafe.Pointer
	// CocoaWindow is the NSWindow pointer on macOS.
	CocoaWindow unsafe.Pointer
	// WaylandSurface is the wl_surface pointer on Wayland.
	WaylandSurface unsafe.Pointer
	// WaylandDisplay is the wl_display pointer on Wayland.
	WaylandDisplay unsafe.Pointer
}

// ErrUnsupportedPlatform is returned by [glfwWindow.NativeHandles] when
// the current OS is one the backend has no native-handle code for.
var ErrUnsupportedPlatform = errors.New("glfw: native handles not implemented for this platform")
