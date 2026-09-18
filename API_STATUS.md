# API Implementation Status

This tracks how much of the Philips Hue API v2 (CLIP v2) `huesdk` currently
covers, and how well the existing code is tested. It's maintained by hand
alongside the code — update it in the same commit/PR that changes API
surface.

_Last updated: 2026-09-17. Resource inventory and operation data verified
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
| CLIP v2 resource types with any support | 43 / 45 (~96%) — see the [Implemented](#implemented) table below for the full list |
| Unit test coverage (core package, `go test -cover`) | 85.8% of statements |
| Unit tests | 250 |
| Integration tests (require a real bridge, `-tags=integration`) | 5 |

### Operation coverage (List / Get / Create / Update / Delete)

CLIP v2 doesn't use PATCH anywhere — partial updates go through PUT (Update
below) on every resource that supports mutation. Counts are per the full
45-resource spec (see [Full operation matrix](#full-operation-matrix)):

| Operation | Supported by the Hue API | Implemented in huesdk |
|---|---|---|
| List (`GET` collection) | 45 / 45 (100%) | 43 / 45 (~96%) |
| Get (`GET` by ID) | 45 / 45 (100%) | 43 / 45 (~96%) |
| Create (`POST`) | 10 / 45 (~22%) — `behavior_instance`, `behavior_script_formula`, `entertainment_configuration`, `geofence_client`, `motion_area_configuration`, `room`, `scene`, `service_group`, `smart_scene`, `zone` | 9 / 10 (90%) — all except `entertainment_configuration` (deferred, see [Roadmap](README.md#roadmap--non-goals)) |
| Update (`PUT`) | 41 / 45 (~91%) — all except `bridge_home`, `behavior_script`, `behavior_script_formula`, `matter_fabric` | 29 / 41 (~71%) — see the Implemented table below |
| Delete (`DELETE`) | 12 / 45 (~27%) — `behavior_instance`, `behavior_script_formula`, `device`, `entertainment_configuration`, `geofence_client`, `matter_fabric`, `motion_area_configuration`, `room`, `scene`, `service_group`, `smart_scene`, `zone` | 11 / 12 (~92%) — all except `entertainment_configuration` |
| **Total operations** | **153** | **135 (~88.2%)** |

That 153 is every (resource, verb) pair the real API exposes, e.g. `light`
contributes List+Get+Update (3) but not Create/Delete since individual
lights are physical devices you can't create or delete over the API. Of
the forty-three resources huesdk has started, it covers 135 / 145 (~93.1%)
of *their* available operations — the gaps are `bridge`, `tamper`,
`bell_button`, `relative_rotary`, `device_power`, `zgp_connectivity`,
`wifi_connectivity`, `device_software_update`, `clip`, and
`motion_area_candidate`, each missing only Update (deliberately — their
PUT bodies accept no real mutable fields; see below). The low headline
number (135/153) reflects that only 2 resource types (`entertainment`,
`entertainment_configuration`) haven't been started at all, not that the started ones
are shallow. See [Roadmap](README.md#roadmap--non-goals).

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
| `light` | ✅ `GetLights` | ✅ `GetLight` | — | ✅ `UpdateLight` (on, dimming, color, color temperature; per-ID only, not the collection's bulk-update variant[^light-bulk-put]) | — | ✅ `light_test.go` | — (not yet exercised in `integration_test.go`) |
| `zone` | ✅ `GetZones` | ✅ `GetZone` | ✅ `CreateZone` | ✅ `UpdateZone` | ✅ `DeleteZone` | ✅ `zone_test.go` | — (not yet exercised in `integration_test.go`) |
| `device` | ✅ `GetDevices` | ✅ `GetDevice` | — | ✅ `UpdateDevice` (metadata, identify) | ✅ `DeleteDevice` | ✅ `device_test.go` | — (not yet exercised in `integration_test.go`) |
| `room` | ✅ `GetRooms` | ✅ `GetRoom` | ✅ `CreateRoom` | ✅ `UpdateRoom` | ✅ `DeleteRoom` | ✅ `room_test.go` | — (not yet exercised in `integration_test.go`) |
| `motion` | ✅ `GetMotionSensors` | ✅ `GetMotionSensor` | — | ✅ `UpdateMotionSensor` (enabled, sensitivity) | — | ✅ `motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `temperature` | ✅ `GetTemperatureSensors` | ✅ `GetTemperatureSensor` | — | ✅ `UpdateTemperatureSensor` (enabled) | — | ✅ `temperature_test.go` | — (not yet exercised in `integration_test.go`) |
| `light_level` | ✅ `GetLightLevelSensors` | ✅ `GetLightLevelSensor` | — | ✅ `UpdateLightLevelSensor` (enabled) | — | ✅ `light_level_test.go` | — (not yet exercised in `integration_test.go`) |
| `contact` | ✅ `GetContactSensors` | ✅ `GetContactSensor` | — | ✅ `UpdateContactSensor` (enabled) | — | ✅ `contact_test.go` | — (not yet exercised in `integration_test.go`) |
| `button` | ✅ `GetButtons` | ✅ `GetButton` | — | ✅ `UpdateButton` (control ID, repeat interval) | — | ✅ `button_test.go` | — (not yet exercised in `integration_test.go`) |
| `scene` | ✅ `GetScenes` | ✅ `GetScene` | ✅ `CreateScene` | ✅ `UpdateScene`, `RecallScene` (activates the scene) | ✅ `DeleteScene` | ✅ `scene_test.go` | — (not yet exercised in `integration_test.go`) |
| `grouped_light` | ✅ `GetGroupedLights` | ✅ `GetGroupedLight` | — | ✅ `UpdateGroupedLight` (on, dimming, color, color temperature) | — | ✅ `grouped_light_test.go` | — (not yet exercised in `integration_test.go`) |
| `bridge_home` | ✅ `GetBridgeHomes` | ✅ `GetBridgeHome` | — | — | — | ✅ `bridge_home_test.go` | — (not yet exercised in `integration_test.go`) |
| `service_group` | ✅ `GetServiceGroups` | ✅ `GetServiceGroup` | ✅ `CreateServiceGroup` | ✅ `UpdateServiceGroup` | ✅ `DeleteServiceGroup` | ✅ `service_group_test.go` | — (not yet exercised in `integration_test.go`) |
| `smart_scene` | ✅ `GetSmartScenes` | ✅ `GetSmartScene` | ✅ `CreateSmartScene` | ✅ `UpdateSmartScene`, `RecallSmartScene` (activates/deactivates the schedule) | ✅ `DeleteSmartScene` | ✅ `smart_scene_test.go` | — (not yet exercised in `integration_test.go`) |
| `tamper` | ✅ `GetTampers` | ✅ `GetTamper` | — | deliberately skipped[^content-free-put] | — | ✅ `tamper_test.go` | — (not yet exercised in `integration_test.go`) |
| `bell_button` | ✅ `GetBellButtons` | ✅ `GetBellButton` | — | deliberately skipped[^content-free-put] | — | ✅ `bell_button_test.go` | — (not yet exercised in `integration_test.go`) |
| `relative_rotary` | ✅ `GetRelativeRotaries` | ✅ `GetRelativeRotary` | — | deliberately skipped[^content-free-put] | — | ✅ `relative_rotary_test.go` | — (not yet exercised in `integration_test.go`) |
| `grouped_motion` | ✅ `GetGroupedMotions` | ✅ `GetGroupedMotion` | — | ✅ `UpdateGroupedMotion` (enabled) | — | ✅ `grouped_motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `grouped_light_level` | ✅ `GetGroupedLightLevels` | ✅ `GetGroupedLightLevel` | — | ✅ `UpdateGroupedLightLevel` (enabled) | — | ✅ `grouped_light_level_test.go` | — (not yet exercised in `integration_test.go`) |
| `camera_motion` | ✅ `GetCameraMotions` | ✅ `GetCameraMotion` | — | ✅ `UpdateCameraMotion` (enabled, sensitivity) | — | ✅ `camera_motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `device_power` | ✅ `GetDevicePowers` | ✅ `GetDevicePower` | — | deliberately skipped[^content-free-put] | — | ✅ `device_power_test.go` | — (not yet exercised in `integration_test.go`) |
| `zgp_connectivity` | ✅ `GetZgpConnectivities` | ✅ `GetZgpConnectivity` | — | deliberately skipped[^content-free-put] | — | ✅ `zgp_connectivity_test.go` | — (not yet exercised in `integration_test.go`) |
| `wifi_connectivity` | ✅ `GetWifiConnectivities` | ✅ `GetWifiConnectivity` | — | deliberately skipped[^content-free-put] | — | ✅ `wifi_connectivity_test.go` | — (not yet exercised in `integration_test.go`) |
| `device_software_update` | ✅ `GetDeviceSoftwareUpdates` | ✅ `GetDeviceSoftwareUpdate` | — | deliberately skipped[^content-free-put] | — | ✅ `device_software_update_test.go` | — (not yet exercised in `integration_test.go`) |
| `clip` | ✅ `GetClipResources` | ✅ `GetClipResource` | — | deliberately skipped[^content-free-put] | — | ✅ `clip_test.go` | — (not yet exercised in `integration_test.go`) |
| `zigbee_connectivity` | ✅ `GetZigbeeConnectivities` | ✅ `GetZigbeeConnectivity` | — | ✅ `UpdateZigbeeConnectivity` (channel) | — | ✅ `zigbee_connectivity_test.go` | — (not yet exercised in `integration_test.go`) |
| `zigbee_device_discovery` | ✅ `GetZigbeeDeviceDiscoveries` | ✅ `GetZigbeeDeviceDiscovery` | — | ✅ `SearchForZigbeeDevices` (starts Zigbee commissioning) | — | ✅ `zigbee_device_discovery_test.go` | — (not yet exercised in `integration_test.go`) |
| `geolocation` | ✅ `GetGeolocations` | ✅ `GetGeolocation` | — | ✅ `UpdateGeolocation` (latitude, longitude) | — | ✅ `geolocation_test.go` | — (not yet exercised in `integration_test.go`) |
| `switch_input_configuration` | ✅ `GetSwitchInputConfigurations` | ✅ `GetSwitchInputConfiguration` | — | ✅ `UpdateSwitchInputConfiguration` (switch mode) | — | ✅ `switch_input_configuration_test.go` | — (not yet exercised in `integration_test.go`) |
| `power_output_configuration` | ✅ `GetPowerOutputConfigurations` | ✅ `GetPowerOutputConfiguration` | — | ✅ `UpdatePowerOutputConfiguration` (output mode) | — | ✅ `power_output_configuration_test.go` | — (not yet exercised in `integration_test.go`) |
| `geofence_client` | ✅ `GetGeofenceClients` | ✅ `GetGeofenceClient` | ✅ `CreateGeofenceClient` | ✅ `UpdateGeofenceClient` | ✅ `DeleteGeofenceClient` | ✅ `geofence_client_test.go` | — (not yet exercised in `integration_test.go`) |
| `homekit` | ✅ `GetHomekits` | ✅ `GetHomekit` | — | ✅ `ResetHomekit` | — | ✅ `homekit_test.go` | — (not yet exercised in `integration_test.go`) |
| `matter` | ✅ `GetMatters` | ✅ `GetMatter` | — | ✅ `ResetMatter` | — | ✅ `matter_test.go` | — (not yet exercised in `integration_test.go`) |
| `matter_fabric` | ✅ `GetMatterFabrics` | ✅ `GetMatterFabric` | — | — | ✅ `DeleteMatterFabric` | ✅ `matter_fabric_test.go` | — (not yet exercised in `integration_test.go`) |
| `speaker` | ✅ `GetSpeakers` | ✅ `GetSpeaker` | — | ✅ `UpdateSpeaker` (alarm, chime, alert, mute) | — | ✅ `speaker_test.go` | — (not yet exercised in `integration_test.go`) |
| `behavior_script` | ✅ `GetBehaviorScripts` | ✅ `GetBehaviorScript` | — | — | — | ✅ `behavior_script_test.go` | — (not yet exercised in `integration_test.go`) |
| `behavior_script_formula` | ✅ `GetBehaviorScriptFormulas` | ✅ `GetBehaviorScriptFormula` | ✅ `CreateBehaviorScriptFormula`[^formula-restricted] | — | ✅ `DeleteBehaviorScriptFormula` | ✅ `behavior_script_formula_test.go` | — (not yet exercised in `integration_test.go`) |
| `behavior_instance` | ✅ `GetBehaviorInstances` | ✅ `GetBehaviorInstance` | ✅ `CreateBehaviorInstance` | ✅ `UpdateBehaviorInstance` | ✅ `DeleteBehaviorInstance` | ✅ `behavior_instance_test.go` | — (not yet exercised in `integration_test.go`) |
| `security_area_motion` | ✅ `GetSecurityAreaMotions` | ✅ `GetSecurityAreaMotion` | — | ✅ `UpdateSecurityAreaMotion` (enabled, sensitivity) | — | ✅ `security_area_motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `convenience_area_motion` | ✅ `GetConvenienceAreaMotions` | ✅ `GetConvenienceAreaMotion` | — | ✅ `UpdateConvenienceAreaMotion` (enabled, sensitivity) | — | ✅ `convenience_area_motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `motion_area_configuration` | ✅ `GetMotionAreaConfigurations` | ✅ `GetMotionAreaConfiguration` | ✅ `CreateMotionAreaConfiguration` | ✅ `UpdateMotionAreaConfiguration` | ✅ `DeleteMotionAreaConfiguration` | ✅ `motion_area_configuration_test.go` | — (not yet exercised in `integration_test.go`) |
| `motion_area_candidate` | ✅ `GetMotionAreaCandidates` | ✅ `GetMotionAreaCandidate` | — | deliberately skipped[^content-free-put] | — | ✅ `motion_area_candidate_test.go`[^candidate-partial] | — (not yet exercised in `integration_test.go`) |

`—` means the Hue API itself doesn't expose that operation for the
resource (e.g. you can't `POST` a new physical light or bridge into
existence). `✓ not implemented` means the API supports it but huesdk
doesn't yet.

[^bridge-put]: The bridge resource's PUT body (per the official API
    reference) only accepts a `type` field re-asserting `"bridge"` —
    there is no actual mutable state on this resource. An `UpdateBridge`
    method would compile and round-trip successfully but change nothing,
    so it's intentionally not implemented rather than shipped as a
    misleading no-op.

[^content-free-put]: Same situation as `bridge` ([^bridge-put]): the
    official reference shows this resource's item PUT body accepting
    only an `id`/`type` re-assertion, no real mutable fields, so no
    Update method is implemented.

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

[^light-bulk-put]: Confirmed live against the official reference: `light`
    is the only resource in the entire API whose collection endpoint
    (`/clip/v2/resource/light`, no ID) accepts `PUT` in addition to `GET`,
    taking a JSON array of per-light update objects (each carrying its
    own `id`) to update several lights in one request. Every other
    resource's collection endpoint is GET-only (or GET+POST for the 10
    creatable resources) — this is unique to `light` and was missed by
    the community spec this doc originally relied on.

### Full operation matrix

The other 2 CLIP v2 resource types. Neither has any Go type, method, or
test coverage yet. The "Core lighting & grouping", "Device & network
management", and "Sensors & input" categories from earlier revisions of
this doc are now fully implemented and folded into the table above.

**Entertainment streaming — deferred**

`entertainment` (per-light streaming capability) and
`entertainment_configuration` (streaming session/channel setup) are
CLIP v2 resources, but their value is inseparable from the Hue
Entertainment API's real-time DTLS/UDP streaming protocol, which this
SDK doesn't implement (see [Roadmap](README.md#roadmap--non-goals)).
Managing the resource metadata without the ability to actually stream to
it would be of limited use, so both are deferred together.

| Resource | List | Get | Create | Update | Delete |
|---|---|---|---|---|---|
| `entertainment_configuration` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `entertainment` | ✓ | ✓ | — | ✓ | — |

The generic aggregate endpoint (`GET /clip/v2/resource`, returning every
resource on the bridge in one call) is also not implemented and isn't
counted in the 45/153 totals above, since it's a convenience alias rather
than a distinct resource type.

`switch_input_configuration`, `power_output_configuration`,
`behavior_script_formula`, and `clip` were not present in the community
spec this doc originally used and were found only by reading the official
reference directly; see [Sourcing](#sourcing).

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

## How coverage is measured

- **Resource-type coverage** (43/45): counts a resource type as
  "supported" if *any* Go method touches it, regardless of which HTTP
  verbs are covered. It does not distinguish a fully-implemented resource
  from one where only GET works — see
  [Operation coverage](#operation-coverage-list--get--create--update--delete)
  and the [full operation matrix](#full-operation-matrix) for that.
- **Operation coverage** (135/153): counts each (resource, verb) pair the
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
