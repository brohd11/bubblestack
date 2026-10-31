package components

import (
	"testing"

	"github.com/brohd11/bubblestack/core"
)

func TestUpdateBatchOwnershipAndDeadline(t *testing.T) {
	var batch, foreign UpdateBatch
	act := batch.Request()
	first := updateBatchMsg{owner: &batch, epoch: batch.epoch}
	if act.Cmd == nil {
		t.Fatal("first change must arm a timer")
	}
	for range 1000 {
		if more := batch.Request(); more.Cmd != nil || more.Msg != nil || batch.epoch != first.epoch {
			t.Fatal("a burst must join the existing deadline rather than postponing it")
		}
	}
	if ready, handled := foreign.Receive(first); ready || handled {
		t.Fatal("another batch consumed this owner's tick")
	}
	if ready, handled := batch.Receive(first); !ready || !handled {
		t.Fatal("matching tick must publish")
	}
	if ready, handled := batch.Receive(first); ready || !handled {
		t.Fatal("duplicate tick must not publish")
	}
	batch.Request()
	second := updateBatchMsg{owner: &batch, epoch: batch.epoch}
	if ready, _ := batch.Receive(first); ready || !batch.pending {
		t.Fatal("old tick released a newer batch")
	}
	batch.Reset()
	if ready, _ := batch.Receive(second); ready {
		t.Fatal("immediate publication must retire the old tick")
	}
}

func TestUpdateBatchCommandBroadcasts(t *testing.T) {
	var batch UpdateBatch
	count := 0
	core.DrainBroadcasts(batch.Request(), func(payload any) core.Action {
		ready, handled := batch.Receive(payload)
		if !ready || !handled {
			t.Fatalf("command returned an unusable payload: %T", payload)
		}
		count++
		return core.Action{}
	})
	if count != 1 {
		t.Fatalf("got %d publications, want 1", count)
	}
}
