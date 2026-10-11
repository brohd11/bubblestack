package core

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// TestBoundedBatchLimitsConcurrency: no more than limit cmds run at once, and every result
// is still delivered.
func TestBoundedBatchLimitsConcurrency(t *testing.T) {
	const limit, n = 3, 12
	var running, peak atomic.Int32
	cmds := make([]tea.Cmd, n)
	for i := range cmds {
		cmds[i] = func() tea.Msg {
			cur := running.Add(1)
			for p := peak.Load(); cur > p && !peak.CompareAndSwap(p, cur); p = peak.Load() {
			}
			time.Sleep(5 * time.Millisecond)
			running.Add(-1)
			return i
		}
	}
	batch, ok := BoundedBatch(limit, cmds...)().(tea.BatchMsg)
	if !ok || len(batch) != n {
		t.Fatalf("want a batch of %d cmds", n)
	}
	var wg sync.WaitGroup
	got := make([]bool, n)
	for _, cmd := range batch {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[cmd().(int)] = true
		}()
	}
	wg.Wait()
	if peak.Load() > limit {
		t.Fatalf("peak concurrency %d exceeds limit %d", peak.Load(), limit)
	}
	for i, ok := range got {
		if !ok {
			t.Fatalf("result %d was not delivered", i)
		}
	}
}
