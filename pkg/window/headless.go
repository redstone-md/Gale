package window

import "sync"

// headlessWindow is the test-friendly stub backend. It records every
// state change so tests can assert against the resulting trace, and
// its [Window.Run] loop terminates synchronously once a frame budget
// is exhausted or the window is closed.
type headlessWindow struct {
	mu sync.Mutex

	title  string
	width  int
	height int

	closed bool

	onEvent  []func(Event)
	onResize []func(w, h int)

	// MaxFrames bounds Run loops so tests cannot hang. Each call to Run
	// decrements an internal counter and exits when it reaches zero.
	MaxFrames int

	// LastFrames stores how many frames were drawn by the most recent
	// Run invocation, for inspection by tests.
	LastFrames int
}

func newHeadless(cfg Config) (Window, error) {
	return &headlessWindow{
		title:     cfg.Title,
		width:     cfg.Width,
		height:    cfg.Height,
		MaxFrames: 1,
	}, nil
}

func (h *headlessWindow) SetTitle(title string) {
	h.mu.Lock()
	h.title = title
	h.mu.Unlock()
}

func (h *headlessWindow) Size() (int, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.width, h.height
}

func (h *headlessWindow) SetSize(w, hgt int) {
	h.mu.Lock()
	h.width = w
	h.height = hgt
	listeners := append([]func(int, int){}, h.onResize...)
	h.mu.Unlock()
	for _, fn := range listeners {
		fn(w, hgt)
	}
}

func (h *headlessWindow) Close() {
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
}

func (h *headlessWindow) Run(draw func()) error {
	frames := 0
	for {
		h.mu.Lock()
		if h.closed {
			h.LastFrames = frames
			h.mu.Unlock()
			return nil
		}
		budget := h.MaxFrames
		h.mu.Unlock()
		if draw != nil {
			draw()
		}
		frames++
		if budget > 0 && frames >= budget {
			h.mu.Lock()
			h.LastFrames = frames
			h.closed = true
			h.mu.Unlock()
			return nil
		}
	}
}

func (h *headlessWindow) OnEvent(fn func(Event)) {
	h.mu.Lock()
	h.onEvent = append(h.onEvent, fn)
	h.mu.Unlock()
}

func (h *headlessWindow) OnResize(fn func(w, h int)) {
	h.mu.Lock()
	h.onResize = append(h.onResize, fn)
	h.mu.Unlock()
}

// emit is used by tests to simulate input events arriving from the OS.
// It is unexported because production code never calls it directly; the
// glfw backend bypasses headless entirely.
func (h *headlessWindow) emit(ev Event) {
	h.mu.Lock()
	listeners := append([]func(Event){}, h.onEvent...)
	h.mu.Unlock()
	for _, fn := range listeners {
		fn(ev)
	}
}
