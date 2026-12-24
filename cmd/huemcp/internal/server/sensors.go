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

// MotionReading is a motion sensor's state.
type MotionReading struct {
	Device  string `json:"device"`
	Motion  bool   `json:"motion"`
	Changed string `json:"changed,omitempty" jsonschema:"when motion last changed (RFC 3339)"`
	Enabled bool   `json:"enabled"`
}

// TemperatureReading is a temperature sensor's state.
type TemperatureReading struct {
	Device  string   `json:"device"`
	Celsius *float64 `json:"celsius,omitempty"`
	Changed string   `json:"changed,omitempty"`
	Enabled bool     `json:"enabled"`
}

// LightLevelReading is a light sensor's state.
type LightLevelReading struct {
	Device  string   `json:"device"`
	Lux     *float64 `json:"lux,omitempty"`
	Changed string   `json:"changed,omitempty"`
	Enabled bool     `json:"enabled"`
}

// ContactReading is a door/window contact sensor's state.
type ContactReading struct {
	Device  string `json:"device"`
	State   string `json:"state" jsonschema:"contact (closed) or no_contact (open)"`
	Changed string `json:"changed,omitempty"`
	Enabled bool   `json:"enabled"`
}

// ButtonReading is a switch button's last press.
type ButtonReading struct {
	Device  string `json:"device"`
	Button  int    `json:"button,omitempty" jsonschema:"the button's number on the switch"`
	Event   string `json:"event,omitempty" jsonschema:"the last event, e.g. initial_press, short_release, long_press"`
	Updated string `json:"updated,omitempty"`
}

// BatteryReading is a battery-powered device's battery.
type BatteryReading struct {
	Device string `json:"device"`
	Level  *int   `json:"level,omitempty" jsonschema:"battery level in percent"`
	State  string `json:"state,omitempty" jsonschema:"normal, low or critical"`
}

// SensorsOutput is the get_sensors result.
type SensorsOutput struct {
	Motion      []MotionReading      `json:"motion"`
	Temperature []TemperatureReading `json:"temperature"`
	LightLevel  []LightLevelReading  `json:"light_level"`
	Contact     []ContactReading     `json:"contact"`
	Buttons     []ButtonReading      `json:"buttons"`
	Batteries   []BatteryReading     `json:"batteries"`
	Unavailable []string             `json:"unavailable,omitempty" jsonschema:"sensor types this bridge couldn't report"`
}

func (s *Server) getSensors(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *SensorsOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	devices, err := c.GetDevices(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get devices: %w", err)
	}
	h := &home{devices: devices}
	out := &SensorsOutput{
		Motion: []MotionReading{}, Temperature: []TemperatureReading{}, LightLevel: []LightLevelReading{},
		Contact: []ContactReading{}, Buttons: []ButtonReading{}, Batteries: []BatteryReading{},
	}
	unavailable := func(what string, err error) bool {
		if err != nil {
			out.Unavailable = append(out.Unavailable, what)
			return true
		}
		return false
	}

	if ms, err := c.GetMotionSensors(ctx); !unavailable("motion", err) {
		for _, m := range ms {
			r := MotionReading{Device: h.deviceName(m.Owner.RID), Enabled: m.Enabled}
			if m.Motion.Report != nil {
				r.Motion, r.Changed = m.Motion.Report.Motion, m.Motion.Report.Changed
			}
			out.Motion = append(out.Motion, r)
		}
	}
	if ts, err := c.GetTemperatureSensors(ctx); !unavailable("temperature", err) {
		for _, t := range ts {
			r := TemperatureReading{Device: h.deviceName(t.Owner.RID), Enabled: t.Enabled}
			if t.Temperature.Report != nil {
				r.Celsius = ptr(math.Round(t.Temperature.Report.Temperature*10) / 10)
				r.Changed = t.Temperature.Report.Changed
			}
			out.Temperature = append(out.Temperature, r)
		}
	}
	if ls, err := c.GetLightLevelSensors(ctx); !unavailable("light_level", err) {
		for _, l := range ls {
			r := LightLevelReading{Device: h.deviceName(l.Owner.RID), Enabled: l.Enabled}
			if l.Light.Report != nil {
				// The bridge reports 10000*log10(lux)+1.
				lux := math.Pow(10, float64(l.Light.Report.LightLevel-1)/10000)
				r.Lux = ptr(math.Round(lux*10) / 10)
				r.Changed = l.Light.Report.Changed
			}
			out.LightLevel = append(out.LightLevel, r)
		}
	}
	if cs, err := c.GetContactSensors(ctx); !unavailable("contact", err) {
		for _, ct := range cs {
			r := ContactReading{Device: h.deviceName(ct.Owner.RID), Enabled: ct.Enabled}
			if ct.ContactReport != nil {
				r.State, r.Changed = ct.ContactReport.State, ct.ContactReport.Changed
			}
			out.Contact = append(out.Contact, r)
		}
	}
	if bs, err := c.GetButtons(ctx); !unavailable("button", err) {
		for _, b := range bs {
			r := ButtonReading{Device: h.deviceName(b.Owner.RID)}
			if b.Metadata != nil {
				r.Button = b.Metadata.ControlID
			}
			if b.Button != nil && b.Button.Report != nil {
				r.Event, r.Updated = b.Button.Report.Event, b.Button.Report.Updated
			}
			out.Buttons = append(out.Buttons, r)
		}
	}
	if ps, err := c.GetDevicePowers(ctx); !unavailable("device_power", err) {
		for _, p := range ps {
			out.Batteries = append(out.Batteries, BatteryReading{
				Device: h.deviceName(p.Owner.RID),
				Level:  p.PowerState.BatteryLevel,
				State:  p.PowerState.BatteryState,
			})
		}
	}
	sort.Slice(out.Batteries, func(i, j int) bool { return out.Batteries[i].Device < out.Batteries[j].Device })
	sort.Slice(out.Buttons, func(i, j int) bool {
		if out.Buttons[i].Device != out.Buttons[j].Device {
			return out.Buttons[i].Device < out.Buttons[j].Device
		}
		return out.Buttons[i].Button < out.Buttons[j].Button
	})
	return text("%s", sensorsSummary(out)), out, nil
}

func sensorsSummary(out *SensorsOutput) string {
	var lines []string
	for _, m := range out.Motion {
		state := "no motion"
		if m.Motion {
			state = "motion"
		}
		if !m.Enabled {
			state = "disabled"
		}
		lines = append(lines, fmt.Sprintf("%s: %s", m.Device, state))
	}
	for _, t := range out.Temperature {
		if t.Celsius != nil {
			lines = append(lines, fmt.Sprintf("%s: %.1f°C", t.Device, *t.Celsius))
		}
	}
	for _, l := range out.LightLevel {
		if l.Lux != nil {
			lines = append(lines, fmt.Sprintf("%s: %.0f lux", l.Device, *l.Lux))
		}
	}
	for _, ct := range out.Contact {
		state := "closed"
		if ct.State == "no_contact" {
			state = "open"
		}
		lines = append(lines, fmt.Sprintf("%s: %s", ct.Device, state))
	}
	for _, b := range out.Batteries {
		if b.Level != nil {
			note := ""
			if b.State == "low" || b.State == "critical" {
				note = " (" + b.State + ")"
			}
			lines = append(lines, fmt.Sprintf("%s battery: %d%%%s", b.Device, *b.Level, note))
		}
	}
	if len(lines) == 0 {
		return "No sensor readings on this bridge."
	}
	return strings.Join(lines, "\n")
}

// AutomationInfo is a smart scene or a bridge automation.
type AutomationInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind" jsonschema:"smart_scene (a weekly schedule of scenes) or automation (a bridge script like wake up or a timer)"`
	Group   string `json:"group,omitempty" jsonschema:"the room or zone, for smart scenes"`
	Script  string `json:"script,omitempty" jsonschema:"the bridge script, for automations"`
	Enabled bool   `json:"enabled" jsonschema:"for smart scenes, whether the schedule is running"`
	Status  string `json:"status,omitempty"`
}

// AutomationsOutput is the list_automations result.
type AutomationsOutput struct {
	Automations []AutomationInfo `json:"automations"`
}

func (s *Server) automations(ctx context.Context) ([]AutomationInfo, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, err
	}
	h, err := fetchHome(ctx, c)
	if err != nil {
		return nil, err
	}
	out := []AutomationInfo{}
	smart, err := c.GetSmartScenes(ctx)
	if err != nil {
		return nil, fmt.Errorf("get smart scenes: %w", err)
	}
	for _, sc := range smart {
		out = append(out, AutomationInfo{
			ID: sc.ID, Name: sc.Metadata.Name, Kind: "smart_scene",
			Group: h.groupName(sc.Group), Enabled: sc.State == "active", Status: sc.State,
		})
	}
	behaviors, err := c.GetBehaviorInstances(ctx)
	if err != nil {
		return nil, fmt.Errorf("get automations: %w", err)
	}
	scripts, _ := c.GetBehaviorScripts(ctx)
	scriptName := map[string]string{}
	for _, sc := range scripts {
		scriptName[sc.ID] = sc.Metadata.Name
	}
	for _, b := range behaviors {
		out = append(out, AutomationInfo{
			ID: b.ID, Name: b.Metadata.Name, Kind: "automation",
			Script: scriptName[b.ScriptID], Enabled: b.Enabled, Status: b.Status,
		})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

func (s *Server) listAutomations(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, *AutomationsOutput, error) {
	list, err := s.automations(ctx)
	if err != nil {
		return nil, nil, err
	}
	var lines []string
	for _, a := range list {
		state := "off"
		if a.Enabled {
			state = "on"
		}
		detail := a.Group
		if a.Kind == "automation" {
			detail = a.Script
		}
		if detail != "" {
			detail = ", " + detail
		}
		lines = append(lines, fmt.Sprintf("%s (%s%s): %s", a.Name, strings.ReplaceAll(a.Kind, "_", " "), detail, state))
	}
	msg := "No smart scenes or automations."
	if len(lines) > 0 {
		msg = strings.Join(lines, "\n")
	}
	return text("%s", msg), &AutomationsOutput{Automations: list}, nil
}

// SetAutomationInput is the set_automation arguments.
type SetAutomationInput struct {
	Name    string `json:"name" jsonschema:"the smart scene's or automation's name or ID"`
	Enabled bool   `json:"enabled" jsonschema:"true to turn it on (start a smart scene's schedule), false to turn it off"`
}

// SetAutomationOutput is the set_automation result.
type SetAutomationOutput struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	Note    string `json:"note,omitempty"`
}

func (s *Server) setAutomation(ctx context.Context, _ *mcp.CallToolRequest, in SetAutomationInput) (*mcp.CallToolResult, *SetAutomationOutput, error) {
	c, err := s.bridge()
	if err != nil {
		return nil, nil, err
	}
	list, err := s.automations(ctx)
	if err != nil {
		return nil, nil, err
	}
	cands := make([]candidate, 0, len(list))
	for _, a := range list {
		cands = append(cands, candidate{id: a.ID, name: a.Name, kind: strings.ReplaceAll(a.Kind, "_", " ")})
	}
	m, err := match(in.Name, cands, "smart scene or automation")
	if err != nil {
		return nil, nil, err
	}
	var a AutomationInfo
	for _, x := range list {
		if x.ID == m.id {
			a = x
		}
	}
	out := &SetAutomationOutput{Name: a.Name, Kind: a.Kind, Enabled: in.Enabled}
	if a.Kind == "smart_scene" {
		action := "deactivate"
		if in.Enabled {
			action = "activate"
		}
		if _, err := c.RecallSmartScene(ctx, a.ID, huesdk.SmartSceneRecall{Action: action}); err != nil {
			return nil, nil, err
		}
	} else {
		if _, err := c.UpdateBehaviorInstance(ctx, a.ID, huesdk.BehaviorInstanceUpdate{Enabled: &in.Enabled}); err != nil {
			return nil, nil, err
		}
		if !in.Enabled {
			// A disabled automation won't run again, but a fade it already
			// sent to the bulbs (a sleep or wake-up routine) carries on.
			out.Note = "If the automation was mid-run (a slow fade, say), the lights finish that transition; send them a new command with set_lights to stop it."
		}
	}
	state := "off"
	if in.Enabled {
		state = "on"
	}
	msg := fmt.Sprintf("Turned %s %s.", a.Name, state)
	if out.Note != "" {
		msg += " " + out.Note
	}
	return text("%s", msg), out, nil
}
