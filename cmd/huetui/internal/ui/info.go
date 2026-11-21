package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// infoLoadedMsg carries the result of an info view's on-demand extra
// fetch (e.g. a light's owning device, for firmware/model).
type infoLoadedMsg struct {
	fields [][2]string
	err    error
}

// infoPage is a read-only view of one resource's raw fields -- distinct
// from the control-oriented detail views (lightDetailPage etc.), which
// stay focused on things you'd actually change. One type serves every
// resource kind; only room/zone/scene fields are known synchronously (from
// the snapshot already in memory), while bridge/light info gets extra
// fields filled in asynchronously (see fetchLightDeviceInfoCmd and
// fetchBridgeDeviceInfoCmd below).
type infoPage struct {
	title   string
	fields  [][2]string
	loading bool
	err     error
}

func (p *infoPage) Title() string { return p.title }

func (p *infoPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case infoLoadedMsg:
		p.loading = false
		// Partial results still show: a fetch that got one of several
		// fields before failing returns both, see fetchDeviceStatusCmd.
		p.fields = append(p.fields, msg.fields...)
		p.err = msg.err
		return p, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "i":
			// "i" both opens an info view and, pressed again while one's
			// already open, closes it -- a toggle, rather than needing
			// esc as the only way back.
			return p, pop
		}
	}
	return p, nil
}

func (p *infoPage) View() string {
	var b strings.Builder
	for _, f := range p.fields {
		fmt.Fprintf(&b, "%-16s%s\n", f[0]+":", f[1])
	}
	if p.loading {
		b.WriteString("\nloading more detail...\n")
	}
	if p.err != nil {
		fmt.Fprintf(&b, "\n%s\n", errorStyle.Render("extra detail unavailable: "+p.err.Error()))
	}
	b.WriteString("\n" + helpStyle.Render("esc/i back"))
	return b.String()
}

// -- per-kind constructors --
//
// Room/Zone/Scene info is served entirely from the snapshot already in
// memory -- no extra fetch. Light and Bridge info do one on-demand fetch
// for richer data (firmware/model) that only lives on the Device
// resource, which isn't part of the snapshot.

func openRoomInfo(room huesdk.Room, memberCount int) tea.Cmd {
	return push(&infoPage{
		title: "Rooms › " + room.Metadata.Name + " (info)",
		fields: [][2]string{
			{"ID", room.ID},
			{"Archetype", valueOr(room.Metadata.Archetype, "—")},
			{"Members", fmt.Sprintf("%d", memberCount)},
		},
	})
}

func openZoneInfo(zone huesdk.Zone, memberCount int) tea.Cmd {
	return push(&infoPage{
		title: "Zones › " + zone.Metadata.Name + " (info)",
		fields: [][2]string{
			{"ID", zone.ID},
			{"Archetype", valueOr(zone.Metadata.Archetype, "—")},
			{"Members", fmt.Sprintf("%d", memberCount)},
		},
	})
}

func openSceneInfo(scene huesdk.Scene) tea.Cmd {
	status := "—"
	if scene.Status != nil {
		status = valueOr(scene.Status.Active, "—")
	}
	return push(&infoPage{
		title: "Scenes › " + scene.Metadata.Name + " (info)",
		fields: [][2]string{
			{"ID", scene.ID},
			{"Group", scene.Group.RID},
			{"Actions", fmt.Sprintf("%d", len(scene.Actions))},
			{"Status", status},
		},
	})
}

func openLightInfo(client *huesdk.Client, light huesdk.Light) tea.Cmd {
	p := &infoPage{
		title: "Lights › " + light.Metadata.Name + " (info)",
		fields: [][2]string{
			{"ID", light.ID},
			{"Device ID", light.Owner.RID},
			{"Archetype", valueOr(light.Metadata.Archetype, "—")},
		},
		loading: true,
	}
	return pushWith(p, fetchLightDeviceInfoCmd(client, light.Owner.RID))
}

func fetchLightDeviceInfoCmd(client *huesdk.Client, deviceID string) tea.Cmd {
	return func() tea.Msg {
		dev, err := client.GetDevice(context.Background(), deviceID)
		if err != nil {
			return infoLoadedMsg{err: err}
		}
		return infoLoadedMsg{fields: [][2]string{
			{"Model", valueOr(dev.ProductData.ModelID, "—")},
			{"Manufacturer", valueOr(dev.ProductData.ManufacturerName, "—")},
			{"Software", valueOr(dev.ProductData.SoftwareVersion, "—")},
		}}
	}
}

// openDeviceInfo shows a device's identity straight from the snapshot,
// then fetches the battery and firmware-update state, which live on the
// device's own device_power/device_software_update services rather than
// on the Device resource itself. Devices with neither service (e.g. a
// mains-powered bridge) get no extra fetch at all.
func openDeviceInfo(client *huesdk.Client, dev huesdk.Device, snap snapshot) tea.Cmd {
	fields := [][2]string{
		{"ID", dev.ID},
		{"Product", valueOr(dev.ProductData.ProductName, "—")},
		{"Model", valueOr(dev.ProductData.ModelID, "—")},
		{"Manufacturer", valueOr(dev.ProductData.ManufacturerName, "—")},
		{"Software", valueOr(dev.ProductData.SoftwareVersion, "—")},
		{"Archetype", valueOr(dev.Metadata.Archetype, "—")},
		{"Services", serviceSummary(dev.Services)},
	}
	if id := serviceID(dev.Services, "zigbee_connectivity"); id != "" {
		for _, z := range snap.zigbeeConns {
			if z.ID == id {
				fields = append(fields, [2]string{"Zigbee", zigbeeText(z)})
			}
		}
	}
	p := &infoPage{title: "Devices › " + dev.Metadata.Name + " (info)", fields: fields}

	powerID, updateID := serviceID(dev.Services, "device_power"), serviceID(dev.Services, "device_software_update")
	if powerID == "" && updateID == "" {
		return push(p)
	}
	p.loading = true
	return pushWith(p, fetchDeviceStatusCmd(client, powerID, updateID))
}

func fetchDeviceStatusCmd(client *huesdk.Client, powerID, updateID string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var fields [][2]string
		if powerID != "" {
			power, err := client.GetDevicePower(ctx, powerID)
			if err != nil {
				return infoLoadedMsg{err: err}
			}
			fields = append(fields, [2]string{"Battery", batteryText(power)})
		}
		if updateID != "" {
			upd, err := client.GetDeviceSoftwareUpdate(ctx, updateID)
			if err != nil {
				return infoLoadedMsg{fields: fields, err: err}
			}
			fields = append(fields, [2]string{"Update", strings.ReplaceAll(valueOr(upd.State, "—"), "_", " ")})
		}
		return infoLoadedMsg{fields: fields}
	}
}

// zigbeeText summarizes a Zigbee radio's state, e.g. "connected
// (00:17:88:01:0b:aa:bb:cc)".
func zigbeeText(z huesdk.ZigbeeConnectivity) string {
	s := humanize(z.Status)
	if z.MACAddress != "" {
		s += " (" + z.MACAddress + ")"
	}
	return s
}

func batteryText(power *huesdk.DevicePower) string {
	state := power.PowerState.BatteryState
	if power.PowerState.BatteryLevel == nil {
		return valueOr(state, "—")
	}
	if state == "" {
		return fmt.Sprintf("%d%%", *power.PowerState.BatteryLevel)
	}
	return fmt.Sprintf("%d%% (%s)", *power.PowerState.BatteryLevel, state)
}

// serviceID returns the RID of the first service of the given type, or
// "" if the device exposes none.
func serviceID(services []huesdk.ResourceRef, rtype string) string {
	for _, s := range services {
		if s.RType == rtype {
			return s.RID
		}
	}
	return ""
}

// serviceSummary lists a device's service types in first-seen order,
// collapsing repeats into a count (a dimmer switch has four "button"
// services, which reads better as "button (4)").
func serviceSummary(services []huesdk.ResourceRef) string {
	if len(services) == 0 {
		return "—"
	}
	counts := map[string]int{}
	var order []string
	for _, s := range services {
		if counts[s.RType] == 0 {
			order = append(order, s.RType)
		}
		counts[s.RType]++
	}
	parts := make([]string, len(order))
	for i, t := range order {
		parts[i] = t
		if counts[t] > 1 {
			parts[i] = fmt.Sprintf("%s (%d)", t, counts[t])
		}
	}
	return strings.Join(parts, ", ")
}

// deviceIdentifiedMsg reports the result of asking a device to blink.
type deviceIdentifiedMsg struct {
	id  string
	err error
}

func identifyDeviceCmd(client *huesdk.Client, id string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateDevice(context.Background(), id, huesdk.DeviceUpdate{
			Identify: &huesdk.DeviceIdentify{Action: "identify"},
		})
		return deviceIdentifiedMsg{id: id, err: err}
	}
}

func isBridgeDevice(d huesdk.Device) bool {
	_, found := bridgeDevice([]huesdk.Device{d})
	return found
}

func openBridgeInfo(client *huesdk.Client, addr string, snap snapshot) tea.Cmd {
	p := &infoPage{
		title: "Bridge (info)",
		fields: [][2]string{
			{"Address", addr},
			{"Rooms", fmt.Sprintf("%d", len(snap.rooms))},
			{"Zones", fmt.Sprintf("%d", len(snap.zones))},
			{"Lights", fmt.Sprintf("%d", len(snap.lights))},
			{"Scenes", fmt.Sprintf("%d", len(snap.scenes))},
			{"Devices", fmt.Sprintf("%d", len(snap.devices))},
		},
		loading: true,
	}
	return pushWith(p, fetchBridgeDeviceInfoCmd(client))
}

func fetchBridgeDeviceInfoCmd(client *huesdk.Client) tea.Cmd {
	return func() tea.Msg {
		devices, err := client.GetDevices(context.Background())
		if err != nil {
			return infoLoadedMsg{err: err}
		}
		dev, found := bridgeDevice(devices)
		if !found {
			return infoLoadedMsg{err: fmt.Errorf("no device on the bridge reports a bridge service")}
		}
		return infoLoadedMsg{fields: [][2]string{
			{"Model", valueOr(dev.ProductData.ModelID, "—")},
			{"Manufacturer", valueOr(dev.ProductData.ManufacturerName, "—")},
			{"Software", valueOr(dev.ProductData.SoftwareVersion, "—")},
		}}
	}
}

// bridgeDevice finds, among every device on the bridge, the one
// representing the bridge itself -- identified by exposing a "bridge"
// service. Verified live against a real bridge: its device is named
// "Hue Bridge", model "BSB002", with ProductData.Manufacturer/Software
// both populated as expected.
func bridgeDevice(devices []huesdk.Device) (huesdk.Device, bool) {
	for _, d := range devices {
		for _, svc := range d.Services {
			if svc.RType == "bridge" {
				return d, true
			}
		}
	}
	return huesdk.Device{}, false
}

func valueOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
