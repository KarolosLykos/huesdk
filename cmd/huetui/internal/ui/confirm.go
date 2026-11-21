package ui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// confirmPage is a single yes/no question pushed on top of whatever
// asked it, used before anything destructive -- the key-press
// equivalent of huectl's own "[y/N]" delete prompt. y pops back to the
// asking page and then runs onConfirm; esc (or n) just pops.
type confirmPage struct {
	title     string
	prompt    string
	onConfirm tea.Cmd
}

func newConfirmPage(title, prompt string, onConfirm tea.Cmd) *confirmPage {
	return &confirmPage{title: title, prompt: prompt, onConfirm: onConfirm}
}

func (p *confirmPage) Title() string { return p.title }

func (p *confirmPage) Update(msg tea.Msg) (page, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "y", "Y":
			// Pop first, so the result message lands on the page that
			// asked, not on this one.
			return p, tea.Sequence(pop, p.onConfirm)
		case "esc", "n", "N":
			return p, pop
		}
	}
	return p, nil
}

func (p *confirmPage) View() string {
	return p.prompt + "\n\n" + helpStyle.Render("y confirm · esc cancel")
}

// -- deletes --

// resourceKind names a deletable resource type, as the API spells it
// (used in log lines and confirm prompts).
type resourceKind string

const (
	kindRoom   resourceKind = "room"
	kindZone   resourceKind = "zone"
	kindScene  resourceKind = "scene"
	kindDevice resourceKind = "device"
	// Automations: named after what the user sees, not the API's
	// behavior_instance/smart_scene.
	kindAutomation    resourceKind = "automation"
	kindSmartScene    resourceKind = "smart scene"
	kindEntertainment resourceKind = "entertainment area"
	kindMotionArea    resourceKind = "motion area"
	kindGeofence      resourceKind = "geofence client"
	kindServiceGroup  resourceKind = "service group"
)

type resourceDeletedMsg struct {
	kind resourceKind
	id   string
	name string
	err  error
}

func deleteResourceCmd(client *huesdk.Client, kind resourceKind, id, name string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		switch kind {
		case kindRoom:
			_, err = client.DeleteRoom(ctx, id)
		case kindZone:
			_, err = client.DeleteZone(ctx, id)
		case kindScene:
			_, err = client.DeleteScene(ctx, id)
		case kindDevice:
			_, err = client.DeleteDevice(ctx, id)
		case kindAutomation:
			_, err = client.DeleteBehaviorInstance(ctx, id)
		case kindSmartScene:
			_, err = client.DeleteSmartScene(ctx, id)
		case kindEntertainment:
			_, err = client.DeleteEntertainmentConfiguration(ctx, id)
		case kindMotionArea:
			_, err = client.DeleteMotionAreaConfiguration(ctx, id)
		case kindGeofence:
			_, err = client.DeleteGeofenceClient(ctx, id)
		case kindServiceGroup:
			_, err = client.DeleteServiceGroup(ctx, id)
		default:
			err = fmt.Errorf("can't delete a %s", kind)
		}
		return resourceDeletedMsg{kind: kind, id: id, name: name, err: err}
	}
}

// confirmDelete pushes the "are you sure" step in front of a delete.
func confirmDelete(client *huesdk.Client, kind resourceKind, id, name string) tea.Cmd {
	return push(newConfirmPage(
		"Delete "+string(kind),
		fmt.Sprintf("Delete %s %q? This can't be undone.", kind, name),
		deleteResourceCmd(client, kind, id, name),
	))
}

// removeDeleted drops a successfully deleted resource from snap, so it
// disappears right away instead of lingering until the next refresh.
func removeDeleted(snap *snapshot, msg resourceDeletedMsg) {
	if msg.err != nil {
		return
	}
	switch msg.kind {
	case kindRoom:
		snap.rooms = without(snap.rooms, func(r huesdk.Room) bool { return r.ID == msg.id })
	case kindZone:
		snap.zones = without(snap.zones, func(z huesdk.Zone) bool { return z.ID == msg.id })
	case kindScene:
		snap.scenes = without(snap.scenes, func(s huesdk.Scene) bool { return s.ID == msg.id })
	case kindAutomation:
		snap.behaviorInstances = without(snap.behaviorInstances, func(b huesdk.BehaviorInstance) bool { return b.ID == msg.id })
	case kindGeofence:
		snap.geofenceClients = without(snap.geofenceClients, func(g huesdk.GeofenceClient) bool { return g.ID == msg.id })
	case kindServiceGroup:
		snap.serviceGroups = without(snap.serviceGroups, func(s huesdk.ServiceGroup) bool { return s.ID == msg.id })
	case kindMotionArea:
		snap.motionAreas = without(snap.motionAreas, func(a huesdk.MotionAreaConfiguration) bool { return a.ID == msg.id })
	case kindEntertainment:
		snap.entertainmentConfigs = without(snap.entertainmentConfigs, func(c huesdk.EntertainmentConfiguration) bool { return c.ID == msg.id })
	case kindSmartScene:
		snap.smartScenes = without(snap.smartScenes, func(s huesdk.SmartScene) bool { return s.ID == msg.id })
	case kindDevice:
		// Deleting a device takes its services with it on the bridge, so
		// its lights and sensors go too.
		owned := func(owner huesdk.ResourceRef) bool { return owner.RID == msg.id }
		snap.devices = without(snap.devices, func(d huesdk.Device) bool { return d.ID == msg.id })
		snap.lights = without(snap.lights, func(l huesdk.Light) bool { return owned(l.Owner) })
		snap.motions = without(snap.motions, func(m huesdk.Motion) bool { return owned(m.Owner) })
		snap.temperatures = without(snap.temperatures, func(t huesdk.Temperature) bool { return owned(t.Owner) })
		snap.lightLevels = without(snap.lightLevels, func(l huesdk.LightLevel) bool { return owned(l.Owner) })
		snap.contacts = without(snap.contacts, func(c huesdk.Contact) bool { return owned(c.Owner) })
		snap.buttons = without(snap.buttons, func(b huesdk.Button) bool { return owned(b.Owner) })
		snap.tampers = without(snap.tampers, func(t huesdk.Tamper) bool { return owned(t.Owner) })
	}
}

// without returns a new slice holding every item drop rejects. It never
// reuses items' backing array, since pages may still hold the old slice.
func without[T any](items []T, drop func(T) bool) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if !drop(it) {
			out = append(out, it)
		}
	}
	return out
}
