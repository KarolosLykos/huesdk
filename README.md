# huesdk

[![Go Reference](https://pkg.go.dev/badge/github.com/karoloslykos/huesdk.svg)](https://pkg.go.dev/github.com/karoloslykos/huesdk)
[![CI](https://github.com/karoloslykos/huesdk/actions/workflows/ci.yml/badge.svg)](https://github.com/karoloslykos/huesdk/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A Go client library for the [Philips Hue API v2](https://developers.meethue.com/develop/hue-api-v2/) (CLIP v2).

It currently covers locating a bridge, registering an application via the
link-button flow, reading bridge and light information, updating lights
(on/off, brightness, color), full CRUD on zones, rooms, scenes, and
smart scenes (recurring weekly schedules), reading/updating/deleting
devices, reading/updating a broad range of sensors (motion, temperature,
light level, contact, button, tamper, bell button, rotary dial, camera
motion, and their grouped/aggregate variants), controlling a whole room
or zone at once via grouped lights, geofence-based presence clients,
network/device diagnostics and configuration (Zigbee/Wi-Fi connectivity,
battery status, firmware update state, bridge geolocation, switch and
power-output modes), Hue Secure motion-area configuration, automations
(behavior scripts and instances), smart-home bridging status (HomeKit,
Matter), real-time Entertainment streaming (DTLS/UDP, for effects
synced to a screen, game, or music), and the CLIP v2 eventstream (a
live feed of resource changes via server-sent events, for detecting
changes made outside your application without polling). All 45 CLIP v2
resource types have
at least List/Get. See [Roadmap](#roadmap--non-goals) and
[API_STATUS.md](API_STATUS.md) for a full breakdown of what's implemented
and tested.

## Install

```sh
go get github.com/karoloslykos/huesdk
```

## Quick Start

```go
ctx := context.Background()

bridges, err := huesdk.DiscoverCloud(ctx)
if err != nil || len(bridges) == 0 {
	log.Fatal("no bridge found")
}

client := huesdk.New(bridges[0].IP)

// Press the physical link button on the bridge before calling Register.
result, err := client.Register(ctx, "my-app", "my-laptop")
if err != nil {
	log.Fatal(err)
}
fmt.Println("application key:", result.Username) // save this — it doesn't expire

lights, err := client.GetLights(ctx)
if err != nil {
	log.Fatal(err)
}
for _, l := range lights {
	fmt.Println(l.Metadata.Name, l.On.On)
}
```

See [Examples](#examples) for a complete, runnable version of this flow,
and more.

## huectl: the command-line client

[`cmd/huectl`](cmd/huectl) is a full CLI built on this library — `huectl
login` once (discovery + link-button registration, or `--addr`/`--key`
for an already-known bridge), then every one of the 45 CLIP v2 resource
types is a subcommand: `huectl light list`, `huectl room create --name
Kitchen`, `huectl entertainment-configuration stream <id>`, and so on.

```sh
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
huectl login
huectl light list
```

It's a separate Go module (its own `go.mod`, depending on this one via a
local `replace` during development) specifically so Cobra and its
dependencies never show up in `go.sum` for anyone who just `go get`s
huesdk as a library. See [`cmd/huectl/README.md`](cmd/huectl/README.md)
for the full command reference, connection precedence, and output
formats.

## huetui: the terminal UI

[`cmd/huetui`](cmd/huetui) is a small [Bubble
Tea](https://github.com/charmbracelet/bubbletea) app built on this
library: it logs into a bridge the same way `huectl login` does
(discovery + link-button registration, saved for next time), then opens
a live dashboard (kept current by the bridge's eventstream) covering
nearly every resource type huesdk supports: lights, rooms, zones, scenes,
devices and their settings, sensors, smart scenes and automations,
entertainment areas, Hue Secure motion areas, and the bridge's own
system settings, with create, edit, and delete wherever the API allows
it, all without leaving the keyboard.

```sh
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
huetui
```

Like `huectl`, it's its own Go module for the same reason — Bubble Tea,
Bubbles, and Lip Gloss stay out of `go.sum` for library-only consumers.
See [`cmd/huetui/README.md`](cmd/huetui/README.md) for keybindings and
details.

## Examples

Runnable example programs demonstrating huesdk as a *library* (as
opposed to huectl and huetui, above, which are full applications) live
under `examples/library/`. Each one is small and focused on one thing:

- [`discovery`](examples/library/discovery) — the three ways to locate a
  bridge (mDNS, cloud, manual IP) and the link-button registration flow.
- [`connect-with-key`](examples/library/connect-with-key) — connecting
  with an already-known bridge address and application key, the pattern
  a real application uses on every run after the first.
- [`turn-on-light`](examples/library/turn-on-light) — the smallest
  possible light control.
- [`bridge-info`](examples/library/bridge-info) — reading bridge details
  and a quick inventory of lights/rooms/zones/devices.
- [`create-room`](examples/library/create-room) — creating a room and
  assigning a device to it.
- [`entertainment-streaming`](examples/library/entertainment-streaming) —
  the full, more advanced real-time Entertainment streaming flow: create
  a configuration, start a session, open the DTLS connection, and stream
  color frames, with cleanup handling.
- [`eventstream`](examples/library/eventstream) — subscribing to the
  bridge's live feed of resource changes and printing them as they
  happen, instead of polling.

All but `discovery` expect `HUE_BRIDGE_ADDR` and `HUE_APP_KEY` already
set in the environment — run `discovery` once first if you don't have
those yet.

## Finding Your Bridge

The library supports all three bridge-location methods documented by
Philips Hue.

### Option 1: mDNS (local network)

```go
bridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second)
```

Browses the local network for a bridge advertising itself over
mDNS/Bonjour. Fast and doesn't require internet access, but depends on
multicast UDP reaching the bridge — some VPNs, VLANs, and cloud/CI
environments block this.

### Option 2: Cloud discovery (discovery.meethue.com)

```go
bridges, err := huesdk.DiscoverCloud(ctx)
```

Queries Philips Hue's public discovery endpoint, which knows the internal
IP of any bridge that has phoned home from your network. Requires
internet access and only finds bridges already registered with the Hue
cloud service.

### Option 3: Manual IP address

```go
client := huesdk.New("192.168.1.10")
```

Skips discovery entirely. Most reliable option if you already know the
bridge's address (e.g. from your router's DHCP client list), and the only
option that works fully offline.

## Authentication (Link Button Flow)

Every Hue bridge requires proof of physical access before it will hand out
an application key: press the button on top of the bridge, then register
within about 30 seconds.

```go
// Press the link button first, then:
result, err := client.Register(ctx, "my-app", "my-laptop")
if err != nil {
	log.Fatal(err)
}
// result.Username is the application key — store it and reuse it;
// it does not expire. client is already configured to use it.
```

`Register` polls the bridge (default: every 1s, up to 60s) so you have a
window to press the button after starting the call. Override the timing
with `huesdk.WithRegisterTimeout` and `huesdk.WithRegisterInterval`:

```go
result, err := client.Register(ctx, "my-app", "my-laptop",
	huesdk.WithRegisterTimeout(2*time.Minute),
	huesdk.WithRegisterInterval(2*time.Second),
)
```

For full control over polling (e.g. custom backoff, progress reporting),
call `huesdk.RegisterOnce` directly and check `huesdk.IsLinkButtonNotPressed`
on the returned error to decide whether to retry.

Once you have an application key, reuse it across runs instead of
re-registering:

```go
client := huesdk.New(bridgeIP, huesdk.WithApplicationKey(savedKey))
```

## Fetching Bridge and Light Information

```go
bridges, err := client.GetBridges(ctx)
bridge, err := client.GetBridge(ctx, bridges[0].ID)

lights, err := client.GetLights(ctx)
light, err := client.GetLight(ctx, lights[0].ID)
```

## Updating Lights

`UpdateLight` sends a partial update — only the fields you set are sent to
the bridge, so unrelated light properties are left untouched:

```go
// Turn a light on and set its brightness.
_, err := client.UpdateLight(ctx, light.ID, huesdk.LightUpdate{
	On:      &huesdk.OnState{On: true},
	Dimming: &huesdk.Dimming{Brightness: 80},
})

// Set a warm-white color temperature (mirek: lower = cooler, higher = warmer).
_, err = client.UpdateLight(ctx, light.ID, huesdk.LightUpdate{
	ColorTemperature: &huesdk.LightColorTemperatureUpdate{Mirek: 366},
})
```

## Managing Zones

Zones group lights and other services together (e.g. "Living Room",
"TV Zone") independently of physical rooms:

```go
zones, err := client.GetZones(ctx)
zone, err := client.GetZone(ctx, zones[0].ID)

ref, err := client.CreateZone(ctx, huesdk.ZoneCreate{
	Children: []huesdk.ResourceRef{{RID: light.ID, RType: "light"}},
	Metadata: huesdk.Metadata{Name: "TV Zone", Archetype: "tv"},
})

_, err = client.UpdateZone(ctx, ref.RID, huesdk.ZoneUpdate{
	Metadata: &huesdk.Metadata{Name: "Media Room"},
})

_, err = client.DeleteZone(ctx, ref.RID)
```

## Managing Rooms

Rooms group devices by physical space (e.g. "Kitchen"); unlike zones,
each device belongs to at most one room. The API shape is identical to
zones:

```go
rooms, err := client.GetRooms(ctx)
room, err := client.GetRoom(ctx, rooms[0].ID)

ref, err := client.CreateRoom(ctx, huesdk.RoomCreate{
	Children: []huesdk.ResourceRef{{RID: device.ID, RType: "device"}},
	Metadata: huesdk.Metadata{Name: "Kitchen", Archetype: "kitchen"},
})

_, err = client.UpdateRoom(ctx, ref.RID, huesdk.RoomUpdate{
	Metadata: &huesdk.Metadata{Name: "Dining Room"},
})

_, err = client.DeleteRoom(ctx, ref.RID)
```

## Managing Devices

Devices are physical hardware (a bulb, the bridge itself, a sensor); a
device exposes one or more services (e.g. a `light` service) via its
`Services` field:

```go
devices, err := client.GetDevices(ctx)
device, err := client.GetDevice(ctx, devices[0].ID)

_, err = client.UpdateDevice(ctx, device.ID, huesdk.DeviceUpdate{
	Metadata: &huesdk.DeviceMetadataUpdate{Name: "New Name"},
})

// Deregisters the device from the bridge; does not factory-reset it.
_, err = client.DeleteDevice(ctx, device.ID)
```

## Managing Scenes

A scene stores a light state (on/off, brightness, color) per target and
recalls them together:

```go
scenes, err := client.GetScenes(ctx)

ref, err := client.CreateScene(ctx, huesdk.SceneCreate{
	Actions: []huesdk.SceneAction{{
		Target: huesdk.ResourceRef{RID: light.ID, RType: "light"},
		Action: huesdk.SceneActionState{
			On:      &huesdk.OnState{On: true},
			Dimming: &huesdk.Dimming{Brightness: 40},
		},
	}},
	Metadata: huesdk.SceneMetadata{Name: "Relax"},
	Group:    huesdk.ResourceRef{RID: room.ID, RType: "room"},
})

// Activate the scene, applying its stored states to the target lights.
_, err = client.RecallScene(ctx, ref.RID, huesdk.SceneRecall{Action: "active"})

_, err = client.DeleteScene(ctx, ref.RID)
```

## Managing Smart Scenes

A smart scene automatically recalls different scenes on a weekly
schedule (e.g. a "wake up" scene on weekday mornings):

```go
ref, err := client.CreateSmartScene(ctx, huesdk.SmartSceneCreate{
	Metadata: huesdk.SceneMetadata{Name: "Weekday Routine"},
	Group:    huesdk.ResourceRef{RID: room.ID, RType: "room"},
	WeekTimeslots: []huesdk.SmartSceneDayTimeslots{{
		Timeslots: []huesdk.SmartSceneTimeslot{{
			StartTime: huesdk.SmartSceneTimePoint{
				Kind: "time",
				Time: &huesdk.SmartSceneClockTime{Hour: 7, Minute: 0},
			},
			Target: huesdk.ResourceRef{RID: wakeUpScene.ID, RType: "scene"},
		}},
		Recurrence: []string{"monday", "tuesday", "wednesday", "thursday", "friday"},
	}},
})

// Turn the weekly schedule on or off.
_, err = client.RecallSmartScene(ctx, ref.RID, huesdk.SmartSceneRecall{Action: "activate"})

_, err = client.DeleteSmartScene(ctx, ref.RID)
```

## Managing Grouped Lights

Every room and zone exposes a `grouped_light` service (listed in its
`Services` field) that controls all of its lights as one — turn a whole
room on/off or dim it in a single request instead of looping over
individual lights:

```go
for _, svc := range room.Services {
	if svc.RType != "grouped_light" {
		continue
	}
	_, err := client.UpdateGroupedLight(ctx, svc.RID, huesdk.GroupedLightUpdate{
		On:      &huesdk.OnState{On: true},
		Dimming: &huesdk.Dimming{Brightness: 100},
	})
}
```

## Reading Sensors

The Hue Motion Sensor exposes `motion`, `temperature`, and `light_level`
as separate services on one physical device; contact sensors, buttons,
bell buttons, rotary dials, camera motion (Hue Secure), and tamper
reports are their own resource types. Most of these are read-only in
practice — their only mutable field toggles whether the sensor is active:

```go
motionSensors, err := client.GetMotionSensors(ctx)
temperatureSensors, err := client.GetTemperatureSensors(ctx)
lightLevelSensors, err := client.GetLightLevelSensors(ctx)
contactSensors, err := client.GetContactSensors(ctx)
buttons, err := client.GetButtons(ctx)
bellButtons, err := client.GetBellButtons(ctx)
rotaries, err := client.GetRelativeRotaries(ctx)
tampers, err := client.GetTampers(ctx)
cameraMotionSensors, err := client.GetCameraMotions(ctx)

// Disable a sensor without removing it.
disabled := false
_, err = client.UpdateTemperatureSensor(ctx, temperatureSensors[0].ID, huesdk.EnabledUpdate{
	Enabled: &disabled,
})
```

`bell_button`, `relative_rotary`, and `tamper` have no mutable state at
all (their PUT body accepts no real fields), so only Get/List are
implemented for them.

A `service_group` aggregates several same-type sensors (e.g. multiple
motion sensors in one area) into a `grouped_motion` or
`grouped_light_level` service, reporting and toggling them together:

```go
groupedMotion, err := client.GetGroupedMotions(ctx)
groupedLightLevels, err := client.GetGroupedLightLevels(ctx)
```

## Entertainment Configurations

An `entertainment_configuration` maps light positions in 3D space to
streaming channels, for effects synced to a screen, game, or music.
huesdk implements the full flow: the REST resource, the start/stop
handshake, and the real-time DTLS/UDP streaming connection itself.

```go
// Service must reference the light's "entertainment" resource, not the
// light resource itself — find it by matching Owner.RID (the owning
// device) between GetLights and GetEntertainments; only devices with a
// renderer-capable entertainment resource support streaming.
ref, err := client.CreateEntertainmentConfiguration(ctx, huesdk.EntertainmentConfigurationCreate{
	Metadata:          huesdk.EntertainmentMetadata{Name: "Living Room TV"},
	ConfigurationType: "screen",
	Locations: huesdk.EntertainmentLocations{
		ServiceLocations: []huesdk.EntertainmentServiceLocation{{
			Service:   huesdk.ResourceRef{RID: entertainment.ID, RType: "entertainment"},
			Positions: []huesdk.Position{{X: 0, Y: 1, Z: 0}},
		}},
	},
})
```

### Streaming

```go
// 1. Tell the bridge a client is about to stream, and wait for it to
//    report the configuration as active.
_, err = client.StartEntertainmentStream(ctx, ref.RID)
for {
	config, err := client.GetEntertainmentConfiguration(ctx, ref.RID)
	if err != nil || config.Status == "active" {
		break
	}
	time.Sleep(100 * time.Millisecond)
}

// 2. Open the DTLS session. clientKey is the RegistrationResult.ClientKey
//    from Register — save it alongside the application key; the bridge
//    cannot re-issue a lost one.
stream, err := client.DialEntertainmentStream(ctx, clientKey)
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

// 3. Stream frames continuously (50-60Hz recommended) for as long as
//    you're playing effects. The bridge times out the session after 10s
//    of no frames, and UDP delivery isn't guaranteed, so repeating
//    unchanged frames is normal, not wasteful.
ticker := time.NewTicker(20 * time.Millisecond)
defer ticker.Stop()
for range ticker.C {
	err := stream.Send(ref.RID, huesdk.EntertainmentColorSpaceRGB, []huesdk.EntertainmentChannelColor{
		{ChannelID: 0, C1: 0xffff, C2: 0x0000, C3: 0x0000}, // channel 0: red
	})
	if err != nil {
		log.Println(err)
		break
	}
}

// 4. Clean up.
stream.Close()
_, err = client.StopEntertainmentStream(ctx, ref.RID)
```

huesdk does not implement anything above the raw streaming
transport — no effect rendering, easing, or spatial mapping engine (that's
what the official EDK's effect engine is for). See
[API_STATUS.md](API_STATUS.md#entertainment-streaming) for protocol
details and what's deliberately out of scope (e.g. context cancellation
mid-handshake).

See [`examples/library/entertainment-streaming`](examples/library/entertainment-streaming)
for a complete, runnable version of this flow: finding entertainment-capable
lights, and streaming a color pulse around the hue wheel until Ctrl+C,
which restores each light's pre-stream state and deletes the
entertainment_configuration it created. A hard kill (SIGKILL, or many
debuggers' "stop" button) can't be caught by any Go program and skips
that cleanup — recover with
`go run ./examples/library/entertainment-streaming -cleanup [bridge-ip]`.

## Eventstream (Push Updates)

`Client.Events` subscribes to the bridge's live feed of resource changes
(CLIP v2's `/eventstream/clip/v2`, server-sent events) instead of polling
`GetLights` etc. on a timer. It reconnects automatically on disconnect:

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

events, errs := client.Events(ctx)
for {
	select {
	case ev := <-events:
		for _, res := range ev.Data {
			if res.RType != "light" {
				continue
			}
			var delta huesdk.LightEvent
			if err := res.Decode(&delta); err != nil {
				continue
			}
			if delta.On != nil {
				fmt.Printf("light %s turned %v\n", res.ID, delta.On.On)
			}
		}
	case err := <-errs:
		fmt.Println("eventstream disconnected, reconnecting:", err)
	case <-ctx.Done():
		return
	}
}
```

Each resource delta (`ResourceEvent`) is sparse — it only carries the
fields that actually changed, which is why `LightEvent`/`GroupedLightEvent`
(the two typed decode targets provided so far) use pointer fields
throughout, mirroring `LightUpdate`'s own "nil = not present" convention.
Any other resource type's delta is still reachable via `ResourceEvent.Raw`.
See [API_STATUS.md](API_STATUS.md#eventstream-push-updates) for what's
been verified live against a real bridge versus not yet exercised (event
replay after a disconnect, and `add`/`delete`/`error` event types).

## Hue Secure Motion Areas

A `motion_area_configuration` groups one or more cameras (`Participants`)
into a named zone, which then reports combined motion as a
`security_area_motion` or `convenience_area_motion` service:

```go
candidates, err := client.GetMotionAreaCandidates(ctx) // eligible cameras

ref, err := client.CreateMotionAreaConfiguration(ctx, huesdk.MotionAreaConfigurationCreate{
	Name:  "Front Yard",
	Group: huesdk.ResourceRef{RID: zone.ID, RType: "zone"},
	Participants: []huesdk.MotionAreaParticipantRef{
		{Resource: huesdk.ResourceRef{RID: candidates[0].ID, RType: "device"}},
	},
})

areas, err := client.GetSecurityAreaMotions(ctx)
```

`MotionAreaCandidate.Capabilities`/`.Characteristics` are `[]json.RawMessage`,
not typed structs — the official API reference never documents their
item field shapes (see [API_STATUS.md](API_STATUS.md) for details), so
huesdk passes them through unparsed rather than guessing.

## Network and Device Diagnostics

Connectivity, power, and firmware status are read-only; a few
device-configuration resources support Update:

```go
devicePowers, err := client.GetDevicePowers(ctx)           // battery level/state
zigbeeLinks, err := client.GetZigbeeConnectivities(ctx)     // Zigbee mesh health
wifi, err := client.GetWifiConnectivities(ctx)              // bridge Wi-Fi status
updates, err := client.GetDeviceSoftwareUpdates(ctx)        // pending firmware updates

// Put the bridge into Zigbee commissioning mode to pair a new device.
_, err = client.SearchForZigbeeDevices(ctx, discovery.ID, huesdk.ZigbeeDeviceSearchAction{
	ActionType: "search",
})

// Set the bridge's location, used for sunset-based automations.
_, err = client.UpdateGeolocation(ctx, geo.ID, huesdk.GeolocationUpdate{
	Latitude: 52.37, Longitude: 4.895,
})

// Change a Hue Wall Switch Module's button layout, or a smart plug's
// power-output behavior.
_, err = client.UpdateSwitchInputConfiguration(ctx, switchConfig.ID, huesdk.SwitchInputConfigurationUpdate{
	SwitchMode: &huesdk.SwitchModeUpdate{Mode: "switch_single_rocker"},
})
_, err = client.UpdatePowerOutputConfiguration(ctx, powerConfig.ID, huesdk.PowerOutputConfigurationUpdate{
	OutputMode: &huesdk.PowerOutputModeUpdate{Mode: "always_on"},
})
```

## Geofence Clients

A `geofence_client` registers a device (e.g. a phone) for presence-based
automation:

```go
ref, err := client.CreateGeofenceClient(ctx, huesdk.GeofenceClientCreate{Name: "My Phone"})

isAtHome := true
_, err = client.UpdateGeofenceClient(ctx, ref.RID, huesdk.GeofenceClientUpdate{IsAtHome: &isAtHome})

_, err = client.DeleteGeofenceClient(ctx, ref.RID)
```

## Automations

A `behavior_instance` is a configured automation running one of the
bridge's built-in `behavior_script`s (e.g. wake-up routines). Each
script defines its own `configuration`/`state` shape, so those fields
are passed through as raw JSON:

```go
scripts, err := client.GetBehaviorScripts(ctx)

ref, err := client.CreateBehaviorInstance(ctx, huesdk.BehaviorInstanceCreate{
	ScriptID:      scripts[0].ID,
	Enabled:       true,
	Configuration: json.RawMessage(`{"wake_time":"07:00"}`),
})

enabled := false
_, err = client.UpdateBehaviorInstance(ctx, ref.RID, huesdk.BehaviorInstanceUpdate{Enabled: &enabled})

_, err = client.DeleteBehaviorInstance(ctx, ref.RID)
```

## Smart-Home Bridging

Check HomeKit/Matter pairing status, or reset them to re-pair:

```go
homekits, err := client.GetHomekits(ctx)
_, err = client.ResetHomekit(ctx, homekits[0].ID)

matters, err := client.GetMatters(ctx)
fabrics, err := client.GetMatterFabrics(ctx) // paired ecosystems, e.g. Apple Home
_, err = client.DeleteMatterFabric(ctx, fabrics[0].ID) // unpair one
```

## Security

By default, `Client` skips TLS certificate verification for requests to
the bridge's local HTTPS endpoint. Hue bridges present a certificate that
does not validate against their LAN IP address under normal Go TLS
verification, so most Hue client libraries treat this as an accepted
tradeoff for a LAN-local device you already trust.

If you need stricter verification (e.g. pinning the bridge's certificate),
supply your own `*http.Client` via `huesdk.WithHTTPClient`:

```go
client := huesdk.New(bridgeIP, huesdk.WithHTTPClient(myVerifyingClient))
```

`DiscoverCloud` always uses full TLS verification, since
`discovery.meethue.com` is backed by a normal publicly-trusted certificate.

## Error Handling

Bridge-reported errors are returned as `*huesdk.APIError`, which you can
match with `errors.As`:

```go
_, err := client.GetLight(ctx, "missing-id")
if errors.Is(err, huesdk.ErrNotFound) {
	// no such resource
}

var apiErr *huesdk.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Description)
}
```

During registration, use `huesdk.IsLinkButtonNotPressed(err)` to detect
the specific "please press the link button" error.

## Roadmap / Non-Goals

This library supports all 45 CLIP v2 resource types with at least
List/Get, covering lighting, grouping, scenes, sensors (including Hue
Secure area-motion), devices, network/diagnostic resources,
entertainment configuration and real-time streaming, automations, and
Matter/HomeKit bridging status. See [API_STATUS.md](API_STATUS.md) for
the full per-resource, per-operation breakdown. Deliberately out of
scope:

- Light-effect rendering, easing, or spatial-mapping logic on top of the
  raw Entertainment stream — huesdk gives you `Send(channelID, color)` at
  the transport level; sequencing frames into an actual effect (matching
  a screen capture, a game, or music) is your application's job, same as
  the official EDK's effect engine is a separate layer on top of the raw
  API
- Context cancellation mid-DTLS-handshake in `DialEntertainmentStream` —
  `pion/dtls`'s `DialWithOptions` has no context-aware variant as of the
  version this SDK depends on; `ctx` only bounds the `ApplicationID`
  lookup that precedes it
- A handful of `PUT` endpoints (`bridge`, `tamper`, `bell_button`,
  `relative_rotary`, `device_power`, `zgp_connectivity`,
  `wifi_connectivity`, `device_software_update`, `clip`,
  `motion_area_candidate`, `entertainment`) — deliberately skipped,
  their bodies accept no real mutable fields; see
  [API_STATUS.md](API_STATUS.md#implemented) for why

## Testing

```sh
go test ./...
```

mDNS discovery isn't exercised by the default test suite since it requires
real multicast UDP and a responding bridge; `discoverMDNS`'s parsing and
cancellation logic is instead covered with an injected fake query
function. End-to-end tests against a real bridge live behind the
`integration` build tag:

```sh
HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
    go test -tags=integration ./...
```

`HUE_BRIDGE_ADDR` is required for all integration tests. `HUE_APP_KEY` is
required for the tests that read resources; the registration test doesn't
need it but does require pressing the bridge's physical link button when
prompted.

## Contributing

Issues and pull requests are welcome.

## License

[MIT](LICENSE)
