package components

import (
	"context"
	"reflect"
	"testing"

	"github.com/brohd11/bubblestack/core"

	tea "charm.land/bubbletea/v2"
)

// fetchResult is a stand-in for a caller's fetch message (releasesMsg / branchesMsg).
type fetchResult struct{ ok bool }

func TestLoadingEscCancelsAndPops(t *testing.T) {
	var ctx context.Context
	s := &LoadingScreen{
		Title: "Fetching",
		Run: func(parent context.Context) tea.Cmd {
			ctx = parent
			return nil
		},
		OnResult: func(*core.Shared, tea.Msg) core.Action { return core.Action{} },
	}
	sh := core.NewShared(nil)
	s.Init(sh)

	_, act := s.Update(sh, keyMsg("esc"))
	if ctx.Err() == nil {
		t.Error("esc should cancel the in-flight fetch")
	}
	if !reflect.DeepEqual(act, core.Seq(core.SetStatus("cancelled"), core.Pop())) {
		t.Errorf("esc should report cancelled and pop, got %+v", act)
	}
}

func TestLoadingNonBackKeyIsInert(t *testing.T) {
	s := &LoadingScreen{OnResult: func(*core.Shared, tea.Msg) core.Action { return core.Action{} }}
	_, act := s.Update(core.NewShared(nil), keyMsg("x"))
	if !reflect.DeepEqual(act, core.Action{}) {
		t.Errorf("a non-Back key should be inert, got %+v", act)
	}
}

func TestLoadingResultRoutesToOnResult(t *testing.T) {
	var got tea.Msg
	s := &LoadingScreen{Run: func(context.Context) tea.Cmd {
		return func() tea.Msg { return fetchResult{ok: true} }
	}, OnResult: func(_ *core.Shared, msg tea.Msg) core.Action {
		got = msg
		return core.Pop()
	}}
	sh := core.NewShared(nil)
	t.Cleanup(s.Dispose)
	msg := commandResult(t, asyncWork(t, s.Init(sh)))
	_, act := s.Update(sh, msg)
	if got != (fetchResult{ok: true}) {
		t.Errorf("a non-key message should be forwarded to OnResult, got %v", got)
	}
	if !reflect.DeepEqual(act, core.Pop()) {
		t.Errorf("OnResult's Action should be returned, got %+v", act)
	}
}
