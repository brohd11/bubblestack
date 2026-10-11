package components

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/brohd11/bubblestack/core"

	tea "charm.land/bubbletea/v2"
)

// refreshTickInterval paces the status line's dots while a Refresh runs.
const refreshTickInterval = 300 * time.Millisecond

// Refresh tracks one asynchronous reload that lands as many independent results (one per
// repo, say): a generation that retires stale results, a done/total count, and an animated
// "Refreshing..." status line. Keep it on the app context rather than a screen, since tab
// roots are rebuilt (theme changes) while results are still in flight.
type Refresh struct {
	gen                atomic.Int64 // read off the UI thread by Stale
	done, total, frame int
}

// RefreshTickMsg is a Refresh's status-line tick, broadcast with core.PropagateAll so it
// reaches the owning root whatever is pushed over it. Hand it to Refresh.Receive.
type RefreshTickMsg struct {
	r   *Refresh
	gen int64
}

// Running reports whether a pass is waiting on results.
func (r *Refresh) Running() bool { return r.done < r.total }

// Stale reports whether pass gen has been superseded. It is safe off the UI thread, so a
// queued result cmd can skip its work once a newer pass has started.
func (r *Refresh) Stale(gen int64) bool { return r.gen.Load() != gen }

// Start begins a pass expecting total results, superseding any running pass, and returns
// its generation (tag each result with it) and the action that shows the status line and
// arms the ticker. An empty pass finishes at once.
func (r *Refresh) Start(total int) (int64, core.Action) {
	gen := r.gen.Add(1)
	r.done, r.total, r.frame = 0, total, 0
	if total == 0 {
		return gen, core.SetStatus("Refreshed")
	}
	return gen, core.Seq(core.SetStatus(r.line()), core.Async(r.tick()))
}

// Land counts one result of pass gen. ok is false for a stale result, which the caller
// drops. The result that completes the pass returns the final status as act.
func (r *Refresh) Land(gen int64) (ok bool, act core.Action) {
	if r.Stale(gen) || !r.Running() {
		return false, core.Action{}
	}
	r.done++
	if !r.Running() {
		return true, core.SetStatus("Refreshed")
	}
	return true, core.Action{}
}

// Receive advances r's own ticks (redrawing the status line and re-arming while the pass
// runs); handled is false for any other payload, including another Refresh's ticks.
func (r *Refresh) Receive(payload any) (act core.Action, handled bool) {
	t, ok := payload.(RefreshTickMsg)
	if !ok || t.r != r {
		return core.Action{}, false
	}
	if r.Stale(t.gen) || !r.Running() {
		return core.Action{}, true
	}
	r.frame++
	return core.Seq(core.SetStatus(r.line()), core.Async(r.tick())), true
}

// line is the status text, e.g. "Refreshing..  (12/40)"; the dots are padded so the count
// does not shift as they cycle.
func (r *Refresh) line() string {
	n := r.frame%3 + 1
	return fmt.Sprintf("Refreshing%s%s (%d/%d)", strings.Repeat(".", n), strings.Repeat(" ", 4-n), r.done, r.total)
}

func (r *Refresh) tick() tea.Cmd {
	msg := RefreshTickMsg{r: r, gen: r.gen.Load()}
	return tea.Tick(refreshTickInterval, func(time.Time) tea.Msg { return core.PropagateAll(msg) })
}
