// Package signal provides fine-grained reactive primitives used by Gale
// to drive incremental UI updates. The model is the same one popularised
// by SolidJS: signals hold mutable state, computed values derive from
// signals automatically tracking which they read, and effects re-run
// whenever any dependency changes.
//
// Goroutine safety: every public method on [Signal], [Computed], and
// [Effect] is safe to call from multiple goroutines. Auto-tracking is
// goroutine-local: a [Computed] or [Effect] body sees only the signals
// it reads on the goroutine that is currently evaluating it.
//
// Batching: wrap multiple [Signal.Set] calls in [Batch] to collapse
// their notifications into a single notification per subscriber, in the
// order the first dirty mark arrived.
package signal

import (
	"os"
	"sync"
)

// Signal is a mutable reactive container. Constructing one with [New]
// is the canonical entry point; the zero value of Signal is unusable
// because its mutex is embedded by value.
type Signal[T any] struct {
	mu    sync.RWMutex
	value T
	equal func(a, b T) bool
	subs  []*subscription
	name  string
}

type subscription struct {
	fn     func()
	queued bool // protected by the global batch mutex
}

// Option customises a [New] signal. Currently the only option is
// [WithEqual]; more knobs (debug labels, capacity hints) may be added
// later without breaking the constructor signature.
type Option[T any] func(*Signal[T])

// WithEqual installs an equality predicate. When set, [Signal.Set]
// performs a no-op when the new value compares equal to the old, which
// suppresses spurious notifications.
func WithEqual[T any](eq func(a, b T) bool) Option[T] {
	return func(s *Signal[T]) { s.equal = eq }
}

// New constructs a signal initialised to the given value.
func New[T any](initial T, opts ...Option[T]) *Signal[T] {
	s := &Signal[T]{value: initial}
	for _, o := range opts {
		o(s)
	}
	if s.name != "" {
		Register(s)
	}
	return s
}

// Get returns the current value. When called from inside a [Computed]
// or [Effect] evaluation it also registers the signal as a dependency
// of that evaluation.
func (s *Signal[T]) Get() T {
	if c := topTracker(); c != nil {
		c.add(s)
	}
	s.mu.RLock()
	v := s.value
	s.mu.RUnlock()
	return v
}

// Peek returns the current value without registering a dependency.
// Use it when reading a signal from a computed function but wanting
// not to subscribe to its changes.
func (s *Signal[T]) Peek() T {
	s.mu.RLock()
	v := s.value
	s.mu.RUnlock()
	return v
}

// Set writes a new value and notifies subscribers. If an equality
// predicate was supplied via [WithEqual] and reports equality with the
// previous value, the write is a no-op and no subscribers are called.
//
// When called inside [Batch] the notifications are deferred and
// deduplicated until the batch completes.
func (s *Signal[T]) Set(v T) {
	s.mu.Lock()
	if s.equal != nil && s.equal(s.value, v) {
		s.mu.Unlock()
		return
	}
	s.value = v
	var snapshot []*subscription
	if len(s.subs) > 0 {
		snapshot = make([]*subscription, len(s.subs))
		copy(snapshot, s.subs)
	}
	s.mu.Unlock()

	dispatch(snapshot)

	if s.name != "" && os.Getenv("GALE_DEV") == "1" {
		if stateFile := os.Getenv("GALE_STATE_FILE"); stateFile != "" {
			triggerAutoSave(stateFile)
		}
	}
}

// Update reads the current value, applies fn, and writes the result.
// It is a convenience for atomic-style update patterns; the read and
// write are not atomic with respect to other writers, so Update is
// safe for single-writer scenarios only.
func (s *Signal[T]) Update(fn func(T) T) {
	s.mu.Lock()
	old := s.value
	s.mu.Unlock()
	s.Set(fn(old))
}

// Subscribe registers fn to be invoked whenever the signal changes.
// The returned function unsubscribes; it is safe to call multiple times.
func (s *Signal[T]) Subscribe(fn func()) func() {
	sb := &subscription{fn: fn}
	s.mu.Lock()
	s.subs = append(s.subs, sb)
	s.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			for i, x := range s.subs {
				if x == sb {
					s.subs = append(s.subs[:i], s.subs[i+1:]...)
					break
				}
			}
			s.mu.Unlock()
		})
	}
}
