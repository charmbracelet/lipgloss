package lipgloss

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Everything Lip Gloss lays out has to line up by the terminal's own measure.
func TestWidthMethod(t *testing.T) {
	defer uv.SetDefaultWidthMethod(WidthMethod())
	const text = "नमस्ते स्त्री शक्ति 👨‍👩‍👧‍👦 ❤️ กำ"
	for _, m := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth, ansi.CappedWidth, ansi.CappedNoMarksWidth, ansi.NoMarksWidth} {
		uv.SetDefaultWidthMethod(m)
		block := NewStyle().Width(16).Render(text)
		for name, tt := range map[string]struct {
			got  string
			want int
		}{
			"width":  {block, 16},
			"border": {NewStyle().Width(16).Border(RoundedBorder()).Render(text), 16},
			"join":   {JoinHorizontal(Top, block, block), 32},
			"place":  {PlaceHorizontal(50, Center, block), 50},
		} {
			for line := range strings.SplitSeq(tt.got, "\n") {
				if w := m.StringWidth(line); w != tt.want {
					t.Errorf("method %d: %s has a line of %d cells, want %d: %q", m, name, w, tt.want, line)
				}
			}
		}
	}
}

// An emoji made of several runes is one piece of a border, not one per rune.
func TestBorderSideEmoji(t *testing.T) {
	t.Parallel()
	b := Border{Top: "─", Bottom: "─", Left: "❤️x", Right: "│", TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘"}
	got := NewStyle().Border(b).Render("a\nb\nc")
	want := "┌──┐\n❤️a│\nx b│\n❤️c│\n└──┘"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
