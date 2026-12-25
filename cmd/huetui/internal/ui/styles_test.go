package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestAdaptiveColor_FollowsBackground checks that styles built before the
// terminal's background is known still render in the matching variant.
func TestAdaptiveColor_FollowsBackground(t *testing.T) {
	t.Cleanup(func() { hasDarkBackground = true })
	style := lipgloss.NewStyle().Foreground(adaptiveColor{light: lipgloss.Color("#010203"), dark: lipgloss.Color("#040506")})
	for dark, want := range map[bool]string{true: "38;2;4;5;6", false: "38;2;1;2;3"} {
		hasDarkBackground = dark
		if got := style.Render("x"); !strings.Contains(got, want) {
			t.Errorf("dark background %v: rendered %q, want %s in it", dark, got, want)
		}
	}
}
