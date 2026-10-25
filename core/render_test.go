package core

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTruncLeft(t *testing.T) {
	if got := TruncLeft("abc", 5); got != "abc" {
		t.Errorf("short string should pass through, got %q", got)
	}
	// Keeps the right (most informative) end, prefixed with "…".
	if got := TruncLeft("abcdefghij", 5); got != "…ghij" {
		t.Errorf("TruncLeft = %q, want …ghij", got)
	}
	// max < 4 is clamped to 4; "abcd" fits.
	if got := TruncLeft("abcd", 2); got != "abcd" {
		t.Errorf("max clamp: got %q, want abcd", got)
	}
}

func TestTruncLeftWideCharacters(t *testing.T) {
	const path = "/日本/日本/日本"
	for _, styled := range []bool{false, true} {
		input := path
		if styled {
			input = Value(input)
		}
		for width := 4; width < ansi.StringWidth(path); width++ {
			got := TruncLeft(input, width)
			if measured := ansi.StringWidth(got); measured > width {
				t.Errorf("styled=%t, width=%d: result occupies %d columns: %q", styled, width, measured, got)
			}
			plain := ansi.Strip(got)
			if !strings.HasPrefix(plain, "…") || !strings.HasSuffix(path, strings.TrimPrefix(plain, "…")) {
				t.Errorf("styled=%t, width=%d: result must retain a path suffix with an ellipsis: %q", styled, width, plain)
			}
		}
	}
}

func TestHeaderInnerWidthAndConfirmWidth(t *testing.T) {
	if got := HeaderInnerWidth(100); got != 96 {
		t.Errorf("HeaderInnerWidth(100) = %d, want 96", got)
	}
	if got := HeaderInnerWidth(10); got != 20 {
		t.Errorf("HeaderInnerWidth floor = %d, want 20", got)
	}

	sh := NewShared(nil)
	sh.width = 100
	if got := sh.ConfirmWidth(); got != 94 {
		t.Errorf("ConfirmWidth(100) = %d, want 94", got)
	}
	sh.width = 5
	if got := sh.ConfirmWidth(); got != 24 {
		t.Errorf("ConfirmWidth floor = %d, want 24", got)
	}
}

func TestBoxMargins(t *testing.T) {
	sh := NewShared(nil)
	for _, width := range []int{80, 81, 120, 30, 5} {
		sh.width = width
		for _, tc := range []struct {
			name   string
			render func(string) string
		}{
			{"plain", sh.Box},
			{"focused", func(body string) string { return sh.BoxFocused(body, true) }},
			{"unfocused", func(body string) string { return sh.BoxFocused(body, false) }},
		} {
			t.Run(fmt.Sprintf("width=%d/%s", width, tc.name), func(t *testing.T) {
				body := strings.Repeat("x", sh.BoxInnerWidth())
				rows := strings.Split(ansi.Strip(tc.render(body)), "\n")
				// Moving the outside blank row inside preserves the total height.
				if len(rows) != 6 {
					t.Fatalf("box renders %d rows, want 6", len(rows))
				}
				wantWidth := max(width, 30) // existing 24-column minimum plus borders and margins
				for i, row := range rows {
					if got := lipgloss.Width(row); got != wantWidth {
						t.Errorf("row %d width = %d, want %d", i, got, wantWidth)
					}
				}
				if want := "  ╭" + strings.Repeat("─", wantWidth-6) + "╮  "; rows[0] != want {
					t.Errorf("top border must have two-column side margins: %q", rows[0])
				}
				if want := "  ╰" + strings.Repeat("─", wantWidth-6) + "╯  "; rows[5] != want {
					t.Errorf("bottom border must occupy the final row: %q", rows[5])
				}
				if want := "  │  " + body + "  │  "; rows[2] != want {
					t.Errorf("budgeted content must fit on its original row: %q", rows[2])
				}
				if x, y := BoxOrigin(); x != 5 || y != 2 {
					t.Errorf("content origin = (%d, %d), want (5, 2)", x, y)
				}
			})
		}
	}
}

func TestHardWrap(t *testing.T) {
	in := "aaaaaaaaaabbbbbbbbbb" // 20 runes
	out := HardWrap(in, 8)
	for _, line := range strings.Split(out, "\n") {
		if len([]rune(line)) > 8 {
			t.Errorf("line exceeds width: %q", line)
		}
	}
	if strings.ReplaceAll(out, "\n", "") != in {
		t.Errorf("HardWrap should preserve content, got %q", out)
	}
	// width < 8 is clamped to 8.
	if got := HardWrap("abcdefghij", 4); !strings.Contains(got, "\n") || len([]rune(strings.SplitN(got, "\n", 2)[0])) != 8 {
		t.Errorf("width clamp: got %q", got)
	}
	// No wrap when the string fits.
	if got := HardWrap("short", 8); got != "short" {
		t.Errorf("no-wrap case: got %q", got)
	}
}

func TestBlanks(t *testing.T) {
	if got := Blanks(0); got != "" {
		t.Errorf("Blanks(0) = %q, want empty", got)
	}
	if got := Blanks(1); got != "" {
		t.Errorf("Blanks(1) = %q, want empty (single line, no newline)", got)
	}
	if got := Blanks(3); strings.Count(got, "\n") != 2 {
		t.Errorf("Blanks(3) should have 2 newlines, got %q", got)
	}
}

func TestIndentLines(t *testing.T) {
	if got := IndentLines("a\nb", "> "); got != "> a\n> b" {
		t.Errorf("IndentLines = %q", got)
	}
}

func TestWithTitle(t *testing.T) {
	if got := WithTitle("", "body"); got != "body" {
		t.Errorf("empty title should return body unchanged, got %q", got)
	}
	got := WithTitle("Title", "body")
	if !strings.Contains(got, "body") {
		t.Errorf("WithTitle should keep the body, got %q", got)
	}
	if !strings.Contains(got, "\n") {
		t.Errorf("WithTitle should prepend a title bar (extra line), got %q", got)
	}
}

func TestGetOptional(t *testing.T) {
	if got := GetOptional(5); got != 5 {
		t.Errorf("default: got %d", got)
	}
	if got := GetOptional(5, 9); got != 9 {
		t.Errorf("supplied: got %d", got)
	}
	if got := GetOptionalIdx(false, 0, true); got != true {
		t.Errorf("idx 0 supplied: got %v", got)
	}
	if got := GetOptionalIdx("x", 1, "a"); got != "x" {
		t.Errorf("idx out of range should return default, got %q", got)
	}
	if got := GetOptionalIdx("x", 1, "a", "b"); got != "b" {
		t.Errorf("idx 1 supplied: got %q", got)
	}
}

func TestMatchKey(t *testing.T) {
	b := Hint("up", Keys.Up) // carries up/k/w
	if !MatchKey("k", b) {
		t.Error("MatchKey should match a key carried by the binding")
	}
	if MatchKey("z", b) {
		t.Error("MatchKey should reject a key the binding does not carry")
	}
}

func TestPopupBox(t *testing.T) {
	withTitle := PopupBox("Title", "Body", 0)
	if !strings.Contains(withTitle, "Title") || !strings.Contains(withTitle, "Body") {
		t.Errorf("PopupBox should contain title and body, got:\n%s", withTitle)
	}
	if !strings.Contains(withTitle, "│") {
		t.Errorf("PopupBox should draw a border, got:\n%s", withTitle)
	}
	// A title adds a head line + blank, so the titled box is taller than the untitled one.
	noTitle := PopupBox("", "Body", 0)
	if strings.Count(withTitle, "\n") <= strings.Count(noTitle, "\n") {
		t.Errorf("titled popup should be taller than untitled")
	}
}

// TestShortHelpFullColumns checks the full (?) help renders the central chrome column
// (output/refresh/mouse/quit) alongside a tab's own action keys, and that an action key
// duplicating a chrome key (a "clear log" a tab still lists) is shown once, not twice.
func TestShortHelpFullColumns(t *testing.T) {
	extra := []key.Binding{
		FullHint("terminal", Keys.Terminal),
		FullHint("open dir", Keys.OpenDir),
		FullHint("clear log", Keys.Clear), // duplicates the chrome column's clear-log key
	}
	l := NewSelectList(nil, "T", extra...)
	l.Help.ShowAll = true
	out := ShortHelp(l, HelpMinimal)

	for _, want := range []string{"focus log", "refresh", "mouse", "quit", "terminal", "open dir"} {
		if !strings.Contains(out, want) {
			t.Errorf("full help missing %q:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "clear log"); n != 1 {
		t.Errorf("clear log should render once (deduped from actions), got %d:\n%s", n, out)
	}
}

type renderListItem string

func (i renderListItem) Title() string       { return string(i) }
func (renderListItem) Description() string   { return "" }
func (i renderListItem) FilterValue() string { return string(i) }

func TestRenderListKeepsAppliedFilterInTitle(t *testing.T) {
	const title = "Repos — A→Z"
	l := NewSelectList([]list.Item{renderListItem("alpha"), renderListItem("beta")}, title)
	l.SetSize(40, 8)

	if got := ansi.Strip(RenderList(l)); !strings.Contains(got, title) {
		t.Fatalf("unfiltered list should render its supplied title, got:\n%s", got)
	}

	l.SetFilterText("alp")
	if l.FilterState() != list.FilterApplied {
		t.Fatalf("setup: filter state = %v, want applied", l.FilterState())
	}
	filter := l.FilterInput.Styles().Blurred.Prompt.Render(l.FilterInput.Prompt) + "alp"
	if got := RenderFilter(&l); got != filter {
		t.Fatalf("applied filter rendering = %q, want prompt-only styling %q", got, filter)
	}
	rendered := RenderList(l)
	// bubbles reserves two cells after any non-editing title for its status message.
	if wantPrefix := l.Styles.TitleBar.Render(filter + "  "); !strings.HasPrefix(rendered, wantPrefix) {
		t.Fatalf("filter title should bypass the normal title foreground/background:\ngot  %q\nwant prefix %q", rendered, wantPrefix)
	}
	if got := ansi.Strip(rendered); !strings.Contains(got, "Filter: alp") || strings.Contains(got, title) {
		t.Fatalf("applied filter should replace the rendered title, got:\n%s", got)
	}
	if l.Title != title {
		t.Fatalf("rendering mutated the underlying title to %q, want %q", l.Title, title)
	}

	// While the query is being edited, bubbles already renders FilterInput (including
	// its cursor); RenderList must leave that path intact.
	l.SetFilterState(list.Filtering)
	if got, want := RenderFilter(&l), l.FilterInput.View(); got != want {
		t.Fatalf("live filter rendering diverged from bubbles:\ngot  %q\nwant %q", got, want)
	}
	if got := ansi.Strip(RenderList(l)); !strings.Contains(got, "Filter: alp") || strings.Contains(got, title) {
		t.Fatalf("live filter should keep bubbles' filter title, got:\n%s", got)
	}

	l.ResetFilter()
	if got := ansi.Strip(RenderList(l)); !strings.Contains(got, title) || strings.Contains(got, "Filter: alp") {
		t.Fatalf("clearing the filter should restore the supplied title, got:\n%s", got)
	}
}

// TestMarqueeSeg pins the window arithmetic that lets a compact row's two differently
// styled halves slide as one string: each half is cut against the SAME [offset,
// offset+width) window, addressed by where the half starts in the combined row.
func TestMarqueeSeg(t *testing.T) {
	const title, tail = "abcdefgh", "  xy" // combined: "abcdefgh  xy", 12 cells
	for _, tc := range []struct {
		name              string
		seg               string
		start, off, width int
		want              string
	}{
		{"whole segment inside window", title, 0, 0, 8, "abcdefgh"},
		{"window wider than the row", title, 0, 0, 99, "abcdefgh"},
		{"title clipped on the right", title, 0, 0, 6, "abcdef"},
		{"title clipped on both ends", title, 0, 2, 4, "cdef"},
		{"title fully scrolled past", title, 0, 8, 4, ""},
		{"tail not reached yet", tail, 8, 0, 6, ""},
		{"tail partly in view", tail, 8, 4, 6, "  "},
		{"tail flush at the right edge", tail, 8, 6, 6, "  xy"},
		{"tail clipped on the left", tail, 8, 10, 6, "xy"},
		{"negative-width window yields nothing", title, 0, 4, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := marqueeSeg(tc.seg, tc.start, tc.off, tc.width); got != tc.want {
				t.Errorf("marqueeSeg(%q, %d, %d, %d) = %q, want %q",
					tc.seg, tc.start, tc.off, tc.width, got, tc.want)
			}
		})
	}
}

// TestMarqueeSegWide: the cuts are cell-based, not byte-based, so a multi-byte path
// windows by what it occupies on screen.
func TestMarqueeSegWide(t *testing.T) {
	const s = "æøå/über/"
	if got := marqueeSeg(s, 0, 0, 4); got != "æøå/" {
		t.Errorf("multi-byte window = %q, want æøå/", got)
	}
	if got := marqueeSeg(s, 0, 4, 5); got != "über/" {
		t.Errorf("multi-byte offset window = %q, want über/", got)
	}
}

type marqueeItem struct{ title, suffix string }

func (i marqueeItem) Title() string       { return i.title }
func (i marqueeItem) SuffixText() string  { return i.suffix }
func (i marqueeItem) FilterValue() string { return i.title }

// markedItem is a row that also flags a status, for the MarkItem assertions below.
type markedItem struct {
	marqueeItem
	mark string
}

func (i markedItem) Mark() string { return i.mark }

type prefixedItem struct {
	marqueeItem
	prefix string
}

func (i prefixedItem) PrefixText() string { return i.prefix }

// renderCompact renders row 0 of a compact list `width` cells wide, with the marquee
// pointed at off (nil ⇒ the static truncation every list had before).
func renderCompact(t *testing.T, off *int, width int, items ...list.Item) string {
	t.Helper()
	l := NewCompactList(items, "")
	l.SetSize(width, 10)
	var b strings.Builder
	CompactDelegate{Offset: off}.Render(&b, l, 0, items[0])
	return b.String()
}

// TestCompactMarqueeRender: an overflowing SELECTED row slides as one string — the two
// windows tile the row exactly at every offset, the left edge advances a cell at a time,
// and the last offset brings the whole suffix into view. Width is the load-bearing
// assertion: a row that changed width mid-slide would shove the frame around it.
func TestCompactMarqueeRender(t *testing.T) {
	const width = 28 // textWidth 26 once the delegate's padding comes off
	item := marqueeItem{title: "architecture-notes.md", suffix: "design/deep/"}
	row, over := CompactMarquee(item, CompactTextWidth(width))
	if !over {
		t.Fatal("test fixture must overflow to exercise the marquee")
	}
	maxOff := row.Width() - CompactTextWidth(width)

	var prev string
	for off := 0; off <= maxOff; off++ {
		out := renderCompact(t, &off, width, item)
		if w := lipgloss.Width(out); w != width {
			t.Fatalf("offset %d: rendered width = %d, want a constant %d\n%q", off, w, width, out)
		}
		if out == prev {
			t.Errorf("offset %d rendered identically to offset %d — the row did not move", off, off-1)
		}
		prev = out
	}

	// Offset 0 shows the name from its start; the last offset has scrolled far enough
	// that the whole suffix — the thing the static fit used to drop — is on screen.
	zero := 0
	if first := renderCompact(t, &zero, width, item); !strings.Contains(ansi.Strip(first), "architecture-notes.md") {
		t.Errorf("offset 0 should show the name from its left edge, got %q", first)
	}
	if last := renderCompact(t, &maxOff, width, item); !strings.HasSuffix(ansi.Strip(last), "design/deep/") {
		t.Errorf("last offset should end on the full suffix, got %q", last)
	}
}

// TestCompactMarqueeOffsetClamped: a stale offset (the panel resized under it, or the
// cursor moved to a shorter row) is clamped rather than windowing past the end into blanks.
func TestCompactMarqueeOffsetClamped(t *testing.T) {
	item := marqueeItem{title: "architecture-notes.md", suffix: "design/deep/"}
	huge, negative := 9999, -5
	row, _ := CompactMarquee(item, CompactTextWidth(28))
	atEnd := renderCompact(t, ptr(row.Width()-CompactTextWidth(28)), 28, item)

	if got := renderCompact(t, &huge, 28, item); got != atEnd {
		t.Errorf("an over-large offset should clamp to the last one:\n got %q\nwant %q", got, atEnd)
	}
	if got, want := renderCompact(t, &negative, 28, item), renderCompact(t, ptr(0), 28, item); got != want {
		t.Errorf("a negative offset should clamp to 0:\n got %q\nwant %q", got, want)
	}
}

func TestCompactPrefixStaysPinnedWhileTitleMarquees(t *testing.T) {
	item := prefixedItem{marqueeItem: marqueeItem{title: "architecture-notes.md", suffix: "design/deep/"}, prefix: "  ▾ "}
	row, over := CompactMarquee(item, CompactTextWidth(24))
	if !over || row.Prefix != "  ▾ " {
		t.Fatalf("prefixed row = %#v, overflow %v", row, over)
	}
	maxOff := row.Width() - CompactTextWidth(24)
	for _, off := range []int{0, maxOff} {
		out := ansi.Strip(renderCompact(t, &off, 24, item))
		if !strings.HasPrefix(out, "│   ▾ ") {
			t.Errorf("offset %d moved the structural prefix: %q", off, out)
		}
		if w := lipgloss.Width(out); w != 24 {
			t.Errorf("offset %d rendered %d cells, want 24", off, w)
		}
	}
}

// TestCompactMarqueeInert: the marquee only ever touches an overflowing selected row.
// Everything else — a row that fits, an unselected row, a list with no offset at all —
// must render byte-for-byte what it did before the marquee existed.
func TestCompactMarqueeInert(t *testing.T) {
	off := 4

	fits := marqueeItem{title: "doc0.md", suffix: "notes/"}
	if got, want := renderCompact(t, &off, 28, fits), renderCompact(t, nil, 28, fits); got != want {
		t.Errorf("a row that fits must not move:\n got %q\nwant %q", got, want)
	}

	long := marqueeItem{title: "architecture-notes.md", suffix: "design/deep/"}
	l := NewCompactList([]list.Item{fits, long}, "")
	l.SetSize(28, 10)
	var moving, static strings.Builder
	CompactDelegate{Offset: &off}.Render(&moving, l, 1, long) // index 1, cursor is on 0
	CompactDelegate{}.Render(&static, l, 1, long)
	if moving.String() != static.String() {
		t.Errorf("an unselected row must not move:\n got %q\nwant %q", moving.String(), static.String())
	}

	// The static path keeps its ellipsis; the sliding one deliberately has none.
	if s := renderCompact(t, nil, 28, long); !strings.Contains(s, "…") {
		t.Errorf("the static fit should still mark truncation with an ellipsis, got %q", s)
	}
}

func ptr(i int) *int { return &i }

// TestCompactMarkSurvivesTruncation: the whole point of MarkItem over SuffixText — the
// flag's cells are reserved before the name is fitted, so it is still there on a row far
// too narrow for the name (where the suffix column is dropped entirely).
func TestCompactMarkSurvivesTruncation(t *testing.T) {
	item := markedItem{marqueeItem{title: "architecture-notes.md", suffix: "design/"}, " (*)"}
	for _, width := range []int{40, 24, 16, 12, 8} {
		out := ansi.Strip(renderCompact(t, nil, width, item))
		if !strings.HasSuffix(out, " (*)") {
			t.Errorf("width %d: mark missing from %q", width, out)
		}
		if w := lipgloss.Width(out); w > width {
			t.Errorf("width %d: row overflowed to %d cells: %q", width, w, out)
		}
	}
}

// A row without the mark renders exactly as it did before MarkItem existed.
func TestCompactUnmarkedRowUnchanged(t *testing.T) {
	plain := marqueeItem{title: "notes.md", suffix: "design/"}
	marked := markedItem{plain, ""}
	if got, want := renderCompact(t, nil, 28, marked), renderCompact(t, nil, 28, plain); got != want {
		t.Errorf("an empty mark changed the row:\n got %q\nwant %q", got, want)
	}
}

// TestCompactMarkPinnedUnderMarquee: the flag holds still while the name and path slide
// beneath it, and the row keeps a constant width at every offset — a mark that scrolled
// away with the text would be exactly as untrustworthy as a truncated one.
func TestCompactMarkPinnedUnderMarquee(t *testing.T) {
	const width = 28
	item := markedItem{marqueeItem{title: "architecture-notes.md", suffix: "design/deep/"}, " (*)"}
	row, over := CompactMarquee(item, CompactTextWidth(width))
	if !over {
		t.Fatal("test fixture must overflow to exercise the marquee")
	}
	if row.Mark != " (*)" {
		t.Fatalf("CompactMarquee dropped the mark: %q", row.Mark)
	}
	for off := 0; off <= row.Width()-CompactTextWidth(width); off++ {
		out := ansi.Strip(renderCompact(t, &off, width, item))
		if !strings.HasSuffix(out, " (*)") {
			t.Errorf("offset %d: mark not pinned: %q", off, out)
		}
		if w := lipgloss.Width(out); w != width {
			t.Errorf("offset %d: rendered width = %d, want %d: %q", off, w, width, out)
		}
	}
}

// ---------- per-row color (ColorItem) ----------

// coloredItem is a compact row that names its own foreground.
type coloredItem struct {
	marqueeItem
	color color.Color
}

func (i coloredItem) TitleColor() color.Color { return i.color }

// renderCompactRow renders one row of a compact list by index, so a test can look at a row
// that is NOT the cursor (renderCompact always draws row 0, which is the selected one).
func renderCompactRow(t *testing.T, index, width int, items ...list.Item) string {
	t.Helper()
	l := NewCompactList(items, "")
	l.SetSize(width, 10)
	var b strings.Builder
	CompactDelegate{}.Render(&b, l, index, items[index])
	return b.String()
}

// TestCompactColorItem: an unselected ColorItem row is drawn in its own color, and the row
// text is untouched — only the style changed, so nothing about the width math moved.
func TestCompactColorItem(t *testing.T) {
	plain := marqueeItem{title: "notes.md"}
	items := []list.Item{marqueeItem{title: "first"}, plain, coloredItem{marqueeItem: plain, color: lipgloss.Color("12")}}

	uncolored := renderCompactRow(t, 1, 30, items...)
	colored := renderCompactRow(t, 2, 30, items...)
	if uncolored == colored {
		t.Fatal("a ColorItem row must render differently from an uncolored one")
	}
	if ansi.Strip(colored) != ansi.Strip(uncolored) {
		t.Fatalf("color must not change the row's text: %q vs %q", ansi.Strip(colored), ansi.Strip(uncolored))
	}
	if lipgloss.Width(colored) != lipgloss.Width(uncolored) {
		t.Fatal("color must not change the row's width")
	}
}

// TestCompactColorItemNilIsPlain: a ColorItem answering nil is exactly an uncolored row —
// the "ordinary file keeps the terminal's foreground" case.
func TestCompactColorItemNilIsPlain(t *testing.T) {
	plain := marqueeItem{title: "notes.md"}
	items := []list.Item{marqueeItem{title: "first"}, plain, coloredItem{marqueeItem: plain}}
	if renderCompactRow(t, 1, 30, items...) != renderCompactRow(t, 2, 30, items...) {
		t.Fatal("a nil TitleColor must render exactly as an uncolored row")
	}
}

// TestCompactSelectionOutranksColor: the cursor row keeps the theme accent whatever its
// type color says. A listing whose selected row could be any of ten colors is a listing
// with no cursor.
func TestCompactSelectionOutranksColor(t *testing.T) {
	plain := marqueeItem{title: "notes.md"}
	items := []list.Item{plain, coloredItem{marqueeItem: plain, color: lipgloss.Color("12")}}

	l := NewCompactList(items, "")
	l.SetSize(30, 10)
	var uncolored, colored strings.Builder
	CompactDelegate{}.Render(&uncolored, l, 0, items[0]) // index 0 is the cursor
	l.Select(1)
	CompactDelegate{}.Render(&colored, l, 1, items[1])
	if uncolored.String() != colored.String() {
		t.Fatal("the selected row must take the accent, not its type color")
	}
}

// TestColorDelegateRow: the three-row delegate colors an unselected ColorItem row too, and
// leaves the selected one to the accent.
func TestColorDelegateRow(t *testing.T) {
	plain := renderListItem("notes.md")
	items := []list.Item{renderListItem("first"), plain, coloredListItem{renderListItem: plain, color: lipgloss.Color("12")}}

	l := NewSelectList(items, "")
	l.SetSize(30, 10)
	d := NewDelegate()
	render := func(index int) string {
		var b strings.Builder
		d.Render(&b, l, index, items[index])
		return b.String()
	}
	if render(1) == render(2) {
		t.Fatal("a ColorItem row must render differently from an uncolored one")
	}
	if ansi.Strip(render(2)) != ansi.Strip(render(1)) {
		t.Fatal("color must not change the row's text")
	}
	l.Select(1)
	selPlain := render(1)
	l.Select(2)
	if selColored := render(2); selColored != selPlain {
		t.Fatal("the selected row must take the accent, not its type color")
	}
}

type coloredListItem struct {
	renderListItem
	color color.Color
}

func (i coloredListItem) TitleColor() color.Color { return i.color }

// keptItem is a compact row that keeps its own color under the cursor.
type keptItem struct{ coloredItem }

func (i keptItem) KeepColor() bool { return true }

// renderCompactSelected renders the row at index as the CURSOR row.
func renderCompactSelected(t *testing.T, index, width int, items ...list.Item) string {
	t.Helper()
	l := NewCompactList(items, "")
	l.SetSize(width, 10)
	l.Select(index)
	var b strings.Builder
	CompactDelegate{}.Render(&b, l, index, items[index])
	return b.String()
}

// TestCompactKeepColorSelected: a KeepColorItem under the cursor is drawn in its own color,
// not the accent — and the row's text and width are untouched, so the border and padding
// SelectedTitle carries are still there.
func TestCompactKeepColorSelected(t *testing.T) {
	plain := marqueeItem{title: "notes.md"}
	colored := coloredItem{marqueeItem: plain, color: lipgloss.Color("12")}
	items := []list.Item{plain, colored, keptItem{coloredItem: colored}}

	accent := renderCompactSelected(t, 1, 30, items...) // a ColorItem that has not opted out
	kept := renderCompactSelected(t, 2, 30, items...)
	if accent == kept {
		t.Fatal("a KeepColorItem must not take the selection accent")
	}
	if ansi.Strip(kept) != ansi.Strip(accent) {
		t.Fatalf("keeping color must not change the row's text: %q vs %q", ansi.Strip(kept), ansi.Strip(accent))
	}
	if lipgloss.Width(kept) != lipgloss.Width(accent) {
		t.Fatal("keeping color must not change the row's width")
	}
	// Same color as the unselected row of the same item: the git color, not the accent.
	unselected := renderCompactRow(t, 1, 30, items...)
	if !strings.Contains(kept, colorSeq(t, lipgloss.Color("12"))) || !strings.Contains(unselected, colorSeq(t, lipgloss.Color("12"))) {
		t.Fatal("the selected KeepColorItem should carry the same foreground it has unselected")
	}
}

// TestCompactKeepColorSelectedUncolored: a KeepColorItem answering nil sheds the accent too,
// falling back to the normal title foreground — so the border alone marks the cursor and an
// opted-out list reads uniformly.
func TestCompactKeepColorSelectedUncolored(t *testing.T) {
	plain := marqueeItem{title: "notes.md"}
	items := []list.Item{plain, keptItem{coloredItem: coloredItem{marqueeItem: plain}}}

	accent := renderCompactSelected(t, 0, 30, items...)
	kept := renderCompactSelected(t, 1, 30, items...)
	if accent == kept {
		t.Fatal("an uncolored KeepColorItem must not take the selection accent")
	}
	if ansi.Strip(kept) != ansi.Strip(accent) {
		t.Fatal("the border and padding must survive shedding the accent")
	}
	normal := list.NewDefaultItemStyles(isDark).NormalTitle.GetForeground()
	if !strings.Contains(kept, colorSeq(t, normal)) {
		t.Fatal("an uncolored KeepColorItem should fall back to the normal title foreground")
	}
}

// coloredListItem's kept counterpart, for the three-row delegate.
type keptListItem struct{ coloredListItem }

func (i keptListItem) KeepColor() bool { return true }

// TestColorDelegateKeepColor: the three-row delegate honors the same contract on its title,
// and leaves the DESCRIPTION line on the accent so the selection stays legible.
func TestColorDelegateKeepColor(t *testing.T) {
	plain := renderListItem("notes.md")
	colored := coloredListItem{renderListItem: plain, color: lipgloss.Color("12")}
	items := []list.Item{plain, colored, keptListItem{coloredListItem: colored}}

	l := NewSelectList(items, "")
	l.SetSize(30, 12)
	d := NewDelegate()
	render := func(index int) string {
		l.Select(index)
		var b strings.Builder
		d.Render(&b, l, index, items[index])
		return b.String()
	}
	accent, kept := render(1), render(2)
	if accent == kept {
		t.Fatal("a KeepColorItem must not take the selection accent")
	}
	if ansi.Strip(kept) != ansi.Strip(accent) {
		t.Fatal("keeping color must not change the row's text")
	}
	if !strings.Contains(kept, colorSeq(t, lipgloss.Color("12"))) {
		t.Fatal("the selected KeepColorItem should carry its own foreground")
	}
}

// colorSeq is the SGR sequence lipgloss emits for a foreground, so a test can assert which
// color a row was actually painted in rather than only that two rows differ.
func colorSeq(t *testing.T, c color.Color) string {
	t.Helper()
	rendered := lipgloss.NewStyle().Foreground(c).Render("x")
	seq, _, ok := strings.Cut(rendered, "x")
	if !ok || seq == "" {
		t.Fatalf("no escape sequence for %v", c)
	}
	return seq
}

// describedItem satisfies bubbles' list.DefaultItem and nothing else — the shape of every
// row that renders under the three-row delegate but knows nothing about SuffixItem.
type describedItem struct{ title, desc string }

func (i describedItem) Title() string       { return i.title }
func (i describedItem) Description() string { return i.desc }
func (i describedItem) FilterValue() string { return i.title }

// TestCompactDelegateFallsBackToDescription: a compact list renders a plain DefaultItem,
// with its description standing in for the suffix. This is what lets ONE list flip between
// the two densities — before it, CompactDelegate.Render silently drew nothing for a row
// that had no SuffixText, so a flipped list went blank.
func TestCompactDelegateFallsBackToDescription(t *testing.T) {
	got := renderCompact(t, nil, 40, describedItem{title: "alpha", desc: "first"})
	if !strings.Contains(got, "alpha") {
		t.Fatalf("a DefaultItem must render compactly, got %q", got)
	}
	if !strings.Contains(got, "first") {
		t.Errorf("the description should stand in for the suffix, got %q", got)
	}
}

// TestCompactTextPrefersSuffixText: a row carrying both contracts is not silently switched
// to its description — an explicit SuffixText is the more specific answer and wins.
func TestCompactTextPrefersSuffixText(t *testing.T) {
	both := struct {
		marqueeItem
		desc string
	}{marqueeItem{title: "alpha", suffix: "chosen"}, "ignored"}

	got := renderCompact(t, nil, 40, both)
	if !strings.Contains(got, "chosen") || strings.Contains(got, "ignored") {
		t.Errorf("SuffixText should outrank Description, got %q", got)
	}
}

// TestCompactMarqueeRejectsUnrenderableRow: a row neither delegate can draw reports ok=false
// rather than an empty row that looks like it fits, so ListPanel's marquee clock and the
// delegate keep agreeing about which rows move.
func TestCompactMarqueeRejectsUnrenderableRow(t *testing.T) {
	if _, over := CompactMarquee(bareItem{}, 10); over {
		t.Error("a row with no Title/Description contract must not report overflow")
	}
}

// bareItem satisfies list.Item alone — no Title, no Description, no SuffixText.
type bareItem struct{}

func (bareItem) FilterValue() string { return "" }
