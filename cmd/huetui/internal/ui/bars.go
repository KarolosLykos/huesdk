package ui

import (
	"fmt"
	"strings"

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

// renderHueBar draws the color wheel unrolled into a strip, each cell
// colored with the hue it stands for, with the cell nearest the current
// hue drawn as a marker. A two-color progress gradient can't span the
// whole spectrum, so this one bar is drawn cell by cell instead.
func renderHueBar(hue float64) string {
	const width = 20
	pos := int(wrapHue(hue) / 360 * width)
	var b strings.Builder
	for i := range width {
		c := lipgloss.Color(hueSatHex(float64(i)/width*360, 1))
		if i == pos {
			b.WriteString(lipgloss.NewStyle().Background(c).Foreground(hueOnBg).Bold(true).Render("│"))
			continue
		}
		b.WriteString(lipgloss.NewStyle().Foreground(c).Render("█"))
	}
	return fmt.Sprintf("%s %3.0f°", b.String(), wrapHue(hue))
}

// renderSaturationBar fills to sat, blending from a washed-out to a
// fully saturated version of the current hue.
func renderSaturationBar(hue, sat float64) string {
	bar := progress.New(
		progress.WithWidth(detailBarWidth),
		progress.WithGradient(hueSatHex(hue, 0.1), hueSatHex(hue, 1)),
		progress.WithColorProfile(lipgloss.ColorProfile()),
	)
	bar.EmptyColor = adaptiveHex(hueMuted)
	return bar.ViewAs(sat)
}

// colorSwatch is a two-cell block of the given color.
func colorSwatch(hex string) string {
	return lipgloss.NewStyle().Background(lipgloss.Color(hex)).Render("  ")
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
