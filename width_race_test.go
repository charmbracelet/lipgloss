package lipgloss

import (
	"sync"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Bubble Tea can change the method while a command is laying out text.
func TestWidthMethodChangesWhileRendering(t *testing.T) {
	defer uv.SetDefaultWidthMethod(WidthMethod())
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				uv.SetDefaultWidthMethod(ansi.WcWidth)
				uv.SetDefaultWidthMethod(ansi.GraphemeWidth)
			}
		}
	})
	b := RoundedBorder()
	b.Left = "👨‍👩‍👧‍👦x"
	for range 20000 {
		JoinHorizontal(Top, "👨‍👩‍👧‍👦 स्त्री\na", "b")
		JoinVertical(Left, "👨‍👩‍👧‍👦 स्त्री", "a")
		NewStyle().Border(b).Render("स्त्री\na")
	}
	close(stop)
	wg.Wait()
}
