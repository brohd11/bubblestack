package components

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/brohd11/bubblestack/core"
)

const updateBatchInterval = 100 * time.Millisecond

// UpdateBatch groups frequent changes into one publication after 100 ms. Keep it
// on the app context when updates must survive rebuilt screens. Its zero value
// is ready to use; do not copy it after use. Methods run on the UI thread only.
type UpdateBatch struct {
	epoch   uint64
	pending bool
}

type updateBatchMsg struct {
	owner *UpdateBatch
	epoch uint64
}

// Request schedules the first outstanding update. Later requests join that batch
// without moving its deadline, so continuous arrivals cannot starve publication.
func (b *UpdateBatch) Request() core.Action {
	if b.pending {
		return core.Action{}
	}
	b.pending = true
	b.epoch++
	msg := updateBatchMsg{owner: b, epoch: b.epoch}
	return core.Async(tea.Tick(updateBatchInterval, func(time.Time) tea.Msg {
		return core.PropagateAll(msg)
	}))
}

// Receive reports a ready publication and whether this batch owns the payload.
// Superseded and repeated ticks are handled but never request another publication.
func (b *UpdateBatch) Receive(payload any) (ready, handled bool) {
	m, ok := payload.(updateBatchMsg)
	if !ok || m.owner != b {
		return false, false
	}
	if !b.pending || m.epoch != b.epoch {
		return false, true
	}
	b.pending = false
	return true, true
}

// Reset invalidates any queued tick after an immediate publication or a new pass.
func (b *UpdateBatch) Reset() {
	b.pending = false
	b.epoch++
}
