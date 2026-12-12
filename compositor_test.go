package lipgloss

import (
	"math"
	"testing"
)

func TestCompositorZIndexOverflow(t *testing.T) {
	// A layer pinned above all others should cover a negative-z background.
	top := NewLayer("T").ID("top").Z(math.MaxInt)
	background := NewLayer("B").ID("background").Z(-2)
	c := NewCompositor(top, background)

	if got := c.Render(); got != "T" {
		t.Errorf("Render() = %q, want T", got)
	}
	if got := c.Hit(0, 0).ID(); got != "top" {
		t.Errorf("Hit(0, 0).ID() = %q, want top", got)
	}
}
