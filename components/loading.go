package components

import (
	"context"
	"fmt"

	"github.com/brohd11/bubblestack/core"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// LoadingScreen shows a spinner while a fetch runs. Run builds the fetch from a
// cancellable context and onResult turns its result into the next navigation. esc
// cancels the fetch and pops.
type LoadingScreen struct {
	Title      string
	Crumb      string // optional breadcrumb segment; defaults to Title
	CrumbShort string // optional short breadcrumb segment; defaults to Crumb/Title
	Label      string
	Run        func(ctx context.Context) tea.Cmd       // builds a single-result fetch command, run on Init
	OnResult   func(*core.Shared, tea.Msg) core.Action // gets Run's one result; a zero Action leaves the screen until esc
	activeRun  *screenRun
	done       bool
}

var _ core.Crumber = (*LoadingScreen)(nil)
var _ core.DisposableScreen = (*LoadingScreen)(nil)

func NewLoadingScreen(Title, Label string, Run func(context.Context) tea.Cmd, OnResult func(*core.Shared, tea.Msg) core.Action) *LoadingScreen {
	return &LoadingScreen{Crumb: "Loading", Title: Title, Label: Label, Run: Run, OnResult: OnResult}
}

// CrumbLabel contributes the loading screen's breadcrumb segment: the short form when
// set, else the explicit crumb, else the title.
func (s *LoadingScreen) CrumbLabel(short bool) string {
	return CrumbSegment(short, s.CrumbShort, s.Crumb, s.Title)
}

func (s *LoadingScreen) Init(sh *core.Shared) tea.Cmd {
	s.Dispose()
	s.activeRun = newScreenRun()
	s.done = false
	return tea.Batch(sh.Spinner.Tick, s.activeRun.command(s.Run(s.activeRun.ctx)))
}

// Dispose cancels the fetch and invalidates results already in the tea queue.
func (s *LoadingScreen) Dispose() { s.activeRun.dispose() }

func (s *LoadingScreen) Update(sh *core.Shared, msg tea.Msg) (core.Screen, core.Action) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		// esc invalidates the fetch even when its result is already queued.
		if core.MatchKey(k.String(), core.Keys.Back) {
			s.Dispose()
			return s, core.Seq(core.SetStatus("cancelled"), core.Pop())
		}
		return s, core.Action{}
	}
	if result, ok := msg.(screenResult); ok && result.run == s.activeRun && s.activeRun.live() && !s.done {
		s.done = true
		s.activeRun.cancel()
		return s, s.OnResult(sh, result.msg)
	}
	return s, core.Action{}
}

func (s *LoadingScreen) View(sh *core.Shared) string {
	return lipgloss.JoinVertical(lipgloss.Left,
		core.RenderTitleBar(s.Title),
		fmt.Sprintf("  %s %s", sh.Spinner.View(), s.Label))
}

func (s *LoadingScreen) HelpView(sh *core.Shared) string {
	return sh.BindingHelp([]key.Binding{core.Hint("cancel", core.Keys.Back)})
}

func (s *LoadingScreen) SetSize(*core.Shared, int, int) {}
