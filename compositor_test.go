package lipgloss

import (
	"math"
	"testing"
)

func TestCompositorZIndexOverflow(t *testing.T) {
	for _, tt := range []struct {
		name              string
		topZ, backgroundZ int
	}{
		{"MaxInt", math.MaxInt, -2},
		{"MinInt", 2, math.MinInt},
	} {
		t.Run(tt.name, func(t *testing.T) {
			top := NewLayer("T").ID("top").Z(tt.topZ)
			background := NewLayer("B").ID("background").Z(tt.backgroundZ)
			c := NewCompositor(top, background)

			if got := c.Render(); got != "T" {
				t.Errorf("Render() = %q, want T", got)
			}
			if got := c.Hit(0, 0).ID(); got != "top" {
				t.Errorf("Hit(0, 0).ID() = %q, want top", got)
			}
		})
	}
}
