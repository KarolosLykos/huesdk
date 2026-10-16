# API Implementation Status

This tracks how much of the Philips Hue API v2 (CLIP v2) `huesdk` currently
covers, and how well the existing code is tested. It's maintained by hand
alongside the code — update it in the same commit/PR that changes API
surface.

_Last updated: 2026-09-18. Resource inventory and operation data verified
live against the authenticated official reference at
[developers.meethue.com/develop/hue-api-v2/api-reference/](https://developers.meethue.com/develop/hue-api-v2/api-reference/)
(requires a Hue developer account login — not fetchable by an unauthenticated
tool). This superseded and corrected several gaps in the community
[openhue-api](https://github.com/openhue/openhue-api) spec originally used
to build this doc; see [Sourcing](#sourcing) below for what changed._

## Summary

| Metric | Status |
|---|---|
| Bridge discovery methods | 3 / 3 (100%) — mDNS, cloud, manual IP |
| Authentication | Link-button flow implemented (100%) |
| CLIP v2 resource types with any support | 45 / 45 (100%) — every CLIP v2 resource type has at least List/Get; see [Implemented](#implemented) |
| Unit test coverage (core package, `go test -cover`) | 84.5% of statements |
| Unit tests | 287 |
| Integration tests (require a real bridge, `-tags=integration`) | 6 top-level, plus 41 read-only per-resource subtests under `TestIntegration_AllResources` (see [Resources](#implemented)) |

### Operation coverage (List / Get / Create / Update / Delete)

CLIP v2 doesn't use PATCH anywhere — partial updates go through PUT (Update
below) on every resource that supports mutation. Counts are per the full
45-resource spec (see [Full operation matrix](#full-operation-matrix) —
now empty, kept as a placeholder section in case future Hue API additions
need triaging the same way):

| Operation | Supported by the Hue API | Implemented in huesdk |
|---|---|---|
| List (`GET` collection) | 45 / 45 (100%) | 45 / 45 (100%) |
| Get (`GET` by ID) | 45 / 45 (100%) | 45 / 45 (100%) |
| Create (`POST`) | 10 / 45 (~22%) — `behavior_instance`, `behavior_script_formula`, `entertainment_configuration`, `geofence_client`, `motion_area_configuration`, `room`, `scene`, `service_group`, `smart_scene`, `zone` | 10 / 10 (100%) |
| Update (`PUT`) | 41 / 45 (~91%) — all except `bridge_home`, `behavior_script`, `behavior_script_formula`, `matter_fabric` | 30 / 41 (~73%) — see the Implemented table below |
| Delete (`DELETE`) | 12 / 45 (~27%) — `behavior_instance`, `behavior_script_formula`, `device`, `entertainment_configuration`, `geofence_client`, `matter_fabric`, `motion_area_configuration`, `room`, `scene`, `service_group`, `smart_scene`, `zone` | 12 / 12 (100%) |
| **Total operations** | **153** | **142 (~92.8%)** |

That 153 is every (resource, verb) pair the real API exposes, e.g. `light`
contributes List+Get+Update (3) but not Create/Delete since individual
lights are physical devices you can't create or delete over the API. Every
one of the 45 resource types now has List, Get, Create (where the API
supports it), and Delete (where the API supports it) — List, Get, Create,
and Delete are each at 100%. The only gap is Update, at 30/41 (~73%):
`bridge`, `tamper`, `bell_button`, `relative_rotary`, `device_power`,
`zgp_connectivity`, `wifi_connectivity`, `device_software_update`, `clip`,
`motion_area_candidate`, and `entertainment` each have no `UpdateXxx`
method, but only because the official reference confirms their PUT bodies
accept no real mutable fields — not because they're unimplemented (see the
`[^content-free-put]` and `[^bridge-put]` footnotes below). The remaining
11 update-capable-but-skipped resources are the entire 11-operation gap
between 142 and 153.

`light`'s collection endpoint (`PUT /clip/v2/resource/light`, no ID) is
the one resource with a genuine bulk-update capability — a single request
can update multiple lights by sending an array of `{id, ...fields}`
objects. This is a distinct capability from the per-ID `UpdateLight`
huesdk already implements, is not yet exposed by this SDK, and is not
separately counted in the 153 total (it's modeled as part of `light`'s one
Update slot, not a 6th operation, to keep the per-resource column count
uniform across all 45 resources).

## Connectivity & Authentication

| Capability | Go API | CLIP v2 / bridge endpoint | Unit tested | Integration tested |
|---|---|---|---|---|
| mDNS discovery | `DiscoverMDNS` | `_hue._tcp` mDNS service | ✅ (`discovery_mdns_test.go`, injected fake query) | ✅ (`TestIntegration_DiscoverMDNS`) |
| Cloud discovery | `DiscoverCloud` | `GET https://discovery.meethue.com` | ✅ (`discovery_cloud_test.go`) | ✅ (`TestIntegration_DiscoverCloud`) |
| Manual IP | `New(addr)` | n/a (no network call) | ✅ (`client_test.go`) | n/a |
| Registration (single attempt) | `RegisterOnce` | `POST /api` | ✅ (`auth_test.go`) | — (covered via `Register`) |
| Registration (poll until link button pressed) | `Register`, `(*Client).Register` | `POST /api` | ✅ (`auth_test.go`) | ✅ (`TestIntegration_Register`, requires pressing the physical button) |

## Resources

### Implemented

| Resource | List | Get | Create | Update | Delete | Unit tested | Integration tested |
|---|---|---|---|---|---|---|---|
| `bridge` | ✅ `GetBridges` | ✅ `GetBridge` | — | deliberately skipped[^bridge-put] | — | ✅ `bridge_test.go` | ✅ `TestIntegration_GetBridges` |
| `light` | ✅ `GetLights` | ✅ `GetLight` | — | ✅ `UpdateLight` (on, dimming, color, color temperature; per-ID only, not the collection's bulk-update variant[^light-bulk-put]) | — | ✅ `light_test.go` | ✅ `TestIntegration_GetLights` |
| `zone` | ✅ `GetZones` | ✅ `GetZone` | ✅ `CreateZone` | ✅ `UpdateZone` | ✅ `DeleteZone` | ✅ `zone_test.go` | ✅ `TestIntegration_AllResources/Zones` |
| `device` | ✅ `GetDevices` | ✅ `GetDevice` | — | ✅ `UpdateDevice` (metadata, identify) | ✅ `DeleteDevice` | ✅ `device_test.go` | ✅ `TestIntegration_AllResources/Devices` |
| `room` | ✅ `GetRooms` | ✅ `GetRoom` | ✅ `CreateRoom` | ✅ `UpdateRoom` | ✅ `DeleteRoom` | ✅ `room_test.go` | ✅ `TestIntegration_AllResources/Rooms` |
| `motion` | ✅ `GetMotionSensors` | ✅ `GetMotionSensor` | — | ✅ `UpdateMotionSensor` (enabled, sensitivity) | — | ✅ `motion_test.go` | ✅ `TestIntegration_AllResources/MotionSensors` |
| `temperature` | ✅ `GetTemperatureSensors` | ✅ `GetTemperatureSensor` | — | ✅ `UpdateTemperatureSensor` (enabled) | — | ✅ `temperature_test.go` | ✅ `TestIntegration_AllResources/TemperatureSensors` |
| `light_level` | ✅ `GetLightLevelSensors` | ✅ `GetLightLevelSensor` | — | ✅ `UpdateLightLevelSensor` (enabled) | — | ✅ `light_level_test.go` | ✅ `TestIntegration_AllResources/LightLevelSensors` |
| `contact` | ✅ `GetContactSensors` | ✅ `GetContactSensor` | — | ✅ `UpdateContactSensor` (enabled) | — | ✅ `contact_test.go` | ✅ `TestIntegration_AllResources/ContactSensors` |
| `button` | ✅ `GetButtons` | ✅ `GetButton` | — | ✅ `UpdateButton` (control ID, repeat interval) | — | ✅ `button_test.go` | ✅ `TestIntegration_AllResources/Buttons` |
| `scene` | ✅ `GetScenes` | ✅ `GetScene` | ✅ `CreateScene` | ✅ `UpdateScene`, `RecallScene` (activates the scene) | ✅ `DeleteScene` | ✅ `scene_test.go` | ✅ `TestIntegration_AllResources/Scenes` |
| `grouped_light` | ✅ `GetGroupedLights` | ✅ `GetGroupedLight` | — | ✅ `UpdateGroupedLight` (on, dimming, color, color temperature) | — | ✅ `grouped_light_test.go` | ✅ `TestIntegration_AllResources/GroupedLights` |
| `bridge_home` | ✅ `GetBridgeHomes` | ✅ `GetBridgeHome` | — | — | — | ✅ `bridge_home_test.go` | ✅ `TestIntegration_AllResources/BridgeHomes` |
| `service_group` | ✅ `GetServiceGroups` | ✅ `GetServiceGroup` | ✅ `CreateServiceGroup` | ✅ `UpdateServiceGroup` | ✅ `DeleteServiceGroup` | ✅ `service_group_test.go` | ✅ `TestIntegration_AllResources/ServiceGroups` |
| `smart_scene` | ✅ `GetSmartScenes` | ✅ `GetSmartScene` | ✅ `CreateSmartScene` | ✅ `UpdateSmartScene`, `RecallSmartScene` (activates/deactivates the schedule) | ✅ `DeleteSmartScene` | ✅ `smart_scene_test.go` | ✅ `TestIntegration_AllResources/SmartScenes` |
| `tamper` | ✅ `GetTampers` | ✅ `GetTamper` | — | deliberately skipped[^content-free-put] | — | ✅ `tamper_test.go` | ✅ `TestIntegration_AllResources/Tampers` |
| `bell_button` | ✅ `GetBellButtons` | ✅ `GetBellButton` | — | deliberately skipped[^content-free-put] | — | ✅ `bell_button_test.go` | ✅ `TestIntegration_AllResources/BellButtons` |
| `relative_rotary` | ✅ `GetRelativeRotaries` | ✅ `GetRelativeRotary` | — | deliberately skipped[^content-free-put] | — | ✅ `relative_rotary_test.go` | ✅ `TestIntegration_AllResources/RelativeRotaries` |
| `grouped_motion` | ✅ `GetGroupedMotions` | ✅ `GetGroupedMotion` | — | ✅ `UpdateGroupedMotion` (enabled) | — | ✅ `grouped_motion_test.go` | ✅ `TestIntegration_AllResources/GroupedMotions` |
| `grouped_light_level` | ✅ `GetGroupedLightLevels` | ✅ `GetGroupedLightLevel` | — | ✅ `UpdateGroupedLightLevel` (enabled) | — | ✅ `grouped_light_level_test.go` | ✅ `TestIntegration_AllResources/GroupedLightLevels` |
| `camera_motion` | ✅ `GetCameraMotions` | ✅ `GetCameraMotion` | — | ✅ `UpdateCameraMotion` (enabled, sensitivity) | — | ✅ `camera_motion_test.go` | ✅ `TestIntegration_AllResources/CameraMotions` |
| `device_power` | ✅ `GetDevicePowers` | ✅ `GetDevicePower` | — | deliberately skipped[^content-free-put] | — | ✅ `device_power_test.go` | ✅ `TestIntegration_AllResources/DevicePowers` |
| `zgp_connectivity` | ✅ `GetZgpConnectivities` | ✅ `GetZgpConnectivity` | — | deliberately skipped[^content-free-put] | — | ✅ `zgp_connectivity_test.go` | ✅ `TestIntegration_AllResources/ZgpConnectivities` |
| `wifi_connectivity` | ✅ `GetWifiConnectivities` | ✅ `GetWifiConnectivity` | — | deliberately skipped[^content-free-put] | — | ✅ `wifi_connectivity_test.go` | ✅ `TestIntegration_AllResources/WifiConnectivities` |
| `device_software_update` | ✅ `GetDeviceSoftwareUpdates` | ✅ `GetDeviceSoftwareUpdate` | — | deliberately skipped[^content-free-put] | — | ✅ `device_software_update_test.go` | ✅ `TestIntegration_AllResources/DeviceSoftwareUpdates` |
| `clip` | ✅ `GetClipResources` | ✅ `GetClipResource` | — | deliberately skipped[^content-free-put] | — | ✅ `clip_test.go` | ✅ `TestIntegration_AllResources/ClipResources` |
| `zigbee_connectivity` | ✅ `GetZigbeeConnectivities` | ✅ `GetZigbeeConnectivity` | — | ✅ `UpdateZigbeeConnectivity` (channel) | — | ✅ `zigbee_connectivity_test.go` | ✅ `TestIntegration_AllResources/ZigbeeConnectivities` |
| `zigbee_device_discovery` | ✅ `GetZigbeeDeviceDiscoveries` | ✅ `GetZigbeeDeviceDiscovery` | — | ✅ `SearchForZigbeeDevices` (starts Zigbee commissioning) | — | ✅ `zigbee_device_discovery_test.go` | ✅ `TestIntegration_AllResources/ZigbeeDeviceDiscoveries` |
| `geolocation` | ✅ `GetGeolocations` | ✅ `GetGeolocation` | — | ✅ `UpdateGeolocation` (latitude, longitude) | — | ✅ `geolocation_test.go` | ✅ `TestIntegration_AllResources/Geolocations` |
| `switch_input_configuration` | ✅ `GetSwitchInputConfigurations` | ✅ `GetSwitchInputConfiguration` | — | ✅ `UpdateSwitchInputConfiguration` (switch mode) | — | ✅ `switch_input_configuration_test.go` | ✅ `TestIntegration_AllResources/SwitchInputConfigurations` |
| `power_output_configuration` | ✅ `GetPowerOutputConfigurations` | ✅ `GetPowerOutputConfiguration` | — | ✅ `UpdatePowerOutputConfiguration` (output mode) | — | ✅ `power_output_configuration_test.go` | ✅ `TestIntegration_AllResources/PowerOutputConfigurations` |
| `geofence_client` | ✅ `GetGeofenceClients` | ✅ `GetGeofenceClient` | ✅ `CreateGeofenceClient` | ✅ `UpdateGeofenceClient` | ✅ `DeleteGeofenceClient` | ✅ `geofence_client_test.go` | ✅ `TestIntegration_AllResources/GeofenceClients` |
| `homekit` | ✅ `GetHomekits` | ✅ `GetHomekit` | — | ✅ `ResetHomekit` | — | ✅ `homekit_test.go` | ✅ `TestIntegration_AllResources/Homekits` |
| `matter` | ✅ `GetMatters` | ✅ `GetMatter` | — | ✅ `ResetMatter` | — | ✅ `matter_test.go` | ✅ `TestIntegration_AllResources/Matters` |
| `matter_fabric` | ✅ `GetMatterFabrics` | ✅ `GetMatterFabric` | — | — | ✅ `DeleteMatterFabric` | ✅ `matter_fabric_test.go` | ✅ `TestIntegration_AllResources/MatterFabrics` |
| `speaker` | ✅ `GetSpeakers` | ✅ `GetSpeaker` | — | ✅ `UpdateSpeaker` (alarm, chime, alert, mute) | — | ✅ `speaker_test.go` | ✅ `TestIntegration_AllResources/Speakers` |
| `behavior_script` | ✅ `GetBehaviorScripts` | ✅ `GetBehaviorScript` | — | — | — | ✅ `behavior_script_test.go` | ✅ `TestIntegration_AllResources/BehaviorScripts` |
| `behavior_script_formula` | ✅ `GetBehaviorScriptFormulas` | ✅ `GetBehaviorScriptFormula` | ✅ `CreateBehaviorScriptFormula`[^formula-restricted] | — | ✅ `DeleteBehaviorScriptFormula` | ✅ `behavior_script_formula_test.go` | ✅ `TestIntegration_AllResources/BehaviorScriptFormulas` |
| `behavior_instance` | ✅ `GetBehaviorInstances` | ✅ `GetBehaviorInstance` | ✅ `CreateBehaviorInstance` | ✅ `UpdateBehaviorInstance` | ✅ `DeleteBehaviorInstance` | ✅ `behavior_instance_test.go` | ✅ `TestIntegration_AllResources/BehaviorInstances` |
| `security_area_motion` | ✅ `GetSecurityAreaMotions` | ✅ `GetSecurityAreaMotion` | — | ✅ `UpdateSecurityAreaMotion` (enabled, sensitivity) | — | ✅ `security_area_motion_test.go` | ✅ `TestIntegration_AllResources/SecurityAreaMotions` |
| `convenience_area_motion` | ✅ `GetConvenienceAreaMotions` | ✅ `GetConvenienceAreaMotion` | — | ✅ `UpdateConvenienceAreaMotion` (enabled, sensitivity) | — | ✅ `convenience_area_motion_test.go` | ✅ `TestIntegration_AllResources/ConvenienceAreaMotions` |
| `motion_area_configuration` | ✅ `GetMotionAreaConfigurations` | ✅ `GetMotionAreaConfiguration` | ✅ `CreateMotionAreaConfiguration` | ✅ `UpdateMotionAreaConfiguration` | ✅ `DeleteMotionAreaConfiguration` | ✅ `motion_area_configuration_test.go` | ✅ `TestIntegration_AllResources/MotionAreaConfigurations` |
| `motion_area_candidate` | ✅ `GetMotionAreaCandidates` | ✅ `GetMotionAreaCandidate` | — | deliberately skipped[^content-free-put] | — | ✅ `motion_area_candidate_test.go`[^candidate-partial] | ✅ `TestIntegration_AllResources/MotionAreaCandidates` |
| `entertainment` | ✅ `GetEntertainments` | ✅ `GetEntertainment` | — | deliberately skipped[^content-free-put] | — | ✅ `entertainment_test.go` | ✅ `TestIntegration_AllResources/Entertainments` |
| `entertainment_configuration` | ✅ `GetEntertainmentConfigurations` | ✅ `GetEntertainmentConfiguration` | ✅ `CreateEntertainmentConfiguration` | ✅ `UpdateEntertainmentConfiguration`, `StartEntertainmentStream`, `StopEntertainmentStream` | ✅ `DeleteEntertainmentConfiguration` | ✅ `entertainment_configuration_test.go`[^entertainment-streaming] | ✅ `TestIntegration_AllResources/EntertainmentConfigurations` |

`—` means the Hue API itself doesn't expose that operation for the
resource (e.g. you can't `POST` a new physical light or bridge into
existence). `✓ not implemented` means the API supports it but huesdk
doesn't yet.

[^bridge-put]: The bridge resource's PUT body (per the official API
    reference) only accepts a `type` field re-asserting `"bridge"` —
    there is no actual mutable state on this resource. An `UpdateBridge`
    method would compile and round-trip successfully but change nothing,
    so it's intentionally not implemented rather than shipped as a
    misleading no-op. Re-checked live on 2026-09-18: unchanged.

[^content-free-put]: Same situation as `bridge` ([^bridge-put]): the
    official reference shows this resource's item PUT body accepting
    only an `id`/`type` re-assertion, no real mutable fields, so no
    Update method is implemented. Re-checked live on 2026-09-18 for all
    10 resources this footnote covers (`tamper`, `bell_button`,
    `relative_rotary`, `device_power`, `zgp_connectivity`,
    `wifi_connectivity`, `device_software_update`, `clip`,
    `motion_area_candidate`, `entertainment`): every one is still
    exactly `id`/`type`, unchanged.

[^formula-restricted]: Per the official reference's own description:
    "Formula creation is currently restricted." `CreateBehaviorScriptFormula`
    is implemented to match the documented spec, but expect it to return
    an error unless your application key has been granted access.

[^candidate-partial]: `MotionAreaCandidate.Capabilities` and
    `.Characteristics` are `[]json.RawMessage`, not typed structs. The
    official reference names their item types (`MotionAreaCapability`,
    `MotionAreaCharacteristic`) but never expands their fields anywhere
    on the page — confirmed by searching the full page source, where
    each type name appears exactly twice (the property declaration
    itself, duplicated once for a modal), with no schema definition
    either time. This is a genuine gap in the official docs, not a
    scraping miss: `motion_area_configuration`, `security_area_motion`,
    and `convenience_area_motion` — checked the same way in the same
    session — are all fully specified.

[^entertainment-streaming]: The real-time streaming transport is unit
    tested in `entertainment_stream_test.go` against a real local
    `pion/dtls` PSK server (verifying the handshake and the exact wire
    format byte-for-byte), not against `entertainment_configuration_test.go`'s
    httptest-based REST fakes. See
    [Entertainment Streaming](#entertainment-streaming) below for the
    full picture, including what's deliberately not covered.

[^light-bulk-put]: Confirmed live against the official reference: `light`
    is the only resource in the entire API whose collection endpoint
    (`/clip/v2/resource/light`, no ID) accepts `PUT` in addition to `GET`,
    taking a JSON array of per-light update objects (each carrying its
    own `id`) to update several lights in one request. Every other
    resource's collection endpoint is GET-only (or GET+POST for the 10
    creatable resources) — this is unique to `light` and was missed by
    the community spec this doc originally relied on. Re-checked live on
    2026-09-18: the bulk endpoint's per-light schema is still identical
    field-for-field to the per-ID `PUT /light/{id}` schema `UpdateLight`
    already implements (`metadata`, `on`, `dimming`(_delta), `color`,
    `color_temperature`(_delta), `dynamics`, `alert`, `signaling`,
    `gradient`, `effects`/`effects_v2`/`timed_effects`, `powerup`,
    `content_configuration`) — no change since last checked. `UpdateLight`
    itself only models a subset of that per-ID schema (on, dimming,
    color, color temperature — the common case, per its own doc
    comment); the bulk variant remains unimplemented as a deliberate
    scope decision, not a documentation gap: it's a request-batching
    optimization over the same per-light fields `UpdateLight` already
    exposes one call at a time, not a distinct capability.

### Full operation matrix

Empty — every CLIP v2 resource type has at least List/Get implemented as
of this revision. This section is kept as a placeholder in case future
Hue API additions need the same triage process documented here.

The generic aggregate endpoint (`GET /clip/v2/resource`, returning every
resource on the bridge in one call) is also not implemented and isn't
counted in the 45/153 totals above, since it's a convenience alias rather
than a distinct resource type.

`switch_input_configuration`, `power_output_configuration`,
`behavior_script_formula`, and `clip` were not present in the community
spec this doc originally used and were found only by reading the official
reference directly; see [Sourcing](#sourcing).

## Entertainment Streaming

Beyond the `entertainment_configuration` REST resource (List/Get/Create/
Update/Delete, covered in the table above), huesdk implements the actual
real-time streaming transport described in the official
[Hue Entertainment API guide](https://developers.meethue.com/develop/hue-entertainment/hue-entertainment-api/):

- **`Client.ApplicationID`** (`auth_v1.go`) — `GET /auth/v1`, returning
  the `hue-application-id` response header. This is the DTLS PSK
  identity, distinct from the application key used everywhere else in
  this SDK.
- **`Client.DialEntertainmentStream`** (`entertainment_stream.go`) —
  opens the DTLS 1.2 session on UDP port 2100 using
  `github.com/pion/dtls/v3`, with PSK key exchange
  (`TLS_PSK_WITH_AES_128_GCM_SHA256`, the only cipher suite the bridge
  accepts) — the PSK is the client key from `Register`
  (`RegistrationResult.ClientKey`), decoded from its 32-character hex
  form to 16 raw bytes.
- **`EntertainmentStream.Send`** (`entertainment_stream.go`, encoding in
  `entertainment_stream_protocol.go`) — encodes and sends one "HueStream"
  v2.0 frame (9-byte protocol name, 2-byte version, sequence/reserved
  bytes, 1-byte color space, the 36-character configuration UUID, then
  up to 20 channels × 7 bytes each: 1 channel ID + 3 big-endian `uint16`
  color components).

`EntertainmentServiceLocation.Service` and `EntertainmentChannelMember.Service`
must reference the light's `entertainment` resource (`RType: "entertainment"`,
from `GetEntertainments`), not the `light` resource itself — confirmed
against a real bridge after `RType: "light"` (a plausible but incorrect
reading of the REST schema, which doesn't distinguish the two at the
type level) produced "Unable to verify Entertainment Configuration
locations" on `CreateEntertainmentConfiguration`. See the
entertainment-streaming example for the Owner-based correlation needed to
find each light's entertainment resource.

### What's tested and how

- The binary frame encoder (`encodeStreamMessage`) is checked byte-for-byte
  against the exact example frame published in the official API guide —
  see `TestEncodeStreamMessage_MatchesOfficialExample` in
  `entertainment_stream_protocol_test.go`.
- The DTLS handshake and `Send` wiring are verified against a real, local
  `pion/dtls` PSK server (not a mock) in
  `TestEntertainmentStream_SendOverRealDTLSConnection` — this proves the
  PSK callback, identity hint, and cipher-suite selection actually
  perform a working DTLS 1.2 handshake with the pion/dtls version this
  SDK depends on, and that `Send` puts the exact expected bytes on the
  wire.
- `DialEntertainmentStream` itself (address resolution against the real
  bridge, port 2100) is **not** exercised by either of the above, since
  neither can safely bind to a fixed, potentially-privileged port in a
  unit test. It also isn't yet covered in `integration_test.go`, since
  validating it needs a bridge with a live `entertainment_configuration`
  actually in the "active" streaming state, not just a bridge reachable
  on the network.

### Deliberately out of scope

- **Effect rendering** — sequencing frames into an actual synchronized
  effect (matching a screen capture, game state, or audio) is
  application-level logic this SDK doesn't provide, the same way the
  official EDK's effect-rendering engine is a separate layer on top of
  its raw streaming API.
- **Context cancellation mid-handshake** — `pion/dtls`'s
  `DialWithOptions` (the function `DialEntertainmentStream` calls) has no
  context-aware variant as of `v3.1.9`. `ctx` only bounds the
  `ApplicationID` REST call that precedes the DTLS dial.

## Eventstream (Push Updates)

Beyond the request/response REST resources in the table above, huesdk
implements the CLIP v2 eventstream — the bridge's server-sent-events feed
of real-time resource changes, used to detect changes made outside the
calling application (e.g. the Hue app, another bridge client) without
polling:

- **`Client.Events`** (`eventstream.go`) — opens `GET
  /eventstream/clip/v2` with `Accept: text/event-stream`, parses the
  `data:` lines (each a JSON array of `Event`, each `Event` carrying a
  `Data []ResourceEvent` of the resources that changed) and delivers them
  on a channel, reconnecting automatically with capped exponential
  backoff whenever the connection fails or is closed by the bridge.
- **`ResourceEvent.Decode`** — unmarshals one resource's sparse delta
  into a typed destination. `LightEvent` and `GroupedLightEvent` are
  provided (every field a pointer, mirroring `LightUpdate`/
  `GroupedLightUpdate`'s own "nil = not present" convention) for the two
  resource types that need one so far; any other resource type's delta
  remains reachable via `ResourceEvent.Raw`.

### What's verified live

Captured against a real bridge on 2026-10-16 (address and application key
redacted), by opening the stream with `curl` and separately with
`Client.Events` while toggling/dimming a light via `huectl`:

- On connect, the bridge sends exactly one SSE comment line (`: hi`) and
  then nothing further until a real change happens — **there is no
  periodic keep-alive ping**. `Client.Events` does not implement an idle
  timeout for this reason; only an actual read failure/EOF triggers a
  reconnect.
- A single bridge-side change can be delivered as one SSE message
  containing multiple `Event`s (e.g. toggling a light produced one
  message with the light's own update and its room/zone/`bridge_home`
  `grouped_light` cascades together), or as separate messages a moment
  apart — both shapes are handled, confirmed via a real captured example
  of each:
  ```
  data: [{"creationtime":"2026-10-16T17:59:15Z","data":[{"id":"...","on":{"on":false},"owner":{"rid":"...","rtype":"device"},"type":"light"}],"id":"...","type":"update"}]
  ```
- Each resource delta is genuinely sparse — a brightness-only change's
  `data` carries only `{"dimming":{...}}`, no `on`/`color`/etc. —
  confirmed by observing a dimming-only change decode into a
  `LightEvent` with every other field nil.
- No `event:` field is ever sent (SSE's implicit default "message"
  event). The `id:` SSE field (`<unix-seconds>:<sequence>`) is distinct
  from each `Event`'s own `id` (a UUID).

### Explicitly not verified / out of scope

- **`Last-Event-ID` resumption** — whether the bridge replays events
  missed while disconnected, if the standard SSE `Last-Event-ID` reconnect
  header is sent, has not been attempted. `Client.Events` always
  resubscribes live on reconnect; a gap in coverage while disconnected is
  possible and not backfilled.
- **`add`/`delete`/`error` event types** — never observed (no resource
  was created or deleted during capture). `Event.Type` passes through
  whatever the bridge sends either way, so these can't crash the parser,
  but no bridge-side behavior around them (e.g. what `data` looks like
  for a deletion) is confirmed.
- **Resource types beyond `light`/`grouped_light`** — every other
  resource's delta is still parsed into the generic `ResourceEvent`
  envelope (`ID`/`IDV1`/`RType`/`Owner`/`Raw`), just without a typed
  `Decode` destination yet.

### How it's tested

- `eventstream_test.go` parses the real captured payloads above directly
  (`TestParseEventBatch_SingleResource`,
  `TestParseEventBatch_MultipleEventsAndResourcesInOneMessage`), confirms
  sparse decode leaves absent fields nil
  (`TestResourceEvent_DecodeSparseFieldsLeaveOthersNil`), and exercises
  `Client.Events` end-to-end (connect, reconnect-after-close-with-an-
  error-reported-first, and clean shutdown on context cancellation)
  against a fake `httptest` SSE server.
- Not covered by `integration_test.go`: doing so would mean either mutating
  a real bridge's state during CI-less manual runs or waiting arbitrarily
  long for an externally-sourced change, neither of which fits that file's
  existing read-only integration tests.

## Sourcing

This doc was originally built entirely from the community-maintained
[openhue-api OpenAPI spec](https://github.com/openhue/openhue-api), since
the official reference at developers.meethue.com requires a logged-in Hue
developer account and returns only a login page to unauthenticated
fetches. Once given browser access to an authenticated session, the full
[API Reference](https://developers.meethue.com/develop/hue-api-v2/api-reference/)
was read directly (DOM-scraped per-resource method badges, not just the
page's visible text, since the rendered text order made collection-level
and by-ID-level method badges easy to misread as belonging to the same
route). That pass found and corrected:

- **4 missing resource types**: `switch_input_configuration`,
  `power_output_configuration`, `behavior_script_formula`, and `clip`
  don't exist in the openhue-api spec's `src/` directory but are real,
  documented resource types — changing the total resource count from 41
  to 45.
- **`device_power` actually supports Update**: the community spec's
  `device_power` schema only defined a GET operation; the official
  reference shows `PUT` on `/resource/device_power/{id}` too.
- **5 resources have Create/Delete the community spec didn't show**:
  `service_group`, `behavior_instance`, `geofence_client`,
  `entertainment_configuration`, and `motion_area_configuration` all
  support full CRUD (List/Get/Create/Update/Delete), not just
  List/Get/Update as originally documented here.
- **`light` has a unique bulk-PUT collection endpoint** — see
  [^light-bulk-put] above.

Everything huesdk actually implements (the "Implemented" table) was
unaffected by these corrections — the errors were all in how the
*unimplemented* remainder was described. Getting-started mechanics
(discovery methods, the link-button `POST /api` flow, `PUT` body shapes
for `on`/`dimming`/`color`) were also spot-checked against the official
walkthrough and matched what's already implemented.

Two self-inflicted arithmetic slips (not sourcing errors) were also
caught and fixed in this pass: the Create-capable resource count was
printed as 9 even though the resource list right next to it already
named 10 (making the grand total 153, not 152, throughout every count in
this doc); and a resource count was printed as "6" for a list that
named 5. Both are corrected as of this revision.

### ErrNotFound was broken for every GetX method until real-hardware testing caught it

Every `GetX(ctx, id)` method's `ErrNotFound` detection assumed the
bridge reports "not found" as a 2xx response with an empty `data` array
— the only behavior documented or inferable from the spec sources above.
Building [`huectl`](cmd/huectl)'s integration tests against a real
bridge (not just the httptest fakes the unit test suite uses) surfaced
the actual behavior: a GET on a syntactically valid but nonexistent
resource ID returns **HTTP 404** with `{"errors":[{"description":"Not
Found"}]}` — no `data` field at all. Since `decodeEnvelope` returned
early on any non-empty `errors` array *before* a caller's own
empty-`data` check could run, `ErrNotFound` was never actually reachable
for this case — every `GetX` method returned an opaque `*APIError`
instead, despite the package's own doc comment promising `ErrNotFound`
for exactly this scenario.

Fixed in `decodeEnvelope` (`errors.go`): a 404 status with a non-empty
`errors` array now wraps both `ErrNotFound` and the `*APIError`, so
`errors.Is(err, ErrNotFound)` works as documented while `errors.As(err,
&apiErr)` still recovers the bridge's own message. Each `GetX` method's
existing empty-`data` check is unchanged, as a second detection path for
any endpoint that does respond with the originally-assumed 2xx/empty-data
shape instead. No API changed — existing callers checking either
`ErrNotFound` or `*APIError` keep working; `ErrNotFound` checks just
start actually matching.

This is the first confirmed case, across this project's entire build,
where real-hardware behavior diverged from every available written
source (official docs included) in a way that broke a documented
guarantee. It's also the reason `huectl`'s own integration tests exist
— see [cmd/huectl's README](cmd/huectl/README.md#testing).

## How coverage is measured

- **Resource-type coverage** (45/45): counts a resource type as
  "supported" if *any* Go method touches it, regardless of which HTTP
  verbs are covered. It does not distinguish a fully-implemented resource
  from one where only GET works — see
  [Operation coverage](#operation-coverage-list--get--create--update--delete)
  for that.
- **Operation coverage** (142/153): counts each (resource, verb) pair the
  Hue API actually exposes and how many of those pairs huesdk implements.
  This is the more honest "how much of the whole API" number;
  resource-type coverage alone can't distinguish a resource with full
  CRUD from one with only List.
- **Unit test coverage**: `go test ./... -cover` against the core
  `huesdk` package only; the `examples/` module is excluded since it's a
  runnable demo, not a unit of library behavior.
- **Integration tests**: require `HUE_BRIDGE_ADDR` (and `HUE_APP_KEY` for
  read tests) against a real bridge; see [README.md#testing](README.md#testing).
  They are not run in CI.

To regenerate the unit test coverage number:

```sh
go test ./... -cover
```
