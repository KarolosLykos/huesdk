# API Implementation Status

This tracks how much of the Philips Hue API v2 (CLIP v2) `huesdk` currently
covers, and how well the existing code is tested. It's maintained by hand
alongside the code — update it in the same commit/PR that changes API
surface.

_Last updated: 2026-09-17._

## Summary

| Metric | Status |
|---|---|
| Bridge discovery methods | 3 / 3 (100%) — mDNS, cloud, manual IP |
| Authentication | Link-button flow implemented (100%) |
| CLIP v2 resource types with any support | 10 / 41 (~24%) — `bridge`, `light`, `zone`, `room`, `device`, `motion`, `temperature`, `light_level`, `contact`, `button` |
| Unit test coverage (core package, `go test -cover`) | 90.3% of statements |
| Unit tests | 102 |
| Integration tests (require a real bridge, `-tags=integration`) | 5 |

### Operation coverage (List / Get / Create / Update / Delete)

CLIP v2 doesn't use PATCH anywhere — partial updates go through PUT (Update
below) on every resource that supports mutation. Counts are per the full
41-resource spec (see [Full operation matrix](#full-operation-matrix)):

| Operation | Supported by the Hue API | Implemented in huesdk |
|---|---|---|
| List (`GET` collection) | 41 / 41 (100%) | 10 / 41 (~24%) |
| Get (`GET` by ID) | 41 / 41 (100%) | 10 / 41 (~24%) |
| Create (`POST`) | 4 / 41 (~10%) — `room`, `scene`, `smart_scene`, `zone` | 2 / 4 (50%) — `zone`, `room` |
| Update (`PUT`) | 39 / 41 (~95%) — all except `bridge_home`, `device_power` | 9 / 39 (~23%) — `light`, `zone`, `room`, `device`, `motion`, `temperature`, `light_level`, `contact`, `button` |
| Delete (`DELETE`) | 5 / 41 (~12%) — `device`, `room`, `scene`, `smart_scene`, `zone` | 3 / 5 (60%) — `zone`, `room`, `device` |
| **Total operations** | **130** | **34 (~26.2%)** |

That 130 is every (resource, verb) pair the real API exposes, e.g. `light`
contributes List+Get+Update (3) but not Create/Delete since individual
lights are physical devices you can't create or delete over the API. Of
the ten resources huesdk has started, it covers 34 / 35 (97%) of *their*
available operations — every one of them is fully covered except `bridge`,
where only Update is missing (deliberately — see below). The low headline
number (34/130) reflects that 31 resource types haven't been started at
all, not that the started ones are shallow. See [Roadmap](README.md#roadmap--non-goals).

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
| `light` | ✅ `GetLights` | ✅ `GetLight` | — | ✅ `UpdateLight` (on, dimming, color, color temperature) | — | ✅ `light_test.go` | — (not yet exercised in `integration_test.go`) |
| `zone` | ✅ `GetZones` | ✅ `GetZone` | ✅ `CreateZone` | ✅ `UpdateZone` | ✅ `DeleteZone` | ✅ `zone_test.go` | — (not yet exercised in `integration_test.go`) |
| `device` | ✅ `GetDevices` | ✅ `GetDevice` | — | ✅ `UpdateDevice` (metadata, identify) | ✅ `DeleteDevice` | ✅ `device_test.go` | — (not yet exercised in `integration_test.go`) |
| `room` | ✅ `GetRooms` | ✅ `GetRoom` | ✅ `CreateRoom` | ✅ `UpdateRoom` | ✅ `DeleteRoom` | ✅ `room_test.go` | — (not yet exercised in `integration_test.go`) |
| `motion` | ✅ `GetMotionSensors` | ✅ `GetMotionSensor` | — | ✅ `UpdateMotionSensor` (enabled, sensitivity) | — | ✅ `motion_test.go` | — (not yet exercised in `integration_test.go`) |
| `temperature` | ✅ `GetTemperatureSensors` | ✅ `GetTemperatureSensor` | — | ✅ `UpdateTemperatureSensor` (enabled) | — | ✅ `temperature_test.go` | — (not yet exercised in `integration_test.go`) |
| `light_level` | ✅ `GetLightLevelSensors` | ✅ `GetLightLevelSensor` | — | ✅ `UpdateLightLevelSensor` (enabled) | — | ✅ `light_level_test.go` | — (not yet exercised in `integration_test.go`) |
| `contact` | ✅ `GetContactSensors` | ✅ `GetContactSensor` | — | ✅ `UpdateContactSensor` (enabled) | — | ✅ `contact_test.go` | — (not yet exercised in `integration_test.go`) |
| `button` | ✅ `GetButtons` | ✅ `GetButton` | — | ✅ `UpdateButton` (control ID, repeat interval) | — | ✅ `button_test.go` | — (not yet exercised in `integration_test.go`) |

`—` means the Hue API itself doesn't expose that operation for the
resource (e.g. you can't `POST` a new physical light or bridge into
existence). `✓ not implemented` means the API supports it but huesdk
doesn't yet.

[^bridge-put]: The bridge resource's PUT body (per the CLIP v2 spec) only
    accepts a `type` field re-asserting `"bridge"` — there is no actual
    mutable state on this resource. An `UpdateBridge` method would compile
    and round-trip successfully but change nothing, so it's intentionally
    not implemented rather than shipped as a misleading no-op.

### Full operation matrix

The other 31 CLIP v2 resource types, grouped by area. None have any Go
type, method, or test coverage yet. `✓` = supported by the Hue API, not
yet implemented; `—` = not supported by the Hue API for that resource.

**Core lighting & grouping**

| Resource | List | Get | Create | Update | Delete |
|---|---|---|---|---|---|
| `scene` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `smart_scene` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `grouped_light` | ✓ | ✓ | — | ✓ | — |
| `bridge_home` | ✓ | ✓ | — | — | — |
| `service_group` | ✓ | ✓ | — | ✓ | — |

**Sensors & input**

| Resource | List | Get | Create | Update | Delete |
|---|---|---|---|---|---|
| `grouped_motion` | ✓ | ✓ | — | ✓ | — |
| `grouped_light_level` | ✓ | ✓ | — | ✓ | — |
| `bell_button` | ✓ | ✓ | — | ✓ | — |
| `relative_rotary` | ✓ | ✓ | — | ✓ | — |
| `tamper` | ✓ | ✓ | — | ✓ | — |
| `camera_motion` | ✓ | ✓ | — | ✓ | — |
| `motion_area_candidate` | ✓ | ✓ | — | ✓ | — |
| `motion_area_configuration` | ✓ | ✓ | — | ✓ | — |
| `security_area_motion` | ✓ | ✓ | — | ✓ | — |
| `convenience_area_motion` | ✓ | ✓ | — | ✓ | — |

**Device & network management**

| Resource | List | Get | Create | Update | Delete |
|---|---|---|---|---|---|
| `device_power` | ✓ | ✓ | — | — | — |
| `device_software_update` | ✓ | ✓ | — | ✓ | — |
| `zigbee_connectivity` | ✓ | ✓ | — | ✓ | — |
| `zigbee_device_discovery` | ✓ | ✓ | — | ✓ | — |
| `zgp_connectivity` | ✓ | ✓ | — | ✓ | — |
| `wifi_connectivity` | ✓ | ✓ | — | ✓ | — |
| `geofence_client` | ✓ | ✓ | — | ✓ | — |
| `geolocation` | ✓ | ✓ | — | ✓ | — |

**Integrations & automation**

| Resource | List | Get | Create | Update | Delete |
|---|---|---|---|---|---|
| `entertainment` | ✓ | ✓ | — | ✓ | — |
| `entertainment_configuration` | ✓ | ✓ | — | ✓ | — |
| `behavior_script` | ✓ | ✓ | — | ✓ | — |
| `behavior_instance` | ✓ | ✓ | — | ✓ | — |
| `homekit` | ✓ | ✓ | — | ✓ | — |
| `matter` | ✓ | ✓ | — | ✓ | — |
| `matter_fabric` | ✓ | ✓ | — | ✓ | — |
| `speaker` | ✓ | ✓ | — | ✓ | — |

The generic aggregate endpoint (`GET /clip/v2/resource`, returning every
resource on the bridge in one call) is also not implemented and isn't
counted in the 41/130 totals above, since it's a convenience alias rather
than a distinct resource type.

The resource type inventory and per-operation data above come from the
community-maintained [openhue-api OpenAPI spec](https://github.com/openhue/openhue-api)
(`src/<resource>/*.yaml`, one file per collection endpoint and one per
by-ID endpoint), cross-checked against the official docs' getting started
guide; it's the most complete machine-readable source available and
should be re-checked periodically since Hue adds resource types as new
hardware ships (e.g. the `*_area_*` and `camera_motion` types are recent
additions for Hue Secure).

## How coverage is measured

- **Resource-type coverage** (2/41): counts a resource type as "supported"
  if *any* Go method touches it, regardless of which HTTP verbs are
  covered. It does not distinguish a fully-implemented resource from one
  where only GET works — see [Operation coverage](#operation-coverage-list--get--create--update--delete)
  and the [full operation matrix](#full-operation-matrix) for that.
- **Operation coverage** (4/130): counts each (resource, verb) pair the
  Hue API actually exposes — e.g. `light` contributes 3 (List, Get,
  Update) since it has no Create/Delete — and how many of those 130 pairs
  huesdk implements. This is the more honest "how much of the whole API"
  number; resource-type coverage alone can't distinguish a resource with
  full CRUD from one with only List.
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
