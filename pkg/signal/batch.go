package signal

import "sync"

// batch is the global batching state. A non-zero depth means at least
// one [Batch] call is on the stack; subscriptions notified during the
// batch are queued and flushed once depth returns to zero.
var (
	batchMu sync.Mutex
	depth   int
	pending []*subscription
)

// Batch defers subscriber notifications produced by [Signal.Set] calls
// inside fn. After fn returns, each unique subscriber is notified once
// in the order it was first queued. Batches may nest; only the
// outermost call flushes.
//
// Batching matters for two reasons: it removes O(N*M) notification
// blow-up when many signals share many subscribers, and it preserves
// invariants that span multiple signals (subscribers see all updates
// at once rather than mid-transaction).
func Batch(fn func()) {
	batchMu.Lock()
	depth++
	batchMu.Unlock()

	defer flushIfOutermost()
	fn()
}

func flushIfOutermost() {
	batchMu.Lock()
	depth--
	if depth > 0 {
		batchMu.Unlock()
		return
	}
	toRun := pending
	pending = nil
	for _, sb := range toRun {
		sb.queued = false
	}
	batchMu.Unlock()

	for _, sb := range toRun {
		sb.fn()
	}
}

// dispatch is called by [Signal.Set] and [Computed] when subscribers
// need to be notified. Outside of a batch each subscription's callback
// runs immediately; inside a batch the subscription is queued for the
// outermost batch to flush, with deduplication so each subscriber fires
// at most once per batch.
func dispatch(subs []*subscription) {
	if len(subs) == 0 {
		return
	}
	batchMu.Lock()
	if depth > 0 {
		for _, sb := range subs {
			if !sb.queued {
				sb.queued = true
				pending = append(pending, sb)
			}
		}
		batchMu.Unlock()
		return
	}
	batchMu.Unlock()

	for _, sb := range subs {
		sb.fn()
	}
}
