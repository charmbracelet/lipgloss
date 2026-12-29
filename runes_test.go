package lipgloss

import (
	"testing"
)

func TestStyleRunes(t *testing.T) {
	matchedStyle := NewStyle().Reverse(true)
	unmatchedStyle := NewStyle()

	tt := []struct {
		name     string
		input    string
		indices  []int
		expected string
	}{
		{
			"hello 0",
			"hello",
			[]int{0},
			"\x1b[7mh\x1b[mello",
		},
		{
			"你好 1",
			"你好",
			[]int{1},
			"你\x1b[7m好\x1b[m",
		},
		{
			"hello 你好 6,7",
			"hello 你好",
			[]int{6, 7},
			"hello \x1b[7m你好\x1b[m",
		},
		{
			"hello 1,3",
			"hello",
			[]int{1, 3},
			"h\x1b[7me\x1b[ml\x1b[7ml\x1b[mo",
		},
		{
			"你好 0,1",
			"你好",
			[]int{0, 1},
			"\x1b[7m你好\x1b[m",
		},
		{
			"match spans newline",
			"abc\nxyz",
			[]int{1, 2, 3, 4},
			"a\x1b[7mbc\x1b[m\n\x1b[7mx\x1b[myz",
		},
	}

	fn := func(str string, indices []int) string {
		return StyleRunes(str, indices, matchedStyle, unmatchedStyle)
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			res := fn(tc.input, tc.indices)
			if res != tc.expected {
				t.Errorf("Expected:\n\n`%q`\n`%q`\n\nActual Output:\n\n`%q`\n`%q`\n\n",
					tc.expected, tc.expected,
					res, res)
			}
		})
	}
}

func TestStyleRunesMultilineUnmatched(t *testing.T) {
	style := NewStyle().Faint(true)
	got := StyleRunes("abc\nxyz", []int{5, 6}, NewStyle(), style)
	want := style.Render("abc") + "\n" + style.Render("x") + "yz"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStyleRunesExplicitLayout(t *testing.T) {
	style := NewStyle().Inline(true)
	got := StyleRunes("abc\nxyz", nil, NewStyle(), style)
	if want := style.Render("abc\nxyz"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
