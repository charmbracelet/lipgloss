package lipgloss

import "testing"

func TestLayerSizeAfterMove(t *testing.T) {
	child := NewLayer("Go")
	parent := NewLayer("menu", child)
	compositor := NewCompositor(parent)

	child.X(5).Y(2)
	compositor.Refresh()
	canvas := NewCanvas(parent.Width(), parent.Height())
	if got, want := canvas.Compose(compositor).Render(), "menu\n\n     Go"; got != want {
		t.Errorf("render after move: got %q, want %q", got, want)
	}

	child.X(1).Y(0)
	if w, h := parent.Width(), parent.Height(); w != 4 || h != 1 {
		t.Errorf("size after moving back: got %dx%d, want 4x1", w, h)
	}
}

func TestLayerSizeAfterNestedAdd(t *testing.T) {
	child := NewLayer("+").X(2).Y(1)
	parent := NewLayer("P", child)
	child.AddLayers(NewLayer("界\n!").X(-5).Y(-3))

	if w, h := parent.Width(), parent.Height(); w != 6 || h != 4 {
		t.Errorf("size after adding grandchild: got %dx%d, want 6x4", w, h)
	}
}
