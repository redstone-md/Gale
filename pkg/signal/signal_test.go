package signal

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSignalGetSet(t *testing.T) {
	s := New(42)
	if s.Get() != 42 {
		t.Errorf("Get = %v, want 42", s.Get())
	}
	s.Set(99)
	if s.Get() != 99 {
		t.Errorf("Get after Set = %v, want 99", s.Get())
	}
}

func TestSignalPeekDoesNotTrack(t *testing.T) {
	a := New(1)
	b := New(2)
	// Build a computed that Peeks at b but Gets a.
	c := NewComputed(func() int {
		return a.Get() + b.Peek()
	})
	if c.Get() != 3 {
		t.Fatalf("initial = %v, want 3", c.Get())
	}
	// Changing b should NOT cause c to update (it was peeked).
	b.Set(100)
	if c.Get() != 3 {
		t.Errorf("c reacted to peeked dep: %v", c.Get())
	}
	// Changing a SHOULD update c.
	a.Set(10)
	if c.Get() != 110 {
		t.Errorf("c did not pick up tracked dep update: %v", c.Get())
	}
}

func TestSignalSubscribe(t *testing.T) {
	s := New(0)
	var calls int32
	unsub := s.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	s.Set(1)
	s.Set(2)
	s.Set(3)
	if atomic.LoadInt32(&calls) != 3 {
		t.Errorf("calls = %v, want 3", calls)
	}
	unsub()
	s.Set(4)
	if atomic.LoadInt32(&calls) != 3 {
		t.Errorf("subscriber fired after unsub: %v", calls)
	}
	// Double unsubscribe must be a no-op.
	unsub()
}

func TestSignalEqualSuppressesNoOp(t *testing.T) {
	s := New(0, WithEqual(func(a, b int) bool { return a == b }))
	var calls int32
	s.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	s.Set(0)
	s.Set(0)
	if atomic.LoadInt32(&calls) != 0 {
		t.Errorf("equality should have suppressed: calls = %v", calls)
	}
	s.Set(1)
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("after change, calls = %v, want 1", calls)
	}
}

func TestSignalUpdate(t *testing.T) {
	s := New(10)
	s.Update(func(v int) int { return v * 2 })
	if s.Get() != 20 {
		t.Errorf("Update result = %v, want 20", s.Get())
	}
}

func TestComputedBasic(t *testing.T) {
	a := New(2)
	b := New(3)
	c := NewComputed(func() int { return a.Get() * b.Get() })
	if c.Get() != 6 {
		t.Fatalf("c = %v, want 6", c.Get())
	}
	a.Set(5)
	if c.Get() != 15 {
		t.Errorf("after a.Set: c = %v, want 15", c.Get())
	}
	b.Set(4)
	if c.Get() != 20 {
		t.Errorf("after b.Set: c = %v, want 20", c.Get())
	}
}

func TestComputedDynamicDeps(t *testing.T) {
	cond := New(true)
	a := New(1)
	b := New(100)
	var aReads, bReads int32
	c := NewComputed(func() int {
		if cond.Get() {
			atomic.AddInt32(&aReads, 1)
			return a.Get()
		}
		atomic.AddInt32(&bReads, 1)
		return b.Get()
	})
	// Initial: reads cond+a.
	if c.Get() != 1 {
		t.Fatalf("initial = %v, want 1", c.Get())
	}
	// Changing b should not trigger recompute (not in current deps).
	b.Set(200)
	if c.Get() != 1 {
		t.Errorf("b should not affect c when cond=true: %v", c.Get())
	}
	// Flip cond: now c depends on cond+b.
	cond.Set(false)
	if c.Get() != 200 {
		t.Errorf("after cond flip: c = %v, want 200", c.Get())
	}
	// Changing a should no longer trigger recompute.
	a.Set(999)
	if c.Get() != 200 {
		t.Errorf("a should not affect c when cond=false: %v", c.Get())
	}
}

func TestComputedSubscribeEager(t *testing.T) {
	a := New(1)
	c := NewComputed(func() int { return a.Get() * 10 })
	var got int32
	unsub := c.Subscribe(func() {
		atomic.StoreInt32(&got, int32(c.Peek()))
	})
	a.Set(5)
	if atomic.LoadInt32(&got) != 50 {
		t.Errorf("eager notify failed: got = %v want 50", got)
	}
	unsub()
}

func TestComputedEqualSuppresses(t *testing.T) {
	a := New(2)
	c := NewComputed(
		func() int { return a.Get() % 3 },
		WithComputedEqual(func(x, y int) bool { return x == y }),
	)
	// Prime before subscribing so the initial computation doesn't count
	// as a notification; subscribers should only see subsequent changes.
	c.Get()

	var calls int32
	c.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	a.Set(5) // 5 % 3 = 2, same as previous (2 % 3 = 2): suppressed
	if atomic.LoadInt32(&calls) != 0 {
		t.Errorf("computed equal should suppress: calls = %v", calls)
	}
	a.Set(7) // 7 % 3 = 1, different: must notify
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("expected 1 notify after real change: calls = %v", calls)
	}
}

func TestEffectInitialAndUpdate(t *testing.T) {
	a := New(0)
	var seen []int
	var mu sync.Mutex
	dispose := Effect(func() {
		v := a.Get()
		mu.Lock()
		seen = append(seen, v)
		mu.Unlock()
	})
	a.Set(1)
	a.Set(2)
	dispose()
	a.Set(3)
	mu.Lock()
	defer mu.Unlock()
	if got := seen; len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 2 {
		t.Errorf("effect history = %v, want [0 1 2]", got)
	}
}

func TestEffectDisposeIsIdempotent(t *testing.T) {
	a := New(0)
	dispose := Effect(func() { _ = a.Get() })
	dispose()
	dispose()
	// Should not panic and should not subscribe again.
}

func TestBatchDeduplicates(t *testing.T) {
	a := New(0)
	var calls int32
	a.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	Batch(func() {
		a.Set(1)
		a.Set(2)
		a.Set(3)
	})
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("batch dedup failed: calls = %v, want 1", calls)
	}
	if a.Get() != 3 {
		t.Errorf("last value lost: %v", a.Get())
	}
}

func TestBatchNested(t *testing.T) {
	a := New(0)
	var calls int32
	a.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	Batch(func() {
		a.Set(1)
		Batch(func() {
			a.Set(2)
			a.Set(3)
		})
		a.Set(4)
	})
	if atomic.LoadInt32(&calls) != 1 {
		t.Errorf("nested batch should flush only at outer: calls = %v", calls)
	}
}

func TestBatchMultipleSubscribersOrder(t *testing.T) {
	a := New(0)
	var order []string
	var mu sync.Mutex
	a.Subscribe(func() {
		mu.Lock()
		order = append(order, "first")
		mu.Unlock()
	})
	a.Subscribe(func() {
		mu.Lock()
		order = append(order, "second")
		mu.Unlock()
	})
	Batch(func() {
		a.Set(1)
		a.Set(2)
	})
	mu.Lock()
	defer mu.Unlock()
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Errorf("subscriber order broken: %v", order)
	}
}

func TestConcurrentSet(t *testing.T) {
	s := New(0)
	var calls int32
	s.Subscribe(func() { atomic.AddInt32(&calls, 1) })
	var wg sync.WaitGroup
	const N = 100
	const G = 8
	for g := 0; g < G; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < N; i++ {
				s.Set(g*N + i)
			}
		}(g)
	}
	wg.Wait()
	if atomic.LoadInt32(&calls) != int32(N*G) {
		t.Errorf("expected %d notifies, got %d", N*G, calls)
	}
}

func TestComputedChain(t *testing.T) {
	a := New(1)
	b := NewComputed(func() int { return a.Get() * 2 })
	c := NewComputed(func() int { return b.Get() + 1 })
	if c.Get() != 3 {
		t.Fatalf("initial chain: c = %v, want 3", c.Get())
	}
	a.Set(10)
	if c.Get() != 21 {
		t.Errorf("after a.Set(10): c = %v, want 21", c.Get())
	}
}

func TestEffectStopsHoldingDeps(t *testing.T) {
	// Disposed effect should release its subscription on the signal,
	// so the signal's subs slice shrinks. We can't observe directly
	// without poking internals, so we test behaviour: setting after
	// dispose must not allocate a goroutine for the dead callback.
	a := New(0)
	var live int32
	dispose := Effect(func() {
		_ = a.Get()
		atomic.AddInt32(&live, 1)
	})
	if atomic.LoadInt32(&live) != 1 {
		t.Fatalf("initial run missing")
	}
	dispose()
	for i := 0; i < 100; i++ {
		a.Set(i + 1)
	}
	if atomic.LoadInt32(&live) != 1 {
		t.Errorf("effect ran %v times after dispose", live-1)
	}
	// Confirm internal subs slice is empty by asserting via a fresh
	// subscription that returns the only remaining subscriber.
	gotInternalCheck := false
	a.mu.RLock()
	gotInternalCheck = len(a.subs) == 0
	a.mu.RUnlock()
	if !gotInternalCheck {
		t.Errorf("signal still holds subscribers after effect dispose")
	}
}

func TestNoTrackingFastPath(t *testing.T) {
	// When no tracking context is active, Get must not allocate
	// goroutine-id storage. Verify trackingActive is zero.
	if v := trackingActive.Load(); v != 0 {
		t.Errorf("trackingActive should be 0 at idle, got %v", v)
	}
	s := New(7)
	for i := 0; i < 1000; i++ {
		_ = s.Get()
	}
	if v := trackingActive.Load(); v != 0 {
		t.Errorf("trackingActive leaked: %v", v)
	}
}

func TestTrackerStackDoesNotLeakBetweenGoroutines(t *testing.T) {
	a := New(1)
	b := New(2)
	c := NewComputed(func() int { return a.Get() })
	d := NewComputed(func() int { return b.Get() })

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = c.Get()
				a.Set(j)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = d.Get()
				b.Set(j)
			}
		}()
	}
	wg.Wait()

	// Force GC so the trackers map can shed any leftover goroutine-ID
	// entries from disposed goroutines.
	runtime.GC()
	time.Sleep(10 * time.Millisecond)

	// After all goroutines exit, no trackers should remain.
	trackerMu.RLock()
	n := len(trackers)
	trackerMu.RUnlock()
	if n != 0 {
		t.Errorf("trackers map leaked %v entries", n)
	}
}

func BenchmarkSignalGetUntracked(b *testing.B) {
	s := New(42)
	b.ReportAllocs()
	b.ResetTimer()
	var sink int
	for i := 0; i < b.N; i++ {
		sink = s.Get()
	}
	_ = sink
}

func BenchmarkSignalSetNoSubs(b *testing.B) {
	s := New(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(i)
	}
}

func BenchmarkComputedGetCached(b *testing.B) {
	a := New(1)
	c := NewComputed(func() int { return a.Get() * 2 })
	c.Get() // prime
	b.ReportAllocs()
	b.ResetTimer()
	var sink int
	for i := 0; i < b.N; i++ {
		sink = c.Get()
	}
	_ = sink
}
