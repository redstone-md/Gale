package signal

import (
	"bytes"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
)

// Subscribable is the contract for anything observable by [Computed] or
// [Effect]: a value that can notify a callback when it changes.
type Subscribable interface {
	Subscribe(fn func()) (unsubscribe func())
}

// collector accumulates the unique set of dependencies read during a
// single tracked evaluation (a [Computed.Get] or [Effect] body).
type collector struct {
	deps map[Subscribable]struct{}
}

func newCollector() *collector {
	return &collector{deps: map[Subscribable]struct{}{}}
}

func (c *collector) add(d Subscribable) {
	c.deps[d] = struct{}{}
}

// trackingActive is a fast-path counter. When it is zero, [topTracker]
// can return nil without locking or inspecting the goroutine id. Reactive
// reads on hot paths therefore pay only an atomic.Int32.Load when no
// tracking context is active anywhere in the process.
var trackingActive atomic.Int32

var (
	trackerMu sync.RWMutex
	trackers  = map[uint64][]*collector{}
)

func pushTracker(c *collector) {
	id := goid()
	trackerMu.Lock()
	trackers[id] = append(trackers[id], c)
	trackerMu.Unlock()
	trackingActive.Add(1)
}

func popTracker() {
	id := goid()
	trackerMu.Lock()
	s := trackers[id]
	if len(s) == 0 {
		trackerMu.Unlock()
		return
	}
	s = s[:len(s)-1]
	if len(s) == 0 {
		delete(trackers, id)
	} else {
		trackers[id] = s
	}
	trackerMu.Unlock()
	trackingActive.Add(-1)
}

func topTracker() *collector {
	if trackingActive.Load() == 0 {
		return nil
	}
	id := goid()
	trackerMu.RLock()
	s := trackers[id]
	var top *collector
	if len(s) > 0 {
		top = s[len(s)-1]
	}
	trackerMu.RUnlock()
	return top
}

// withTracking runs fn while collecting the set of Subscribables it
// reads. It returns the populated collector. Nested withTracking calls
// produce a stack: the inner evaluation does not contaminate the outer.
func withTracking(fn func()) *collector {
	c := newCollector()
	pushTracker(c)
	defer popTracker()
	fn()
	return c
}

// goid returns the current goroutine identifier by parsing the stack
// prefix produced by [runtime.Stack]. This is a well-known idiom; the
// alternative would be to plumb a context through every Get call, which
// is hostile to the ergonomic signal API.
//
// The parse cost is paid only when at least one tracker is active in
// the process (see [trackingActive]). On the no-tracking fast path the
// caller pays a single atomic.Int32.Load.
func goid() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := buf[:n]
	const prefix = "goroutine "
	if !bytes.HasPrefix(s, []byte(prefix)) {
		return 0
	}
	s = s[len(prefix):]
	i := bytes.IndexByte(s, ' ')
	if i < 0 {
		return 0
	}
	id, _ := strconv.ParseUint(string(s[:i]), 10, 64)
	return id
}
