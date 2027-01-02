package lipgloss

import (
	"testing"
)

func TestStyleRanges(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		ranges   []Range
		expected string
	}{
		{
			name:     "empty ranges",
			input:    "hello world",
			ranges:   []Range{},
			expected: "hello world",
		},
		{
			name:  "single range in middle",
			input: "hello world",
			ranges: []Range{
				NewRange(6, 11, NewStyle().Bold(true)),
			},
			expected: "hello \x1b[1mworld\x1b[m",
		},
		{
			name:  "multiple ranges",
			input: "hello world",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),
				NewRange(6, 11, NewStyle().Italic(true)),
			},
			expected: "\x1b[1mhello\x1b[m \x1b[3mworld\x1b[m",
		},
		{
			name:  "overlapping with existing ANSI",
			input: "hello \x1b[32mworld\x1b[m",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),
			},
			expected: "\x1b[1mhello\x1b[m \x1b[32mworld\x1b[m",
		},
		{
			name:  "style at start",
			input: "hello world",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),
			},
			expected: "\x1b[1mhello\x1b[m world",
		},
		{
			name:  "style at end",
			input: "hello world",
			ranges: []Range{
				NewRange(6, 11, NewStyle().Bold(true)),
			},
			expected: "hello \x1b[1mworld\x1b[m",
		},
		{
			name:  "multiple styles with gap",
			input: "hello beautiful world",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),
				NewRange(16, 23, NewStyle().Italic(true)),
			},
			expected: "\x1b[1mhello\x1b[m beautiful \x1b[3mworld\x1b[m",
		},
		{
			name:  "adjacent ranges",
			input: "hello world",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),
				NewRange(6, 11, NewStyle().Italic(true)),
			},
			expected: "\x1b[1mhello\x1b[m \x1b[3mworld\x1b[m",
		},
		{
			name:  "wide-width characters",
			input: "Hello 你好 世界",
			ranges: []Range{
				NewRange(0, 5, NewStyle().Bold(true)),    // "Hello"
				NewRange(7, 10, NewStyle().Italic(true)), // "你好"
				NewRange(11, 50, NewStyle().Bold(true)),  // "世界"
			},
			expected: "\x1b[1mHello\x1b[m \x1b[3m你好\x1b[m \x1b[1m世界\x1b[m",
		},
		{
			name:  "ansi and emoji",
			input: "\x1b[90m\ue615\x1b[39m \x1b[3mDownloads",
			ranges: []Range{
				NewRange(2, 5, NewStyle().Foreground(Color("2"))),
			},
			expected: "\x1b[90m\ue615\x1b[39m \x1b[3m\x1b[32mDow\x1b[m\x1b[90m\x1b[39m\x1b[3mnloads",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StyleRanges(tt.input, tt.ranges...)
			if result != tt.expected {
				t.Errorf("StyleRanges()\n got = %q\nwant = %q\n", result, tt.expected)
			}
		})
	}
}

func TestStyleRangesUnsorted(t *testing.T) {
	bold := NewStyle().Bold(true)
	italic := NewStyle().Italic(true)
	tests := []struct {
		name        string
		input       string
		left, right Range
		want        string
	}{
		{
			name:  "ranges with a gap",
			input: "hello world",
			left:  NewRange(0, 5, bold),
			right: NewRange(6, 11, italic),
			want:  "\x1b[1mhello\x1b[m \x1b[3mworld\x1b[m",
		},
		{
			name:  "adjacent ranges",
			input: "helloworld",
			left:  NewRange(0, 5, bold),
			right: NewRange(5, 10, italic),
			want:  "\x1b[1mhello\x1b[m\x1b[3mworld\x1b[m",
		},
		{
			name:  "wide characters",
			input: "你好 世界!",
			left:  NewRange(0, 4, bold),
			right: NewRange(5, 9, italic),
			want:  "\x1b[1m你好\x1b[m \x1b[3m世界\x1b[m!",
		},
		{
			name:  "zero-width range",
			input: "hello world",
			left:  NewRange(5, 5, NewStyle()),
			right: NewRange(6, 11, italic),
			want:  "hello \x1b[3mworld\x1b[m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranges := []Range{tt.right, tt.left}
			got := StyleRanges(tt.input, ranges...)
			if got != tt.want {
				t.Errorf("StyleRanges()\n got = %q\nwant = %q", got, tt.want)
			}
			if ranges[0].Start != tt.right.Start || ranges[1].Start != tt.left.Start {
				t.Error("StyleRanges() changed the caller's range order")
			}
		})
	}
}

func TestStyleRangesZeroWidth(t *testing.T) {
	bold := NewStyle().Bold(true)
	italic := NewStyle().Italic(true)
	marker := func(text string) Style {
		return NewStyle().Transform(func(string) string { return text })
	}
	tests := []struct {
		name   string
		input  string
		ranges []Range
		want   string
	}{
		{
			name:  "empty range at the same start",
			input: "hello world",
			ranges: []Range{
				NewRange(0, 5, bold),
				NewRange(0, 0, NewStyle()),
			},
			want: "\x1b[1mhello\x1b[m world",
		},
		{
			name:  "transformed empty ranges at a shared boundary",
			input: "helloworld",
			ranges: []Range{
				NewRange(5, 10, italic),
				NewRange(5, 5, marker("|")),
				NewRange(0, 5, bold),
				NewRange(5, 5, marker("+")),
			},
			want: "\x1b[1mhello\x1b[m|+\x1b[3mworld\x1b[m",
		},
		{
			name:  "empty range strictly within a styled range",
			input: "hello world",
			ranges: []Range{
				NewRange(2, 2, marker("!")),
				NewRange(0, 5, bold),
			},
			want: "\x1b[1mhello\x1b[m world",
		},
		{
			name:   "transformed empty range outside styled text",
			input:  "hello",
			ranges: []Range{NewRange(2, 2, marker("|"))},
			want:   "he|llo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StyleRanges(tt.input, tt.ranges...)
			if got != tt.want {
				t.Errorf("StyleRanges()\n got = %q\nwant = %q", got, tt.want)
			}
		})
	}
}
