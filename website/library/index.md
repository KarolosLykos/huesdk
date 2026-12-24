# The library

`huesdk` is a Go client for the Philips Hue CLIP v2 API. It has no
dependencies beyond the standard library, apart from mDNS discovery and
the DTLS transport used for entertainment streaming.

```sh
go get github.com/karoloslykos/huesdk
```

Every one of the 45 CLIP v2 resource types has at least List and Get,
and 142 of the API's 153 operations are implemented. See
[API coverage](../api-coverage.md) for the per-resource breakdown, and the
[Go reference](https://pkg.go.dev/github.com/karoloslykos/huesdk) for
every type and method.

## Quick start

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

See [Examples](#examples) below for a complete, runnable version of this flow,
and more.

## Guides

- [Connecting to a bridge](connecting.md): discovery, pairing, TLS
- [Lights, rooms, zones and devices](lights.md)
- [Scenes, smart scenes and automations](scenes.md)
- [Sensors and Hue Secure](sensors.md)
- [Entertainment](entertainment.md): areas and real-time streaming
- [Eventstream](eventstream.md): live updates instead of polling
- [Diagnostics and system](system.md): connectivity, geofencing, HomeKit and Matter
- [Errors](errors.md)
- [Scope and non-goals](scope.md)

## Examples

Runnable example programs demonstrating huesdk as a *library* (as
opposed to huectl and huetui, above, which are full applications) live
under `examples/library/`. Each one is small and focused on one thing:

- [`discovery`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/discovery) — the three ways to locate a
  bridge (mDNS, cloud, manual IP) and the link-button registration flow.
- [`connect-with-key`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/connect-with-key) — connecting
  with an already-known bridge address and application key, the pattern
  a real application uses on every run after the first.
- [`turn-on-light`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/turn-on-light) — the smallest
  possible light control.
- [`bridge-info`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/bridge-info) — reading bridge details
  and a quick inventory of lights/rooms/zones/devices.
- [`create-room`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/create-room) — creating a room and
  assigning a device to it.
- [`entertainment-streaming`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/entertainment-streaming) —
  the full, more advanced real-time Entertainment streaming flow: create
  a configuration, start a session, open the DTLS connection, and stream
  color frames, with cleanup handling.
- [`eventstream`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/eventstream) — subscribing to the
  bridge's live feed of resource changes and printing them as they
  happen, instead of polling.

All but `discovery` expect `HUE_BRIDGE_ADDR` and `HUE_APP_KEY` already
set in the environment — run `discovery` once first if you don't have
those yet.
