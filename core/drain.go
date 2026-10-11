package core

import tea "charm.land/bubbletea/v2"

// DrainBroadcasts runs act the way the router would, without one, for tests that drive a
// Receiver directly: async cmds run concurrently (batches fan out), Seqs apply in order,
// each PropagateAll payload goes to receive (whose Action is drained too), and status
// writes are collected and returned in order. Navigation messages are ignored. It returns
// once no cmd is left running.
func DrainBroadcasts(act Action, receive func(payload any) Action) (statuses []string) {
	results := make(chan tea.Msg)
	running := 0
	run := func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		running++
		go func() { results <- cmd() }()
	}
	var apply func(Action)
	var resolve func(tea.Msg)
	resolve = func(msg tea.Msg) {
		switch m := msg.(type) {
		case Action:
			apply(m)
		case seqMsg:
			for _, a := range m.acts {
				apply(a)
			}
		case propagateMsg:
			apply(receive(m.payload))
		case statusSetMsg:
			statuses = append(statuses, m.str)
		case tea.BatchMsg:
			for _, cmd := range m {
				run(cmd)
			}
		}
	}
	apply = func(a Action) {
		resolve(a.Msg)
		run(a.Cmd)
	}
	apply(act)
	for running > 0 {
		msg := <-results
		running--
		resolve(msg)
	}
	return statuses
}
