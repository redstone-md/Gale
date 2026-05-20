// Package window abstracts the host operating system's windowing and
// input layer so the rest of Gale never touches GLFW, Cocoa, Win32, or
// X11 directly. The default build links no native dependencies; a
// concrete backend is opted into by importing a sub-package whose init
// function calls [Register].
//
//	import (
//	    "github.com/redstone-md/Gale/pkg/window"
//	    _ "github.com/redstone-md/Gale/pkg/window/glfw"
//	)
//
// Without any backend imported, [Open] returns a headless stub that
// records calls for tests but does not present pixels.
package window

import (
	"errors"
	"sync"
)

// Config carries the parameters of a window. Fields with zero values
// fall back to platform-appropriate defaults: 800x600 client area,
// title "Gale Window", no min size.
type Config struct {
	Title       string
	Width       int
	Height      int
	MinWidth    int
	MinHeight   int
	Resizable   bool
	Borderless  bool
	Transparent bool
}

// Window is a single OS-level window. Implementations are not safe
// for concurrent use — every method must be invoked on the goroutine
// that called [Window.Run].
type Window interface {
	SetTitle(title string)
	Size() (width, height int)
	SetSize(width, height int)
	Close()

	// Run drives the event loop until the window is closed. The draw
	// callback is invoked once per frame on the main thread. Run is
	// allowed to lock the OS thread; callers should themselves call
	// [runtime.LockOSThread] before invoking it.
	Run(draw func()) error

	// OnEvent registers an input/lifecycle event listener. Listeners
	// are invoked synchronously on the main thread.
	OnEvent(fn func(Event))

	// OnResize registers a resize listener. The new client-area size
	// is passed in device-independent pixels.
	OnResize(fn func(width, height int))
}

// EventKind enumerates the kinds of user input and lifecycle events.
type EventKind uint8

const (
	EventPointerMove EventKind = iota + 1
	EventPointerDown
	EventPointerUp
	EventScroll
	EventKeyDown
	EventKeyUp
	EventChar
	EventClose
	EventFocus
	EventBlur
)

// Event carries all the data of a single input or lifecycle event.
// Backends fill only the fields relevant to Kind; the rest stay at
// their zero values.
type Event struct {
	Kind EventKind

	// Pointer-related (Move/Down/Up/Scroll).
	PointerX float32
	PointerY float32
	Button   PointerButton
	ScrollDX float32
	ScrollDY float32

	// Keyboard-related (KeyDown/KeyUp/Char).
	Key  KeyCode
	Char rune

	// Modifiers active when the event fired.
	Modifiers Modifiers
}

// PointerButton identifies a pointer button.
type PointerButton uint8

const (
	ButtonLeft PointerButton = iota + 1
	ButtonRight
	ButtonMiddle
)

// KeyCode identifies a physical key. The numbering matches GLFW's
// constants so a GLFW backend can pass them through without translation.
type KeyCode uint16

// Modifiers is a bitmask of active modifier keys.
type Modifiers uint8

const (
	ModShift Modifiers = 1 << iota
	ModControl
	ModAlt
	ModSuper
)

// Has reports whether m has the given modifier set.
func (m Modifiers) Has(other Modifiers) bool { return m&other != 0 }

// ErrNoBackend is returned by [Open] when no backend has registered
// itself and the application has not selected the headless backend
// explicitly via [UseHeadless].
var ErrNoBackend = errors.New("window: no backend registered; import a backend sub-package")

// Backend constructs a Window for the host platform. A backend
// registers itself via [Register]; importing the GLFW sub-package is
// the standard way to wire it up.
type Backend func(Config) (Window, error)

var (
	backendMu sync.RWMutex
	backend   Backend
)

// Register installs a backend factory. The most recently registered
// backend wins, which lets tests substitute a backend by importing a
// fake sub-package after the real one.
func Register(b Backend) {
	backendMu.Lock()
	backend = b
	backendMu.Unlock()
}

// UseHeadless explicitly selects the bundled headless backend. This is
// the default for tests; it never displays pixels and silently consumes
// every Window method call.
func UseHeadless() { Register(newHeadless) }

// HasBackend reports whether a Backend has been registered. It is
// primarily useful for backend sub-package tests that need to verify
// their init function wired up the framework correctly.
func HasBackend() bool {
	backendMu.RLock()
	defer backendMu.RUnlock()
	return backend != nil
}

// Open creates a window using the registered backend. Without any
// backend installed it returns [ErrNoBackend].
func Open(cfg Config) (Window, error) {
	cfg = applyDefaults(cfg)
	backendMu.RLock()
	b := backend
	backendMu.RUnlock()
	if b == nil {
		return nil, ErrNoBackend
	}
	return b(cfg)
}

func applyDefaults(cfg Config) Config {
	if cfg.Title == "" {
		cfg.Title = "Gale Window"
	}
	if cfg.Width <= 0 {
		cfg.Width = 800
	}
	if cfg.Height <= 0 {
		cfg.Height = 600
	}
	return cfg
}
