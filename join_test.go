package lipgloss

import (
	"strings"
	"testing"
)

func TestJoinVertical(t *testing.T) {
	type test struct {
		name     string
		result   string
		expected string
	}
	tests := []test{
		{"pos0", JoinVertical(Left, "A", "BBBB"), "A   \nBBBB"},
		{"pos1", JoinVertical(Right, "A", "BBBB"), "   A\nBBBB"},
		{"mixed widths", JoinVertical(Right, "界\r\n", "\x1b[31mA\x1b[0m\n\t"), "  界\n    \n   \x1b[31mA\x1b[0m\n    "},
		{"pos0.25", JoinVertical(0.25, "A", "BBBB"), " A  \nBBBB"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.result != test.expected {
				t.Errorf("Got \n%s\n, expected \n%s\n", test.result, test.expected)
			}
		})
	}
}

func TestJoinHorizontal(t *testing.T) {
	type test struct {
		name     string
		result   string
		expected string
	}
	tests := []test{
		{"pos0", JoinHorizontal(Top, "A", "B\nB\nB\nB"), "AB\n B\n B\n B"},
		{"pos1", JoinHorizontal(Bottom, "A", "B\nB\nB\nB"), " B\n B\n B\nAB"},
		{"mixed widths", JoinHorizontal(Center, "a\r\n界\n", "\x1b[31mB\x1b[0m"), "a  \n界\x1b[31mB\x1b[0m\n   "},
		{"odd gap", JoinHorizontal(Center, "A", "1\n2\n3\n4"), " 1\n 2\nA3\n 4"},
		{"pos0.25", JoinHorizontal(0.25, "A", "B\nB\nB\nB"), " B\nAB\n B\n B"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.result != test.expected {
				t.Errorf("Got \n%s\n, expected \n%s\n", test.result, test.expected)
			}
		})
	}
}

func BenchmarkJoin(b *testing.B) {
	for _, tc := range []struct {
		name   string
		blocks []string
	}{
		{"short", []string{"one", "two", "three"}},
		{"panels", []string{
			strings.Repeat("\x1b[32m✓\x1b[0m Build complete\n", 20) + "Done",
			strings.Repeat("Deploy to \x1b[34m東京\x1b[0m\n", 12) + "In progress",
		}},
	} {
		b.Run("horizontal/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				JoinHorizontal(Center, tc.blocks...)
			}
		})
		b.Run("vertical/"+tc.name, func(b *testing.B) {
			for b.Loop() {
				JoinVertical(Center, tc.blocks...)
			}
		})
	}
}
