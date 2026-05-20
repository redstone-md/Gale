package animation

import (
	"sync"
	"time"

	"github.com/redstone-md/Gale/pkg/signal"
)

// EasingFunc maps an animation progress value t in [0, 1] to an eased value.
type EasingFunc func(t float32) float32

// Easing curves
func Linear(t float32) float32  { return t }
func EaseIn(t float32) float32  { return t * t }
func EaseOut(t float32) float32 { return t * (2 - t) }
func EaseInOut(t float32) float32 {
	if t < 0.5 {
		return 2 * t * t
	}
	return -1 + (4-2*t)*t
}

var (
	runningMu sync.Mutex
	running   = make(map[any]chan struct{})
)

// Animate updates a signal value towards a target over a given duration.
// If an animation is already running on the same signal, it will be cancelled.
// The returned channel is closed when the animation completes (or is cancelled).
func Animate(sig *signal.Signal[float32], target float32, duration time.Duration, ease EasingFunc) chan struct{} {
	done := make(chan struct{})
	cancel := make(chan struct{})

	runningMu.Lock()
	if oldCancel, exists := running[sig]; exists {
		close(oldCancel)
	}
	running[sig] = cancel
	runningMu.Unlock()

	startVal := sig.Peek()
	startTime := time.Now()

	if ease == nil {
		ease = Linear
	}

	go func() {
		defer close(done)

		runningMu.Lock()
		if active, exists := running[sig]; !exists || active != cancel {
			runningMu.Unlock()
			return
		}
		runningMu.Unlock()

		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()

		defer func() {
			runningMu.Lock()
			if active, exists := running[sig]; exists && active == cancel {
				delete(running, sig)
			}
			runningMu.Unlock()
		}()

		for {
			select {
			case <-cancel:
				return
			case <-ticker.C:
				elapsed := time.Since(startTime)
				if elapsed >= duration {
					sig.Set(target)
					return
				}

				t := float32(elapsed.Seconds() / duration.Seconds())
				val := startVal + (target-startVal)*ease(t)
				sig.Set(val)
			}
		}
	}()

	return done
}
