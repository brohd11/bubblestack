package components

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

// screenRun is a private identity for one initialization. Worker cancellation and
// screen removal are separate: Escape may cancel work while its task still waits for
// the terminating event; removal must also release that wait.
type screenRun struct {
	ctx      context.Context
	cancel   context.CancelFunc
	disposed chan struct{}
}

func newScreenRun() *screenRun {
	ctx, cancel := context.WithCancel(context.Background())
	return &screenRun{ctx: ctx, cancel: cancel, disposed: make(chan struct{})}
}

func (r *screenRun) live() bool {
	if r == nil {
		return false
	}
	select {
	case <-r.disposed:
		return false
	default:
		return true
	}
}

// dispose is called on the UI thread; workers only read the closed channel.
func (r *screenRun) dispose() {
	if r.live() {
		close(r.disposed)
		r.cancel()
	}
}

// screenResult keeps ownership after a worker's result enters the global tea queue.
type screenResult struct {
	run *screenRun
	msg tea.Msg
}

// command wraps a loading screen's single-result fetch, leaving the original payload
// intact for OnResult. The spinner is scheduled separately from this command.
func (r *screenRun) command(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		if !r.live() {
			return nil
		}
		msg := cmd()
		if msg == nil || !r.live() {
			return nil
		}
		return screenResult{run: r, msg: msg}
	}
}
