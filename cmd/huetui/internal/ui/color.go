package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// Mirek bounds every CLIP v2 color-temperature light supports. The
// library doesn't model a per-light mirek_schema, so these fixed bounds
// (the spec's documented range) are used for every light instead.
const (
	mirekCool = 153 // ~6500K, coolest/bluest
	mirekWarm = 500 // ~2000K, warmest/most orange
	mirekStep = 10
)

// colorPreset is one quick-pick swatch in a light's color section.
type colorPreset struct {
	Name string
	Hex  string
}

var colorPresets = []colorPreset{
	{"Warm White", "#FFB366"},
	{"Soft White", "#FFE4B5"},
	{"Daylight", "#F5F5F5"},
	{"Cool White", "#D6E6FF"},
	{"Red", "#FF3B30"},
	{"Orange", "#FF9500"},
	{"Yellow", "#FFCC00"},
	{"Green", "#34C759"},
	{"Teal", "#30D5C8"},
	{"Blue", "#0A84FF"},
	{"Purple", "#AF52DE"},
	{"Pink", "#FF2D96"},
}

// hexToXY converts a "#rrggbb" string to the CIE xy chromaticity
// huesdk.LightColorUpdate expects.
func hexToXY(hex string) (huesdk.XY, error) {
	c, err := colorful.Hex(hex)
	if err != nil {
		return huesdk.XY{}, fmt.Errorf("invalid hex color %q: %w", hex, err)
	}
	x, y, _ := c.Xyy()
	return huesdk.XY{X: x, Y: y}, nil
}

// xyToHex converts huesdk's CIE xy chromaticity back to a "#rrggbb"
// string for display (e.g. a swatch showing a light's current color).
// Luminance is fixed since huesdk.XY doesn't carry brightness -- that's
// Dimming's job, tracked separately.
func xyToHex(xy huesdk.XY) string {
	return colorful.Xyy(xy.X, xy.Y, 0.5).Clamped().Hex()
}

// mirekToKelvin converts a mirek value to the Kelvin value shown to the
// user (mirek = 1,000,000 / kelvin).
func mirekToKelvin(mirek int) int {
	if mirek <= 0 {
		return 0
	}
	return 1_000_000 / mirek
}

// clampMirek keeps a mirek value within the range every CLIP v2
// color-temperature light supports.
func clampMirek(mirek int) int {
	return max(mirekCool, min(mirek, mirekWarm))
}

// renderSwatches renders the preset color row, bracketing the selected
// swatch so it's identifiable even when the terminal can't render color.
func renderSwatches(selected int) string {
	var row strings.Builder
	for i, p := range colorPresets {
		swatch := lipgloss.NewStyle().Background(lipgloss.Color(p.Hex)).Render("  ")
		if i == selected {
			row.WriteString("[" + swatch + "]")
		} else {
			row.WriteString(" " + swatch + " ")
		}
	}
	row.WriteString("  " + colorPresets[selected].Name)
	return row.String()
}

// renderTemperatureBar renders a light's mirek value as a cool<->warm
// position bar plus its Kelvin equivalent.
func renderTemperatureBar(mirek int) string {
	const width = 20
	pos := int(float64(mirek-mirekCool) / float64(mirekWarm-mirekCool) * float64(width))
	pos = max(0, min(pos, width))
	bar := strings.Repeat("░", pos) + "●" + strings.Repeat("░", width-pos)
	return fmt.Sprintf("cool %s warm  (%dK)", bar, mirekToKelvin(mirek))
}
