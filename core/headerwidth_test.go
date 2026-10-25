package core

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// HeaderInnerWidth already excludes the borders and padding; only the label remains.
func TestHeaderValueWidth(t *testing.T) {
	const width = 80
	inner := HeaderInnerWidth(width) // 80 - 4 (border 2 + padding 2)

	tests := []struct {
		label string
		want  int
	}{
		{"Root:  ", inner - 7},
		{"Root:   ", inner - 8},
		{"Manifest: ", inner - 10},
	}
	for _, tt := range tests {
		if got := HeaderValueWidth(width, tt.label); got != tt.want {
			t.Errorf("HeaderValueWidth(%d, %q) = %d, want %d", width, tt.label, got, tt.want)
		}
	}
}

func TestHeaderBoxFillsTerminalWidth(t *testing.T) {
	for _, width := range []int{80, 81, 120} {
		for _, tc := range []struct {
			name, label, value string
		}{
			{"short", "Root:  ", "/tmp"},
			{"long path", "Manifest: ", strings.Repeat("/long/path", 30)},
			{"styled wide label", Label("日本: "), strings.Repeat("/long/path", 30)},
			{"wide value", Label("Root:  "), strings.Repeat("/日本", 60)},
		} {
			t.Run(fmt.Sprintf("width=%d/%s", width, tc.name), func(t *testing.T) {
				value := TruncLeft(tc.value, HeaderValueWidth(width, tc.label))
				body := tc.label + Value(value) + "\n" + Label("Status: ") + "ready"
				rows := strings.Split(HeaderBox(width, body), "\n")
				if len(rows) != 4 {
					t.Fatalf("header renders %d rows, want 4 (two body rows and borders)", len(rows))
				}
				for i, row := range rows {
					if got := lipgloss.Width(row); got != width {
						t.Errorf("row %d width = %d, want terminal width %d", i, got, width)
					}
				}
				if !strings.Contains(ansi.Strip(rows[1]), ansi.Strip(tc.label)+value) {
					t.Errorf("header did not preserve the budgeted label and value: %q", rows[1])
				}
			})
		}
	}
}

// A label wider than the box must not yield a negative or absurd budget.
func TestHeaderValueWidthFloor(t *testing.T) {
	if got := HeaderValueWidth(10, "an extremely long label that cannot fit"); got != 4 {
		t.Errorf("floor = %d, want 4", got)
	}
}

// Wide runes count as the columns they occupy, which len() would get wrong.
func TestHeaderValueWidthMeasuresColumnsNotBytes(t *testing.T) {
	const width = 80
	wide := HeaderValueWidth(width, "日本: ")     // 2 wide runes (4 cols) + ": " = 6 cols
	narrow := HeaderValueWidth(width, "abcdef") // 6 cols
	if wide != narrow {
		t.Errorf("wide-rune label gave %d, ascii label of equal width gave %d", wide, narrow)
	}
}
