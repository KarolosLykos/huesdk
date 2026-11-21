package ui

import (
	"fmt"
	"math"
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

// Hue/saturation steps for the light detail page's advanced color rows.
const (
	hueStep        = 10.0 // degrees
	saturationStep = 0.05
)

// xyToHueSat converts a light's xy chromaticity to the hue (0-360) and
// saturation (0-1) the advanced color rows edit. xy carries no
// brightness (that's Dimming's job), so the color is scaled in linear
// RGB until its brightest channel is exactly 1 -- picking a fixed
// luminance instead (and clamping) pushes saturated colors out of gamut
// and washes their saturation out.
func xyToHueSat(xy huesdk.XY) (hue, sat float64) {
	if xy.Y <= 0 {
		return 0, 0
	}
	r, g, b := colorful.XyzToLinearRgb(xy.X/xy.Y, 1, (1-xy.X-xy.Y)/xy.Y)
	r, g, b = max(r, 0), max(g, 0), max(b, 0) // outside sRGB: nearest edge
	peak := max(r, g, b)
	if peak <= 0 {
		return 0, 0
	}
	h, s, _ := colorful.LinearRgb(r/peak, g/peak, b/peak).Hsv()
	return h, s
}

// hueSatToXY is xyToHueSat's inverse, at full value: scaling a color's
// value doesn't move its chromaticity, so the choice of value here only
// affects precision, and full value gives the most.
func hueSatToXY(hue, sat float64) huesdk.XY {
	x, y, _ := colorful.Hsv(hue, sat, 1).Xyy()
	return huesdk.XY{X: x, Y: y}
}

func hueSatHex(hue, sat float64) string {
	return colorful.Hsv(hue, sat, 1).Hex()
}

// wrapHue keeps a hue in [0, 360).
func wrapHue(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}
