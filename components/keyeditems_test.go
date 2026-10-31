package components

import (
	"testing"

	"charm.land/bubbles/v2/list"
)

func TestKeyedSelectionAcrossPublications(t *testing.T) {
	for _, state := range []list.FilterState{list.Unfiltered, list.FilterApplied, list.Filtering} {
		l := docList("unused")
		SetListItems(&l, []list.Item{
			Item{Key: "a", Name: "alpha one"}, Item{Key: "b", Name: "alpha two"}, Item{Key: "c", Name: "alpha three"},
		})
		if state != list.Unfiltered {
			l.SetFilterText("alpha")
			l.SetFilterState(state)
		}
		l.Select(1)
		SetListItems(&l, []list.Item{
			Item{Key: "b", Name: "alpha updated ⚠"}, Item{Key: "c", Name: "alpha three"}, Item{Key: "a", Name: "alpha one"},
		})
		if itemKey(l.SelectedItem()) != "b" || l.FilterState() != state {
			t.Fatalf("selection or filter state lost: key=%q state=%v", itemKey(l.SelectedItem()), l.FilterState())
		}
		if state != list.Unfiltered && l.FilterValue() != "alpha" {
			t.Fatal("publication changed the query")
		}
		l.Select(len(l.VisibleItems()) - 1)
		SetListItems(&l, []list.Item{Item{Key: "new", Name: "alpha replacement"}})
		if l.Index() != 0 || itemKey(l.SelectedItem()) != "new" {
			t.Fatal("removed selection must clamp to an available visible row")
		}
		SetListItems(&l, nil)
		if l.SelectedItem() != nil || len(l.VisibleItems()) != 0 {
			t.Fatal("empty publication left a stale selection")
		}
	}
}

func TestCycleSortKeepsKeyWithDuplicateTitles(t *testing.T) {
	l := docList("unused")
	rows := []list.Item{Item{Key: "a", Name: "same"}, Item{Key: "b", Name: "same"}}
	SetListItems(&l, rows)
	l.Select(1)
	mode := SortAlpha
	CycleSort(&l, &mode, []SortMode{SortAlpha, SortStatus}, "Rows", func(SortMode) []list.Item { return rows })
	if itemKey(l.SelectedItem()) != "b" {
		t.Fatal("title restoration overrode stable identity")
	}
}

func TestKeyedSelectionWhenRowStopsMatching(t *testing.T) {
	l := docList("unused")
	SetListItems(&l, []list.Item{Item{Key: "a", Name: "keep a"}, Item{Key: "b", Name: "keep b"}, Item{Key: "c", Name: "keep c"}})
	l.SetFilterText("keep")
	l.Select(1)
	SetListItems(&l, []list.Item{Item{Key: "a", Name: "keep a"}, Item{Key: "b", Name: "hidden"}, Item{Key: "c", Name: "keep c"}})
	if itemKey(l.SelectedItem()) != "c" || len(l.VisibleItems()) != 2 {
		t.Fatal("a filtered-out key must fall back to the previous visible position")
	}
}
