package components

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/brohd11/bubblestack/core"

	tea "charm.land/bubbletea/v2"
)

// Branch tests queue events on the current run and use its real wait command, so they
// preserve the ownership envelope instead of injecting unscoped TaskEvents into Update.

func noopRun(context.Context, *core.Shared, func(string, ...any), chan<- core.TaskEvent) {}

func taskMessage(t *testing.T, s *TaskScreen, sh *core.Shared, ev core.TaskEvent) tea.Msg {
	t.Helper()
	if s.activeRun == nil {
		s.Init(sh)
		t.Cleanup(s.Dispose)
	}
	s.events <- ev
	return commandResult(t, waitForEvent(s.activeRun, s.events))
}

func TestTaskProgressEventReArms(t *testing.T) {
	s := NewTask("install", noopRun, func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} })
	sh := core.NewShared(nil)
	_, act := s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Line: "downloading"}))
	if act.Cmd == nil {
		t.Error("a non-terminating event should re-arm the wait (Async cmd)")
	}
}

func TestTaskDoneRunsOnDone(t *testing.T) {
	ran := false
	s := NewTask("install", noopRun, func(*core.Shared, core.TaskEvent) core.Action {
		ran = true
		return core.ShowTab("Project")
	})
	sh := core.NewShared(nil)
	_, act := s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Done: true}))
	if !ran {
		t.Fatal("a terminating event should run onDone")
	}
	if !reflect.DeepEqual(act, core.ShowTab("Project")) {
		t.Errorf("Done should return onDone's Action, got %+v", act)
	}
}

func TestTaskAbortSkipsOnDone(t *testing.T) {
	ranOnDone := false
	s := NewTask("install", noopRun, func(*core.Shared, core.TaskEvent) core.Action { ranOnDone = true; return core.Action{} })
	sh := core.NewShared(nil)
	s.Init(sh)
	t.Cleanup(s.Dispose)

	// esc while running requests an abort.
	_, act := s.Update(sh, keyMsg("esc"))
	if !reflect.DeepEqual(act, core.SetStatusAndLog("aborting…")) {
		t.Fatalf("esc should request an abort, got %+v", act)
	}

	// The run then unwinds with its terminating event: stay on the log as "aborted",
	// and do NOT run onDone's success navigation.
	_, act = s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Done: true}))
	if !reflect.DeepEqual(act, core.SetStatusAndLog("aborted")) {
		t.Fatalf("an aborted run should report aborted, got %+v", act)
	}
	if ranOnDone {
		t.Error("onDone must not run after an abort")
	}

	// esc on the finished-aborted non-stay task falls back to a plain Pop.
	_, act = s.Update(sh, keyMsg("esc"))
	if !reflect.DeepEqual(act, core.Pop()) {
		t.Errorf("dismissing an aborted non-stay task should pop, got %+v", act)
	}
}

func TestStayTaskLingersThenDismisses(t *testing.T) {
	dismissed := false
	s := NewStayTask("archiving", "archived", noopRun,
		func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} },
		func(*core.Shared) core.Action { dismissed = true; return core.Pop() })
	sh := core.NewShared(nil)

	// Finishing keeps the screen (act is non-navigational); it lingers on its log.
	s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Done: true}))
	// enter (Select) then dismisses via onDismiss.
	_, act := s.Update(sh, keyMsg("enter"))
	if !dismissed || !reflect.DeepEqual(act, core.Pop()) {
		t.Errorf("a finished stay-task should dismiss via onDismiss, got dismissed=%v act=%+v", dismissed, act)
	}
}

func TestStayTaskClickDismisses(t *testing.T) {
	dismissed := false
	s := NewStayTask("archiving", "archived", noopRun,
		func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} },
		func(*core.Shared) core.Action { dismissed = true; return core.Pop() })
	sh := core.NewShared(nil)
	click := tea.MouseClickMsg{Button: tea.MouseLeft}

	// A click while the task runs must neither abort nor dismiss.
	_, act := s.Update(sh, click)
	if dismissed || !reflect.DeepEqual(act, core.Action{}) {
		t.Errorf("a click on a running task should do nothing, got dismissed=%v act=%+v", dismissed, act)
	}

	// Finished: a click dismisses, same as esc/enter.
	s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Done: true}))
	_, act = s.Update(sh, click)
	if !dismissed || !reflect.DeepEqual(act, core.Pop()) {
		t.Errorf("a click should dismiss a finished stay-task, got dismissed=%v act=%+v", dismissed, act)
	}
}

func TestTaskViewLabels(t *testing.T) {
	sh := core.NewShared(nil)
	s := NewStayTask("archiving", "archived", noopRun,
		func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} },
		func(*core.Shared) core.Action { return core.Pop() })
	if !containsAll(s.View(sh), "archiving") {
		t.Errorf("a running stay-task should show its label, got %q", s.View(sh))
	}
	s.Update(sh, taskMessage(t, s, sh, core.TaskEvent{Done: true}))
	if !containsAll(s.View(sh), "archived") {
		t.Errorf("a finished stay-task should show its doneLabel, got %q", s.View(sh))
	}
}

func TestTaskInitStreamsOnOwnChannel(t *testing.T) {
	// Progress and completion both retain their run identity through the command queue.
	run := func(ctx context.Context, sh *core.Shared, report func(string, ...any), done chan<- core.TaskEvent) {
		report("working")
		done <- core.TaskEvent{Done: true}
	}
	s := NewTask("install", run, func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} })
	sh := core.NewShared(nil)
	t.Cleanup(s.Dispose)
	first := commandResult(t, asyncWork(t, s.Init(sh))).(screenResult)
	if first.run != s.activeRun || first.msg.(core.TaskEvent).Line != "working" {
		t.Fatalf("first event = %+v, want owned report line", first)
	}
	_, act := s.Update(sh, first)
	last := commandResult(t, act.Cmd).(screenResult)
	if last.run != s.activeRun || !last.msg.(core.TaskEvent).Done {
		t.Fatalf("last event = %+v, want owned terminating event", last)
	}
}

func TestTaskAbortKeepsUnwindLines(t *testing.T) {
	// After esc the screen stays on its log, so lines the run reports while unwinding
	// must all reach it.
	pane := NewLogPane()
	sh := core.NewShared(nil)
	sh.Chrome = &core.Chrome{Output: pane}
	var want []string
	for i := range 10 {
		want = append(want, fmt.Sprintf("unwinding %d", i))
	}
	s := NewTask("task", func(ctx context.Context, _ *core.Shared, report func(string, ...any), done chan<- core.TaskEvent) {
		<-ctx.Done()
		for _, line := range want {
			report("%s", line)
		}
		done <- core.TaskEvent{Done: true}
	}, func(*core.Shared, core.TaskEvent) core.Action { return core.Action{} })
	cmd := asyncWork(t, s.Init(sh))
	t.Cleanup(s.Dispose)
	s.Update(sh, keyMsg("esc"))
	for !s.done {
		if cmd == nil {
			t.Fatal("wait was not re-armed before completion")
		}
		var act core.Action
		_, act = s.Update(sh, commandResult(t, cmd))
		cmd = act.Cmd
	}
	if !reflect.DeepEqual(pane.logs, want) {
		t.Fatalf("unwind lines = %q, want %q", pane.logs, want)
	}
}
