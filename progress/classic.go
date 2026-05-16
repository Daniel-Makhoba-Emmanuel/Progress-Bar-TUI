package progress

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func RenderClassic(percent float64, width int) string {

	filledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#52f183"))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#52f183"))
	bracketStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#52f183"))

	// Calculates the "Classic" Bar
	// If width is 30 and percent is 0.5, we get 15 filled blocks and 15 dots.
	// This ensures the bar is always exactly 30 characters wide.
	filledCount := int(percent * float64(width))
	emptyCount := width - filledCount

	filled := filledStyle.Render(strings.Repeat("▉", filledCount))
	empty := emptyStyle.Render(strings.Repeat(".", emptyCount))

	leftBracket := bracketStyle.Render("[ ")
	rightBracket := bracketStyle.Render(" ]")
	label := fmt.Sprintf(" %3.0f%%", percent*100)

	finalBarString := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftBracket,
		filled,
		empty,
		rightBracket,
		label,
	)

	return finalBarString
}
