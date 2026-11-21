package ui

import "strings"

// Icons for the sidebar's resource categories and for individual lights
// by archetype. Chosen entirely from the Geometric Shapes Unicode block
// (U+25A0-25FF) -- the same block ● ○ ◆ █ ░ already come from elsewhere
// in this codebase, so they're already proven to render at a reliable
// single-column width in this environment, unlike emoji, which vary by
// terminal/font and would risk reintroducing the width bugs fixed twice
// already this project.
const (
	iconBridge        = "◈"
	iconRoom          = "▣"
	iconZone          = "▦"
	iconLights        = "◆" // the Lights category itself, in the sidebar
	iconScene         = "▶"
	iconDevice        = "◘"
	iconSensor        = "◍"
	iconAutomation    = "◷"
	iconEntertainment = "◫"
	iconSecurity      = "◬"
	iconSystem        = "◩"

	iconLightBulb      = "◎" // round bulb shapes: classic/sultan/candle/luster/vintage bulbs
	iconLightStrip     = "▬" // hue_lightstrip and anything else with "strip" in its archetype
	iconLightPlug      = "▭" // smart plugs
	iconLightPendant   = "▼" // hangs down
	iconLightCeiling   = "▲" // mounted up
	iconLightFloor     = "■" // grounded
	iconLightTable     = "▪" // tabletop-sized
	iconLightWall      = "◀" // mounted sideways
	iconLightSpot      = "◉" // spotlights, incl. "spot_bulb"-style archetypes
	iconLightAccessory = "◇" // hue_go/bloom/iris/play/signe/centris and similar accessories
	iconLightGeneric   = "◦" // unknown/unset archetype
)

func (i sidebarItem) icon() string {
	switch i {
	case sidebarBridge:
		return iconBridge
	case sidebarRooms:
		return iconRoom
	case sidebarZones:
		return iconZone
	case sidebarLights:
		return iconLights
	case sidebarScenes:
		return iconScene
	case sidebarDevices:
		return iconDevice
	case sidebarSensors:
		return iconSensor
	case sidebarAutomations:
		return iconAutomation
	case sidebarEntertainment:
		return iconEntertainment
	case sidebarSecurity:
		return iconSecurity
	case sidebarSystem:
		return iconSystem
	default:
		return ""
	}
}

// lightIcon picks an icon for a light based on its archetype, grouping
// Hue's ~35 documented archetype strings (not enumerated in huesdk,
// which only models the field as a bare string) by substring rather
// than listing every exact value. Order matters: "spot" is checked
// before "bulb" so a spot-shaped bulb (e.g. a "spot_bulb"-style
// archetype) reads as a spot, and "strip"/"plug" are checked first
// since those shapes are the least bulb-like of the bunch.
func lightIcon(archetype string) string {
	a := strings.ToLower(archetype)
	switch {
	case a == "":
		return iconLightGeneric
	case strings.Contains(a, "strip"):
		return iconLightStrip
	case strings.Contains(a, "plug"):
		return iconLightPlug
	case strings.Contains(a, "spot"):
		return iconLightSpot
	case strings.Contains(a, "pendant"):
		return iconLightPendant
	case strings.Contains(a, "ceiling"):
		return iconLightCeiling
	case strings.Contains(a, "floor"):
		return iconLightFloor
	case strings.Contains(a, "table"):
		return iconLightTable
	case strings.Contains(a, "wall"):
		return iconLightWall
	case strings.Contains(a, "bulb"):
		return iconLightBulb
	case strings.HasPrefix(a, "hue_"):
		return iconLightAccessory
	default:
		return iconLightGeneric
	}
}
