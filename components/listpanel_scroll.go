package components

import (
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Scroll mode (ListPanelOpts.Scroll): the panel keeps bubbles' list for items, cursor and
// filter but draws the rows itself from top, so the view moves a row at a time instead of
// a page. bubbles' header and pagination are off; the panel draws the title and filter
// lines. Pagination still runs underneath, unseen: with nothing else drawn, PerPage is the
// rows that fit, so bubbles' page keys move a screen.

// wheelRows is how far one notch scrolls, rounded to whole items (at least one).
const wheelRows = 3

// startScroll switches the panel to scroll mode, keeping the paged header state for
// SetScroll(false).
func (p *ListPanel) startScroll() {
	p.pagedOwnFilter, p.pagedTitle, p.pagedFilter = p.ownFilter, p.list.ShowTitle(), p.list.ShowFilter()
	p.scroll = true
	p.ownFilter = true
	p.list.SetShowFilter(false)
	p.list.SetShowTitle(false)
	p.list.SetShowPagination(false)
}

// SetScroll switches between scrolling and pagination live (see ListPanelOpts.Scroll),
// keeping the rows, cursor and any filter.
func (p *ListPanel) SetScroll(on bool) {
	if on == p.scroll {
		return
	}
	if on {
		p.startScroll()
	} else {
		p.scroll = false
		p.ownFilter = p.pagedOwnFilter
		p.list.SetShowTitle(p.pagedTitle)
		p.list.SetShowFilter(p.pagedFilter)
		p.list.SetShowPagination(true)
		p.barShown, p.top = false, 0
		p.bar.Release()
	}
	// A fresh follow: the next sync scrolls the cursor into view.
	p.scrollIdx = -1
	p.sizeList()
}

// titleLine is an unframed scroll panel's title, drawn with the list's own styles since
// bubbles' title bar is off. Empty when framed (the legend carries it) or untitled.
func (p *ListPanel) titleLine() string {
	if !p.scroll || p.frame != nil || p.list.Title == "" {
		return ""
	}
	return p.list.Styles.TitleBar.Render(p.list.Styles.Title.Render(p.list.Title))
}

// titleRows is titleLine's height.
func (p *ListPanel) titleRows() int {
	if line := p.titleLine(); line != "" {
		return lipgloss.Height(line)
	}
	return 0
}

// fit is how many items the list height shows whole, as bubbles' PerPage counts them: the
// last item needs no spacing row below it.
func (p *ListPanel) fit() int {
	if p.delegate == nil {
		return 1
	}
	sp := p.delegate.Spacing()
	return max((p.list.Height()+sp)/(p.delegate.Height()+sp), 1)
}

// maxTop is the last useful top: the final screen ends on the last item.
func (p *ListPanel) maxTop() int {
	return max(len(p.list.VisibleItems())-p.fit(), 0)
}

// syncScroll re-fits the view after anything that can move the cursor or change the rows:
// a cursor that moved is scrolled into view, top is clamped to the rows, and the bar is
// loaded. A bar that appears or goes re-sizes the list for its column (sizeList calls
// back here once, with the bar settled).
func (p *ListPanel) syncScroll() {
	if !p.scroll {
		return
	}
	fit := p.fit()
	if idx := p.list.Index(); idx != p.scrollIdx {
		p.scrollIdx = idx
		if idx < p.top {
			p.top = idx
		} else if idx >= p.top+fit {
			p.top = idx - fit + 1
		}
	}
	p.top = min(max(p.top, 0), p.maxTop())
	sp := 0
	if p.delegate != nil {
		sp = p.delegate.Spacing()
	}
	// Rows, not items: the track is the list's height. The last item has no spacing row.
	p.bar.Total = max(len(p.list.VisibleItems())*p.itemRows-sp, 0)
	p.bar.Height, p.bar.Offset = p.list.Height(), p.top*p.itemRows
	if p.bar.Needed() != p.barShown {
		p.barShown = !p.barShown
		p.sizeList()
	}
}

// setTop scrolls the view to top and drags the cursor to the nearest edge row if it would
// fall off, so the selection stays on screen. The cursor move is the view's own, so the
// next sync must not scroll for it.
func (p *ListPanel) setTop(top int) {
	p.top = min(max(top, 0), p.maxTop())
	n := len(p.list.VisibleItems())
	if n == 0 {
		return
	}
	if idx := p.list.Index(); idx < p.top {
		p.list.Select(p.top)
	} else if last := min(p.top+p.fit(), n) - 1; idx > last {
		p.list.Select(last)
	}
	p.scrollIdx = p.list.Index()
	p.syncScroll()
}

// scrollMouse takes the wheel and the scrollbar, reporting whether it consumed the event.
// Coordinates are panel-local. A row click is left to listDispatch through itemAt.
func (p *ListPanel) scrollMouse(mm tea.MouseMsg) bool {
	if !p.scroll {
		return false
	}
	m := mm.Mouse()
	row := m.Y - p.chromeRows()
	switch mm.(type) {
	case tea.MouseWheelMsg:
		step := max(wheelRows/p.itemRows, 1)
		switch m.Button {
		case tea.MouseWheelUp:
			p.setTop(p.top - step)
		case tea.MouseWheelDown:
			p.setTop(p.top + step)
		default:
			return false
		}
		return true
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft || !p.barShown || m.X != p.barX() || row < 0 || row >= p.bar.Height {
			return false
		}
		p.setTopRow(p.bar.Press(row))
		return true
	case tea.MouseMotionMsg:
		if !p.bar.Dragging() {
			return false
		}
		p.setTopRow(p.bar.DragTo(row))
		return true
	case tea.MouseReleaseMsg:
		if !p.bar.Dragging() {
			return false
		}
		p.bar.Release()
		return true
	}
	return false
}

// setTopRow is setTop for a bar offset, which counts rows: the nearest item wins.
func (p *ListPanel) setTopRow(off int) {
	p.setTop((off + p.itemRows/2) / p.itemRows)
}

// barX is the panel-local column the bar is drawn in: the last inside the frame.
func (p *ListPanel) barX() int {
	return p.insets().Left + p.listWidth() - 1
}

// itemAt is listDispatch's hit test for this panel: paged math, or the rows from top.
func (p *ListPanel) itemAt() func(int) (int, bool) {
	if !p.scroll {
		return pagedItemAt(&p.list, p.chromeRows(), p.itemRows)
	}
	return func(y int) (int, bool) {
		row := y - p.chromeRows()
		if row < 0 || row >= p.list.Height() {
			return 0, false
		}
		idx := p.top + row/p.itemRows
		if idx >= min(p.top+p.fit(), len(p.list.VisibleItems())) {
			return 0, false
		}
		return idx, true
	}
}

// scrollRowY is RowY in scroll mode; false for an item off screen. It syncs first: a host
// may have moved the cursor through List() since the last update.
func (p *ListPanel) scrollRowY(idx int) (int, bool) {
	p.syncScroll()
	if idx < p.top || idx >= min(p.top+p.fit(), len(p.list.VisibleItems())) {
		return 0, false
	}
	return (idx-p.top)*p.itemRows + p.chromeRows(), true
}

// scrollView renders the rows from top, padded to the list's height, with the bar's cell
// on each line while it shows. The empty states match bubbles' populatedView.
func (p *ListPanel) scrollView(focused bool) string {
	p.syncScroll()
	p.bar.Focused = focused
	items := p.list.VisibleItems()
	var b strings.Builder
	switch {
	case len(items) == 0 && p.list.FilterState() == list.Filtering:
	case len(items) == 0:
		_, plural := p.list.StatusBarItemName()
		b.WriteString(p.list.Styles.NoItems.Render("No " + plural + "."))
	default:
		end := min(p.top+p.fit(), len(items))
		for i := p.top; i < end; i++ {
			p.delegate.Render(&b, p.list, i, items[i])
			if i != end-1 {
				b.WriteString(strings.Repeat("\n", p.delegate.Spacing()+1))
			}
		}
	}
	lines := strings.Split(b.String(), "\n")
	out := make([]string, p.list.Height())
	w := p.list.Width()
	for r := range out {
		var line string
		if r < len(lines) {
			line = lines[r]
		}
		if p.barShown {
			// Pad to the column so the bar lines up whatever the delegate drew.
			line = ansi.Truncate(line, w, "")
			line += strings.Repeat(" ", max(w-ansi.StringWidth(line), 0)) + p.bar.Cell(r)
		}
		out[r] = line
	}
	return strings.Join(out, "\n")
}
