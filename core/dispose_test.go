package core

import (
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
)

type disposableScreen struct {
	stubScreen
	name  string
	order *[]string
	stop  bool
}

func (s *disposableScreen) Dispose()                                 { *s.order = append(*s.order, s.name) }
func (s *disposableScreen) Update(*Shared, tea.Msg) (Screen, Action) { return s, Action{} }
func (s *disposableScreen) PopStop() bool                            { return s.stop }
func (s *disposableScreen) CrumbLabel(bool) string                   { return s.name }

func TestDisposeNavigation(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  func(Router) tea.Msg
		want []string
	}{
		{"pop", func(Router) tea.Msg { return Pop(2) }, []string{"task", "middle"}},
		{"pop to", func(Router) tea.Msg { return PopTo() }, []string{"task", "middle"}},
		{"unwind", func(Router) tea.Msg { return ResetToRoot() }, []string{"task", "middle", "hub"}},
		{"replace", func(Router) tea.Msg { return Replace(stubScreen{}) }, []string{"task"}},
		{"show tab", func(Router) tea.Msg { return ShowTab("Tab1") }, []string{"task", "middle", "hub"}},
		{"tab click", func(r Router) tea.Msg {
			return clickAt(r.tabSpans()[1].start, 0)
		}, []string{"task", "middle", "hub"}},
		{"breadcrumb", func(r Router) tea.Msg {
			crumbs, idxs := r.crumbTrail()
			spans, ok := crumbSpans(crumbs, r.sh.width)
			if !ok {
				t.Fatal("breadcrumb does not fit")
			}
			for i, idx := range idxs {
				if idx == 1 {
					return clickAt(spans[i].start, vheight(r.tabStripView()))
				}
			}
			t.Fatal("hub breadcrumb missing")
			return nil
		}, []string{"task", "middle"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var order []string
			root := &disposableScreen{name: "root", order: &order}
			inactive := &disposableScreen{name: "inactive", order: &order}
			r := twoTabRouter(root, inactive)
			r.sh.Chrome = &Chrome{}
			var model tea.Model = sized(r)
			for _, name := range []string{"hub", "middle", "task"} {
				model, _ = model.Update(Push(&disposableScreen{name: name, order: &order, stop: name == "hub"}))
			}
			if len(order) != 0 {
				t.Fatalf("pushing disposed covered screens: %v", order)
			}
			model.Update(tc.msg(model.(Router)))
			if !reflect.DeepEqual(order, tc.want) {
				t.Fatalf("disposal order = %v, want %v", order, tc.want)
			}
		})
	}
}

func TestDisposeRootReplacementUpdatesCache(t *testing.T) {
	var order []string
	root := &disposableScreen{name: "root", order: &order}
	replacement := &disposableScreen{name: "replacement", order: &order}
	r := twoTabRouter(root, stubScreen{})
	model, _ := r.Update(Replace(replacement))
	if model.(Router).roots[0] != replacement || !reflect.DeepEqual(order, []string{"root"}) {
		t.Fatalf("root replacement did not update cache and dispose old root: %v", order)
	}
	model, _ = model.Update(ShowTab("Tab1"))
	model, _ = model.Update(ShowTab("Tab0"))
	if model.(Router).Top() != replacement || len(order) != 1 {
		t.Fatalf("cached root was disposed or resurrected: %v", order)
	}
	// A screen may also replace itself through Update's returned Screen.
	next := &replacingScreen{disposableScreen: disposableScreen{name: "self", order: &order}, next: replacement}
	model, _ = model.Update(Push(next))
	model, _ = model.Update("replace self")
	if model.(Router).Top() != replacement || !reflect.DeepEqual(order, []string{"root", "self"}) {
		t.Fatalf("Update replacement did not dispose old screen: %v", order)
	}
}

type replacingScreen struct {
	disposableScreen
	next Screen
}

func (s *replacingScreen) Update(*Shared, tea.Msg) (Screen, Action) { return s.next, Action{} }

func TestDisposeRefreshRoots(t *testing.T) {
	var order []string
	root := &disposableScreen{name: "root", order: &order}
	inactive := &disposableScreen{name: "inactive", order: &order}
	r := twoTabRouter(root, inactive)
	// Constructors return fresh roots; the deeper screen survives a root refresh.
	r.tabs[0].New = func(*Shared) Screen { return stubScreen{} }
	r.tabs[1].New = func(*Shared) Screen { return stubScreen{} }
	child := &disposableScreen{name: "child", order: &order}
	model, _ := r.Update(Push(child))
	model, _ = model.Update(RefreshRoots())
	if !reflect.DeepEqual(order, []string{"root", "inactive"}) || model.(Router).Top() != child {
		t.Fatalf("root refresh disposed the wrong screens: %v", order)
	}
}

func TestDisposePreservesRetainedScreens(t *testing.T) {
	var order []string
	root := &disposableScreen{name: "root", order: &order}
	inactive := &disposableScreen{name: "inactive", order: &order}
	var model tea.Model = twoTabRouter(root, inactive)
	for _, msg := range []tea.Msg{Pop(), PopTo(), ResetToRoot(), ShowTab("missing"), ShowTab("Tab1"), ShowTab("Tab0"), RefreshRoots()} {
		model, _ = model.Update(msg)
	}
	if len(order) != 0 {
		t.Fatalf("retained roots were disposed: %v", order)
	}
	if model.(Router).Top() != root {
		t.Fatal("root identity changed")
	}
}
