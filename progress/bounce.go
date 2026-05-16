package progress

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func RenderBounce(width int, offset int, blockWidth int, percent float64) string {

	blockStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#bd93f9")) // Purple
	dotStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))

	// Leading dots: length = offset
	leading := dotStyle.Render(strings.Repeat(".", offset))

	// The Bouncing Block: length = blockWidth
	block := blockStyle.Render(strings.Repeat("▉", blockWidth))

	// Trailing dots: length = total width - (offset + blockWidth)
	trailingCount := width - (offset + blockWidth)
	trailing := dotStyle.Render(strings.Repeat(".", trailingCount))

	label := fmt.Sprintf(" %3.0f%%", percent*100)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		dotStyle.Render("[ "),
		leading,
		block,
		trailing,
		dotStyle.Render(" ]"),
		label,
	)
}
