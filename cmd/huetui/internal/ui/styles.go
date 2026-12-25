package ui

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// hasDarkBackground is whether the terminal's background is dark. Run asks
// the terminal before the program starts; every adaptiveColor follows it.
var hasDarkBackground = true

// adaptiveColor is a color with a variant for light and for dark terminal
// backgrounds. It picks one when it's rendered, so the styles below can be
// package variables even though the background is only known in Run.
type adaptiveColor struct{ light, dark color.Color }

// RGBA implements color.Color.
func (c adaptiveColor) RGBA() (r, g, b, a uint32) {
	if hasDarkBackground {
		return c.dark.RGBA()
	}
	return c.light.RGBA()
}

// Palette draws on the full range Hue's color-light branding actually
// covers, not just the warm amber glow of a white bulb -- amber stays
// the primary accent (anything "on" or in focus, and the brand's
// original color), but blue and green give the dashboard's panes their
// own identity instead of bordering everything in the same orange. Every
// color is adaptive so the UI stays legible against both light and dark
// terminal backgrounds.
var (
	hueAmber = adaptiveColor{light: lipgloss.Color("#C1690A"), dark: lipgloss.Color("#F5A623")}
	huePink  = adaptiveColor{light: lipgloss.Color("#A61E5C"), dark: lipgloss.Color("#F45D9D")}
	hueBlue  = adaptiveColor{light: lipgloss.Color("#0B5FA8"), dark: lipgloss.Color("#4FA8FF")}
	hueGreen = adaptiveColor{light: lipgloss.Color("#1C7C4D"), dark: lipgloss.Color("#4CD88A")}
	hueMuted = adaptiveColor{light: lipgloss.Color("#6B6B6B"), dark: lipgloss.Color("#8A8A8A")}
	hueRed   = adaptiveColor{light: lipgloss.Color("#B3261E"), dark: lipgloss.Color("#FF6B6B")}
	hueOnBg  = adaptiveColor{light: lipgloss.Color("#FFFFFF"), dark: lipgloss.Color("#1A1A1A")}
)

var (
	appBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(hueAmber).
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(hueAmber)

	subtitleStyle = lipgloss.NewStyle().Foreground(hueMuted)

	errorStyle = lipgloss.NewStyle().Foreground(hueRed).Bold(true)

	okStyle = lipgloss.NewStyle().Foreground(hueAmber)

	helpStyle = lipgloss.NewStyle().Foreground(hueMuted)
)

// hueLogoArt is a small hand-drawn ASCII wordmark for the dashboard's
// header banner -- a tasteful text-art treatment, not a reproduction of
// Philips' actual logo mark. hueLogoPhilips is the small "PHILIPS" line
// shown above it, echoing the real brand's "company name over product
// wordmark" layout.
const hueLogoPhilips = "P H I L I P S"

const hueLogoArt = `█   █  █   █  █████
█   █  █   █  █
█████  █   █  ████
█   █  █   █  █
█   █  █████  █████`

// renderSpectrumArt colors each non-space column of a multi-line ASCII
// art block with a left-to-right hue sweep across the visible color
// spectrum (red through violet) -- "hue" being both the product name
// and the thing it controls. Colors are computed per column (not per
// character) so the sweep stays consistent down each vertical stroke
// rather than varying per row.
func renderSpectrumArt(art string) string {
	lines := strings.Split(art, "\n")
	width := 0
	for _, l := range lines {
		if w := len([]rune(l)); w > width {
			width = w
		}
	}
	if width <= 1 {
		return art
	}

	colored := make([]string, len(lines))
	for i, line := range lines {
		var b strings.Builder
		runes := []rune(line)
		for col, r := range runes {
			if r == ' ' {
				b.WriteRune(' ')
				continue
			}
			// 300, not 360: stops at violet instead of sweeping back to
			// red, so the gradient doesn't visually loop.
			hue := float64(col) / float64(width-1) * 300
			c := colorful.Hsv(hue, 0.85, 1)
			b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.Hex())).Render(string(r)))
		}
		// Pad to the common width -- a source line that's shorter (e.g.
		// trailing whitespace trimmed by an editor somewhere) would
		// otherwise render narrower than the others, throwing off
		// centering when the caller joins these lines with Align(Center).
		for pad := len(runes); pad < width; pad++ {
			b.WriteRune(' ')
		}
		colored[i] = b.String()
	}
	return strings.Join(colored, "\n")
}

// frame wraps body in the same bordered, titled panel on every screen,
// so the UI reads as one consistent app from the very first frame
// (loading) through the dashboard, rather than the dashboard being the
// only "designed" screen. Its border is always amber -- the login/
// discovery screens frame() alone covers have no other panes to
// distinguish it from; see frameColored for panes that do.
func frame(width int, subtitle, body string) string {
	return frameColored(width, hueAmber, subtitle, body)
}

// frameColored is frame() with a caller-chosen border color, for the
// dashboard's panes -- each gets its own color (see dashboard.View())
// rather than every pane bordering in the same orange.
func frameColored(width int, border color.Color, subtitle, body string) string {
	style := appBorderStyle.BorderForeground(border)
	// lipgloss's Width() is the box's whole outer width, border and
	// padding included, so the text wraps at width-6, matching what every
	// page/table is sized to.
	if inner := width - 6; inner > 20 {
		style = style.Width(width)
	}

	header := titleStyle.Render("● huetui")
	if subtitle != "" {
		header += "  " + subtitleStyle.Render(subtitle)
	}

	return style.Render(header + "\n\n" + body)
}

// plainBoxColored wraps body in the same bordered panel as frame(), but
// without frame()'s own "● huetui" branding line -- for panes inside
// the dashboard, which already shows huetui's identity once, in its
// header banner, rather than repeating it in every pane. Each dashboard
// pane picks its own color (see dashboard.View()) rather than every
// pane bordering in the same orange.
//
// Unlike frameColored, this always sets an explicit Width (down to the
// point where border+padding alone would overflow it) rather than
// falling back to natural sizing below some content threshold: every
// caller is a dashboard pane with a fixed, pre-gated outer width (e.g.
// sidebarOuterWidth), not login/discovery's frame() wrapping
// arbitrary-length prose at an arbitrary terminal width. A fixed-width,
// non-wrapping sidebar list legitimately has very little inner content
// room, and skipping Width() there left the sidebar box rendering
// narrower than sidebarOuterWidth -- which, once joined with the main
// pane, undershot the terminal's full width by the same gap.
func plainBoxColored(width int, border color.Color, body string) string {
	style := appBorderStyle.BorderForeground(border)
	if width > 6 {
		style = style.Width(width)
	}
	return style.Render(body)
}

// styleInput gives a text field the shared prompt and cursor colors.
func styleInput(ti *textinput.Model) {
	st := ti.Styles()
	st.Focused.Prompt = lipgloss.NewStyle().Foreground(hueAmber)
	st.Focused.Text = lipgloss.NewStyle()
	st.Blurred = st.Focused
	st.Cursor.Color = huePink
	ti.SetStyles(st)
}
