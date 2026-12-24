package server

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/karoloslykos/huesdk"
)

// colorChange is what a color argument asks for: either a color (as CIE
// xy) or a white color temperature (as mirek), never both.
type colorChange struct {
	xy    *huesdk.XY
	mirek *int
	label string
}

// Named whites map to color temperatures, since a white bulb can show
// them but not an xy color.
var namedWhites = map[string]int{
	"candle":       2000,
	"warm white":   2700,
	"warm":         2700,
	"soft white":   3000,
	"white":        4000,
	"neutral":      4000,
	"cool white":   5000,
	"cool":         5000,
	"daylight":     6500,
	"bright white": 6500,
}

// namedColors are the color names a model is likely to use.
var namedColors = map[string]string{
	"red":       "#ff0000",
	"orange":    "#ff7f00",
	"amber":     "#ffbf00",
	"yellow":    "#ffff00",
	"lime":      "#bfff00",
	"green":     "#00ff00",
	"mint":      "#3eb489",
	"teal":      "#008080",
	"cyan":      "#00ffff",
	"turquoise": "#40e0d0",
	"sky blue":  "#87ceeb",
	"blue":      "#0000ff",
	"indigo":    "#4b0082",
	"purple":    "#8000ff",
	"violet":    "#8f00ff",
	"magenta":   "#ff00ff",
	"pink":      "#ff69b4",
	"hot pink":  "#ff1493",
	"rose":      "#ff007f",
	"lavender":  "#b57edc",
	"coral":     "#ff7f50",
	"salmon":    "#fa8072",
	"gold":      "#ffd700",
	"peach":     "#ffcba4",
}

// colorNames lists every accepted name, for tool descriptions and errors.
func colorNames() string {
	names := make([]string, 0, len(namedColors)+len(namedWhites))
	for n := range namedColors {
		names = append(names, n)
	}
	for n := range namedWhites {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// parseColor turns a color argument (a name, or #rrggbb) into a change.
func parseColor(s string) (colorChange, error) {
	name := strings.ToLower(strings.TrimSpace(s))
	if k, ok := namedWhites[name]; ok {
		m := kelvinToMirek(k)
		return colorChange{mirek: &m, label: fmt.Sprintf("%s (%dK)", name, k)}, nil
	}
	hex := name
	if h, ok := namedColors[name]; ok {
		hex = h
	}
	r, g, b, err := parseHex(hex)
	if err != nil {
		return colorChange{}, fmt.Errorf("unknown color %q: use #rrggbb or one of: %s", s, colorNames())
	}
	xy := rgbToXY(r, g, b)
	label := name
	if label == hex {
		label = strings.ToLower(hex)
	}
	return colorChange{xy: &xy, label: label}, nil
}

func parseHex(s string) (r, g, b float64, err error) {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("not a hex color")
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}
	return float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255, nil
}

// kelvinToMirek converts a color temperature, clamped to the 153-500
// mirek range Hue white bulbs support (about 2000K-6500K).
func kelvinToMirek(k int) int {
	if k <= 0 {
		k = 4000
	}
	m := int(math.Round(1e6 / float64(k)))
	return min(max(m, 153), 500)
}

func mirekToKelvin(m int) int {
	if m <= 0 {
		return 0
	}
	return int(math.Round(1e6/float64(m)/50) * 50)
}

// rgbToXY converts sRGB to CIE xy using the conversion Philips documents
// for Hue (gamma correction, then the wide-gamut D65 matrix).
func rgbToXY(r, g, b float64) huesdk.XY {
	gamma := func(c float64) float64 {
		if c > 0.04045 {
			return math.Pow((c+0.055)/1.055, 2.4)
		}
		return c / 12.92
	}
	r, g, b = gamma(r), gamma(g), gamma(b)
	x := r*0.664511 + g*0.154324 + b*0.162028
	y := r*0.283881 + g*0.668433 + b*0.047685
	z := r*0.000088 + g*0.072310 + b*0.986039
	sum := x + y + z
	if sum == 0 {
		return huesdk.XY{X: 0.3227, Y: 0.329} // white point
	}
	return huesdk.XY{X: round4(x / sum), Y: round4(y / sum)}
}

// xyToHex is the inverse, at full brightness: an approximate #rrggbb for
// showing a light's current color.
func xyToHex(xy huesdk.XY) string {
	if xy.Y == 0 {
		return ""
	}
	Y := 1.0
	X := (Y / xy.Y) * xy.X
	Z := (Y / xy.Y) * (1 - xy.X - xy.Y)
	r := X*1.656492 - Y*0.354851 - Z*0.255038
	g := -X*0.707196 + Y*1.655397 + Z*0.036152
	b := X*0.051713 - Y*0.121364 + Z*1.011530
	if m := max(r, g, b); m > 1 {
		r, g, b = r/m, g/m, b/m
	}
	degamma := func(c float64) float64 {
		if c <= 0.0031308 {
			c = 12.92 * c
		} else {
			c = 1.055*math.Pow(c, 1/2.4) - 0.055
		}
		return min(max(c, 0), 1)
	}
	to8 := func(c float64) int { return int(math.Round(degamma(c) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", to8(r), to8(g), to8(b))
}

func round4(f float64) float64 { return math.Round(f*10000) / 10000 }
