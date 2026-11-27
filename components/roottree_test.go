package components

import (
	"strings"
	"testing"

	"github.com/brohd11/bubblestack/core"
	"github.com/brohd11/bubblestack/tuitest"

	tea "charm.land/bubbletea/v2"
)

func rootTreeNodes(picked *string) []TreeNode {
	leaf := func(id, name string) TreeNode {
		return TreeNode{ID: id, Item: CompactItem{Name: name, Pick: func(*core.Shared) core.Action {
			*picked = id
			return core.Action{}
		}}}
	}
	return []TreeNode{
		{ID: "cat:tools", Item: CompactItem{Name: "tools"}, Collapsed: true, Children: []TreeNode{
			{ID: "cat:tools/editor", Item: CompactItem{Name: "editor"}, Collapsed: true, Children: []TreeNode{
				leaf("plugin:deep", "deep"),
			}},
			leaf("plugin:hammer", "hammer"),
		}},
		leaf("plugin:loose", "loose"),
	}
}

func visibleIDs(p *TreePanel) []string {
	var ids []string
	for _, item := range p.List().VisibleItems() {
		ids = append(ids, item.(treeRow).id)
	}
	return ids
}

func TestTreeFoldsSurvivePanelRebuild(t *testing.T) {
	var picked string
	folds := NewTreeFolds()
	sh := core.NewShared(nil)
	p := NewTreePanel(rootTreeNodes(&picked), "T", TreePanelOpts{Folds: folds})
	p.SetSize(40, 10)
	p.Focus()
	if got := strings.Join(visibleIDs(p), ","); got != "cat:tools,plugin:loose" {
		t.Fatalf("collapsed nodes should start folded, got %s", got)
	}
	p.UpdatePanel(sh, keyMsg("right")) // open tools

	rebuilt := NewTreePanel(rootTreeNodes(&picked), "T", TreePanelOpts{Folds: folds})
	rebuilt.SetSize(40, 10)
	if got := strings.Join(visibleIDs(rebuilt), ","); got != "cat:tools,cat:tools/editor,plugin:hammer,plugin:loose" {
		t.Fatalf("a rebuilt panel sharing folds should keep tools open, got %s", got)
	}
	private := NewTreePanel(rootTreeNodes(&picked), "T", TreePanelOpts{})
	private.SetSize(40, 10)
	if len(visibleIDs(private)) != 2 {
		t.Fatal("a panel without shared folds must start from the nodes' own Collapsed")
	}
}

// treeRouter hosts a RootTreeScreen as the only tab, sized like a terminal.
func treeRouter(t *testing.T, root *RootTreeScreen) tea.Model {
	t.Helper()
	sh := core.NewShared(nil)
	var tm tea.Model = core.NewRouter(sh, []core.TabEntry{{Title: "Tree", New: func(*core.Shared) core.Screen { return root }}})
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	return tm
}

// rowY finds the screen row whose text contains needle.
func rowY(t *testing.T, tm tea.Model, needle string) int {
	t.Helper()
	for y, line := range strings.Split(tuitest.View(tm), "\n") {
		if strings.Contains(line, needle) {
			return y
		}
	}
	t.Fatalf("%q not on screen:\n%s", needle, tuitest.View(tm))
	return -1
}

func TestRootTreeEnterFoldsAndPicks(t *testing.T) {
	var picked string
	root := NewRootTree(rootTreeNodes(&picked), RootTreeOpts{Title: "Plugins"})
	tm := treeRouter(t, root)

	tm = tuitest.Pump(tm, keyMsg("enter")) // toggles tools open
	if got := strings.Join(visibleIDs(root.Tree()), ","); got != "cat:tools,cat:tools/editor,plugin:hammer,plugin:loose" {
		t.Fatalf("enter on a folder should open it, got %s", got)
	}
	if picked != "" {
		t.Fatalf("enter on a folder must not pick, picked %q", picked)
	}
	tm = tuitest.Pump(tm, keyMsg("down"))
	tm = tuitest.Pump(tm, keyMsg("down"))
	tuitest.Pump(tm, keyMsg("enter"))
	if picked != "plugin:hammer" {
		t.Fatalf("enter on a leaf should run its Pick, picked %q", picked)
	}
}

func TestRootTreeClickHonorsBodyOffset(t *testing.T) {
	var picked string
	root := NewRootTree(rootTreeNodes(&picked), RootTreeOpts{Title: "Plugins"})
	tm := treeRouter(t, root)

	// Absolute screen rows: the click must land on the row drawn there, chrome above it.
	y := rowY(t, tm, "loose")
	tm = tuitest.Pump(tm, tuitest.Press(6, y, tea.MouseLeft))
	if node, _ := root.Tree().Selected(); node.ID != "plugin:loose" {
		t.Fatalf("click on the loose row selected %q", node.ID)
	}
	if picked != "plugin:loose" {
		t.Fatalf("click on a selected leaf should pick it, picked %q", picked)
	}
	y = rowY(t, tm, "tools")
	tuitest.Pump(tm, tuitest.Press(6, y, tea.MouseLeft))
	if got := len(visibleIDs(root.Tree())); got != 4 {
		t.Fatalf("click on the tools folder should open it, %d rows visible", got)
	}
}

type treeDirty struct{}

func TestRootTreeRefreshKeepsFolds(t *testing.T) {
	var picked string
	extra := false
	nodes := func() []TreeNode {
		n := rootTreeNodes(&picked)
		if extra {
			n[0].Children = append(n[0].Children, TreeNode{ID: "plugin:new", Item: CompactItem{Name: "new"}})
		}
		return n
	}
	root := NewRootTree(nodes(), RootTreeOpts{
		Title: "Plugins",
		Refresh: func(_ *core.Shared, payload any) ([]TreeNode, bool) {
			if _, ok := payload.(treeDirty); !ok {
				return nil, false
			}
			return nodes(), true
		},
	})
	tm := treeRouter(t, root)
	tuitest.Pump(tm, keyMsg("right")) // open tools

	sh := core.NewShared(nil)
	root.Receive(sh, "unrelated")
	extra = true
	root.Receive(sh, treeDirty{})
	if got := strings.Join(visibleIDs(root.Tree()), ","); got != "cat:tools,cat:tools/editor,plugin:hammer,plugin:new,plugin:loose" {
		t.Fatalf("refresh should add the node and keep tools open, got %s", got)
	}
	if root.CrumbLabel(false) != "Tab" {
		t.Fatalf("crumb defaults to Tab, got %q", root.CrumbLabel(false))
	}
}
