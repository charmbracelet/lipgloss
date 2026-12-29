package lipgloss

import (
	"strings"
)

// StyleRunes apply a given style to runes at the given indices in the string.
// Note that you must provide styling options for both matched and unmatched
// runes. Indices out of bounds will be ignored.
func StyleRunes(str string, indices []int, matched, unmatched Style) string {
	// Convert slice of indices to a map for easier lookups
	m := make(map[int]struct{})
	for _, i := range indices {
		m[i] = struct{}{}
	}

	var (
		out   strings.Builder
		group strings.Builder
		style Style
		runes = []rune(str)
	)

	for i, r := range runes {
		group.WriteRune(r)

		_, matches := m[i]
		_, nextMatches := m[i+1]

		if matches != nextMatches || i == len(runes)-1 {
			// Flush
			if matches {
				style = matched
			} else {
				style = unmatched
			}
			out.WriteString(renderRuneGroup(style, group.String()))
			group.Reset()
		}
	}

	return out.String()
}

// Render aligns multiline blocks, which can insert spaces inside a word when
// a group ends partway through a line. Render text decorations line by line,
// but keep the whole group for styles that explicitly change the layout.
func renderRuneGroup(style Style, text string) string {
	const decorations = props(boldKey | italicKey | strikethroughKey | reverseKey |
		blinkKey | faintKey | underlineSpacesKey | strikethroughSpacesKey |
		colorWhitespaceKey | underlineKey | foregroundKey | backgroundKey |
		underlineColorKey | tabWidthKey | linkKey | linkParamsKey)
	if style.props == 0 || style.props&^decorations != 0 || style.value != "" || !strings.Contains(text, "\n") {
		return style.Render(text)
	}

	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = style.Render(line)
	}
	return strings.Join(lines, "\n")
}
