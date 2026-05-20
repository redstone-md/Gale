package signal

import "sync"

// Computed is a derived reactive value. Its function reads other
// signals (or other computeds), and Computed automatically tracks
// which it read on the most recent evaluation. When any of those
// dependencies change, Computed marks itself dirty and re-evaluates
// the next time [Computed.Get] is called or, if it has its own
// subscribers, immediately so they observe a consistent value.
type Computed[T any] struct {
	fn func() T

	mu       sync.Mutex
	value    T
	hasValue bool
	dirty    bool
	deps     map[Subscribable]func()
	subs     []*subscription
	equal    func(a, b T) bool
}

// ComputedOption customises [NewComputed].
type ComputedOption[T any] func(*Computed[T])

// WithComputedEqual installs an equality predicate. Re-evaluations that
// produce a value equal to the previous one will not notify subscribers.
func WithComputedEqual[T any](eq func(a, b T) bool) ComputedOption[T] {
	return func(c *Computed[T]) { c.equal = eq }
}

// NewComputed constructs a computed signal. The function is not invoked
// until the first [Computed.Get]; subsequent invocations are cached until
// a dependency reports a change.
func NewComputed[T any](fn func() T, opts ...ComputedOption[T]) *Computed[T] {
	c := &Computed[T]{fn: fn, dirty: true, deps: map[Subscribable]func(){}}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Get returns the current derived value, recomputing if a dependency
// reported a change since the last evaluation. Like [Signal.Get] it
// registers this computed as a dependency of any outer tracked scope.
func (c *Computed[T]) Get() T {
	if t := topTracker(); t != nil {
		t.add(c)
	}
	c.mu.Lock()
	if !c.dirty && c.hasValue {
		v := c.value
		c.mu.Unlock()
		return v
	}
	c.mu.Unlock()

	c.recompute()

	c.mu.Lock()
	v := c.value
	c.mu.Unlock()
	return v
}

// Peek returns the cached value without recomputing or registering a
// dependency. Useful from debugging tooling. If the value has never been
// computed, returns the zero value.
func (c *Computed[T]) Peek() T {
	c.mu.Lock()
	v := c.value
	c.mu.Unlock()
	return v
}

// Subscribe registers fn to be invoked whenever the computed value
// changes. Subscribing also opts the computed into eager evaluation:
// dependency changes will recompute the value and notify all subscribers
// even if nothing calls Get.
func (c *Computed[T]) Subscribe(fn func()) func() {
	sb := &subscription{fn: fn}
	c.mu.Lock()
	c.subs = append(c.subs, sb)
	wasEmpty := len(c.subs) == 1
	c.mu.Unlock()

	if wasEmpty && c.dirty {
		c.recompute()
	}

	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			for i, x := range c.subs {
				if x == sb {
					c.subs = append(c.subs[:i], c.subs[i+1:]...)
					break
				}
			}
			c.mu.Unlock()
		})
	}
}

func (c *Computed[T]) recompute() {
	coll := newCollector()
	pushTracker(coll)
	newValue := c.fn()
	popTracker()

	c.mu.Lock()
	prev := c.value
	hadValue := c.hasValue
	c.value = newValue
	c.hasValue = true
	c.dirty = false

	// Diff dependency set: unsubscribe from deps we no longer read,
	// subscribe to new ones. This keeps the watcher graph minimal.
	for dep, unsub := range c.deps {
		if _, ok := coll.deps[dep]; !ok {
			unsub()
			delete(c.deps, dep)
		}
	}
	for dep := range coll.deps {
		if _, ok := c.deps[dep]; !ok {
			c.deps[dep] = dep.Subscribe(c.markDirty)
		}
	}

	changed := !hadValue || c.equal == nil || !c.equal(prev, newValue)
	var snapshot []*subscription
	if changed && len(c.subs) > 0 {
		snapshot = make([]*subscription, len(c.subs))
		copy(snapshot, c.subs)
	}
	c.mu.Unlock()

	if changed {
		dispatch(snapshot)
	}
}

func (c *Computed[T]) markDirty() {
	c.mu.Lock()
	c.dirty = true
	hasSubs := len(c.subs) > 0
	c.mu.Unlock()

	if hasSubs {
		c.recompute()
	}
}
