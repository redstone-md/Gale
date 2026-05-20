package signal

import "sync"

// Effect runs fn once, recording the signals and computeds it reads,
// and re-runs fn whenever any of them change. The returned dispose
// function unsubscribes the effect and stops further re-runs; it is
// safe to call dispose more than once.
//
// Effects are the bridge between reactive state and side effects:
// laying out a frame, sending a network request, updating non-reactive
// storage. Pure derivations should use [NewComputed] instead so
// callers control when work is performed.
func Effect(fn func()) (dispose func()) {
	e := &effect{fn: fn, deps: map[Subscribable]func(){}}
	e.run()
	var once sync.Once
	return func() {
		once.Do(e.dispose)
	}
}

type effect struct {
	fn       func()
	mu       sync.Mutex
	deps     map[Subscribable]func()
	disposed bool
}

func (e *effect) run() {
	e.mu.Lock()
	if e.disposed {
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()

	coll := newCollector()
	pushTracker(coll)
	e.fn()
	popTracker()

	e.mu.Lock()
	if e.disposed {
		// Effect was disposed while running; drop the freshly collected deps.
		e.mu.Unlock()
		return
	}
	for dep, unsub := range e.deps {
		if _, ok := coll.deps[dep]; !ok {
			unsub()
			delete(e.deps, dep)
		}
	}
	for dep := range coll.deps {
		if _, ok := e.deps[dep]; !ok {
			e.deps[dep] = dep.Subscribe(e.run)
		}
	}
	e.mu.Unlock()
}

func (e *effect) dispose() {
	e.mu.Lock()
	if e.disposed {
		e.mu.Unlock()
		return
	}
	e.disposed = true
	deps := e.deps
	e.deps = nil
	e.mu.Unlock()

	for _, unsub := range deps {
		unsub()
	}
}
