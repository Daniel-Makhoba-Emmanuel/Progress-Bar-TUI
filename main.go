package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Daniel-Makhoba-Emmanuel/Progress-Bar-TUI/progress"
)

// barMode is a custom type that represents the different styles of progress bars we have.
type barMode int

const (
	modeClassic barMode = iota
	modeBounce
	modeMarquee
)

// tickMsg is a custom message type that wraps time.Time. This allows us to send "tick" messages through the Bubble Tea update loop,
// It allows us to create animations by scheduling these tick messages at regular intervals (e.g., every 50 milliseconds),
// enabling us to update the progress bar's state and re-render it smoothly over time.
type tickMsg time.Time

// model struct holds the state of our application. It includes:
// mode: which progress bar style is currently active (Classic or Bounce).
// width: the total width of the progress bar in characters.
// percent: how much of the progress bar is filled (0.0 to 1.0).
// offset: used for the Bounce mode to determine where the bouncing block is.
// direction: also for Bounce mode, indicating whether the block is moving left (-1) or right (1).
type model struct {
	mode      barMode
	width     int
	percent   float64
	offset    int
	direction int
}

// Setting up the initial state of the application.
func initialModel() model {
	return model{
		mode:      modeClassic,
		width:     30,
		percent:   0.0,
		direction: 1,
		offset:    0,
	}
}

// tick() is a helper function that creates a tea.Cmd to send a tickMsg
// every 50 milliseconds to the the update method, which is essential
// for creating animations.
func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*50, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Sends the initial tick command when the program starts, to kick off the animation loop.
func (m model) Init() tea.Cmd {
	return tick()

}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:

		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit

		// Cycle modes
		// if m.mode is modeClassic (0), then m.mode + 1 is 1, and 1 % 2 is 1, so we switch to modeBounce.
		// If m.mode is modeBounce (1), then m.mode + 1 is 2, and 2 % 2 is 0, so we switch back to modeClassic.
		case "tab":

			m.mode = (m.mode + 1) % 3 // Toggle between modeClassic and modeBounce

			// Reset offset and direction when switching modes
			m.offset = 0
			m.direction = 1
			return m, nil
		}

	case tickMsg:

		// Logic for Classic (Filling)
		if m.percent < 1.0 {
			m.percent += 0.005
		}

		// Logic for Bounce (Moving)
		if m.mode == modeBounce {
			blockWidth := 5
			m.offset += m.direction

			if m.offset+blockWidth >= m.width || m.offset <= 0 {
				m.direction *= -1
			}
		}

		// Logic for Marquee (Scrolling)
		if m.mode == modeMarquee {
			m.offset++
		}

		return m, tick() // Schedule the next tick
	}

	return m, nil
}

func (m model) View() tea.View {
	var bar string

	// Choose which renderer to use from our package
	switch m.mode {
	case modeClassic:
		bar = progress.RenderClassic(m.percent, m.width)
	case modeBounce:
		bar = progress.RenderBounce(m.width, m.offset, 5, m.percent)
	case modeMarquee:
		bar = progress.RenderMarquee(m.width, m.offset, m.percent)

	}

	// Add instructions so the user knows they can switch
	help := "\n\n(tab: switch mode • q: quit)"
	return tea.NewView(bar + help)
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
