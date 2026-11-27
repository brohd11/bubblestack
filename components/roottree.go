package components

import (
	"github.com/brohd11/bubblestack/core"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// RootTreeOpts configures a RootTreeScreen. Folds keeps fold state across root rebuilds
// (a theme change reinstances every tab root), as RootListOpts.CompactState keeps density.
// Refresh claims broadcasts and returns the replacement nodes; folds follow stable IDs.
type RootTreeOpts struct {
	Title      string
	Crumb      string // breadcrumb segment; defaults to "Tab"
	CrumbShort string
	Help       []key.Binding
	Folds      *TreeFolds
	// OnKey handles row keys after built-in folding and before the item's own keys.
	OnKey   func(*core.Shared, string, TreeNode) (core.Action, bool)
	Refresh func(*core.Shared, any) ([]TreeNode, bool)
	// Receive handles any broadcast after Refresh, for roots that repaint themselves
	// (async row updates), as RootListOpts.Receive.
	Receive func(*core.Shared, any) core.Action
	Init    func(*core.Shared) tea.Cmd
}

// RootTreeScreen is a TreePanel as a tab root: Enter or a click folds a branch and picks
// a leaf (its CompactItem.Pick), ←/→ fold and walk, / filters across folded nodes. Rows
// are single-line, so it has no density toggle.
type RootTreeScreen struct {
	tree       *TreePanel
	crumb      string
	crumbShort string
	refresh    func(*core.Shared, any) ([]TreeNode, bool)
	receive    func(*core.Shared, any) core.Action
	init       func(*core.Shared) tea.Cmd
	embedded   bool
}

var _ core.Screen = (*RootTreeScreen)(nil)
var _ core.Receiver = (*RootTreeScreen)(nil)
var _ core.Crumber = (*RootTreeScreen)(nil)
var _ core.Filterer = (*RootTreeScreen)(nil)
var _ core.Embeddable = (*RootTreeScreen)(nil)

// NewRootTree builds the root over nodes.
func NewRootTree(nodes []TreeNode, opts RootTreeOpts) *RootTreeScreen {
	if opts.Crumb == "" {
		opts.Crumb = "Tab"
	}
	tree := NewTreePanel(nodes, opts.Title, TreePanelOpts{
		ToggleBranchesOnSelect: true,
		OnKey:                  opts.OnKey,
		Help:                   opts.Help,
		Scroll:                 true,
		Folds:                  opts.Folds,
	})
	tree.Focus()
	// Roots have no Back action: advertise select and the root's own hints, not back
	// (as RootListScreen does).
	help := append([]key.Binding{core.Hint("fold", core.Keys.Left, core.Keys.Right)}, opts.Help...)
	tree.List().AdditionalFullHelpKeys = func() []key.Binding {
		return append([]key.Binding{core.FullHint("select", core.Keys.Select)}, help...)
	}
	return &RootTreeScreen{
		tree: tree, crumb: opts.Crumb, crumbShort: opts.CrumbShort,
		refresh: opts.Refresh, receive: opts.Receive, init: opts.Init,
	}
}

// Tree exposes the panel for selection and inspection.
func (s *RootTreeScreen) Tree() *TreePanel { return s.tree }

// SetNodes replaces the data, keeping folds and selection by ID.
func (s *RootTreeScreen) SetNodes(nodes []TreeNode) { s.tree.SetNodes(nodes) }

// SetTitle replaces the title bar text (a sort mode suffix, say).
func (s *RootTreeScreen) SetTitle(title string) { s.tree.List().Title = title }

func (s *RootTreeScreen) Init(sh *core.Shared) tea.Cmd {
	cmd := s.tree.Init(sh)
	if s.init != nil {
		return tea.Batch(cmd, s.init(sh))
	}
	return cmd
}

func (s *RootTreeScreen) Update(sh *core.Shared, msg tea.Msg) (core.Screen, core.Action) {
	if mm, ok := msg.(tea.MouseMsg); ok && !s.embedded {
		// Root mouse rows are absolute; the panel hit-tests in its own cells.
		msg = translateMouse(mm, 0, sh.BodyY())
	}
	if km, ok := msg.(tea.KeyPressMsg); ok && !s.tree.filtering() {
		if _, isRow := s.tree.selectedRow(); isRow && core.MatchKey(km.String(), core.Keys.Select) {
			sh.ClearStatus()
		}
	}
	act, _ := s.tree.UpdatePanel(sh, msg)
	return s, act
}

func (s *RootTreeScreen) View(*core.Shared) string { return s.tree.View(true) }

func (s *RootTreeScreen) HelpView(*core.Shared) string {
	return core.ShortHelp(*s.tree.List(), core.HelpMinimal)
}

func (s *RootTreeScreen) SetSize(_ *core.Shared, width, bodyHeight int) {
	s.tree.SetSize(width, bodyHeight)
}

// Receive rebuilds the nodes on broadcasts the Refresh hook claims, then runs Receive.
func (s *RootTreeScreen) Receive(sh *core.Shared, payload any) core.Action {
	if s.refresh != nil {
		if nodes, ok := s.refresh(sh, payload); ok {
			s.tree.SetNodes(nodes)
		}
	}
	if s.receive != nil {
		return s.receive(sh, payload)
	}
	return core.Action{}
}

func (s *RootTreeScreen) CrumbLabel(short bool) string {
	return CrumbSegment(short, s.crumbShort, s.crumb, s.tree.List().Title)
}

// Filtering keeps the router's single-key shortcuts out of a live filter.
func (s *RootTreeScreen) Filtering() bool { return s.tree.Capturing() }

// SetEmbedded marks the root as a pane, whose mouse rows arrive pane-relative.
func (s *RootTreeScreen) SetEmbedded(on bool) { s.embedded = on }
