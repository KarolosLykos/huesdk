package server

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/karoloslykos/huesdk"
)

// home is a snapshot of the resources most tools need: the lights, the
// groups they're in, and the devices that own them.
type home struct {
	lights      []huesdk.Light
	rooms       []huesdk.Room
	zones       []huesdk.Zone
	grouped     []huesdk.GroupedLight
	devices     []huesdk.Device
	zigbee      []huesdk.ZigbeeConnectivity
	bridgeHomes []huesdk.BridgeHome
}

func fetchHome(ctx context.Context, c *huesdk.Client) (*home, error) {
	h := &home{}
	var err error
	if h.lights, err = c.GetLights(ctx); err != nil {
		return nil, fmt.Errorf("get lights: %w", err)
	}
	if h.rooms, err = c.GetRooms(ctx); err != nil {
		return nil, fmt.Errorf("get rooms: %w", err)
	}
	if h.zones, err = c.GetZones(ctx); err != nil {
		return nil, fmt.Errorf("get zones: %w", err)
	}
	if h.grouped, err = c.GetGroupedLights(ctx); err != nil {
		return nil, fmt.Errorf("get grouped lights: %w", err)
	}
	if h.devices, err = c.GetDevices(ctx); err != nil {
		return nil, fmt.Errorf("get devices: %w", err)
	}
	// Reachability and the "all lights" group are nice to have; a bridge
	// that can't report them still works for everything else.
	h.zigbee, _ = c.GetZigbeeConnectivities(ctx)
	h.bridgeHomes, _ = c.GetBridgeHomes(ctx)
	return h, nil
}

func (h *home) deviceName(id string) string {
	for _, d := range h.devices {
		if d.ID == id {
			return d.Metadata.Name
		}
	}
	return ""
}

// unreachable is the set of device IDs whose Zigbee radio isn't connected:
// what the Hue app shows as "Unreachable".
func (h *home) unreachable() map[string]bool {
	out := map[string]bool{}
	for _, z := range h.zigbee {
		if z.Status != "" && z.Status != "connected" {
			out[z.Owner.RID] = true
		}
	}
	return out
}

// lightsOf returns the lights in a room or zone, given its children.
// Rooms list devices; zones list lights (and sometimes devices).
func (h *home) lightsOf(children []huesdk.ResourceRef) []huesdk.Light {
	devices := map[string]bool{}
	lights := map[string]bool{}
	for _, c := range children {
		switch c.RType {
		case "device":
			devices[c.RID] = true
		case "light":
			lights[c.RID] = true
		}
	}
	var out []huesdk.Light
	for _, l := range h.lights {
		if lights[l.ID] || devices[l.Owner.RID] {
			out = append(out, l)
		}
	}
	return out
}

func (h *home) roomOfLight(l huesdk.Light) string {
	for _, r := range h.rooms {
		for _, c := range r.Children {
			if c.RID == l.Owner.RID || c.RID == l.ID {
				return r.Metadata.Name
			}
		}
	}
	return ""
}

func groupedLightID(services []huesdk.ResourceRef) string {
	for _, s := range services {
		if s.RType == "grouped_light" {
			return s.RID
		}
	}
	return ""
}

// allLightsGroup is the bridge's built-in group of every light.
func (h *home) allLightsGroup() string {
	for _, bh := range h.bridgeHomes {
		if id := groupedLightID(bh.Services); id != "" {
			return id
		}
	}
	return ""
}

// target is something a lights command can act on.
type target struct {
	kind    string // "light", "room", "zone" or "all"
	id      string // the light's ID, or the group's grouped_light ID
	name    string
	light   *huesdk.Light
	members []huesdk.Light
}

// candidate is one thing a name can match.
type candidate struct {
	id, name, kind string
	detail         string // shown in error listings, e.g. "in Kitchen"
}

// match finds the one candidate a query names: by exact ID, then exact
// name, then name prefix, then name substring, all case-insensitive. More
// than one match at the first level that has any is an error listing them,
// so the model can ask or pick by ID instead of guessing.
func match(query string, cands []candidate, what string) (candidate, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return candidate{}, fmt.Errorf("no %s given", what)
	}
	for _, c := range cands {
		if strings.EqualFold(c.id, q) {
			return c, nil
		}
	}
	tests := []func(name string) bool{
		func(n string) bool { return n == q },
		func(n string) bool { return strings.HasPrefix(n, q) },
		func(n string) bool { return strings.Contains(n, q) },
	}
	for _, test := range tests {
		var found []candidate
		for _, c := range cands {
			if test(strings.ToLower(c.name)) {
				found = append(found, c)
			}
		}
		if len(found) == 0 {
			continue
		}
		if sameThing(found) {
			return found[0], nil
		}
		return candidate{}, ambiguous(query, found, what)
	}
	return candidate{}, notFound(query, cands, what)
}

// sameThing reports whether every match is the same resource under
// different names (a light and its device, say).
func sameThing(found []candidate) bool {
	for _, c := range found[1:] {
		if c.id != found[0].id || c.kind != found[0].kind {
			return false
		}
	}
	return true
}

func ambiguous(query string, found []candidate, what string) error {
	parts := make([]string, len(found))
	for i, c := range found {
		parts[i] = describeCandidate(c)
	}
	return fmt.Errorf("%q matches more than one %s: %s. Use a more specific name or the ID", query, what, strings.Join(parts, "; "))
}

func notFound(query string, cands []candidate, what string) error {
	names := make([]string, 0, len(cands))
	for _, c := range cands {
		names = append(names, describeCandidate(c))
	}
	sort.Strings(names)
	if len(names) > 30 {
		names = append(names[:30], "...")
	}
	if len(names) == 0 {
		return fmt.Errorf("no %s named %q, and there are none on this bridge", what, query)
	}
	return fmt.Errorf("no %s named %q. Options: %s", what, query, strings.Join(names, "; "))
}

func describeCandidate(c candidate) string {
	d := fmt.Sprintf("%q", c.name)
	if c.kind != "" {
		d = c.kind + " " + d
	}
	if c.detail != "" {
		d += " " + c.detail
	}
	return d + " (id " + c.id + ")"
}

var errNoAllGroup = errors.New(`this bridge has no "all lights" group`)

// resolveTarget finds the light, room or zone a name refers to. "all"
// (or "everything", "home", "house") means every light.
func (h *home) resolveTarget(query string) (target, error) {
	switch strings.ToLower(strings.TrimSpace(query)) {
	case "all", "all lights", "everything", "home", "house", "every light":
		id := h.allLightsGroup()
		if id == "" {
			return target{}, errNoAllGroup
		}
		return target{kind: "all", id: id, name: "all lights", members: h.lights}, nil
	}

	var cands []candidate
	for _, r := range h.rooms {
		cands = append(cands, candidate{id: r.ID, name: r.Metadata.Name, kind: "room"})
	}
	for _, z := range h.zones {
		cands = append(cands, candidate{id: z.ID, name: z.Metadata.Name, kind: "zone"})
	}
	for _, l := range h.lights {
		cands = append(cands, candidate{id: l.ID, name: l.Metadata.Name, kind: "light"})
	}
	// A device ID or name also finds its light, since that's how people
	// often name a bulb.
	for _, l := range h.lights {
		if name := h.deviceName(l.Owner.RID); name != "" && !strings.EqualFold(name, l.Metadata.Name) {
			cands = append(cands, candidate{id: l.ID, name: name, kind: "light"})
		}
	}
	c, err := match(query, dedupe(cands), "light, room or zone")
	if err != nil {
		return target{}, err
	}
	switch c.kind {
	case "room":
		for _, r := range h.rooms {
			if r.ID == c.id {
				id := groupedLightID(r.Services)
				if id == "" {
					return target{}, fmt.Errorf("room %q has no light group (does it have any lights?)", r.Metadata.Name)
				}
				return target{kind: "room", id: id, name: r.Metadata.Name, members: h.lightsOf(r.Children)}, nil
			}
		}
	case "zone":
		for _, z := range h.zones {
			if z.ID == c.id {
				id := groupedLightID(z.Services)
				if id == "" {
					return target{}, fmt.Errorf("zone %q has no light group (does it have any lights?)", z.Metadata.Name)
				}
				return target{kind: "zone", id: id, name: z.Metadata.Name, members: h.lightsOf(z.Children)}, nil
			}
		}
	default:
		for i := range h.lights {
			if h.lights[i].ID == c.id {
				l := &h.lights[i]
				return target{kind: "light", id: l.ID, name: l.Metadata.Name, light: l, members: []huesdk.Light{*l}}, nil
			}
		}
	}
	return target{}, fmt.Errorf("%q not found", query)
}

// resolveGroup finds a room or zone (not a light) by name or ID.
func (h *home) resolveGroup(query string) (kind, id, name string, children []huesdk.ResourceRef, err error) {
	var cands []candidate
	for _, r := range h.rooms {
		cands = append(cands, candidate{id: r.ID, name: r.Metadata.Name, kind: "room"})
	}
	for _, z := range h.zones {
		cands = append(cands, candidate{id: z.ID, name: z.Metadata.Name, kind: "zone"})
	}
	c, err := match(query, cands, "room or zone")
	if err != nil {
		return "", "", "", nil, err
	}
	for _, r := range h.rooms {
		if r.ID == c.id {
			return "room", r.ID, r.Metadata.Name, r.Children, nil
		}
	}
	for _, z := range h.zones {
		if z.ID == c.id {
			return "zone", z.ID, z.Metadata.Name, z.Children, nil
		}
	}
	return "", "", "", nil, fmt.Errorf("%q not found", query)
}

// groupName names the room or zone with the given ID, for scene listings.
func (h *home) groupName(ref huesdk.ResourceRef) string {
	for _, r := range h.rooms {
		if r.ID == ref.RID {
			return r.Metadata.Name
		}
	}
	for _, z := range h.zones {
		if z.ID == ref.RID {
			return z.Metadata.Name
		}
	}
	return ""
}

func dedupe(cands []candidate) []candidate {
	seen := map[string]bool{}
	out := cands[:0]
	for _, c := range cands {
		key := c.kind + "\x00" + c.id + "\x00" + strings.ToLower(c.name)
		if !seen[key] {
			seen[key] = true
			out = append(out, c)
		}
	}
	return out
}
