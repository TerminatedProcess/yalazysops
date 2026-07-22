package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	cursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	selectedRowStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#3a3a4a"))

	keyNameStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF"))

	branchStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	fingerprintStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#666666")).
				Italic(true)

	// helpStyle / statusStyle / errorStyle deliberately have no MarginTop —
	// the per-view renderers compose their own layout (see frame() in
	// model.go) so the View output is constant-height regardless of whether
	// a status line is currently showing. Margin-from-styles would re-flow
	// the bottom bar each time status appears or clears.
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00CC66"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	// panelKeyStyle is the selected key's path shown at the top of the detail
	// panel — bright and bold so it anchors the panel.
	panelKeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true)

	// descStyle renders a (non-secret) description in the detail panel.
	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A6E3A1")).
			Italic(true)

	// descDotStyle is the dim marker next to a list row that has a description.
	descDotStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4"))

	// peekStyle renders a partial (first5…last5) value peek — a deliberate,
	// opt-in, temporary softening of the screen-safe default. Amber to signal
	// "sensitive, on screen right now".
	peekStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F9E2AF")).
			Bold(true)
)
