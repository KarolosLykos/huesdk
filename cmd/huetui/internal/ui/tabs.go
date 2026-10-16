package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/karoloslykos/huesdk"
)

// -- messages & commands shared by the Rooms/Zones bulk toggle and the
// Scenes recall action --

type groupToggledMsg struct {
	id  string
	on  bool
	err error
}

func toggleGroupCmd(client *huesdk.Client, id string, on bool) tea.Cmd {
	return func() tea.Msg {
		onState := huesdk.OnState{On: on}
		_, err := client.UpdateGroupedLight(context.Background(), id, huesdk.GroupedLightUpdate{On: &onState})
		return groupToggledMsg{id: id, on: on, err: err}
	}
}

type sceneRecalledMsg struct {
	id  string
	err error
}

func recallSceneCmd(client *huesdk.Client, id string) tea.Cmd {
	return func() tea.Msg {
		_, err := client.RecallScene(context.Background(), id, huesdk.SceneRecall{Action: "active"})
		return sceneRecalledMsg{id: id, err: err}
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

// -- tabs --

type tabKind int

const (
	tabRooms tabKind = iota
	tabZones
	tabLights
	tabScenes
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
	default:
		return ""
	}
}

// tabsPage is the bottom of the navigation stack: the four resource
// lists, switchable with 1-4/tab/shift+tab, each with its own quick
// action (space) and detail view (enter).
type tabsPage struct {
	client *huesdk.Client
	snap   snapshot

	// derived from snap by setSnapshot
	roomByDevice  map[string]string
	zonesByDevice map[string][]string
	roomMembers   map[string][]huesdk.Light
	zoneMembers   map[string][]huesdk.Light
	unassigned    []huesdk.Light
	roomNameByID  map[string]string
	zoneNameByID  map[string]string

	active         tabKind
	rooms          simpleTable
	zones          simpleTable
	lights         lightsTable
	scenes         simpleTable
	togglingLights map[string]bool

	width, height int
	message       string
}

func newTabsPage(client *huesdk.Client, snap snapshot, width, height int) *tabsPage {
	p := &tabsPage{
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
		togglingLights: map[string]bool{},
	}
	p.setSnapshot(snap)
	p.Resize(width, height)
	return p
}

func (p *tabsPage) Title() string { return "" }

func (p *tabsPage) setSnapshot(snap snapshot) {
	p.snap = snap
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
}

func (p *tabsPage) roomNamesFor(lights []huesdk.Light) []string {
	names := make([]string, len(lights))
	for i, l := range lights {
		if roomID, ok := p.roomByDevice[l.Owner.RID]; ok {
			names[i] = p.roomNameByID[roomID]
		}
	}
	return names
}

func (p *tabsPage) rebuildRoomsTable() {
	rows := make([]table.Row, len(p.snap.rooms))
	for i, r := range p.snap.rooms {
		gl, found := groupedLightFor(p.snap.groupedLights, r.ID)
		rows[i] = table.Row{
			r.Metadata.Name,
			groupStateCell(gl, found),
			dimmingBar(groupDimming(gl, found)),
			fmt.Sprintf("%d", len(p.roomMembers[r.ID])),
		}
	}
	p.rooms.SetRows(rows)
}

func (p *tabsPage) rebuildZonesTable() {
	rows := make([]table.Row, len(p.snap.zones))
	for i, z := range p.snap.zones {
		gl, found := groupedLightFor(p.snap.groupedLights, z.ID)
		rows[i] = table.Row{
			z.Metadata.Name,
			groupStateCell(gl, found),
			dimmingBar(groupDimming(gl, found)),
			fmt.Sprintf("%d", len(p.zoneMembers[z.ID])),
		}
	}
	p.zones.SetRows(rows)
}

func (p *tabsPage) rebuildScenesTable() {
	rows := make([]table.Row, len(p.snap.scenes))
	for i, s := range p.snap.scenes {
		groupName := "—"
		if name, ok := p.roomNameByID[s.Group.RID]; ok {
			groupName = name
		} else if name, ok := p.zoneNameByID[s.Group.RID]; ok {
			groupName = name
		}
		rows[i] = table.Row{s.Metadata.Name, groupName, fmt.Sprintf("%d", len(s.Actions))}
	}
	p.scenes.SetRows(rows)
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

func (p *tabsPage) Resize(width, height int) {
	p.width, p.height = width, height
	p.rooms.Resize(width, height)
	p.zones.Resize(width, height)
	p.lights.Resize(width, height)
	p.scenes.Resize(width, height)
}

func (p *tabsPage) Update(msg tea.Msg) (page, tea.Cmd) {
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

	case sceneRecalledMsg:
		if msg.err != nil {
			p.message = errorStyle.Render("recall failed: " + msg.err.Error())
		} else {
			p.message = okStyle.Render("scene recalled")
		}
		return p, nil

	case tea.KeyMsg:
		return p.handleKey(msg)
	}
	return p, nil
}

func (p *tabsPage) handleLightToggled(msg lightToggledMsg) tea.Cmd {
	delete(p.togglingLights, msg.id)
	if msg.err != nil {
		p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
	} else {
		for i := range p.snap.lights {
			if p.snap.lights[i].ID == msg.id {
				p.snap.lights[i].On.On = msg.on
			}
		}
	}
	p.lights.SetLights(p.snap.lights, p.roomNamesFor(p.snap.lights), p.togglingLights)
	return nil
}

func (p *tabsPage) handleGroupToggled(msg groupToggledMsg) tea.Cmd {
	if msg.err != nil {
		p.message = errorStyle.Render("toggle failed: " + msg.err.Error())
		return nil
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

func (p *tabsPage) handleKey(msg tea.KeyMsg) (page, tea.Cmd) {
	switch msg.String() {
	case "q":
		return p, tea.Quit
	case "1":
		p.active = tabRooms
		return p, nil
	case "2":
		p.active = tabZones
		return p, nil
	case "3":
		p.active = tabLights
		return p, nil
	case "4":
		p.active = tabScenes
		return p, nil
	case "tab":
		p.active = (p.active + 1) % tabCount
		return p, nil
	case "shift+tab":
		p.active = (p.active - 1 + tabCount) % tabCount
		return p, nil
	case "r":
		p.message = ""
		return p, fetchSnapshotCmd(p.client)
	case "n":
		if p.active == tabRooms {
			return p, push(newRoomCreatePage(p.client, p.unassigned))
		}
		return p, nil
	case "enter":
		return p, p.openDetail()
	case " ":
		return p, p.quickAction()
	default:
		return p, p.delegateToActiveTable(msg)
	}
}

func (p *tabsPage) openDetail() tea.Cmd {
	switch p.active {
	case tabRooms:
		if i := p.rooms.Cursor(); i >= 0 && i < len(p.snap.rooms) {
			r := p.snap.rooms[i]
			return push(newGroupDetailPage(p.client, groupRoom, roomGroupInfo(r), p.roomMembers[r.ID], p.snap.groupedLights, p.width, p.height))
		}
	case tabZones:
		if i := p.zones.Cursor(); i >= 0 && i < len(p.snap.zones) {
			z := p.snap.zones[i]
			return push(newGroupDetailPage(p.client, groupZone, zoneGroupInfo(z), p.zoneMembers[z.ID], p.snap.groupedLights, p.width, p.height))
		}
	case tabLights:
		if light, ok := p.lights.SelectedLight(p.snap.lights); ok {
			return push(newLightDetailPage(p.client, light))
		}
	case tabScenes:
		if i := p.scenes.Cursor(); i >= 0 && i < len(p.snap.scenes) {
			return push(newSceneDetailPage(p.client, p.snap.scenes[i], p.snap.lights))
		}
	}
	return nil
}

func (p *tabsPage) quickAction() tea.Cmd {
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
	}
	return nil
}

func (p *tabsPage) toggleLight(light huesdk.Light) tea.Cmd {
	if p.togglingLights[light.ID] {
		return nil
	}
	p.togglingLights[light.ID] = true
	p.message = ""
	p.lights.SetLights(p.snap.lights, p.roomNamesFor(p.snap.lights), p.togglingLights)
	return toggleLightCmd(p.client, light.ID, !light.On.On)
}

func (p *tabsPage) toggleGroup(id string) tea.Cmd {
	gl, found := groupedLightFor(p.snap.groupedLights, id)
	if !found || gl.On == nil {
		return nil
	}
	p.message = ""
	return toggleGroupCmd(p.client, gl.ID, !gl.On.On)
}

func (p *tabsPage) delegateToActiveTable(msg tea.Msg) tea.Cmd {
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
	}
	return cmd
}

func (p *tabsPage) View() string {
	var b strings.Builder
	b.WriteString(p.renderTabBar())
	b.WriteString("\n\n")

	switch p.active {
	case tabRooms:
		b.WriteString(p.rooms.View())
	case tabZones:
		b.WriteString(p.zones.View())
	case tabLights:
		b.WriteString(p.lights.View())
	case tabScenes:
		b.WriteString(p.scenes.View())
	}

	if p.message != "" {
		fmt.Fprintf(&b, "\n\n%s", p.message)
	}

	b.WriteString("\n\n" + helpStyle.Render(p.helpLine()))
	return b.String()
}

func (p *tabsPage) renderTabBar() string {
	tabs := make([]string, 0, int(tabCount))
	for k := tabKind(0); k < tabCount; k++ {
		label := fmt.Sprintf(" %d %s ", k+1, k.label())
		if k == p.active {
			tabs = append(tabs, lipgloss.NewStyle().Bold(true).Foreground(hueOnBg).Background(hueAmber).Render(label))
		} else {
			tabs = append(tabs, helpStyle.Render(label))
		}
	}
	return strings.Join(tabs, " ")
}

func (p *tabsPage) helpLine() string {
	var b strings.Builder
	b.WriteString("tab/1-4 switch · ↑/↓ select · enter detail · space ")
	if p.active == tabScenes {
		b.WriteString("recall")
	} else {
		b.WriteString("toggle")
	}
	b.WriteString(" · r refresh · q quit")
	if p.active == tabRooms {
		b.WriteString(" · n new room")
	}
	return b.String()
}
