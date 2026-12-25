package server

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/karoloslykos/huesdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LightInfo is one light's current state.
type LightInfo struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Room              string   `json:"room,omitempty" jsonschema:"the room the light is in, if any"`
	On                bool     `json:"on" jsonschema:"for an unreachable light, only its last known state"`
	Brightness        *float64 `json:"brightness,omitempty" jsonschema:"brightness in percent (0-100), for dimmable lights"`
	Color             string   `json:"color,omitempty" jsonschema:"approximate current color as #rrggbb, when the light is in color mode"`
	ColorTemperatureK *int     `json:"color_temperature_k,omitempty" jsonschema:"current white color temperature in kelvin, when the light is in white mode"`
	Reachable         bool     `json:"reachable" jsonschema:"false if the bridge can't reach the light (e.g. switched off at the wall)"`
	Capabilities      []string `json:"capabilities" jsonschema:"what the light supports: on_off, dimming, color, color_temperature"`
}

// GroupInfo is a room or zone and how many of its lights are on. Unreachable
// lights don't count as on: the bridge only knows their last state.
type GroupInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Lights      []string `json:"lights" jsonschema:"names of the lights in it"`
	LightsOn    int      `json:"lights_on" jsonschema:"how many of its lights are on, not counting unreachable ones"`
	Unreachable int      `json:"unreachable,omitempty" jsonschema:"how many of its lights the bridge can't reach"`
}

// HomeOutput is the get_home result.
type HomeOutput struct {
	Rooms  []GroupInfo `json:"rooms"`
	Zones  []GroupInfo `json:"zones" jsonschema:"zones are groups of lights that can span rooms"`
	Lights []LightInfo `json:"lights"`
}

func (s *Server) homeOverview(ctx context.Context) (*HomeOutput, *home, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	unreachable := h.unreachable()
	out := &HomeOutput{Rooms: []GroupInfo{}, Zones: []GroupInfo{}, Lights: []LightInfo{}}
	group := func(id, name string, children []huesdk.ResourceRef) GroupInfo {
		g := GroupInfo{ID: id, Name: name, Lights: []string{}}
		for _, l := range h.lightsOf(children) {
			g.Lights = append(g.Lights, l.Metadata.Name)
			switch {
			case unreachable[l.Owner.RID]:
				g.Unreachable++
			case l.On.On:
				g.LightsOn++
			}
		}
		sort.Strings(g.Lights)
		return g
	}
	for _, r := range h.rooms {
		out.Rooms = append(out.Rooms, group(r.ID, r.Metadata.Name, r.Children))
	}
	for _, z := range h.zones {
		out.Zones = append(out.Zones, group(z.ID, z.Metadata.Name, z.Children))
	}
	for _, l := range h.lights {
		out.Lights = append(out.Lights, lightInfo(l, h.roomOfLight(l), !unreachable[l.Owner.RID]))
	}
	sort.Slice(out.Rooms, func(i, j int) bool { return out.Rooms[i].Name < out.Rooms[j].Name })
	sort.Slice(out.Zones, func(i, j int) bool { return out.Zones[i].Name < out.Zones[j].Name })
	sort.Slice(out.Lights, func(i, j int) bool {
		if out.Lights[i].Room != out.Lights[j].Room {
			return out.Lights[i].Room < out.Lights[j].Room
		}
		return out.Lights[i].Name < out.Lights[j].Name
	})
	return out, h, nil
}

func lightInfo(l huesdk.Light, room string, reachable bool) LightInfo {
	info := LightInfo{ID: l.ID, Name: l.Metadata.Name, Room: room, On: l.On.On, Reachable: reachable, Capabilities: []string{"on_off"}}
	if l.Dimming != nil {
		info.Capabilities = append(info.Capabilities, "dimming")
		info.Brightness = ptr(math.Round(l.Dimming.Brightness))
	}
	if l.Color != nil {
		info.Capabilities = append(info.Capabilities, "color")
	}
	if l.ColorTemperature != nil {
		info.Capabilities = append(info.Capabilities, "color_temperature")
	}
	switch {
	case l.ColorTemperature != nil && l.ColorTemperature.MirekValid && l.ColorTemperature.Mirek != nil:
		info.ColorTemperatureK = ptr(mirekToKelvin(*l.ColorTemperature.Mirek))
	case l.Color != nil:
		info.Color = xyToHex(l.Color.XY)
	}
	return info
}

func homeSummary(out *HomeOutput) string {
	on := 0
	var unreachable []string
	for _, l := range out.Lights {
		switch {
		case !l.Reachable:
			unreachable = append(unreachable, l.Name)
		case l.On:
			on++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d rooms, %d zones, %d lights (%d on).", len(out.Rooms), len(out.Zones), len(out.Lights), on)
	for _, r := range out.Rooms {
		fmt.Fprintf(&b, "\n- %s: %d of %d lights on", r.Name, r.LightsOn, len(r.Lights))
		if r.Unreachable > 0 {
			fmt.Fprintf(&b, ", %d unreachable", r.Unreachable)
		}
	}
	if len(unreachable) > 0 {
		fmt.Fprintf(&b, "\nUnreachable: %s.", strings.Join(unreachable, ", "))
	}
	return b.String()
}

func (s *Server) getHome(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *HomeOutput, error) {
	out, _, err := s.homeOverview(ctx)
	if err != nil {
		return nil, nil, err
	}
	return text("%s", homeSummary(out)), out, nil
}

// SetLightsInput is the set_lights arguments.
type SetLightsInput struct {
	Target            string   `json:"target" jsonschema:"a light, room or zone (name or ID), or \"all\" for every light"`
	On                *bool    `json:"on,omitempty" jsonschema:"true to turn on, false to turn off"`
	Brightness        *float64 `json:"brightness,omitempty" jsonschema:"brightness in percent, 1-100; also turns the lights on"`
	Color             string   `json:"color,omitempty" jsonschema:"a color: a name like red, warm white or daylight, or #rrggbb; also turns the lights on"`
	ColorTemperatureK *int     `json:"color_temperature_k,omitempty" jsonschema:"white color temperature in kelvin, about 2000 (warm) to 6500 (cool); also turns the lights on"`
}

// SetLightsOutput is the set_lights result.
type SetLightsOutput struct {
	Target  string   `json:"target"`
	Kind    string   `json:"kind" jsonschema:"light, room, zone or all"`
	Lights  int      `json:"lights" jsonschema:"how many lights the change applies to"`
	Changes []string `json:"changes"`
	Warning string   `json:"warning,omitempty"`
}

func (s *Server) setLights(ctx context.Context, _ *mcp.CallToolRequest, in SetLightsInput) (*mcp.CallToolResult, *SetLightsOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	if in.On == nil && in.Brightness == nil && in.Color == "" && in.ColorTemperatureK == nil {
		return nil, nil, fmt.Errorf("nothing to change: give on, brightness, color or color_temperature_k")
	}
	if in.Color != "" && in.ColorTemperatureK != nil {
		return nil, nil, fmt.Errorf("give either color or color_temperature_k, not both")
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	t, err := h.resolveTarget(in.Target)
	if err != nil {
		return nil, nil, err
	}

	var (
		on      *huesdk.OnState
		dimming *huesdk.Dimming
		ct      *huesdk.LightColorTemperatureUpdate
		color   *huesdk.LightColorUpdate
		changes []string
	)
	turnOn := false
	if in.Brightness != nil {
		b := *in.Brightness
		if b <= 0 {
			if in.On != nil && *in.On {
				return nil, nil, fmt.Errorf("brightness must be 1-100 to turn lights on")
			}
			on = &huesdk.OnState{On: false}
			changes = append(changes, "off")
		} else {
			dimming = &huesdk.Dimming{Brightness: min(b, 100)}
			changes = append(changes, fmt.Sprintf("brightness %.0f%%", dimming.Brightness))
			turnOn = true
		}
	}
	if in.Color != "" {
		cc, err := parseColor(in.Color)
		if err != nil {
			return nil, nil, err
		}
		if cc.xy != nil {
			color = &huesdk.LightColorUpdate{XY: *cc.xy}
		} else {
			ct = &huesdk.LightColorTemperatureUpdate{Mirek: *cc.mirek}
		}
		changes = append(changes, "color "+cc.label)
		turnOn = true
	}
	if in.ColorTemperatureK != nil {
		m := kelvinToMirek(*in.ColorTemperatureK)
		ct = &huesdk.LightColorTemperatureUpdate{Mirek: m}
		changes = append(changes, fmt.Sprintf("white %dK", mirekToKelvin(m)))
		turnOn = true
	}
	if in.On != nil && on == nil {
		on = &huesdk.OnState{On: *in.On}
		if *in.On {
			changes = append([]string{"on"}, changes...)
		} else {
			changes = append([]string{"off"}, changes...)
		}
	} else if turnOn && on == nil {
		on = &huesdk.OnState{On: true}
	}
	if on != nil && !on.On {
		// Turning off: other settings would be ignored by the bridge, and
		// asking for them on an off light is an error on some firmware.
		dimming, color, ct = nil, nil, nil
	}

	if t.light != nil {
		if (color != nil) && t.light.Color == nil {
			return nil, nil, fmt.Errorf("%s doesn't support colors; use a white color temperature instead", t.name)
		}
		if ct != nil && t.light.ColorTemperature == nil {
			return nil, nil, fmt.Errorf("%s doesn't support white color temperatures", t.name)
		}
		if dimming != nil && t.light.Dimming == nil {
			return nil, nil, fmt.Errorf("%s isn't dimmable", t.name)
		}
	}

	out := &SetLightsOutput{Target: t.name, Kind: t.kind, Lights: len(t.members), Changes: changes}
	if t.kind == "light" {
		if err := s.lightLimit.wait(ctx); err != nil {
			return nil, nil, err
		}
		_, err = c.UpdateLight(ctx, t.id, huesdk.LightUpdate{On: on, Dimming: dimming, ColorTemperature: ct, Color: color})
	} else {
		if err := s.groupLimit.wait(ctx); err != nil {
			return nil, nil, err
		}
		_, err = c.UpdateGroupedLight(ctx, t.id, huesdk.GroupedLightUpdate{On: on, Dimming: dimming, ColorTemperature: ct, Color: color})
	}
	warning, err := sent(err)
	if err != nil {
		return nil, nil, err
	}
	out.Warning = warning

	summary := fmt.Sprintf("Set %s (%s, %d light%s): %s.", t.name, t.kind, out.Lights, plural(out.Lights), strings.Join(changes, ", "))
	if warning != "" {
		summary += " Warning: " + warning + "."
	}
	return text("%s", summary), out, nil
}

// IdentifyInput is the identify arguments.
type IdentifyInput struct {
	Target string `json:"target" jsonschema:"a light or device (name or ID) to blink"`
}

// IdentifyOutput is the identify result.
type IdentifyOutput struct {
	Device  string `json:"device"`
	Warning string `json:"warning,omitempty"`
}

func (s *Server) identify(ctx context.Context, _ *mcp.CallToolRequest, in IdentifyInput) (*mcp.CallToolResult, *IdentifyOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	var cands []candidate
	for _, d := range h.devices {
		if d.ProductData.ProductArchetype == "bridge_v2" || d.ProductData.ProductArchetype == "bridge_v3" {
			continue
		}
		cands = append(cands, candidate{id: d.ID, name: d.Metadata.Name, kind: "device"})
	}
	for _, l := range h.lights {
		cands = append(cands, candidate{id: l.Owner.RID, name: l.Metadata.Name, kind: "device"})
	}
	m, err := match(in.Target, dedupe(cands), "light or device")
	if err != nil {
		return nil, nil, err
	}
	if err := s.lightLimit.wait(ctx); err != nil {
		return nil, nil, err
	}
	_, err = c.UpdateDevice(ctx, m.id, huesdk.DeviceUpdate{Identify: &huesdk.DeviceIdentify{Action: "identify"}})
	warning, err := sent(err)
	if err != nil {
		return nil, nil, err
	}
	name := h.deviceName(m.id)
	if name == "" {
		name = m.name
	}
	msg := fmt.Sprintf("%s is blinking.", name)
	if warning != "" {
		msg += " Warning: " + warning + "."
	}
	return text("%s", msg), &IdentifyOutput{Device: name, Warning: warning}, nil
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
