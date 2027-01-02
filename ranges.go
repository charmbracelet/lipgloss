package lipgloss

import (
	"cmp"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// StyleRanges applies styling to ranges in a string, taking existing styles
// into account. Ranges may be supplied in any order, but non-empty ranges must
// not overlap. An empty range may add styled output at its position, but is
// ignored if it falls strictly inside a non-empty range.
func StyleRanges(s string, ranges ...Range) string {
	if len(ranges) == 0 {
		return s
	}

	compareRanges := func(a, b Range) int {
		if c := cmp.Compare(a.Start, b.Start); c != 0 {
			return c
		}
		return cmp.Compare(a.End, b.End)
	}
	if !slices.IsSortedFunc(ranges, compareRanges) {
		ranges = slices.Clone(ranges)
		slices.SortStableFunc(ranges, compareRanges)
	}

	var buf strings.Builder
	lastIdx := 0
	stripped := ansi.Strip(s)

	// Use Truncate and TruncateLeft to style match.MatchedIndexes without
	// losing the original option style:
	for _, rng := range ranges {
		if rng.Start == rng.End && rng.Start < lastIdx {
			continue
		}
		// Add the text before this match
		if rng.Start > lastIdx {
			buf.WriteString(ansi.Cut(s, lastIdx, rng.Start))
		}
		// Add the matched range with its highlight
		buf.WriteString(rng.Style.Render(ansi.Cut(stripped, rng.Start, rng.End)))
		lastIdx = rng.End
	}

	// Add any remaining text after the last match
	buf.WriteString(ansi.TruncateLeft(s, lastIdx, ""))

	return buf.String()
}

// NewRange returns a range and style that can be used with [StyleRanges].
func NewRange(start, end int, style Style) Range {
	return Range{start, end, style}
}

// Range is a range of text and associated styling to be used with
// [StyleRanges].
type Range struct {
	Start, End int
	Style      Style
}
