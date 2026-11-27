package core

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// genScreen is a pointer screen so each constructor call is a distinct root.
type genScreen struct {
	stubScreen
	tab string
	gen int
}

func TestRebuildRootRebuildsOnlyTheActiveTab(t *testing.T) {
	built := map[string]int{}
	newTab := func(title string) TabEntry {
		return TabEntry{Title: title, New: func(*Shared) Screen {
			built[title]++
			return &genScreen{tab: title, gen: built[title]}
		}}
	}
	sh := NewShared(nil)
	var tm tea.Model = NewRouter(sh, []TabEntry{newTab("A"), newTab("B")})
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	tm, _ = tm.Update(ShowTab("B"))
	oldA := tm.(Router).roots[0]

	tm = pump(tm, RebuildRoot())
	r := tm.(Router)
	if built["A"] != 1 || built["B"] != 2 {
		t.Fatalf("only the active tab should rebuild, constructor calls = %v", built)
	}
	if got := r.Top().(*genScreen); got.tab != "B" || got.gen != 2 {
		t.Fatalf("the active root should be the rebuilt B, got %s#%d", got.tab, got.gen)
	}
	if r.roots[0] != oldA {
		t.Fatal("the inactive tab's root must be kept")
	}

	pushed := &genScreen{tab: "pushed"}
	tm = pump(tm, Push(pushed))
	tm = pump(tm, RebuildRoot())
	r = tm.(Router)
	if r.Top() != pushed || r.stack[0].(*genScreen).gen != 3 {
		t.Fatal("a rebuild under a pushed screen should replace the root and keep the push")
	}
}
