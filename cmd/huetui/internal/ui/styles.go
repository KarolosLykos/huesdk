package ui

import "github.com/charmbracelet/lipgloss"

// Palette approximates Philips Hue's brand colors: the warm amber glow
// of a lit white bulb (the primary accent, used for anything "on" or in
// focus) and the pink/magenta Hue's color-light branding adds alongside
// it (used for selection/emphasis, so the two never compete for the same
// meaning). Every color is adaptive so the UI stays legible against both
// light and dark terminal backgrounds.
var (
	hueAmber = lipgloss.AdaptiveColor{Light: "#C1690A", Dark: "#F5A623"}
	huePink  = lipgloss.AdaptiveColor{Light: "#A61E5C", Dark: "#F45D9D"}
	hueMuted = lipgloss.AdaptiveColor{Light: "#6B6B6B", Dark: "#8A8A8A"}
	hueRed   = lipgloss.AdaptiveColor{Light: "#B3261E", Dark: "#FF6B6B"}
	hueOnBg  = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#1A1A1A"}
)

var (
	appBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(hueAmber).
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(hueAmber)

	subtitleStyle = lipgloss.NewStyle().Foreground(hueMuted)

	errorStyle = lipgloss.NewStyle().Foreground(hueRed).Bold(true)

	helpStyle = lipgloss.NewStyle().Foreground(hueMuted)
)

// frame wraps body in the same bordered, titled panel on every screen,
// so the UI reads as one consistent app from the very first frame
// (loading) through the dashboard, rather than the dashboard being the
// only "designed" screen.
func frame(width int, subtitle, body string) string {
	style := appBorderStyle
	if inner := width - 6; inner > 20 { // 6 = border(2) + horizontal padding(4)
		style = style.Width(inner)
	}

	header := titleStyle.Render("● huetui")
	if subtitle != "" {
		header += "  " + subtitleStyle.Render(subtitle)
	}

	return style.Render(header + "\n\n" + body)
}
