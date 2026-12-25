package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// systemKind is which resource a System row came from.
type systemKind int

const (
	sysGeolocation systemKind = iota
	sysHomekit
	sysMatter
	sysMatterFabric
	sysWifi
	sysZigbee
	sysDiscovery
	sysGeofence
	sysServiceGroup
)

func (k systemKind) label() string {
	return [...]string{"Location", "HomeKit", "Matter", "Matter fabric", "Wi-Fi", "Zigbee", "Device search",
		"Geofence client", "Service group"}[k]
}

// systemRow is one row of the System table.
type systemRow struct {
	kind   systemKind
	id     string
	name   string
	status string
	info   [][2]string // extra fields for the info view
}

func buildSystemRows(snap snapshot) []systemRow {
	var rows []systemRow
	for _, g := range snap.geolocations {
		status, info := "not set", [][2]string{{"Configured", yesNo(g.IsConfigured)}}
		if g.IsConfigured {
			status = "set"
		}
		if g.SunToday != nil {
			status += ", sunset " + g.SunToday.SunsetTime
			info = append(info, [2]string{"Sunset today", g.SunToday.SunsetTime}, [2]string{"Day type", humanize(g.SunToday.DayType)})
		}
		rows = append(rows, systemRow{kind: sysGeolocation, id: g.ID, name: "Bridge location", status: status, info: info})
	}
	for _, h := range snap.homekits {
		rows = append(rows, systemRow{kind: sysHomekit, id: h.ID, name: "HomeKit", status: humanize(valueOr(h.Status, "—"))})
	}
	for _, m := range snap.matters {
		rows = append(rows, systemRow{kind: sysMatter, id: m.ID, name: "Matter",
			status: fmt.Sprintf("%s of %d", plural(len(snap.matterFabrics), "fabric"), m.MaxFabrics),
			info: [][2]string{{"Max fabrics", fmt.Sprintf("%d", m.MaxFabrics)}, {"QR code", yesNo(m.HasQRCode)},
				{"Software", valueOr(m.SoftwareVersionString, "—")}}})
	}
	for _, f := range snap.matterFabrics {
		name, info := "Fabric", [][2]string{{"Created", valueOr(f.CreationTime, "—")}}
		if f.FabricData != nil {
			name = valueOr(f.FabricData.Label, name)
			info = append(info, [2]string{"Vendor ID", fmt.Sprintf("%d", f.FabricData.VendorID)})
		}
		rows = append(rows, systemRow{kind: sysMatterFabric, id: f.ID, name: "  ↳ " + name, status: humanize(valueOr(f.Status, "—")), info: info})
	}
	for _, w := range snap.wifiConns {
		rows = append(rows, systemRow{kind: sysWifi, id: w.ID, name: "Wi-Fi", status: humanize(valueOr(w.Status, "—")),
			info: [][2]string{{"Network set", yesNo(w.HasSSID)}}})
	}
	if bridge, ok := bridgeDevice(snap.devices); ok {
		zid := serviceID(bridge.Services, "zigbee_connectivity")
		for _, z := range snap.zigbeeConns {
			if z.ID != zid {
				continue
			}
			status, info := humanize(valueOr(z.Status, "—")), [][2]string{{"MAC", valueOr(z.MACAddress, "—")}, {"PAN ID", valueOr(z.ExtendedPANID, "—")}}
			if z.Channel != nil && z.Channel.Value != "" {
				status += ", " + humanize(z.Channel.Value)
				info = append(info, [2]string{"Channel", humanize(z.Channel.Value)})
			}
			rows = append(rows, systemRow{kind: sysZigbee, id: z.ID, name: "Zigbee network", status: status, info: info})
		}
	}
	for _, d := range snap.zigbeeDiscoveries {
		rows = append(rows, systemRow{kind: sysDiscovery, id: d.ID, name: "Zigbee device search", status: humanize(valueOr(d.Status, "—"))})
	}
	for _, g := range snap.geofenceClients {
		rows = append(rows, systemRow{kind: sysGeofence, id: g.ID, name: g.Name, status: "—"})
	}
	for _, s := range snap.serviceGroups {
		rows = append(rows, systemRow{kind: sysServiceGroup, id: s.ID, name: s.Metadata.Name, status: plural(len(s.Children), "member")})
	}
	return rows
}

func systemTableRows(rows []systemRow) []table.Row {
	out := make([]table.Row, len(rows))
	for i, r := range rows {
		name := r.name
		if !strings.HasPrefix(name, "  ↳") { // child rows are indented, not iconed
			name = iconSystem + " " + name
		}
		out[i] = table.Row{name, r.kind.label(), r.status}
	}
	return out
}

func openSystemInfo(r systemRow) tea.Cmd {
	fields := append([][2]string{{"ID", r.id}, {"Type", r.kind.label()}, {"Status", r.status}}, r.info...)
	return push(&infoPage{title: "System › " + strings.TrimPrefix(r.name, "  ↳ ") + " (info)", fields: fields})
}

// -- mutations --

// systemSavedMsg reports a create (id == "") or update of a geofence
// client, service group, or the bridge's location.
type systemSavedMsg struct {
	kind     systemKind
	id       string
	name     string // new or created name, if that's what changed
	children []huesdk.ResourceRef
	atHome   *bool
	err      error
}

func setGeolocationCmd(client *huesdk.Client, id string, lat, lon float64) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateGeolocation(context.Background(), id, huesdk.GeolocationUpdate{Latitude: lat, Longitude: lon})
		return systemSavedMsg{kind: sysGeolocation, id: id, err: err}
	}
}

func createGeofenceCmd(client *huesdk.Client, name string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateGeofenceClient(context.Background(), huesdk.GeofenceClientCreate{Name: name})
		return systemSavedMsg{kind: sysGeofence, name: name, err: err}
	}
}

func updateGeofenceCmd(client *huesdk.Client, id string, update huesdk.GeofenceClientUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateGeofenceClient(context.Background(), id, update)
		msg := systemSavedMsg{kind: sysGeofence, id: id, atHome: update.IsAtHome, err: err}
		if update.Name != nil {
			msg.name = *update.Name
		}
		return msg
	}
}

func createServiceGroupCmd(client *huesdk.Client, name string, children []huesdk.ResourceRef) tea.Cmd {
	return func() tea.Msg {
		_, err := client.CreateServiceGroup(context.Background(), huesdk.ServiceGroupCreate{
			Metadata: huesdk.ServiceGroupMetadata{Name: name}, Children: children,
		})
		return systemSavedMsg{kind: sysServiceGroup, name: name, err: err}
	}
}

func updateServiceGroupCmd(client *huesdk.Client, id string, update huesdk.ServiceGroupUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := client.UpdateServiceGroup(context.Background(), id, update)
		msg := systemSavedMsg{kind: sysServiceGroup, id: id, children: update.Children, err: err}
		if update.Metadata != nil {
			msg.name = update.Metadata.Name
		}
		return msg
	}
}

func applySystemSaved(snap *snapshot, msg systemSavedMsg) {
	if msg.err != nil || msg.id == "" {
		return
	}
	switch msg.kind {
	case sysGeolocation:
		snap.geolocations = replaced(snap.geolocations, func(g huesdk.Geolocation) bool { return g.ID == msg.id },
			func(g huesdk.Geolocation) huesdk.Geolocation { g.IsConfigured = true; return g })
	case sysGeofence:
		if msg.name != "" {
			snap.geofenceClients = replaced(snap.geofenceClients, func(g huesdk.GeofenceClient) bool { return g.ID == msg.id },
				func(g huesdk.GeofenceClient) huesdk.GeofenceClient { g.Name = msg.name; return g })
		}
	case sysServiceGroup:
		snap.serviceGroups = replaced(snap.serviceGroups, func(s huesdk.ServiceGroup) bool { return s.ID == msg.id },
			func(s huesdk.ServiceGroup) huesdk.ServiceGroup {
				if msg.name != "" {
					s.Metadata.Name = msg.name
				}
				if msg.children != nil {
					s.Children = append([]huesdk.ResourceRef(nil), msg.children...)
				}
				return s
			})
	}
}

// -- geolocation --

// parseCoordinate parses a latitude or longitude, bounded to ±limit.
func parseCoordinate(s string, limit float64) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("%q isn't a number", strings.TrimSpace(s))
	}
	if v < -limit || v > limit {
		return 0, fmt.Errorf("%g is outside ±%g", v, limit)
	}
	return v, nil
}

// geolocationPage sets the bridge's location, which sunset-based
// automations and smart scenes depend on. The API never reports the
// stored coordinates back, so both fields start empty.
type geolocationPage struct {
	client  *huesdk.Client
	id      string
	inputs  [2]textinput.Model
	focus   int
	saving  bool
	message string
}

func newGeolocationPage(client *huesdk.Client, id string) *geolocationPage {
	p := &geolocationPage{client: client, id: id}
	for i, ph := range []string{"e.g. 52.37", "e.g. 4.90"} {
		ti := textinput.New()
		ti.Placeholder = ph
		ti.CharLimit = 12
		styleInput(&ti)
		p.inputs[i] = ti
	}
	p.inputs[0].Focus()
	return p
}

func (p *geolocationPage) Title() string { return "System › Bridge location" }

func (p *geolocationPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case systemSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("save failed: " + msg.err.Error())
			return p, nil
		}
		return p, pop

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		switch msg.String() {
		case "esc":
			return p, pop
		case "up", "down", "tab", "shift+tab":
			p.inputs[p.focus].Blur()
			p.focus = 1 - p.focus
			p.inputs[p.focus].Focus()
			return p, textinput.Blink
		case "enter":
			lat, err := parseCoordinate(p.inputs[0].Value(), 90)
			if err != nil {
				p.message = errorStyle.Render("latitude: " + err.Error())
				return p, nil
			}
			lon, err := parseCoordinate(p.inputs[1].Value(), 180)
			if err != nil {
				p.message = errorStyle.Render("longitude: " + err.Error())
				return p, nil
			}
			p.saving, p.message = true, ""
			return p, setGeolocationCmd(p.client, p.id, lat, lon)
		}
		var cmd tea.Cmd
		p.inputs[p.focus], cmd = p.inputs[p.focus].Update(msg)
		return p, cmd
	}
	return p, nil
}

func (p *geolocationPage) activeInput() *textinput.Model {
	if !p.saving {
		return &p.inputs[p.focus]
	}
	return nil
}

func (p *geolocationPage) View() string {
	var b strings.Builder
	b.WriteString("Used for sunset times in smart scenes and automations.\n\n")
	fmt.Fprintf(&b, "Latitude:   %s\nLongitude:  %s\n", p.inputs[0].View(), p.inputs[1].View())
	if p.saving {
		b.WriteString("\nsaving...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render("↑/↓ field · enter save · esc cancel"))
	return b.String()
}

// -- geofence clients --

// geofencePage creates (id == "") or edits a geofence client: a phone
// or other device whose presence at home automations can react to. Its
// at-home state can only be set, never read back, so it's two explicit
// keys rather than a toggle.
type geofencePage struct {
	client    *huesdk.Client
	id        string
	name      string
	nameInput textinput.Model
	renaming  bool
	saving    bool
	message   string
}

func newGeofencePage(client *huesdk.Client, id, name string) *geofencePage {
	p := &geofencePage{client: client, id: id, name: name}
	if id == "" {
		p.renaming = true
		p.nameInput = newNameInput("Client name, e.g. Alex's phone", "")
		p.nameInput.Focus()
	}
	return p
}

func (p *geofencePage) Title() string {
	if p.id == "" {
		return "System › New geofence client"
	}
	return "System › " + p.name
}

func (p *geofencePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case systemSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("failed: " + msg.err.Error())
			return p, nil
		}
		if p.id == "" {
			return p, pop
		}
		if msg.name != "" {
			p.name = msg.name
		}
		if msg.atHome != nil {
			p.message = okStyle.Render("marked " + map[bool]string{true: "at home", false: "away"}[*msg.atHome])
		}
		return p, nil

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		if p.renaming {
			switch msg.String() {
			case "esc":
				if p.id == "" {
					return p, pop
				}
				p.renaming = false
				return p, nil
			case "enter":
				name := strings.TrimSpace(p.nameInput.Value())
				if name == "" {
					return p, nil
				}
				p.saving, p.message = true, ""
				if p.id == "" {
					return p, createGeofenceCmd(p.client, name)
				}
				p.renaming = false
				return p, updateGeofenceCmd(p.client, p.id, huesdk.GeofenceClientUpdate{Name: &name})
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		}
		switch msg.String() {
		case "esc":
			return p, pop
		case "r":
			p.renaming = true
			p.nameInput = newNameInput("Client name", p.name)
			p.nameInput.CursorEnd()
			p.nameInput.Focus()
			return p, textinput.Blink
		case "h", "a":
			home := msg.String() == "h"
			p.saving, p.message = true, ""
			return p, updateGeofenceCmd(p.client, p.id, huesdk.GeofenceClientUpdate{IsAtHome: &home})
		}
	}
	return p, nil
}

func (p *geofencePage) activeInput() *textinput.Model {
	if p.renaming && !p.saving {
		return &p.nameInput
	}
	return nil
}

func (p *geofencePage) View() string {
	var b strings.Builder
	if p.renaming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n")
	} else {
		fmt.Fprintf(&b, "%-8s%s\n\n", "Name:", p.name)
		b.WriteString(helpStyle.Render("The bridge only accepts presence updates; it never reports them back.") + "\n")
	}
	if p.saving {
		b.WriteString("\nsending...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	help := "h at home · a away · r rename · esc back"
	if p.renaming {
		help = "enter save · esc cancel"
	}
	b.WriteString("\n" + helpStyle.Render(help))
	return b.String()
}

// -- service groups --

// groupableService is a sensor service a service group can contain:
// motion and light-level services, whose aggregate the group then
// reports (as a grouped_motion / grouped_light_level).
type groupableService struct {
	ref  huesdk.ResourceRef
	name string
}

func groupableServices(snap snapshot) []groupableService {
	name := ownerNames(snap)
	var out []groupableService
	for _, m := range snap.motions {
		out = append(out, groupableService{huesdk.ResourceRef{RID: m.ID, RType: "motion"}, name(m.Owner) + " · motion"})
	}
	for _, c := range snap.cameraMotions {
		out = append(out, groupableService{huesdk.ResourceRef{RID: c.ID, RType: "camera_motion"}, name(c.Owner) + " · camera"})
	}
	for _, l := range snap.lightLevels {
		out = append(out, groupableService{huesdk.ResourceRef{RID: l.ID, RType: "light_level"}, name(l.Owner) + " · light level"})
	}
	return out
}

// serviceGroupPage creates (id == "") or edits a service group: a name
// and a multi-select of the sensor services it aggregates.
type serviceGroupPage struct {
	client    *huesdk.Client
	id        string
	name      string
	options   []groupableService
	selected  map[string]bool
	cursor    int
	nameInput textinput.Model
	naming    bool

	saving  bool
	message string
}

func newServiceGroupPage(client *huesdk.Client, snap snapshot, group *huesdk.ServiceGroup) *serviceGroupPage {
	p := &serviceGroupPage{client: client, options: groupableServices(snap), selected: map[string]bool{}}
	if group == nil {
		p.naming = true
		p.nameInput = newNameInput("Group name", "")
		p.nameInput.Focus()
		return p
	}
	p.id, p.name = group.ID, group.Metadata.Name
	for _, c := range group.Children {
		p.selected[c.RID] = true
	}
	return p
}

func (p *serviceGroupPage) Title() string {
	if p.id == "" {
		return "System › New service group"
	}
	return "System › " + p.name
}

func (p *serviceGroupPage) children() []huesdk.ResourceRef {
	var out []huesdk.ResourceRef
	for _, o := range p.options {
		if p.selected[o.ref.RID] {
			out = append(out, o.ref)
		}
	}
	return out
}

func (p *serviceGroupPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case systemSavedMsg:
		p.saving = false
		if msg.err != nil {
			p.message = errorStyle.Render("save failed: " + msg.err.Error())
			return p, nil
		}
		return p, pop

	case tea.KeyPressMsg:
		if p.saving {
			return p, nil
		}
		if p.naming {
			switch msg.String() {
			case "esc":
				if p.id == "" {
					return p, pop
				}
				p.naming = false
				return p, nil
			case "enter":
				if name := strings.TrimSpace(p.nameInput.Value()); name != "" {
					p.name, p.naming = name, false
				}
				return p, nil
			}
			var cmd tea.Cmd
			p.nameInput, cmd = p.nameInput.Update(msg)
			return p, cmd
		}
		p.message = ""
		switch msg.String() {
		case "esc":
			return p, pop
		case "up", "k":
			p.cursor = max(0, p.cursor-1)
		case "down", "j":
			p.cursor = min(len(p.options)-1, p.cursor+1)
		case "space":
			if len(p.options) > 0 {
				id := p.options[p.cursor].ref.RID
				p.selected[id] = !p.selected[id]
			}
		case "r":
			p.naming = true
			p.nameInput = newNameInput("Group name", p.name)
			p.nameInput.CursorEnd()
			p.nameInput.Focus()
			return p, textinput.Blink
		case "enter":
			children := p.children()
			if len(children) == 0 {
				p.message = errorStyle.Render("select at least one sensor")
				return p, nil
			}
			p.saving = true
			if p.id == "" {
				return p, createServiceGroupCmd(p.client, p.name, children)
			}
			return p, updateServiceGroupCmd(p.client, p.id, huesdk.ServiceGroupUpdate{
				Metadata: &huesdk.ServiceGroupMetadata{Name: p.name}, Children: children,
			})
		}
	}
	return p, nil
}

func (p *serviceGroupPage) activeInput() *textinput.Model {
	if p.naming && !p.saving {
		return &p.nameInput
	}
	return nil
}

func (p *serviceGroupPage) View() string {
	var b strings.Builder
	if p.naming {
		b.WriteString("Name:  " + p.nameInput.View() + "\n\n" + helpStyle.Render("enter continue · esc cancel"))
		return b.String()
	}
	fmt.Fprintf(&b, "%s\n\nSensors in this group:\n\n", p.name)
	if len(p.options) == 0 {
		b.WriteString("No motion or light-level sensors on this bridge.\n")
	}
	for i, o := range p.options {
		cursor, check := "  ", "[ ]"
		if i == p.cursor {
			cursor = "▸ "
		}
		if p.selected[o.ref.RID] {
			check = "[x]"
		}
		fmt.Fprintf(&b, "%s%s %s\n", cursor, check, o.name)
	}
	if p.saving {
		b.WriteString("\nsaving...\n")
	}
	if p.message != "" {
		fmt.Fprintf(&b, "\n%s\n", p.message)
	}
	b.WriteString("\n" + helpStyle.Render("↑/↓ move · space select · enter save · r rename · esc cancel"))
	return b.String()
}
