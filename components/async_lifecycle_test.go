package components

import (
	"context"
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/brohd11/bubblestack/core"
)

// asyncWork skips the shared spinner tick and keeps the real command scheduled by Init.
func asyncWork(t *testing.T, cmd tea.Cmd) tea.Cmd {
	t.Helper()
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("want spinner and work commands, got %T", batch)
	}
	return batch[1]
}

func commandResult(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	result := make(chan tea.Msg, 1)
	go func() { result <- cmd() }()
	select {
	case msg := <-result:
		return msg
	case <-time.After(3 * time.Second):
		t.Fatal("command did not return")
		return nil
	}
}

func asyncRouter(sh *core.Shared) tea.Model {
	return core.NewRouter(sh, []core.TabEntry{{Title: "Root", New: func(*core.Shared) core.Screen {
		return NewPicker(nil, PickerOpts{Title: "Root"})
	}}})
}

func TestTaskRouterIgnoresPreviousRun(t *testing.T) {
	sh := core.NewShared(nil)
	sh.Chrome = &core.Chrome{Output: NewLogPane()}
	model := asyncRouter(sh)
	old := NewTask("old", func(_ context.Context, _ *core.Shared, report func(string, ...any), done chan<- core.TaskEvent) {
		report("old progress")
		done <- core.TaskEvent{Done: true, Payload: "old"}
	}, func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} })
	model, cmd := model.Update(core.Push(old))
	progress := commandResult(t, asyncWork(t, cmd))
	model, cmd = model.Update(progress)
	completion := commandResult(t, cmd)
	model, _ = model.Update(core.ResetToRoot())

	var received []any
	current := NewTask("current", func(_ context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
		done <- core.TaskEvent{Done: true, Payload: "current"}
	}, func(_ *core.Shared, ev core.TaskEvent) core.Action {
		received = append(received, ev.Payload)
		return core.Action{}
	})
	model, cmd = model.Update(core.Push(current))
	currentWork := asyncWork(t, cmd)
	before := sh.Chrome.Output.View(false)
	model, cmd = model.Update(progress)
	if cmd != nil || sh.Chrome.Output.View(false) != before {
		t.Fatal("old progress affected the current task or rearmed its wait")
	}
	model, _ = model.Update(completion)
	if len(received) != 0 {
		t.Fatalf("old completion invoked the current callback: %v", received)
	}
	currentResult := commandResult(t, currentWork)
	model, _ = model.Update(currentResult)
	model, _ = model.Update(currentResult)
	if !reflect.DeepEqual(received, []any{"current"}) {
		t.Fatalf("current completion must run exactly once: %v", received)
	}
}

func TestLoadingRouterIgnoresPreviousRun(t *testing.T) {
	sh := core.NewShared(nil)
	model := asyncRouter(sh)
	var received []string
	newLoading := func(name string) *LoadingScreen {
		return NewLoadingScreen(name, "loading", func(context.Context) tea.Cmd {
			return func() tea.Msg { return name }
		}, func(_ *core.Shared, msg tea.Msg) core.Action {
			received = append(received, msg.(string))
			return core.Action{}
		})
	}
	old := newLoading("old")
	model, cmd := model.Update(core.Push(old))
	stale := commandResult(t, asyncWork(t, cmd))
	model, _ = model.Update(keyMsg("esc"))
	current := newLoading("current")
	model, cmd = model.Update(core.Push(current))
	currentWork := asyncWork(t, cmd)
	model, _ = model.Update(stale)
	if len(received) != 0 {
		t.Fatalf("old result invoked a loading callback: %v", received)
	}
	result := commandResult(t, currentWork)
	model, _ = model.Update(result)
	model, _ = model.Update(result)
	if !reflect.DeepEqual(received, []string{"current"}) {
		t.Fatalf("current loading callback must run exactly once: %v", received)
	}
}

func TestAsyncNavigationCancelsWorkers(t *testing.T) {
	for _, kind := range []string{"task", "loading"} {
		for _, navigation := range []struct {
			name string
			msg  tea.Msg
		}{
			{"pop", core.Pop()},
			{"pop to", core.PopTo()},
			{"replace", core.Replace(NewPicker(nil, PickerOpts{}))},
			{"unwind", core.ResetToRoot()},
			{"tab", core.ShowTab("Other")},
			{"tab click", tea.MouseClickMsg{X: 9, Y: 0, Button: tea.MouseLeft}},
		} {
			t.Run(kind+"/"+navigation.name, func(t *testing.T) {
				sh := core.NewShared(nil)
				sh.Chrome = &core.Chrome{}
				var model tea.Model = core.NewRouter(sh, []core.TabEntry{
					{Title: "Root", New: func(*core.Shared) core.Screen { return NewPicker(nil, PickerOpts{}) }},
					{Title: "Other", New: func(*core.Shared) core.Screen { return NewPicker(nil, PickerOpts{}) }},
				})
				model, _ = model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				contexts := make(chan context.Context, 1)
				var screen core.Screen
				if kind == "task" {
					screen = NewTask("task", func(ctx context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
						contexts <- ctx
						<-ctx.Done()
						done <- core.TaskEvent{Done: true}
					}, func(*core.Shared, core.TaskEvent) core.Action {
						t.Error("removed task completed")
						return core.Action{}
					})
				} else {
					screen = NewLoadingScreen("loading", "loading", func(ctx context.Context) tea.Cmd {
						contexts <- ctx
						return func() tea.Msg { <-ctx.Done(); return "cancelled" }
					}, func(*core.Shared, tea.Msg) core.Action { t.Error("removed loading completed"); return core.Action{} })
				}
				model, cmd := model.Update(core.Push(screen))
				ctx := <-contexts
				t.Cleanup(screen.(core.DisposableScreen).Dispose)
				work := asyncWork(t, cmd)
				// Covering and uncovering the screen must not cancel its worker. (Its results
				// still go only to the top screen while covered.)
				model, _ = model.Update(core.Push(NewPicker(nil, PickerOpts{})))
				model, _ = model.Update(core.Pop())
				if ctx.Err() != nil {
					t.Fatal("covering the screen cancelled its worker")
				}
				model, _ = model.Update(navigation.msg)
				if ctx.Err() == nil {
					t.Fatal("removing the screen did not cancel its worker")
				}
				model.Update(commandResult(t, work))
			})
		}
	}
}

func TestAsyncReinitializationRetiresPreviousRun(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		sh := core.NewShared(nil)
		var received []any
		s := NewTask("task", nil, func(_ *core.Shared, ev core.TaskEvent) core.Action {
			received = append(received, ev.Payload)
			return core.Action{}
		})
		t.Cleanup(s.Dispose)
		start := func(payload string) tea.Msg {
			s.run = func(_ context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
				done <- core.TaskEvent{Done: true, Payload: payload}
			}
			return commandResult(t, asyncWork(t, s.Init(sh)))
		}
		old := start("old")
		oldContext := s.activeRun.ctx
		current := start("current")
		if oldContext.Err() == nil {
			t.Fatal("reinitialization did not cancel old worker")
		}
		s.Update(sh, old)
		s.Update(sh, current)
		if !reflect.DeepEqual(received, []any{"current"}) {
			t.Fatalf("callbacks = %v", received)
		}
	})
	t.Run("loading", func(t *testing.T) {
		sh := core.NewShared(nil)
		var received []string
		s := NewLoadingScreen("loading", "loading", nil, func(_ *core.Shared, msg tea.Msg) core.Action {
			received = append(received, msg.(string))
			return core.Action{}
		})
		t.Cleanup(s.Dispose)
		start := func(payload string) tea.Msg {
			s.Run = func(context.Context) tea.Cmd { return func() tea.Msg { return payload } }
			return commandResult(t, asyncWork(t, s.Init(sh)))
		}
		old := start("old")
		oldContext := s.activeRun.ctx
		current := start("current")
		if oldContext.Err() == nil {
			t.Fatal("reinitialization did not cancel old worker")
		}
		s.Update(sh, old)
		s.Update(sh, current)
		if !reflect.DeepEqual(received, []string{"current"}) {
			t.Fatalf("callbacks = %v", received)
		}
	})
}

func TestTaskDisposeReleasesWaitWithoutWaitingForWorker(t *testing.T) {
	sh := core.NewShared(nil)
	release, returned := make(chan struct{}), make(chan struct{})
	s := NewTask("slow cancellation", func(_ context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
		<-release // deliberately delays cancellation to simulate uninterruptible work
		done <- core.TaskEvent{Done: true}
		close(returned)
	}, func(*core.Shared, core.TaskEvent) core.Action { t.Error("disposed callback ran"); return core.Action{} })
	work := asyncWork(t, s.Init(sh))
	s.Dispose()
	s.Dispose()
	if msg := commandResult(t, work); msg != nil {
		t.Fatalf("disposed wait returned %T", msg)
	}
	close(release)
	select {
	case <-returned:
	case <-time.After(3 * time.Second):
		t.Fatal("abandoned worker blocked sending completion")
	}
}

func TestTaskRemovalWithFullProgressBuffer(t *testing.T) {
	returned := make(chan struct{})
	s := NewTask("verbose", func(_ context.Context, _ *core.Shared, report func(string, ...any), done chan<- core.TaskEvent) {
		for range 1000 {
			report("progress")
		}
		done <- core.TaskEvent{Done: true}
		close(returned)
	}, func(*core.Shared, core.TaskEvent) core.Action { t.Error("disposed callback ran"); return core.Action{} })
	sh := core.NewShared(nil)
	work := asyncWork(t, s.Init(sh))
	select {
	case <-returned:
	case <-time.After(3 * time.Second):
		t.Fatal("progress or completion blocked the worker")
	}
	s.Dispose()
	s.Dispose()
	msg := commandResult(t, work)
	_, act := s.Update(sh, msg)
	if !reflect.DeepEqual(act, core.Action{}) {
		t.Fatal("disposed task acted on queued progress")
	}
}

func TestTaskEscapeWaitsForWorkerCompletion(t *testing.T) {
	contexts := make(chan context.Context, 1)
	s := NewTask("task", func(ctx context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
		contexts <- ctx
		<-ctx.Done()
		done <- core.TaskEvent{Done: true}
	}, func(*core.Shared, core.TaskEvent) core.Action { t.Error("aborted callback ran"); return core.Action{} })
	sh := core.NewShared(nil)
	work := asyncWork(t, s.Init(sh))
	t.Cleanup(s.Dispose)
	ctx := <-contexts
	s.Update(sh, keyMsg("esc"))
	if ctx.Err() == nil || s.done {
		t.Fatal("Escape must cancel work and wait for its completion")
	}
	msg := commandResult(t, work)
	_, act := s.Update(sh, msg)
	if !s.done || !reflect.DeepEqual(act, core.SetStatusAndLog("aborted")) {
		t.Fatalf("aborted completion was lost: done=%v action=%+v", s.done, act)
	}
}

func TestAsyncScreensIgnoreUnscopedResults(t *testing.T) {
	sh := core.NewShared(nil)
	task := NewTask("task", noopRun, func(*core.Shared, core.TaskEvent) core.Action {
		t.Error("bare task completion accepted")
		return core.Action{}
	})
	task.Init(sh)
	t.Cleanup(task.Dispose)
	loading := NewLoadingScreen("loading", "loading", func(context.Context) tea.Cmd { return func() tea.Msg { return "owned" } },
		func(*core.Shared, tea.Msg) core.Action { t.Error("bare loading result accepted"); return core.Action{} })
	loading.Init(sh)
	t.Cleanup(loading.Dispose)
	for _, msg := range []tea.Msg{core.TaskEvent{Done: true}, core.TaskEvent{Line: "foreign"}, "bare result"} {
		for _, screen := range []core.Screen{task, loading} {
			_, act := screen.Update(sh, msg)
			if !reflect.DeepEqual(act, core.Action{}) {
				t.Fatalf("unscoped result acted on by %T", screen)
			}
		}
	}
}

func TestTaskRemovalLogsAbortOnce(t *testing.T) {
	pane := NewLogPane()
	sh := core.NewShared(nil)
	sh.Chrome = &core.Chrome{Output: pane}
	model := asyncRouter(sh)
	waitForCancel := func(ctx context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
		<-ctx.Done()
		done <- core.TaskEvent{Done: true}
	}
	noop := func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} }

	running := NewTask("install", waitForCancel, noop)
	model, _ = model.Update(core.Push(running))
	model, _ = model.Update(core.ResetToRoot())
	running.Dispose()
	if !reflect.DeepEqual(pane.logs, []string{"aborted: install"}) {
		t.Fatalf("removing a running task logged %q", pane.logs)
	}

	// A finished task leaves quietly.
	finished := NewStayTask("archive", "archived", func(_ context.Context, _ *core.Shared, _ func(string, ...any), done chan<- core.TaskEvent) {
		done <- core.TaskEvent{Done: true}
	}, noop, func(*core.Shared) core.Action { return core.Pop() })
	model, cmd := model.Update(core.Push(finished))
	model, _ = model.Update(commandResult(t, asyncWork(t, cmd)))
	model.Update(core.Pop())
	if len(pane.logs) != 1 {
		t.Fatalf("removing a finished task logged %q", pane.logs[1:])
	}
}
