package progress

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

func RenderMarquee(width int, offset int, percent float64) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#f1c40f")) // Yellow/Gold
	dotStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))

	//Creates a pattern longer than the width
	pattern := "=- "
	fullPattern := ""
	for len(fullPattern) < width+len(pattern) {
		fullPattern += pattern
	}

	// "Slice" the pattern based on the offset
	// This creates the illusion of movement
	start := offset % len(pattern)
	displayPattern := fullPattern[start : start+width]

	label := fmt.Sprintf(" %3.0f%%", percent*100)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		dotStyle.Render("[ "),
		style.Render(displayPattern),
		dotStyle.Render(" ]"),
		label,
	)
}
