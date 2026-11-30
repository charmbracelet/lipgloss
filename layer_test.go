package lipgloss

import (
	"image"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCompositorDrawClipsToArea(t *testing.T) {
	tests := []struct {
		name       string
		background string
		layer      *Layer
		area       image.Rectangle
		want       string
	}{
		{
			name:       "partial overlap",
			background: "........\n........\n........\n........",
			layer:      NewLayer("ABCDE\nabcde").X(1).Y(1),
			area:       image.Rect(3, 2, 5, 3),
			want:       "........\n........\n...cd...\n........",
		},
		{
			name:       "incoming wide cells",
			background: "........",
			layer:      NewLayer("界x界").X(1),
			area:       image.Rect(2, 0, 5, 1),
			want:       ".. x ...",
		},
		{
			name:       "existing wide cells",
			background: ".界...界",
			layer:      NewLayer("01234567"),
			area:       image.Rect(2, 0, 7, 1),
			want:       ".界345界",
		},
		{
			name:       "combining mark on a clipped wide cell",
			background: "........",
			layer:      NewLayer("界\x1b[31m\u0301").X(1),
			area:       image.Rect(0, 0, 2, 1),
			want:       ". ......",
		},
		{
			name:       "combining mark on a visible wide cell",
			background: "........",
			layer:      NewLayer("界\x1b[31m\u0301").X(1),
			area:       image.Rect(0, 0, 3, 1),
			want:       ".界\u0301.....",
		},
		{
			name:       "overlapping screen edge",
			background: "........",
			layer:      NewLayer("ABCDE").X(1),
			area:       image.Rect(3, 0, 12, 1),
			want:       "...CDE..",
		},
		{
			name:       "empty area",
			background: "........",
			layer:      NewLayer("ABCDE").X(1),
			area:       image.Rect(3, 0, 3, 1),
			want:       "........",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			canvas := NewCanvas(8, strings.Count(tt.background, "\n")+1)
			canvas.Compose(NewLayer(tt.background))
			NewCompositor(tt.layer).Draw(canvas, tt.area)
			if got := canvas.Render(); got != tt.want {
				t.Errorf("Draw: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCompositorDrawKeepsClippedCellStyle(t *testing.T) {
	canvas := NewCanvas(5, 1).Compose(NewLayer("....."))
	content := "\x1b[31m\x1b]8;;https://example.com\x1b\\ABC\x1b]8;;\x1b\\\x1b[0m"
	NewCompositor(NewLayer(content).X(1)).Draw(canvas, image.Rect(2, 0, 3, 1))
	if got := ansi.Strip(canvas.Render()); got != "..B.." {
		t.Errorf("Draw: got %q, want %q", got, "..B..")
	}
	cell := canvas.CellAt(2, 0)
	if cell.Style.Fg != ansi.Red || cell.Link.URL != "https://example.com" {
		t.Errorf("Draw: clipped cell lost its color or link: %+v", cell)
	}
}
