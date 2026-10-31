// Package tuitest builds key and mouse messages for driving bubblestack screens in tests.
package tuitest

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// KeyMsg builds the tea.KeyPressMsg whose String() is s ("ctrl+x", "enter", "a").
func KeyMsg(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	for stripped := true; stripped; {
		stripped = false
		for _, p := range []struct {
			prefix string
			mod    tea.KeyMod
		}{{"ctrl+", tea.ModCtrl}, {"alt+", tea.ModAlt}, {"shift+", tea.ModShift}} {
			if rest, ok := strings.CutPrefix(s, p.prefix); ok {
				mod, s, stripped = mod|p.mod, rest, true
			}
		}
	}
	if code, ok := namedKeyCodes[s]; ok {
		k := tea.KeyPressMsg{Code: code, Mod: mod}
		// Space is the one named key that also types a character, and the only Text a
		// real terminal reports for it is the blank itself — which Key.String() then
		// special-cases back to "space".
		if code == tea.KeySpace && mod&^tea.ModShift == 0 {
			k.Text = " "
		}
		return k
	}
	if s == "" {
		// A key that types nothing, used to drive "type an empty line".
		return tea.KeyPressMsg{Mod: mod}
	}
	k := tea.KeyPressMsg{Code: []rune(s)[0], Mod: mod}
	// Text is populated only for keys standing for printable characters; a ctrl/alt
	// combo produces none. That is the distinction QueryUpdate and the editor read.
	if mod&^tea.ModShift == 0 {
		k.Text = s
	}
	return k
}

var namedKeyCodes = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab,
	"backspace": tea.KeyBackspace, "delete": tea.KeyDelete, "space": tea.KeySpace,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
	"f3": tea.KeyF3,
}

// Press builds a click, or a wheel message for a wheel button, at one cell.
func Press(x, y int, b tea.MouseButton) tea.MouseMsg {
	m := tea.Mouse{X: x, Y: y, Button: b}
	switch b {
	case tea.MouseWheelUp, tea.MouseWheelDown, tea.MouseWheelLeft, tea.MouseWheelRight:
		return tea.MouseWheelMsg(m)
	}
	return tea.MouseClickMsg(m)
}

// Pump delivers msg, then feeds each resulting single (non-batch) message back in, up to
// eight rounds: enough to drive push/pop navigation commands.
func Pump(tm tea.Model, msg tea.Msg) tea.Model {
	tm, cmd := tm.Update(msg)
	for i := 0; i < 8 && cmd != nil; i++ {
		out := cmd()
		if out == nil {
			break
		}
		if _, isBatch := out.(tea.BatchMsg); isBatch {
			break
		}
		tm, cmd = tm.Update(out)
	}
	return tm
}

// View renders the model's content with ANSI styling stripped, for substring assertions.
func View(tm tea.Model) string { return ansi.Strip(tm.View().Content) }
