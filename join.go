package lipgloss

import (
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type measuredLine struct {
	text  string
	width int
}

// Keep each line's cell width so padding doesn't need to measure it again.
func measureBlock(s string) ([]measuredLine, int) {
	s = normalizeLines(s)
	lines := make([]measuredLine, 0, Height(s))
	widest := 0
	for text := range strings.SplitSeq(s, "\n") {
		width := ansi.StringWidth(text)
		lines = append(lines, measuredLine{text: text, width: width})
		widest = max(widest, width)
	}
	return lines, widest
}

// JoinHorizontal is a utility function for horizontally joining two
// potentially multi-lined strings along a vertical axis. The first argument is
// the position, with 0 being all the way at the top and 1 being all the way
// at the bottom.
//
// If you just want to align to the top, center or bottom you may as well just
// use the helper constants Top, Center, and Bottom.
//
// Example:
//
//	blockB := "...\n...\n..."
//	blockA := "...\n...\n...\n...\n..."
//
//	// Join 20% from the top
//	str := lipgloss.JoinHorizontal(0.2, blockA, blockB)
//
//	// Join on the top edge
//	str := lipgloss.JoinHorizontal(lipgloss.Top, blockA, blockB)
func JoinHorizontal(pos Position, strs ...string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}

	type horizontalBlock struct {
		lines  []measuredLine
		width  int
		offset int
	}
	blocks := make([]horizontalBlock, len(strs))
	var maxHeight, inputBytes int
	for i, str := range strs {
		inputBytes += len(str)
		blocks[i].lines, blocks[i].width = measureBlock(str)
		maxHeight = max(maxHeight, len(blocks[i].lines))
	}

	// Offset shorter blocks instead of allocating rows of blank lines.
	for i := range blocks {
		gap := maxHeight - len(blocks[i].lines)
		blocks[i].offset = int(math.Round(float64(gap) * pos.value()))
	}

	var b strings.Builder
	b.Grow(inputBytes)
	for row := range maxHeight {
		if row > 0 {
			b.WriteByte('\n')
		}
		for _, block := range blocks {
			var line measuredLine
			if i := row - block.offset; i >= 0 && i < len(block.lines) {
				line = block.lines[i]
			}
			b.WriteString(line.text)
			b.WriteString(strings.Repeat(" ", block.width-line.width))
		}
	}

	return b.String()
}

// JoinVertical is a utility function for vertically joining two potentially
// multi-lined strings along a horizontal axis. The first argument is the
// position, with 0 being all the way to the left and 1 being all the way to
// the right.
//
// If you just want to align to the left, right or center you may as well just
// use the helper constants Left, Center, and Right.
//
// Example:
//
//	blockB := "...\n...\n..."
//	blockA := "...\n...\n...\n...\n..."
//
//	// Join 20% from the top
//	str := lipgloss.JoinVertical(0.2, blockA, blockB)
//
//	// Join on the right edge
//	str := lipgloss.JoinVertical(lipgloss.Right, blockA, blockB)
func JoinVertical(pos Position, strs ...string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}

	blocks := make([][]measuredLine, len(strs))
	var maxWidth, inputBytes int
	for i, str := range strs {
		inputBytes += len(str)
		var w int
		blocks[i], w = measureBlock(str)
		maxWidth = max(maxWidth, w)
	}

	var b strings.Builder
	b.Grow(inputBytes)
	for i, block := range blocks {
		for j, line := range block {
			w := maxWidth - line.width

			switch pos {
			case Left:
				b.WriteString(line.text)
				b.WriteString(strings.Repeat(" ", w))

			case Right:
				b.WriteString(strings.Repeat(" ", w))
				b.WriteString(line.text)

			default: // Somewhere in the middle
				if w < 1 {
					b.WriteString(line.text)
					break
				}

				split := int(math.Round(float64(w) * pos.value()))
				right := w - split
				left := w - right

				b.WriteString(strings.Repeat(" ", left))
				b.WriteString(line.text)
				b.WriteString(strings.Repeat(" ", right))
			}

			// Write a newline as long as we're not on the last line of the
			// last block.
			if !(i == len(blocks)-1 && j == len(block)-1) { //nolint:staticcheck
				b.WriteRune('\n')
			}
		}
	}

	return b.String()
}
