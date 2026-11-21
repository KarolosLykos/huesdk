package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
	"github.com/muesli/termenv"
)

// Every bar in huetui is a bubbles/progress bar rendered statically via
// ViewAs -- no animation, so no Update/FrameMsg wiring. There are two
// flavors, and which one a caller needs depends only on where the bar
// ends up:
//
//   - inside a bubbles/table cell: plain (termenv.Ascii, no escape
//     codes at all). The table measures and truncates cells by width,
//     and escape codes inside a cell got mis-measured there before, so
//     table bars stay plain text exactly as the old hand-rolled bars were.
//   - anywhere else (a detail page's View, joined as a plain string):
//     colored, in the same palette as the rest of the UI.
const (
	tableBarWidth  = 15 // 10 bar cells + " 100%"; fits colBrightnessWidth
	detailBarWidth = 25 // 20 bar cells + " 100%"
)

// dimmingBar renders a brightness level for a table cell, or "--" for
// lights/groups that don't support dimming.
func dimmingBar(d *huesdk.Dimming) string {
	if d == nil {
		return "--"
	}
	bar := progress.New(progress.WithWidth(tableBarWidth), progress.WithColorProfile(termenv.Ascii))
	return bar.ViewAs(d.Brightness / 100)
}

// brightnessMeter is dimmingBar's colored, wider counterpart for detail
// pages.
func brightnessMeter(d *huesdk.Dimming) string {
	if d == nil {
		return "--"
	}
	bar := progress.New(
		progress.WithWidth(detailBarWidth),
		progress.WithSolidFill(adaptiveHex(hueAmber)),
		progress.WithColorProfile(lipgloss.ColorProfile()),
	)
	bar.EmptyColor = adaptiveHex(hueMuted)
	return bar.ViewAs(d.Brightness / 100)
}

// renderTemperatureBar renders a light's mirek value as a fill from the
// cool end, its filled part blending from cool blue toward warm amber
// so the bar itself reads as a color temperature, plus its Kelvin
// equivalent.
func renderTemperatureBar(mirek int) string {
	bar := progress.New(
		progress.WithWidth(20),
		progress.WithoutPercentage(),
		progress.WithGradient("#9CC9FF", "#FFB366"),
		progress.WithColorProfile(lipgloss.ColorProfile()),
	)
	bar.EmptyColor = adaptiveHex(hueMuted)
	warmth := float64(mirek-mirekCool) / float64(mirekWarm-mirekCool)
	return fmt.Sprintf("cool %s warm  (%dK)", bar.ViewAs(warmth), mirekToKelvin(mirek))
}

// sensitivityBar renders a motion sensor's sensitivity step (level out
// of maxLevel) as one bar cell per step.
func sensitivityBar(level, maxLevel int) string {
	if maxLevel <= 0 {
		return "—"
	}
	bar := progress.New(
		progress.WithWidth(maxLevel),
		progress.WithoutPercentage(),
		progress.WithSolidFill(adaptiveHex(hueAmber)),
		progress.WithColorProfile(lipgloss.ColorProfile()),
	)
	bar.EmptyColor = adaptiveHex(hueMuted)
	return fmt.Sprintf("%s %d/%d", bar.ViewAs(float64(level)/float64(maxLevel)), level, maxLevel)
}

// adaptiveHex picks the light- or dark-background variant of c, for
// APIs (like progress) that take a single hex string rather than a
// lipgloss color.
func adaptiveHex(c lipgloss.AdaptiveColor) string {
	if lipgloss.HasDarkBackground() {
		return c.Dark
	}
	return c.Light
}
