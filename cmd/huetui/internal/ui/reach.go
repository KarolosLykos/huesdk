package ui

import (
	"errors"
	"fmt"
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

// unreachableDevices is the set of device IDs whose Zigbee radio the
// bridge reports as anything but connected ("connectivity_issue",
// "disconnected", ...) -- what the Hue app shows as "Unreachable". A
// device with no Zigbee status at all (the bridge itself, a Wi-Fi
// device, or a bridge that couldn't report it) isn't counted.
func unreachableDevices(snap snapshot) map[string]bool {
	out := map[string]bool{}
	for _, z := range snap.zigbeeConns {
		if z.Status != "" && z.Status != "connected" {
			out[z.Owner.RID] = true
		}
	}
	return out
}

// unreachableLights counts how many of lights are unreachable.
func unreachableLights(lights []huesdk.Light, unreachable map[string]bool) int {
	n := 0
	for _, l := range lights {
		if unreachable[l.Owner.RID] {
			n++
		}
	}
	return n
}

// memberCountCell is a room/zone's light count, noting any that are
// unreachable, e.g. "4 (1△)".
func memberCountCell(lights []huesdk.Light, unreachable map[string]bool) string {
	if n := unreachableLights(lights, unreachable); n > 0 {
		return fmt.Sprintf("%d (%d△)", len(lights), n)
	}
	return fmt.Sprintf("%d", len(lights))
}

// mergeZigbeeEvent folds a zigbee_connectivity status change into snap.
func mergeZigbeeEvent(snap *snapshot, res huesdk.ResourceEvent) {
	var delta struct {
		Status *string `json:"status"`
	}
	if res.Decode(&delta) != nil || delta.Status == nil {
		return
	}
	snap.zigbeeConns = replaced(snap.zigbeeConns, func(z huesdk.ZigbeeConnectivity) bool { return z.ID == res.ID },
		func(z huesdk.ZigbeeConnectivity) huesdk.ZigbeeConnectivity { z.Status = *delta.Status; return z })
}

// reachabilityLogEntry describes a zigbee_connectivity status change as
// a device becoming unreachable or reachable again, or "" if the change
// doesn't cross that line. snap is the state before the change.
func reachabilityLogEntry(snap snapshot, res huesdk.ResourceEvent) string {
	var delta struct {
		Status *string `json:"status"`
	}
	if res.Decode(&delta) != nil || delta.Status == nil {
		return ""
	}
	for _, z := range snap.zigbeeConns {
		if z.ID != res.ID {
			continue
		}
		was := z.Status == "" || z.Status == "connected"
		now := *delta.Status == "connected"
		name := ownerNames(snap)(z.Owner)
		switch {
		case was && !now:
			return name + " became unreachable"
		case !was && now:
			return name + " is reachable again"
		}
	}
	return ""
}

// unreachableNote is the page message for a command sent to something
// that didn't confirm it.
func unreachableNote(what string) string {
	return warnStyle.Render("△ sent, but " + what + " didn't confirm it -- it may be unreachable")
}
