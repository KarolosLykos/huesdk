package ui

import (
	"errors"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

// warnStyle marks a command that was sent but may not have taken effect.
var warnStyle = lipgloss.NewStyle().Foreground(hueAmber).Bold(true)

// splitUnreachable separates the bridge's "device ... has communication
// issues, command ... may not have effect" reply from real failures.
// The bridge sends that when it accepted a command but a light didn't
// confirm it -- in the Hue app's words, the light is unreachable. The
// command was still sent, so it's reported as a warning rather than an
// error. The reply carries no machine-readable code for this, so it's
// recognized by the bridge's own wording.
func splitUnreachable(err error) (error, bool) {
	var apiErr *huesdk.APIError
	if errors.As(err, &apiErr) && strings.Contains(apiErr.Description, "has communication issues") {
		return nil, true
	}
	return err, false
}

// unreachableNote is the page message for a command sent to something
// that didn't confirm it.
func unreachableNote(what string) string {
	return warnStyle.Render("△ sent, but " + what + " didn't confirm it -- it may be unreachable")
}
