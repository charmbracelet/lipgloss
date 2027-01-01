package lipgloss

import (
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// WidthMethod returns how Lip Gloss measures text. Bubble Tea keeps it in step
// with the terminal.
func WidthMethod() ansi.Method { return uv.DefaultWidthMethod() }
