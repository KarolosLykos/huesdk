package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/karoloslykos/huesdk"
)

// -- messages & commands shared by the Rooms/Zones bulk toggle and the
// Scenes recall action --

type groupToggledMsg struct {
	id          string
	on          bool
	err         error
	unconfirmed bool // sent, but some light didn't confirm it (see splitUnreachable)
}

func toggleGroupCmd(client *huesdk.Client, id string, on bool) tea.Cmd {
	return func() tea.Msg {
		onState := huesdk.OnState{On: on}
		ownChanges.record(client, "grouped_light", id, huesdk.LightUpdate{On: &onState})
		_, err := client.UpdateGroupedLight(context.Background(), id, huesdk.GroupedLightUpdate{On: &onState})
		err, unconfirmed := splitUnreachable(err)
		return groupToggledMsg{id: id, on: on, err: err, unconfirmed: unconfirmed}
	}
}

type sceneRecalledMsg struct {
	id          string
	err         error
	unconfirmed bool // sent, but some light didn't confirm it (see splitUnreachable)
}

func recallSceneCmd(client *huesdk.Client, id string) tea.Cmd {
	return func() tea.Msg {
		ownChanges.record(client, "scene", id, huesdk.LightUpdate{})
		_, err := client.RecallScene(context.Background(), id, huesdk.SceneRecall{Action: "active"})
		err, unconfirmed := splitUnreachable(err)
		return sceneRecalledMsg{id: id, err: err, unconfirmed: unconfirmed}
	}
}

// groupInfo is the minimal identity groupDetailPage needs for a room or
// a zone -- the two are distinct Go types but API-identical in shape
// (see Room/Zone's own doc comments), so this is what lets one page type
// serve both tabs.
type groupInfo struct {
	id   string
	name string
}

func roomGroupInfo(r huesdk.Room) groupInfo { return groupInfo{id: r.ID, name: r.Metadata.Name} }
func zoneGroupInfo(z huesdk.Zone) groupInfo { return groupInfo{id: z.ID, name: z.Metadata.Name} }

// -- categories --

type tabKind int

const (
	tabRooms tabKind = iota
	tabZones
	tabLights
	tabScenes
	tabDevices
	tabSensors
	tabAutomations
	tabEntertainment
	tabSecurity
	tabSystem
	tabCount
)

func (k tabKind) label() string {
	switch k {
	case tabRooms:
		return "Rooms"
	case tabZones:
		return "Zones"
	case tabLights:
		return "Lights"
	case tabScenes:
		return "Scenes"
	case tabDevices:
		return "Devices"
	case tabSensors:
		return "Sensors"
	case tabAutomations:
		return "Automations"
	case tabEntertainment:
		return "Entertainment"
	case tabSecurity:
		return "Security"
	case tabSystem:
		return "System"
	default:
		return ""
	}
}

// categoryPage is the permanent bottom of the navigation stack: the
// resource lists. Which one is active is driven entirely by the
// sidebar (see dashboard.go's syncCategoryFromSidebar) -- categoryPage
// itself no longer switches its own active tab or owns a tab bar; that
// moved to the sidebar when huetui grew the multi-pane dashboard.
type categoryPage struct {
	client *huesdk.Client
	snap   snapshot

	// derived from snap by setSnapshot
	unreachable   map[string]bool // device IDs, see unreachableDevices
	roomByDevice  map[string]string
	zonesByDevice map[string][]string
	roomMembers   map[string][]huesdk.Light
	zoneMembers   map[string][]huesdk.Light
	unassigned    []huesdk.Light
	roomNameByID  map[string]string
	zoneNameByID  map[string]string
	sensorRows    []sensorRow
	autoRows      []automationRow
	securityRows  []securityRow
	systemRows    []systemRow

	active         tabKind
	rooms          simpleTable
	zones          simpleTable
	lights         lightsTable
	scenes         simpleTable
	devices        simpleTable
	sensors        simpleTable
	automations    simpleTable
	entertainment  simpleTable
	security       simpleTable
	system         simpleTable
	togglingLights map[string]bool

	width, height int
	message       string
}

func newCategoryPage(client *huesdk.Client, snap snapshot, width, height int) *categoryPage {
	p := &categoryPage{
		client: client,
		rooms: newSimpleTable("Name",
			table.Column{Title: "State", Width: colStateWidth},
			table.Column{Title: "Brightness", Width: colBrightnessWidth},
			table.Column{Title: "Lights", Width: 8},
		),
		zones: newSimpleTable("Name",
			table.Column{Title: "State", Width: colStateWidth},
			table.Column{Title: "Brightness", Width: colBrightnessWidth},
			table.Column{Title: "Lights", Width: 8},
		),
		lights: newLightsTable(true),
		scenes: newSimpleTable("Name",
			table.Column{Title: "Group", Width: colRoomWidth},
			table.Column{Title: "Targets", Width: 10},
		),
		devices: newSimpleTable("Name",
			table.Column{Title: "Model", Width: colModelWidth},
			table.Column{Title: "Room", Width: colRoomWidth},
			table.Column{Title: "Software", Width: colSoftwareWidth},
		),
		sensors: newSimpleTable("Name",
			table.Column{Title: "Type", Width: colSensorTypeWidth},
			table.Column{Title: "Reading", Width: colReadingWidth},
			table.Column{Title: "Enabled", Width: colEnabledWidth},
		),
		automations: newSimpleTable("Name",
			table.Column{Title: "Kind", Width: colKindWidth},
			table.Column{Title: "Runs", Width: colRoomWidth},
			table.Column{Title: "State", Width: colAutoStateWidth},
		),
		entertainment: newSimpleTable("Name",
			table.Column{Title: "Type", Width: 10},
			table.Column{Title: "Status", Width: 10},
			table.Column{Title: "Lights", Width: 8},
		),
		security: newSimpleTable("Name",
			table.Column{Title: "Type", Width: 22},
			table.Column{Title: "Status", Width: colReadingWidth},
			table.Column{Title: "Enabled", Width: colEnabledWidth},
		),
		system: newSimpleTable("Name",
			table.Column{Title: "Kind", Width: 16},
			table.Column{Title: "Status", Width: 28},
		),
		togglingLights: map[string]bool{},
	}
	p.setSnapshot(snap)
	p.Resize(width, height)
	return p
}

func (p *categoryPage) Title() string { return p.active.label() }

func (p *categoryPage) setSnapshot(snap snapshot) {
	p.snap = snap
	p.unreachable = unreachableDevices(snap)
	p.lights.SetUnreachable(p.unreachable)
	p.roomByDevice = deviceRoom(snap.rooms)
	p.zonesByDevice = deviceZones(snap.zones)
	p.roomMembers = roomLights(snap.lights, p.roomByDevice)
	p.zoneMembers = zoneLights(snap.lights, p.zonesByDevice)
	p.unassigned = unassignedLights(snap.lights, p.roomByDevice)

	p.roomNameByID = make(map[string]string, len(snap.rooms))
	for _, r := range snap.rooms {
		p.roomNameByID[r.ID] = r.Metadata.Name
	}
	p.zoneNameByID = make(map[string]string, len(snap.zones))
	for _, z := range snap.zones {
		p.zoneNameByID[z.ID] = z.Metadata.Name
	}

	p.rebuildRoomsTable()
	p.rebuildZonesTable()
	p.lights.SetLights(snap.lights, p.roomNamesFor(snap.lights), p.togglingLights)
	p.rebuildScenesTable()
	p.rebuildDevicesTable()
	p.sensorRows = buildSensorRows(snap)
	p.sensors.SetRows(sensorTableRows(p.sensorRows))
	p.resizeSensors()
	p.autoRows = buildAutomationRows(snap)
	p.automations.SetRows(automationTableRows(p.autoRows))
	p.resizeAutomations()
	p.entertainment.SetRows(entertainmentTableRows(snap.entertainmentConfigs))
	p.resizeWithNote(&p.entertainment, p.entertainmentNote())
	p.securityRows = buildSecurityRows(snap)
	p.security.SetRows(securityTableRows(snap, p.securityRows))
	p.resizeWithNote(&p.security, p.securityNote())
	p.systemRows = buildSystemRows(snap)
	p.system.SetRows(systemTableRows(p.systemRows))
	p.resizeWithNote(&p.system, p.systemNote())
}

func (p *categoryPage) systemNote() string {
	return unavailableNote(p.snap, "geolocation", "homekit", "matter", "matter_fabric", "wifi_connectivity",
		"zigbee_connectivity", "zigbee_device_discovery", "geofence_client", "service_group")
}

func (p *categoryPage) securityNote() string {
	return unavailableNote(p.snap, "motion_area_configuration", "security_area_motion", "convenience_area_motion")
}

func (p *categoryPage) entertainmentNote() string {
	return unavailableNote(p.snap, "entertainment_configuration", "entertainment")
}

// resizeWithNote sizes t, one row shorter while note is showing under
// it (see resizeSensors).
func (p *categoryPage) resizeWithNote(t *simpleTable, note string) {
	h := p.height
	if note != "" {
		h--
	}
	t.Resize(p.width, h)
}

func (p *categoryPage) automationsNote() string {
	return unavailableNote(p.snap, "behavior_instance", "smart_scene")
}

func (p *categoryPage) resizeAutomations() {
	h := p.height
	if p.automationsNote() != "" {
		h--
	}
	p.automations.Resize(p.width, h)
}

func (p *categoryPage) sensorsNote() string {
	return unavailableNote(p.snap, "camera_motion", "grouped_motion", "grouped_light_level", "bell_button", "relative_rotary")
}

// resizeSensors gives the Sensors table one row less while the
// "couldn't load" note is showing under it, so the note doesn't push the
// help line out of the pane.
func (p *categoryPage) resizeSensors() {
	h := p.height
	if p.sensorsNote() != "" {
		h--
	}
	p.sensors.Resize(p.width, h)
}

func (p *categoryPage) roomNamesFor(lights []huesdk.Light) []string {
	names := make([]string, len(lights))
	for i, l := range lights {
		if roomID, ok := p.roomByDevice[l.Owner.RID]; ok {
			names[i] = p.roomNameByID[roomID]
		}
	}
	return names
}

func (p *categoryPage) rebuildRoomsTable() {
	rows := make([]table.Row, len(p.snap.rooms))
	for i, r := range p.snap.rooms {
		gl, found := groupedLightFor(p.snap.groupedLights, r.ID)
		rows[i] = table.Row{
			iconRoom + " " + r.Metadata.Name,
			groupStateCell(gl, found),
			dimmingBar(groupDimming(gl, found)),
			memberCountCell(p.roomMembers[r.ID], p.unreachable),
		}
	}
	p.rooms.SetRows(rows)
}

func (p *categoryPage) rebuildZonesTable() {
	rows := make([]table.Row, len(p.snap.zones))
	for i, z := range p.snap.zones {
		gl, found := groupedLightFor(p.snap.groupedLights, z.ID)
		rows[i] = table.Row{
			iconZone + " " + z.Metadata.Name,
			groupStateCell(gl, found),
			dimmingBar(groupDimming(gl, found)),
			memberCountCell(p.zoneMembers[z.ID], p.unreachable),
		}
	}
	p.zones.SetRows(rows)
}

func (p *categoryPage) rebuildScenesTable() {
	rows := make([]table.Row, len(p.snap.scenes))
	for i, s := range p.snap.scenes {
		groupName := "—"
		if name, ok := p.roomNameByID[s.Group.RID]; ok {
			groupName = name
		} else if name, ok := p.zoneNameByID[s.Group.RID]; ok {
			groupName = name
		}
		rows[i] = table.Row{iconScene + " " + s.Metadata.Name, groupName, fmt.Sprintf("%d", len(s.Actions))}
	}
	p.scenes.SetRows(rows)
}

func (p *categoryPage) rebuildDevicesTable() {
	rows := make([]table.Row, len(p.snap.devices))
	for i, d := range p.snap.devices {
		roomName := "—"
		if roomID, ok := p.roomByDevice[d.ID]; ok {
			roomName = p.roomNameByID[roomID]
		}
		rows[i] = table.Row{
			iconDevice + " " + d.Metadata.Name,
			deviceModel(d),
			roomName,
			valueOr(d.ProductData.SoftwareVersion, "—"),
		}
	}
	p.devices.SetRows(rows)
}

// deviceModel prefers the human-readable product name ("Hue color lamp")
// over the raw model ID ("LCA001"), falling back to the ID when a
// device doesn't report one.
func deviceModel(d huesdk.Device) string {
	if d.ProductData.ProductName != "" {
		return d.ProductData.ProductName
	}
	return valueOr(d.ProductData.ModelID, "—")
}

func groupStateCell(gl huesdk.GroupedLight, found bool) string {
	if !found {
		return onStateCell(nil, false)
	}
	return onStateCell(gl.On, false)
}

func groupDimming(gl huesdk.GroupedLight, found bool) *huesdk.Dimming {
	if !found {
		return nil
	}
	return gl.Dimming
}

func (p *categoryPage) Resize(width, height int) {
	p.width, p.height = width, height
	p.rooms.Resize(width, height)
	p.zones.Resize(width, height)
	p.lights.Resize(width, height)
	p.scenes.Resize(width, height)
	p.devices.Resize(width, height)
	p.resizeSensors()
	p.resizeAutomations()
	p.resizeWithNote(&p.entertainment, p.entertainmentNote())
	p.resizeWithNote(&p.security, p.securityNote())
	p.resizeWithNote(&p.system, p.systemNote())
}

func (p *categoryPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.Resize(msg.Width, msg.Height)
		return p, nil

	case snapshotLoadedMsg:
		p.setSnapshot(msg.snap)
		p.message = ""
		return p, nil

	case snapshotErrMsg:
		p.message = errorStyle.Render("refresh failed: " + msg.err.Error())
		return p, nil

	case lightToggledMsg:
		return p, p.handleLightToggled(msg)

	case groupToggledMsg:
		return p, p.handleGroupToggled(msg)

	case resourceDeletedMsg:
		if msg.err != nil {
			p.message = errorStyle.Render("delete failed: " + msg.err.Error())
		} else {
			p.message = okStyle.Render(fmt.Sprintf("deleted %s %s", msg.kind, msg.name))
		}
		return p, nil

	case deviceIdentifiedMsg:
		if msg.err != nil {
			p.message = errorStyle.Render("identify failed: " + msg.err.Error())
		} else {
			p.message = okStyle.Render("identifying -- watch for the blink")
		}
		return p, nil

	case sensorUpdatedMsg:
		// The data change itself arrives via the snapshotLoadedMsg the
		// dashboard forwards right before this (see applySensorUpdate);
		// only a failure needs anything shown here.
		if msg.err != nil {
			p.message = errorStyle.Render("update failed: " + msg.err.Error())
		}
		return p, nil

	case sceneRecalledMsg:
		switch {
		case msg.err != nil:
			p.message = errorStyle.Render("recall failed: " + msg.err.Error())
		case msg.unconfirmed:
			p.message = unreachableNote("a light in it")
		default:
			p.message = okStyle.Render("scene recalled")
		}
		return p, nil

	case tea.KeyPressMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *categoryPage) handleLightToggled(msg lightToggledMsg) tea.Cmd {
	delete(p.togglingLights, msg.id)
	if msg.err != nil {
		p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
	} else {
		if msg.unconfirmed {
			p.message = unreachableNote("the light")
		}
		for i := range p.snap.lights {
			if p.snap.lights[i].ID == msg.id {
				p.snap.lights[i].On.On = msg.on
			}
		}
	}
	p.lights.SetLights(p.snap.lights, p.roomNamesFor(p.snap.lights), p.togglingLights)
	return nil
}

func (p *categoryPage) handleGroupToggled(msg groupToggledMsg) tea.Cmd {
	if msg.err != nil {
		p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
		return nil
	}
	if msg.unconfirmed {
		p.message = unreachableNote("a light in it")
	}
	for i := range p.snap.groupedLights {
		if p.snap.groupedLights[i].ID == msg.id {
			if p.snap.groupedLights[i].On == nil {
				p.snap.groupedLights[i].On = &huesdk.OnState{}
			}
			p.snap.groupedLights[i].On.On = msg.on
		}
	}
	p.rebuildRoomsTable()
	p.rebuildZonesTable()
	return nil
}

func (p *categoryPage) handleKey(msg tea.KeyPressMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "n":
		switch p.active {
		case tabRooms:
			return p, push(newGroupCreatePage(p.client, groupRoom, p.unassigned))
		case tabZones:
			return p, push(newGroupCreatePage(p.client, groupZone, p.snap.lights))
		case tabScenes:
			return p, push(newSceneCreatePage(p.client, sceneGroupChoices(p.snap, p.roomMembers, p.zoneMembers)))
		case tabEntertainment:
			return p, push(newEntertainmentCreatePage(p.client, renderers(p.snap)))
		case tabSecurity:
			return p, push(newMotionAreaCreatePage(p.client, p.snap))
		case tabSystem:
			return p, push(&choicePage{title: "System › New", choices: []choice{
				{"Geofence client: a phone whose presence automations react to", push(newGeofencePage(p.client, "", ""))},
				{"Service group: sensors combined into one reading", push(newServiceGroupPage(p.client, p.snap, nil))},
			}})
		case tabAutomations:
			return p, push(&choicePage{title: "Automations › New", choices: []choice{
				{"Smart scene: a weekly schedule of scenes for a room or zone", push(newSmartSceneCreatePage(p.client, smartSceneGroups(p.snap)))},
				{"Automation: a configured bridge script (wake up, timers, ...)", push(newAutomationCreatePage(p.client, automationScripts(p.snap)))},
			}})
		}
		return p, nil
	case "d":
		return p, p.confirmDeleteSelected()
	case "enter":
		return p, p.openDetail()
	case "i":
		return p, p.openInfo()
	case "space":
		return p, p.quickAction()
	default:
		return p, p.delegateToActiveTable(msg)
	}
}

func (p *categoryPage) openDetail() tea.Cmd {
	switch p.active {
	case tabRooms:
		if i := p.rooms.Cursor(); i >= 0 && i < len(p.snap.rooms) {
			r := p.snap.rooms[i]
			return push(newGroupDetailPage(p.client, groupRoom, roomGroupInfo(r), p.roomMembers[r.ID], p.snap.groupedLights, p.unreachable, p.width, p.height))
		}
	case tabZones:
		if i := p.zones.Cursor(); i >= 0 && i < len(p.snap.zones) {
			z := p.snap.zones[i]
			return push(newGroupDetailPage(p.client, groupZone, zoneGroupInfo(z), p.zoneMembers[z.ID], p.snap.groupedLights, p.unreachable, p.width, p.height))
		}
	case tabLights:
		if light, ok := p.lights.SelectedLight(p.snap.lights); ok {
			ld := newLightDetailPage(p.client, light)
			ld.unreachable = p.unreachable[light.Owner.RID]
			return push(ld)
		}
	case tabScenes:
		if i := p.scenes.Cursor(); i >= 0 && i < len(p.snap.scenes) {
			s := p.snap.scenes[i]
			return push(newSceneDetailPage(p.client, s, p.snap.lights, p.groupMembers(s.Group)))
		}
	case tabDevices:
		if i := p.devices.Cursor(); i >= 0 && i < len(p.snap.devices) {
			return push(newDeviceDetailPage(p.client, p.snap.devices[i], p.snap))
		}
	case tabAutomations:
		if r, ok := p.selectedAutomation(); ok {
			return push(newAutomationDetailPage(p.client, p.snap, r))
		}
	case tabEntertainment:
		if c, ok := p.selectedEntertainment(); ok {
			return push(newEntertainmentDetailPage(p.client, p.snap, c))
		}
	case tabSystem:
		if r, ok := p.selectedSystem(); ok {
			switch r.kind {
			case sysGeolocation:
				return push(newGeolocationPage(p.client, r.id))
			case sysGeofence:
				return push(newGeofencePage(p.client, r.id, r.name))
			case sysServiceGroup:
				for i := range p.snap.serviceGroups {
					if p.snap.serviceGroups[i].ID == r.id {
						return push(newServiceGroupPage(p.client, p.snap, &p.snap.serviceGroups[i]))
					}
				}
			}
			return openSystemInfo(r)
		}
	case tabSecurity:
		if r, ok := p.selectedSecurity(); ok {
			if r.area != nil {
				return push(newMotionAreaDetailPage(p.client, p.snap, *r.area))
			}
			if r.service.adjustable() {
				d := newSensorDetailPage(p.client, *r.service)
				d.section, d.rows = "Security", buildAreaMotionRows
				return push(d)
			}
			return openSensorInfo(*r.service)
		}
	case tabSensors:
		if r, ok := p.selectedSensor(); ok {
			if r.adjustable() {
				return push(newSensorDetailPage(p.client, r))
			}
			return openSensorInfo(r)
		}
	}
	return nil
}

func (p *categoryPage) openInfo() tea.Cmd {
	switch p.active {
	case tabRooms:
		if i := p.rooms.Cursor(); i >= 0 && i < len(p.snap.rooms) {
			r := p.snap.rooms[i]
			return openRoomInfo(r, len(p.roomMembers[r.ID]))
		}
	case tabZones:
		if i := p.zones.Cursor(); i >= 0 && i < len(p.snap.zones) {
			z := p.snap.zones[i]
			return openZoneInfo(z, len(p.zoneMembers[z.ID]))
		}
	case tabLights:
		if light, ok := p.lights.SelectedLight(p.snap.lights); ok {
			return openLightInfo(p.client, light)
		}
	case tabScenes:
		if i := p.scenes.Cursor(); i >= 0 && i < len(p.snap.scenes) {
			return openSceneInfo(p.snap.scenes[i])
		}
	case tabDevices:
		if i := p.devices.Cursor(); i >= 0 && i < len(p.snap.devices) {
			return openDeviceInfo(p.client, p.snap.devices[i], p.snap)
		}
	case tabSensors:
		if r, ok := p.selectedSensor(); ok {
			return openSensorInfo(r)
		}
	case tabAutomations:
		if r, ok := p.selectedAutomation(); ok {
			return openAutomationInfo(p.snap, r)
		}
	case tabEntertainment:
		if c, ok := p.selectedEntertainment(); ok {
			return openEntertainmentInfo(p.snap, c)
		}
	case tabSecurity:
		if r, ok := p.selectedSecurity(); ok {
			return openSecurityInfo(p.snap, r)
		}
	case tabSystem:
		if r, ok := p.selectedSystem(); ok {
			return openSystemInfo(r)
		}
	}
	return nil
}

func (p *categoryPage) quickAction() tea.Cmd {
	switch p.active {
	case tabRooms:
		if i := p.rooms.Cursor(); i >= 0 && i < len(p.snap.rooms) {
			return p.toggleGroup(p.snap.rooms[i].ID)
		}
	case tabZones:
		if i := p.zones.Cursor(); i >= 0 && i < len(p.snap.zones) {
			return p.toggleGroup(p.snap.zones[i].ID)
		}
	case tabLights:
		if light, ok := p.lights.SelectedLight(p.snap.lights); ok {
			return p.toggleLight(light)
		}
	case tabScenes:
		if i := p.scenes.Cursor(); i >= 0 && i < len(p.snap.scenes) {
			return recallSceneCmd(p.client, p.snap.scenes[i].ID)
		}
	case tabDevices:
		if i := p.devices.Cursor(); i >= 0 && i < len(p.snap.devices) {
			p.message = ""
			return identifyDeviceCmd(p.client, p.snap.devices[i].ID)
		}
	case tabSensors:
		if r, ok := p.selectedSensor(); ok && r.kind.toggleable() {
			p.message = ""
			return setSensorEnabledCmd(p.client, r.kind, r.id, !r.enabled)
		}
	case tabAutomations:
		if r, ok := p.selectedAutomation(); ok {
			p.message = ""
			return toggleAutomationCmd(p.client, r.kind, r.id, !r.on)
		}
	case tabSecurity:
		if r, ok := p.selectedSecurity(); ok {
			p.message = ""
			if r.area != nil {
				on := !r.area.Enabled
				return updateMotionAreaCmd(p.client, r.area.ID, huesdk.MotionAreaConfigurationUpdate{Enabled: &on})
			}
			return setSensorEnabledCmd(p.client, r.service.kind, r.service.id, !r.service.enabled)
		}
	}
	return nil
}

func (p *categoryPage) selectedSystem() (systemRow, bool) {
	i := p.system.Cursor()
	if i < 0 || i >= len(p.systemRows) {
		return systemRow{}, false
	}
	return p.systemRows[i], true
}

func (p *categoryPage) selectedSecurity() (securityRow, bool) {
	i := p.security.Cursor()
	if i < 0 || i >= len(p.securityRows) {
		return securityRow{}, false
	}
	return p.securityRows[i], true
}

func (p *categoryPage) selectedEntertainment() (huesdk.EntertainmentConfiguration, bool) {
	i := p.entertainment.Cursor()
	if i < 0 || i >= len(p.snap.entertainmentConfigs) {
		return huesdk.EntertainmentConfiguration{}, false
	}
	return p.snap.entertainmentConfigs[i], true
}

func (p *categoryPage) selectedAutomation() (automationRow, bool) {
	i := p.automations.Cursor()
	if i < 0 || i >= len(p.autoRows) {
		return automationRow{}, false
	}
	return p.autoRows[i], true
}

// groupMembers returns the current lights of the room or zone ref
// points at.
func (p *categoryPage) groupMembers(ref huesdk.ResourceRef) []huesdk.Light {
	if ref.RType == "zone" {
		return p.zoneMembers[ref.RID]
	}
	return p.roomMembers[ref.RID]
}

func (p *categoryPage) confirmDeleteSelected() tea.Cmd {
	switch p.active {
	case tabRooms:
		if i := p.rooms.Cursor(); i >= 0 && i < len(p.snap.rooms) {
			r := p.snap.rooms[i]
			return confirmDelete(p.client, kindRoom, r.ID, r.Metadata.Name)
		}
	case tabZones:
		if i := p.zones.Cursor(); i >= 0 && i < len(p.snap.zones) {
			z := p.snap.zones[i]
			return confirmDelete(p.client, kindZone, z.ID, z.Metadata.Name)
		}
	case tabScenes:
		if i := p.scenes.Cursor(); i >= 0 && i < len(p.snap.scenes) {
			s := p.snap.scenes[i]
			return confirmDelete(p.client, kindScene, s.ID, s.Metadata.Name)
		}
	case tabDevices:
		if i := p.devices.Cursor(); i >= 0 && i < len(p.snap.devices) {
			d := p.snap.devices[i]
			if isBridgeDevice(d) {
				p.message = errorStyle.Render("the bridge itself can't be deleted")
				return nil
			}
			return confirmDelete(p.client, kindDevice, d.ID, d.Metadata.Name)
		}
	case tabAutomations:
		if r, ok := p.selectedAutomation(); ok {
			kind := kindAutomation
			if r.kind == automationSmartScene {
				kind = kindSmartScene
			}
			return confirmDelete(p.client, kind, r.id, r.name)
		}
	case tabEntertainment:
		if c, ok := p.selectedEntertainment(); ok {
			return confirmDelete(p.client, kindEntertainment, c.ID, c.Metadata.Name)
		}
	case tabSecurity:
		if r, ok := p.selectedSecurity(); ok && r.area != nil {
			return confirmDelete(p.client, kindMotionArea, r.area.ID, r.area.Name)
		}
	case tabSystem:
		if r, ok := p.selectedSystem(); ok {
			switch r.kind {
			case sysGeofence:
				return confirmDelete(p.client, kindGeofence, r.id, r.name)
			case sysServiceGroup:
				return confirmDelete(p.client, kindServiceGroup, r.id, r.name)
			}
		}
	}
	return nil
}

func (p *categoryPage) selectedSensor() (sensorRow, bool) {
	i := p.sensors.Cursor()
	if i < 0 || i >= len(p.sensorRows) {
		return sensorRow{}, false
	}
	return p.sensorRows[i], true
}

func (p *categoryPage) toggleLight(light huesdk.Light) tea.Cmd {
	if p.togglingLights[light.ID] {
		return nil
	}
	p.togglingLights[light.ID] = true
	p.message = ""
	p.lights.SetLights(p.snap.lights, p.roomNamesFor(p.snap.lights), p.togglingLights)
	return toggleLightCmd(p.client, light.ID, !light.On.On)
}

func (p *categoryPage) toggleGroup(id string) tea.Cmd {
	gl, found := groupedLightFor(p.snap.groupedLights, id)
	if !found || gl.On == nil {
		return nil
	}
	p.message = ""
	return toggleGroupCmd(p.client, gl.ID, !gl.On.On)
}

func (p *categoryPage) delegateToActiveTable(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch p.active {
	case tabRooms:
		p.rooms, cmd = p.rooms.Update(msg)
	case tabZones:
		p.zones, cmd = p.zones.Update(msg)
	case tabLights:
		p.lights, cmd = p.lights.Update(msg)
	case tabScenes:
		p.scenes, cmd = p.scenes.Update(msg)
	case tabDevices:
		p.devices, cmd = p.devices.Update(msg)
	case tabSensors:
		p.sensors, cmd = p.sensors.Update(msg)
	case tabAutomations:
		p.automations, cmd = p.automations.Update(msg)
	case tabEntertainment:
		p.entertainment, cmd = p.entertainment.Update(msg)
	case tabSecurity:
		p.security, cmd = p.security.Update(msg)
	case tabSystem:
		p.system, cmd = p.system.Update(msg)
	}
	return cmd
}

func (p *categoryPage) View() string {
	var b strings.Builder

	switch p.active {
	case tabRooms:
		b.WriteString(p.rooms.View())
	case tabZones:
		b.WriteString(p.zones.View())
	case tabLights:
		b.WriteString(p.lights.View())
	case tabScenes:
		b.WriteString(p.scenes.View())
	case tabDevices:
		b.WriteString(p.devices.View())
	case tabSensors:
		b.WriteString(p.sensors.View())
		if note := p.sensorsNote(); note != "" {
			b.WriteString("\n" + helpStyle.Render(note))
		}
	case tabAutomations:
		b.WriteString(p.automations.View())
		if note := p.automationsNote(); note != "" {
			b.WriteString("\n" + helpStyle.Render(note))
		}
	case tabEntertainment:
		b.WriteString(p.entertainment.View())
		if note := p.entertainmentNote(); note != "" {
			b.WriteString("\n" + helpStyle.Render(note))
		}
	case tabSecurity:
		b.WriteString(p.security.View())
		if note := p.securityNote(); note != "" {
			b.WriteString("\n" + helpStyle.Render(note))
		}
	case tabSystem:
		b.WriteString(p.system.View())
		if note := p.systemNote(); note != "" {
			b.WriteString("\n" + helpStyle.Render(note))
		}
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n\n%s", p.message)
	}

	b.WriteString("\n\n" + helpStyle.Render(p.helpLine()))
	return b.String()
}

func (p *categoryPage) helpLine() string {
	switch p.active {
	case tabDevices:
		return "↑/↓ select · enter detail · i info · space identify · d delete"
	case tabSensors:
		return "↑/↓ select · enter detail · i info · space enable/disable"
	case tabAutomations:
		return "↑/↓ select · enter detail · i info · space on/off · n new · d delete"
	case tabEntertainment:
		return "↑/↓ select · enter detail · i info · n new area · d delete"
	case tabSecurity:
		return "↑/↓ select · enter detail · i info · space on/off · n new area · d delete"
	case tabSystem:
		return "↑/↓ select · enter edit · i info · n new client/group · d delete"
	}
	var b strings.Builder
	b.WriteString("↑/↓ select · enter detail · i info · space ")
	if p.active == tabScenes {
		b.WriteString("recall")
	} else {
		b.WriteString("toggle")
	}
	switch p.active {
	case tabRooms:
		b.WriteString(" · n new room")
	case tabZones:
		b.WriteString(" · n new zone")
	case tabScenes:
		b.WriteString(" · n new scene")
	}
	if p.active != tabLights {
		b.WriteString(" · d delete")
	}
	return b.String()
}
