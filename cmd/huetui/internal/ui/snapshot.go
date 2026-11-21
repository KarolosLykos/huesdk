package ui

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/karoloslykos/huesdk"
)

// snapshot is everything the dashboard needs about the bridge's current
// state, fetched together right after login (and on refresh) so every
// tab and detail view works from one consistent view of the world.
type snapshot struct {
	lights        []huesdk.Light
	rooms         []huesdk.Room
	zones         []huesdk.Zone
	scenes        []huesdk.Scene
	groupedLights []huesdk.GroupedLight
	devices       []huesdk.Device

	motions      []huesdk.Motion
	temperatures []huesdk.Temperature
	lightLevels  []huesdk.LightLevel
	contacts     []huesdk.Contact
	buttons      []huesdk.Button
	tampers      []huesdk.Tamper

	// Extras: fetched by fetchExtras, which records a failure per type
	// in unavailable rather than failing the whole snapshot -- see its
	// doc comment.
	cameraMotions        []huesdk.CameraMotion
	groupedMotions       []huesdk.GroupedMotion
	groupedLightLevels   []huesdk.GroupedLightLevel
	bellButtons          []huesdk.BellButton
	relativeRotaries     []huesdk.RelativeRotary
	speakers             []huesdk.Speaker
	switchInputs         []huesdk.SwitchInputConfiguration
	powerOutputs         []huesdk.PowerOutputConfiguration
	zigbeeConns          []huesdk.ZigbeeConnectivity
	behaviorInstances    []huesdk.BehaviorInstance
	behaviorScripts      []huesdk.BehaviorScript
	behaviorFormulas     []huesdk.BehaviorScriptFormula
	smartScenes          []huesdk.SmartScene
	entertainmentConfigs []huesdk.EntertainmentConfiguration
	entertainments       []huesdk.Entertainment
	motionAreas          []huesdk.MotionAreaConfiguration
	motionCandidates     []huesdk.MotionAreaCandidate
	securityAreas        []huesdk.SecurityAreaMotion
	convenienceAreas     []huesdk.ConvenienceAreaMotion
	geolocations         []huesdk.Geolocation
	homekits             []huesdk.Homekit
	matters              []huesdk.Matter
	matterFabrics        []huesdk.MatterFabric
	wifiConns            []huesdk.WifiConnectivity
	zigbeeDiscoveries    []huesdk.ZigbeeDeviceDiscovery
	geofenceClients      []huesdk.GeofenceClient
	serviceGroups        []huesdk.ServiceGroup

	unavailable map[string]error // keyed by CLIP v2 resource type
}

type snapshotLoadedMsg struct{ snap snapshot }

type snapshotErrMsg struct{ err error }

// fetchSnapshotCmd fetches every resource type the dashboard covers. The
// calls are small and the bridge is on the local network, so they're
// made one after another in a single command rather than orchestrated as
// parallel tea.Cmds -- simpler, and fast enough in practice.
func fetchSnapshotCmd(client *huesdk.Client) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()

		lights, err := client.GetLights(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		rooms, err := client.GetRooms(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		zones, err := client.GetZones(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		scenes, err := client.GetScenes(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		groupedLights, err := client.GetGroupedLights(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		devices, err := client.GetDevices(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		motions, err := client.GetMotionSensors(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		temperatures, err := client.GetTemperatureSensors(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		lightLevels, err := client.GetLightLevelSensors(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		contacts, err := client.GetContactSensors(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		buttons, err := client.GetButtons(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}
		tampers, err := client.GetTampers(ctx)
		if err != nil {
			return snapshotErrMsg{err: err}
		}

		snap := snapshot{
			lights:        lights,
			rooms:         rooms,
			zones:         zones,
			scenes:        scenes,
			groupedLights: groupedLights,
			devices:       devices,
			motions:       motions,
			temperatures:  temperatures,
			lightLevels:   lightLevels,
			contacts:      contacts,
			buttons:       buttons,
			tampers:       tampers,
		}
		fetchExtras(ctx, client, &snap)
		return snapshotLoadedMsg{snap: snap}
	}
}

// fetchExtras fetches the resource types huetui added after its core
// set. Unlike the core types, which every bridge has and which fail the
// whole snapshot if they can't be read, these may simply not exist on a
// given bridge or firmware (cameras, Matter, Hue Secure), so a failure
// is recorded in snap.unavailable for that one type and everything else
// carries on.
func fetchExtras(ctx context.Context, client *huesdk.Client, snap *snapshot) {
	snap.unavailable = map[string]error{}
	extra := func(rtype string, fetch func() error) {
		if err := fetch(); err != nil {
			snap.unavailable[rtype] = err
		}
	}

	extra("camera_motion", func() (err error) { snap.cameraMotions, err = client.GetCameraMotions(ctx); return })
	extra("grouped_motion", func() (err error) { snap.groupedMotions, err = client.GetGroupedMotions(ctx); return })
	extra("grouped_light_level", func() (err error) { snap.groupedLightLevels, err = client.GetGroupedLightLevels(ctx); return })
	extra("bell_button", func() (err error) { snap.bellButtons, err = client.GetBellButtons(ctx); return })
	extra("relative_rotary", func() (err error) { snap.relativeRotaries, err = client.GetRelativeRotaries(ctx); return })
	extra("speaker", func() (err error) { snap.speakers, err = client.GetSpeakers(ctx); return })
	extra("switch_input_configuration", func() (err error) {
		snap.switchInputs, err = client.GetSwitchInputConfigurations(ctx)
		return
	})
	extra("power_output_configuration", func() (err error) {
		snap.powerOutputs, err = client.GetPowerOutputConfigurations(ctx)
		return
	})
	extra("behavior_instance", func() (err error) { snap.behaviorInstances, err = client.GetBehaviorInstances(ctx); return })
	extra("behavior_script", func() (err error) { snap.behaviorScripts, err = client.GetBehaviorScripts(ctx); return })
	extra("behavior_script_formula", func() (err error) {
		snap.behaviorFormulas, err = client.GetBehaviorScriptFormulas(ctx)
		return
	})
	extra("smart_scene", func() (err error) { snap.smartScenes, err = client.GetSmartScenes(ctx); return })
	extra("entertainment_configuration", func() (err error) {
		snap.entertainmentConfigs, err = client.GetEntertainmentConfigurations(ctx)
		return
	})
	extra("entertainment", func() (err error) { snap.entertainments, err = client.GetEntertainments(ctx); return })
	extra("motion_area_configuration", func() (err error) {
		snap.motionAreas, err = client.GetMotionAreaConfigurations(ctx)
		return
	})
	extra("motion_area_candidate", func() (err error) {
		snap.motionCandidates, err = client.GetMotionAreaCandidates(ctx)
		return
	})
	extra("security_area_motion", func() (err error) {
		snap.securityAreas, err = client.GetSecurityAreaMotions(ctx)
		return
	})
	extra("convenience_area_motion", func() (err error) {
		snap.convenienceAreas, err = client.GetConvenienceAreaMotions(ctx)
		return
	})
	extra("geolocation", func() (err error) { snap.geolocations, err = client.GetGeolocations(ctx); return })
	extra("homekit", func() (err error) { snap.homekits, err = client.GetHomekits(ctx); return })
	extra("matter", func() (err error) { snap.matters, err = client.GetMatters(ctx); return })
	extra("matter_fabric", func() (err error) { snap.matterFabrics, err = client.GetMatterFabrics(ctx); return })
	extra("wifi_connectivity", func() (err error) { snap.wifiConns, err = client.GetWifiConnectivities(ctx); return })
	extra("zigbee_device_discovery", func() (err error) {
		snap.zigbeeDiscoveries, err = client.GetZigbeeDeviceDiscoveries(ctx)
		return
	})
	extra("geofence_client", func() (err error) { snap.geofenceClients, err = client.GetGeofenceClients(ctx); return })
	extra("service_group", func() (err error) { snap.serviceGroups, err = client.GetServiceGroups(ctx); return })
	extra("zigbee_connectivity", func() (err error) { snap.zigbeeConns, err = client.GetZigbeeConnectivities(ctx); return })
}

// unavailableNote lists which of rtypes couldn't be fetched (see
// fetchExtras), as a one-line note for under a category's table, or ""
// if they all loaded.
func unavailableNote(snap snapshot, rtypes ...string) string {
	var missing []string
	for _, t := range rtypes {
		if _, ok := snap.unavailable[t]; ok {
			missing = append(missing, strings.ReplaceAll(t, "_", " "))
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "couldn't load from this bridge: " + strings.Join(missing, ", ")
}

// -- membership: joining lights to the rooms/zones they belong to --
//
// A Light's Owner is the ResourceRef of the device it belongs to, which
// is also what Room/Zone.Children lists (as RType "device") -- so a
// light's room/zone membership is found via its owning device ID. The
// same deviceRoom map serves the Devices tab directly, keyed by each
// device's own ID.

// deviceRoom maps a device ID to the room it belongs to (at most one,
// per the CLIP v2 API itself -- see Room's doc comment).
func deviceRoom(rooms []huesdk.Room) map[string]string {
	m := make(map[string]string)
	for _, r := range rooms {
		for _, child := range r.Children {
			if child.RType == "device" {
				m[child.RID] = r.ID
			}
		}
	}
	return m
}

// deviceZones maps a device ID to every zone it belongs to (zero or
// more -- unlike rooms, zone membership is many-to-many).
func deviceZones(zones []huesdk.Zone) map[string][]string {
	m := make(map[string][]string)
	for _, z := range zones {
		for _, child := range z.Children {
			if child.RType == "device" {
				m[child.RID] = append(m[child.RID], z.ID)
			}
		}
	}
	return m
}

// roomLights groups lights by the room they belong to, keyed by room ID.
// Lights whose device isn't in any room are omitted; see unassignedLights.
func roomLights(lights []huesdk.Light, byDevice map[string]string) map[string][]huesdk.Light {
	out := make(map[string][]huesdk.Light)
	for _, l := range lights {
		if roomID, ok := byDevice[l.Owner.RID]; ok {
			out[roomID] = append(out[roomID], l)
		}
	}
	return out
}

// zoneLights groups lights by every zone they belong to, keyed by zone ID.
func zoneLights(lights []huesdk.Light, byDevice map[string][]string) map[string][]huesdk.Light {
	out := make(map[string][]huesdk.Light)
	for _, l := range lights {
		for _, zoneID := range byDevice[l.Owner.RID] {
			out[zoneID] = append(out[zoneID], l)
		}
	}
	return out
}

// unassignedLights returns the lights whose device isn't a member of any
// room -- candidates for the room-create flow, and shown with no room
// name in the Lights tab.
func unassignedLights(lights []huesdk.Light, byDevice map[string]string) []huesdk.Light {
	var out []huesdk.Light
	for _, l := range lights {
		if _, ok := byDevice[l.Owner.RID]; !ok {
			out = append(out, l)
		}
	}
	return out
}

// groupedLightFor returns the grouped_light reporting aggregate state for
// the room/zone with the given ID (matched via GroupedLight.Owner, which
// points back at the room/zone/bridge_home that exposes it), and whether
// one was found.
func groupedLightFor(groupedLights []huesdk.GroupedLight, ownerID string) (huesdk.GroupedLight, bool) {
	for _, gl := range groupedLights {
		if gl.Owner.RID == ownerID {
			return gl, true
		}
	}
	return huesdk.GroupedLight{}, false
}
