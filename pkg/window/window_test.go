package window

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestOpenWithoutBackend(t *testing.T) {
	// Reset backend to nil to assert the error path.
	Register(nil)
	defer UseHeadless()

	_, err := Open(Config{})
	if !errors.Is(err, ErrNoBackend) {
		t.Errorf("Open without backend: got %v, want ErrNoBackend", err)
	}
}

func TestHeadlessBackendApplied(t *testing.T) {
	UseHeadless()
	w, err := Open(Config{Title: "Test"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	hw, _ := w.Size()
	if hw <= 0 {
		t.Errorf("default width not applied: %d", hw)
	}
}

func TestHeadlessSize(t *testing.T) {
	UseHeadless()
	w, _ := Open(Config{Width: 400, Height: 300})
	gotW, gotH := w.Size()
	if gotW != 400 || gotH != 300 {
		t.Errorf("Size = (%d,%d), want (400,300)", gotW, gotH)
	}
}

func TestHeadlessSetSizeFiresResize(t *testing.T) {
	UseHeadless()
	w, _ := Open(Config{Width: 100, Height: 100})
	var gotW, gotH int32
	w.OnResize(func(nw, nh int) {
		atomic.StoreInt32(&gotW, int32(nw))
		atomic.StoreInt32(&gotH, int32(nh))
	})
	w.SetSize(200, 150)
	if atomic.LoadInt32(&gotW) != 200 || atomic.LoadInt32(&gotH) != 150 {
		t.Errorf("resize listener got (%d,%d), want (200,150)", gotW, gotH)
	}
}

func TestHeadlessRunCallsDraw(t *testing.T) {
	UseHeadless()
	w, _ := Open(Config{})
	hw := w.(*headlessWindow)
	hw.MaxFrames = 3

	var calls int32
	if err := w.Run(func() { atomic.AddInt32(&calls, 1) }); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Errorf("draw called %d times, want 3", got)
	}
}

func TestHeadlessEmitDispatchesEvent(t *testing.T) {
	UseHeadless()
	w, _ := Open(Config{})
	hw := w.(*headlessWindow)

	var got Event
	w.OnEvent(func(ev Event) { got = ev })
	hw.emit(Event{Kind: EventKeyDown, Key: KeyCode(65)})
	if got.Kind != EventKeyDown || got.Key != 65 {
		t.Errorf("event dispatched wrong: %+v", got)
	}
}

func TestEventModifiers(t *testing.T) {
	m := ModShift | ModControl
	if !m.Has(ModShift) {
		t.Error("Has(Shift) false")
	}
	if !m.Has(ModControl) {
		t.Error("Has(Control) false")
	}
	if m.Has(ModAlt) {
		t.Error("Has(Alt) should be false")
	}
}

func TestCloseStopsRun(t *testing.T) {
	UseHeadless()
	w, _ := Open(Config{})
	hw := w.(*headlessWindow)
	hw.MaxFrames = 1000 // very high so Close is what stops it

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		_ = w.Run(func() {})
	}()

	// Allow at least one frame to enter the loop.
	hw.mu.Lock()
	hw.closed = true
	hw.mu.Unlock()

	<-closed
}
