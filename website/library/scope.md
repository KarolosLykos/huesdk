# Scope and non-goals

This library supports all 45 CLIP v2 resource types with at least
List/Get, covering lighting, grouping, scenes, sensors (including Hue
Secure area-motion), devices, network/diagnostic resources,
entertainment configuration and real-time streaming, automations, and
Matter/HomeKit bridging status. See [API coverage](../api-coverage.md) for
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
  [API coverage](../api-coverage.md#implemented) for why
