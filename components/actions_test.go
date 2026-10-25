package components

import (
	"reflect"
	"testing"

	"github.com/brohd11/bubblestack/core"
)

// The Actions menu tests inspect the built picker's rows and run their Pick closures
// against a shared — no router involved.

func actionsItems(s *PickerScreen) []Item {
	var out []Item
	for _, li := range s.list.Items() {
		if it, ok := li.(Item); ok {
			out = append(out, it)
		}
	}
	return out
}

var actionsTestPages = []DocPage{{Title: "Getting started"}, {Title: "Controls"}}

func TestActionsMenuStandardRows(t *testing.T) {
	s := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things", func(*core.Shared) core.Action { return core.Action{} }, nil)
	items := actionsItems(s)
	if len(items) != 3 {
		t.Fatalf("rows = %d, want 3 (Theme, Update, Refresh)", len(items))
	}
	want := []string{"◑ Theme", "⟲ Update testapp", "⟳ Refresh"}
	for i, name := range want {
		if items[i].Name != name {
			t.Errorf("row %d = %q, want %q", i, items[i].Name, name)
		}
	}
	if !s.PopStop() {
		t.Error("the Actions menu should be a PopTo boundary (PopStop)")
	}
}

// TestActionsMenuDocsRow: the standard docs row appears first only when the
// app has docs pages — an empty (or nil) page set means no row.
func TestActionsMenuDocsRow(t *testing.T) {
	s := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things", func(*core.Shared) core.Action { return core.Action{} }, actionsTestPages)
	items := actionsItems(s)
	if len(items) != 4 || items[0].Name != "? Docs" {
		t.Fatalf("with pages, rows should be Docs, Theme, Update, Refresh — got %+v", items)
	}
	if want := "getting started, controls"; items[0].Desc != want {
		t.Errorf("docs row desc = %q, want %q (derived from the page titles)", items[0].Desc, want)
	}
	// The row pushes the docs index over the given pages.
	if got := reflect.TypeOf(items[0].Pick(core.NewShared(nil)).Msg).String(); got != "core.pushMsg" {
		t.Errorf("the docs row should push its index, got %s", got)
	}

	s = NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things", func(*core.Shared) core.Action { return core.Action{} }, []DocPage{})
	if got := len(actionsItems(s)); got != 3 {
		t.Fatalf("no pages, no docs row: rows = %d, want 3", got)
	}
}

func TestActionsMenuExtraRowsBeforeTheme(t *testing.T) {
	for _, tc := range []struct {
		name string
		docs []DocPage
	}{
		{name: "with docs", docs: actionsTestPages},
		{name: "nil docs"},
		{name: "empty docs", docs: []DocPage{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things", func(*core.Shared) core.Action { return core.Action{} }, tc.docs,
				Item{Name: "✦ First"}, Item{Name: "✦ Second"})
			var names []string
			for _, item := range actionsItems(s) {
				names = append(names, item.Name)
			}
			want := []string{"✦ First", "✦ Second", "◑ Theme", "⟲ Update testapp", "⟳ Refresh"}
			if len(tc.docs) > 0 {
				want = append([]string{"? Docs"}, want...)
			}
			if !reflect.DeepEqual(names, want) {
				t.Fatalf("rows = %v, want %v", names, want)
			}
		})
	}
}

func TestActionsMenuRowActions(t *testing.T) {
	refreshed := false
	s := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things",
		func(*core.Shared) core.Action { refreshed = true; return core.SetStatus("refreshed") }, nil)
	items := actionsItems(s)
	sh := core.NewShared(nil)

	// Theme pushes the theme picker; Update pushes the loading screen. Both are Push
	// navigation — assert the type, the screens are unexported inside core's pushMsg.
	for _, i := range []int{0, 1} {
		if got := reflect.TypeOf(items[i].Pick(sh).Msg).String(); got != "core.pushMsg" {
			t.Errorf("row %d should push its screen, got %s", i, got)
		}
	}
	// Refresh runs the app's own action verbatim.
	if act := items[2].Pick(sh); !refreshed || !reflect.DeepEqual(act, core.SetStatus("refreshed")) {
		t.Errorf("Refresh should run the app's refresh action, got refreshed=%v act=%+v", refreshed, act)
	}
}

// TestActionsMenuRestylesInPlace pins the nested theme-picker flow: the Actions
// menu remains live underneath the picker, so it must consume the theme broadcast
// and repaint without requiring the user to back out and reopen it.
func TestActionsMenuRestylesInPlace(t *testing.T) {
	prev := core.CurrentTheme()
	t.Cleanup(func() { core.SetTheme(prev) })

	core.SetTheme("godot")
	s := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things",
		func(*core.Shared) core.Action { return core.Action{} }, nil)
	s.SetSize(core.NewShared(nil), 80, 24)

	core.SetTheme("mono")
	s.Receive(core.NewShared(nil), core.MsgThemeChanged{})
	fresh := NewActionsMenu(fakeHooks(SelfUpdateInfo{}, nil), "rescan things",
		func(*core.Shared) core.Action { return core.Action{} }, nil)
	fresh.SetSize(core.NewShared(nil), 80, 24)

	if got, want := s.View(nil), fresh.View(nil); got != want {
		t.Fatalf("live Actions menu did not repaint like a newly themed menu\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// TestDocsItem pins the standard row's shape: no pages, no row; the desc is the
// lowercased page titles, capped at four topics with a trailing ellipsis.
func TestDocsItem(t *testing.T) {
	if _, ok := DocsItem(nil); ok {
		t.Fatal("no pages should mean no row")
	}

	item, ok := DocsItem(actionsTestPages)
	if !ok {
		t.Fatal("pages should produce a row")
	}
	if item.(Item).Name != "? Docs" {
		t.Errorf("row name = %q, want %q", item.(Item).Name, "? Docs")
	}

	pages := []DocPage{{Title: "One"}, {Title: "Two"}, {Title: "Three"}, {Title: "Four"}, {Title: "Five"}}
	if got, want := docTopics(pages), "one, two, three, four, …"; got != want {
		t.Errorf("docTopics = %q, want %q (capped at four topics)", got, want)
	}
}
