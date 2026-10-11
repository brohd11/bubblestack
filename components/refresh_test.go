package components

import (
	"strings"
	"testing"

	"github.com/brohd11/bubblestack/core"

	"charm.land/bubbles/v2/list"
	"github.com/charmbracelet/x/ansi"
)

// TestRefreshLandsAndRetiresStale: results count toward their own pass only, the last one
// finishes it, and a superseded pass's results are dropped.
func TestRefreshLandsAndRetiresStale(t *testing.T) {
	var r Refresh
	old, _ := r.Start(2)
	gen, _ := r.Start(2)
	if ok, _ := r.Land(old); ok {
		t.Fatal("a superseded pass's result must be dropped")
	}
	if ok, act := r.Land(gen); !ok || !zeroAction(act) || !r.Running() {
		t.Fatal("the first of two results must count without finishing")
	}
	if ok, act := r.Land(gen); !ok || zeroAction(act) || r.Running() {
		t.Fatal("the last result must finish the pass with a status")
	}
	if ok, _ := r.Land(gen); ok {
		t.Fatal("a result past the total must be dropped")
	}
}

// TestRefreshEmptyFinishesAtOnce: an empty pass never runs or ticks.
func TestRefreshEmptyFinishesAtOnce(t *testing.T) {
	var r Refresh
	if _, act := r.Start(0); r.Running() || act.Cmd != nil {
		t.Fatal("an empty pass must finish immediately without a ticker")
	}
}

// TestRefreshTicksOwnPassOnly: a tick re-arms while its pass runs, goes quiet once it ends,
// and another Refresh's ticks are not claimed.
func TestRefreshTicksOwnPassOnly(t *testing.T) {
	var r, other Refresh
	gen, _ := r.Start(1)
	tick := RefreshTickMsg{r: &r, gen: gen}
	if act, ok := r.Receive(tick); !ok || zeroAction(act) {
		t.Fatal("a running pass's tick must redraw and re-arm")
	}
	if _, ok := other.Receive(tick); ok {
		t.Fatal("another Refresh's tick must not be claimed")
	}
	if !strings.HasPrefix(r.line(), "Refreshing..") || !strings.HasSuffix(r.line(), "(0/1)") {
		t.Fatalf("unexpected status line %q", r.line())
	}
	r.Land(gen)
	if act, ok := r.Receive(tick); !ok || !zeroAction(act) {
		t.Fatal("a finished pass's tick must be swallowed without re-arming")
	}
}

// TestPendingItemMuted: a pending row keeps its text but drops the accent under the cursor,
// in both densities.
func TestPendingItemMuted(t *testing.T) {
	for _, tc := range []struct {
		name        string
		plain, pend list.Item
		delegate    list.ItemDelegate
		newList     func([]list.Item) list.Model
	}{
		{"three-row", Item{Name: "repo", Desc: "main"}, Item{Name: "repo", Desc: "main", Pending: true}, core.NewDelegate(),
			func(items []list.Item) list.Model { return core.NewSelectList(items, "") }},
		{"compact", CompactItem{Name: "repo"}, CompactItem{Name: "repo", Pending: true}, core.CompactDelegate{},
			func(items []list.Item) list.Model { return core.NewCompactList(items, "") }},
	} {
		render := func(it list.Item) string {
			l := tc.newList([]list.Item{it})
			l.SetSize(30, 10)
			var b strings.Builder
			tc.delegate.Render(&b, l, 0, it)
			return b.String()
		}
		plain, pend := render(tc.plain), render(tc.pend)
		if plain == pend {
			t.Fatalf("%s: a pending cursor row must not take the accent", tc.name)
		}
		if ansi.Strip(plain) != ansi.Strip(pend) {
			t.Fatalf("%s: pending must not change the row's text", tc.name)
		}
	}
}

func zeroAction(a core.Action) bool { return a.Msg == nil && a.Cmd == nil }
