package components

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brohd11/bubblestack/core"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// scrollPanel is a framed compact panel in scroll mode over n rows "row00".., plus a
// "zebra" row last for filtering. At 30x8 the frame leaves 6 rows of 28 cells, and the bar
// sits in panel column 28, just inside the right edge.
func scrollPanel(t *testing.T, n int, picked *string) *CompactListPanel {
	t.Helper()
	items := make([]list.Item, 0, n+1)
	for i := range n {
		items = append(items, compactTestItem{title: fmt.Sprintf("row%02d", i)})
	}
	items = append(items, compactTestItem{title: "zebra"})
	p := NewCompactListPanel(items, "Docs", ListPanelOpts{
		Border: true,
		Scroll: true,
		OnSelect: func(_ *core.Shared, it list.Item) core.Action {
			if picked != nil {
				*picked = it.(compactTestItem).title
			}
			return core.Action{}
		},
	})
	p.SetSize(30, 8)
	p.Focus()
	return p
}

// firstRow is the title of the topmost visible row, read off the rendered view.
func firstRow(p *CompactListPanel) string {
	lines := strings.Split(ansi.Strip(p.View(true)), "\n")
	return strings.Fields(strings.Trim(lines[1], "│┃ "))[0]
}

const scrollBarX = 28

func TestScrollPanelBarOnlyWhenOverflowing(t *testing.T) {
	long := scrollPanel(t, 19, nil) // 20 rows in 6
	v := long.View(true)
	if w, h := lipgloss.Width(v), lipgloss.Height(v); w != 30 || h != 8 {
		t.Fatalf("view is %dx%d, want the allocated 30x8", w, h)
	}
	if strings.Contains(ansi.Strip(v), "•") {
		t.Fatal("scroll mode must draw no pagination dots")
	}
	if got := long.List().Width(); got != 27 {
		t.Fatalf("an overflowing list renders %d wide, want 27 (one column for the bar)", got)
	}
	for i, line := range strings.Split(ansi.Strip(v), "\n")[1:7] {
		if cell := ansi.Cut(line, scrollBarX, scrollBarX+1); cell != "│" {
			t.Fatalf("row %d: bar column holds %q, want the track", i, cell)
		}
	}

	short := scrollPanel(t, 3, nil) // 4 rows in 6
	if got := short.List().Width(); got != 28 {
		t.Fatalf("a list that fits renders %d wide, want the full 28", got)
	}
	if lines := strings.Split(ansi.Strip(short.View(true)), "\n"); ansi.Cut(lines[1], scrollBarX, scrollBarX+1) != " " {
		t.Fatal("a list that fits must draw no bar")
	}
}

func TestScrollPanelKeysScrollARowAtATime(t *testing.T) {
	sh := core.NewShared(nil)
	p := scrollPanel(t, 19, nil)
	for range 6 {
		p.UpdatePanel(sh, keyMsg("down"))
	}
	if idx := p.List().Index(); idx != 6 {
		t.Fatalf("cursor = %d, want 6", idx)
	}
	if got := firstRow(p); got != "row01" {
		t.Fatalf("one row past the bottom should scroll one row, top row is %q", got)
	}
	p.UpdatePanel(sh, keyMsg("up"))
	if got := firstRow(p); got != "row01" {
		t.Fatalf("moving inside the view must not scroll, top row is %q", got)
	}
}

func TestScrollPanelWheelDragsCursor(t *testing.T) {
	sh := core.NewShared(nil)
	p := scrollPanel(t, 19, nil)
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown))
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown))
	if got := firstRow(p); got != "row06" {
		t.Fatalf("two notches should scroll six rows, top row is %q", got)
	}
	if idx := p.List().Index(); idx != 6 {
		t.Fatalf("the cursor should be dragged to the top edge, at 6, got %d", idx)
	}
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelUp))
	if got, idx := firstRow(p), p.List().Index(); got != "row03" || idx != 6 {
		t.Fatalf("a notch up keeps a still-visible cursor: top %q cursor %d, want row03 and 6", got, idx)
	}
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelUp))
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelUp))
	if got, idx := firstRow(p), p.List().Index(); got != "row00" || idx != 5 {
		t.Fatalf("scrolling up drags the cursor to the bottom edge: top %q cursor %d, want row00 and 5", got, idx)
	}
	for range 10 {
		p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown))
	}
	if got := firstRow(p); got != "row14" {
		t.Fatalf("the wheel stops at the last screen, top row is %q", got)
	}
}

func TestScrollPanelClickAndRowY(t *testing.T) {
	sh := core.NewShared(nil)
	picked := ""
	p := scrollPanel(t, 19, &picked)
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown))
	p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown)) // top is row06
	p.UpdatePanel(sh, tea.MouseClickMsg{X: 5, Y: 3, Button: tea.MouseLeft})
	if picked != "row08" {
		t.Fatalf("panel row 3 is the third visible row, row08; picked %q", picked)
	}
	if _, ok := p.RowY(0); ok {
		t.Fatal("RowY must be false for a row scrolled off the top")
	}
	if y, ok := p.RowY(7); !ok || y != 2 {
		t.Fatalf("RowY(7) = %d, %v; want 2 (frame row, then row06)", y, ok)
	}
}

func TestScrollPanelBarPressAndDrag(t *testing.T) {
	sh := core.NewShared(nil)
	picked := ""
	p := scrollPanel(t, 19, &picked)
	p.View(true)
	p.UpdatePanel(sh, tea.MouseClickMsg{X: scrollBarX, Y: 6, Button: tea.MouseLeft}) // the track's last row
	if picked != "" {
		t.Fatalf("a press on the bar must not pick a row, picked %q", picked)
	}
	if got, idx := firstRow(p), p.List().Index(); got != "row14" || idx != 14 {
		t.Fatalf("the track's foot jumps to the end: top %q cursor %d, want row14 and 14", got, idx)
	}
	p.UpdatePanel(sh, tea.MouseMotionMsg{X: 3, Y: 1, Button: tea.MouseLeft}) // off the column: rows count
	if got := firstRow(p); got == "row14" {
		t.Fatal("dragging up the bar should scroll up")
	}
	top, idx := firstRow(p), p.List().Index()
	if want := fmt.Sprintf("row%02d", idx-5); idx < 5 || top != want {
		t.Fatalf("after the drag the cursor %d should sit on the bottom edge under top %q", idx, top)
	}
	p.UpdatePanel(sh, tea.MouseReleaseMsg{X: 3, Y: 1, Button: tea.MouseLeft})
	p.UpdatePanel(sh, tea.MouseMotionMsg{X: 3, Y: 6, Button: tea.MouseLeft})
	if got := firstRow(p); got != top {
		t.Fatal("motion after the release must not scroll")
	}
}

func TestScrollPanelFilterDropsBar(t *testing.T) {
	sh := core.NewShared(nil)
	p := scrollPanel(t, 19, nil)
	for range 3 {
		p.UpdatePanel(sh, wheelMsg(tea.MouseWheelDown))
	}
	l := p.List()
	startFiltering(l, "zebra")
	var cmd tea.Cmd
	*l, cmd = l.Update(keyMsg("enter"))
	pumpList(l, cmd)
	if n := len(p.List().VisibleItems()); n != 1 {
		t.Fatalf("filter left %d rows, want only zebra", n)
	}
	v := ansi.Strip(p.View(true))
	if !strings.Contains(v, "zebra") {
		t.Fatalf("the one match must be on screen, got\n%s", v)
	}
	if got := p.List().Width(); got != 28 {
		t.Fatalf("with one row the bar goes and the list is 28 wide again, got %d", got)
	}
}

// TestFilePanelScrollKeepsCursorVisible: the density rebuild and walking up both put the
// cursor somewhere the fresh view has not scrolled to yet.
func TestFilePanelScrollKeepsCursorVisible(t *testing.T) {
	sh := core.NewShared(nil)
	root := t.TempDir()
	for i := range 20 {
		if err := os.Mkdir(filepath.Join(root, fmt.Sprintf("d%02d", i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	p := NewFilePanel(FilePanelOpts{Dir: root, Root: root, Border: true, Compact: true, Scroll: true})
	p.SetSize(30, 8)
	p.Focus()

	p.SetDir(sh, filepath.Join(root, "d18"))
	p.SetDir(sh, root) // walking up selects d18, far below the first screen
	idx := p.List().Index()
	if e, _ := p.Selected(); e.Name != "d18" {
		t.Fatalf("walking up should select the folder left, got %q", e.Name)
	}
	if _, ok := p.RowY(idx); !ok {
		t.Fatal("the folder just left must be on screen")
	}
	if !strings.Contains(ansi.Strip(p.View(true)), "d18/") {
		t.Fatal("the view must show the folder just left")
	}

	p.SetCompact(false)
	if _, ok := p.RowY(p.List().Index()); !ok {
		t.Fatal("after the density flip the cursor must still be on screen")
	}
	if !strings.Contains(ansi.Strip(p.View(true)), "d18/") {
		t.Fatal("the standard density must keep scroll mode and show the cursor row")
	}
}

// TestListPanelSetScroll: the live switch restores the paged look exactly (dots, full
// width, paged click math), and switching back follows the cursor.
func TestListPanelSetScroll(t *testing.T) {
	sh := core.NewShared(nil)
	picked := ""
	p := scrollPanel(t, 19, &picked)
	for range 10 {
		p.UpdatePanel(sh, keyMsg("down"))
	}

	p.SetScroll(false)
	v := ansi.Strip(p.View(true))
	if !strings.Contains(v, "•") {
		t.Fatalf("paged again, the dots should be back:\n%s", v)
	}
	if got := p.List().Width(); got != 28 {
		t.Fatalf("paged, the list takes the full 28 columns, got %d", got)
	}
	if lipgloss.Height(p.View(true)) != 8 {
		t.Fatal("paged, the view must still fill its 8 rows")
	}
	// Paged click math again: panel row 1 is the first item of the cursor's page.
	page := p.List().Paginator
	first := page.Page * page.PerPage
	p.UpdatePanel(sh, tea.MouseClickMsg{X: 5, Y: 1, Button: tea.MouseLeft})
	if want := fmt.Sprintf("row%02d", first); picked != want {
		t.Fatalf("paged click on row 1 picked %q, want %q", picked, want)
	}

	p.SetScroll(true)
	if _, ok := p.RowY(p.List().Index()); !ok {
		t.Fatal("back in scroll mode the cursor must be on screen")
	}
	if strings.Contains(ansi.Strip(p.View(true)), "•") {
		t.Fatal("back in scroll mode the dots must go")
	}
	if got := p.List().Width(); got != 27 {
		t.Fatalf("back in scroll mode the bar takes a column, list is %d wide", got)
	}
}

func TestFilePanelAndTreePanelSetScroll(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fp := NewFilePanel(FilePanelOpts{Dir: root, Border: true, Compact: true})
	fp.SetSize(30, 8)
	fp.SetScroll(true)
	if !fp.panel.scroll {
		t.Fatal("FilePanel.SetScroll must reach the inner panel")
	}
	fp.SetCompact(false)
	if !fp.panel.scroll {
		t.Fatal("a density rebuild must keep scroll mode")
	}

	nodes := make([]TreeNode, 20)
	for i := range nodes {
		nodes[i] = TreeNode{ID: fmt.Sprint(i), Item: compactTestItem{title: fmt.Sprintf("n%02d", i)}}
	}
	tp := NewTreePanel(nodes, "Tree", TreePanelOpts{Border: true})
	tp.SetSize(30, 8)
	tp.SetScroll(true)
	if strings.Contains(ansi.Strip(tp.View(true)), "•") {
		t.Fatal("a scrolling tree must draw no dots")
	}
	tp.SetScroll(false)
	if !strings.Contains(ansi.Strip(tp.View(true)), "•") {
		t.Fatal("a paged tree draws its dots again")
	}
}
