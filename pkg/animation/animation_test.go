package animation

import (
	"testing"
	"time"

	"github.com/redstone-md/Gale/pkg/signal"
)

func TestAnimateCompletes(t *testing.T) {
	sig := signal.New[float32](0.0)
	done := Animate(sig, 1.0, 100*time.Millisecond, Linear)

	select {
	case <-done:
		// Success
	case <-time.After(500 * time.Millisecond):
		t.Fatal("animation timed out")
	}

	if sig.Get() != 1.0 {
		t.Errorf("expected final value 1.0, got %v", sig.Get())
	}
}

func TestAnimateCancellation(t *testing.T) {
	sig := signal.New[float32](0.0)
	done1 := Animate(sig, 10.0, 500*time.Millisecond, Linear)

	time.Sleep(50 * time.Millisecond)

	// Start second animation which should cancel the first
	done2 := Animate(sig, 1.0, 100*time.Millisecond, Linear)

	select {
	case <-done1:
		// First should finish immediately (cancelled)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("first animation was not cancelled/closed")
	}

	select {
	case <-done2:
		// Second should finish normally
	case <-time.After(300 * time.Millisecond):
		t.Fatal("second animation timed out")
	}

	if sig.Get() != 1.0 {
		t.Errorf("expected final value 1.0, got %v", sig.Get())
	}
}
