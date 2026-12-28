# huesdk

[![Go Reference](https://pkg.go.dev/badge/github.com/karoloslykos/huesdk.svg)](https://pkg.go.dev/github.com/karoloslykos/huesdk)
[![CI](https://github.com/karoloslykos/huesdk/actions/workflows/ci.yml/badge.svg)](https://github.com/karoloslykos/huesdk/actions/workflows/ci.yml)
[![Docs](https://img.shields.io/badge/docs-karoloslykos.github.io%2Fhuesdk-amber)](https://karoloslykos.github.io/huesdk/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**The complete Philips Hue developer kit for Go.** Batteries (and bulbs)
included.

A Go library for the [Philips Hue CLIP v2 API](https://developers.meethue.com/develop/hue-api-v2/),
plus a CLI, a terminal UI and an MCP server built on it. Code it,
script it, click it, or just ask your AI.

| | What it is | |
| --- | --- | --- |
| **huesdk** | Go library: all 45 CLIP v2 resource types, the eventstream, and real-time entertainment streaming | [guide](https://karoloslykos.github.io/huesdk/library/) |
| **[huectl](cmd/huectl)** | command-line client, every resource a subcommand, with JSON output | [docs](https://karoloslykos.github.io/huesdk/huectl/) |
| **[huetui](cmd/huetui)** | terminal dashboard, live from the eventstream, with create/edit/delete | [docs](https://karoloslykos.github.io/huesdk/huetui/) |
| **[huemcp](cmd/huemcp)** | MCP server, so AI assistants like Claude can see and control your home | [docs](https://karoloslykos.github.io/huesdk/huemcp/) |

📖 **Full documentation: [karoloslykos.github.io/huesdk](https://karoloslykos.github.io/huesdk/)**

## Install

```sh
# the library
go get github.com/karoloslykos/huesdk

# the tools, with Homebrew (macOS and Linux)
brew install --cask karoloslykos/tap/huectl
brew install --cask karoloslykos/tap/huetui
brew install --cask karoloslykos/tap/huemcp

# or with Go
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
go install github.com/karoloslykos/huesdk/cmd/huemcp@latest
```

Or download prebuilt binaries for Linux, macOS and Windows from the
[releases](https://github.com/karoloslykos/huesdk/releases). Requires Go
1.26 or later to build.

## Quick start

### Library

```go
ctx := context.Background()

bridges, err := huesdk.DiscoverCloud(ctx)
if err != nil || len(bridges) == 0 {
	log.Fatal("no bridge found")
}
client := huesdk.New(bridges[0].IP)

// Press the bridge's link button, then:
result, err := client.Register(ctx, "my-app", "my-laptop")
if err != nil {
	log.Fatal(err)
}
fmt.Println("application key:", result.Username) // save it; it doesn't expire

lights, err := client.GetLights(ctx)
if err != nil {
	log.Fatal(err)
}
for _, l := range lights {
	fmt.Println(l.Metadata.Name, l.On.On)
}
```

More in the [library guide](https://karoloslykos.github.io/huesdk/library/)
and the runnable programs under [`examples/library`](examples/library).

### huectl

```sh
huectl login                    # find the bridge, press its link button, save the key
huectl light list
huectl light update <id> --on
huectl room list -o json | jq '.[].metadata.name'
```

![huectl listing lights, turning one on and filtering JSON output with jq](website/assets/huectl.gif)

### huetui

```sh
huetui
```

On first run it finds your bridge and asks you to press the link button.
After that it goes straight to the dashboard.

![huetui browsing lights, changing a color and activating a scene](website/assets/huetui.gif)

### huemcp

```sh
claude mcp add hue --scope user -- huemcp   # Claude Code; see the docs for other clients
```

It reuses huectl's or huetui's pairing (or run `huemcp login`). Then just
ask: "dim the living room to 30% and make it warm", "is the back door
closed?", "save this as a scene called Movie".

## What's covered

- Lights, rooms, zones, grouped lights, scenes and smart scenes (weekly schedules)
- Devices, sensors (motion, temperature, light level, contact, buttons, dials,
  tamper) and Hue Secure motion areas
- Automations (bridge scripts), geofencing, HomeKit and Matter status
- Diagnostics: Zigbee and Wi-Fi connectivity, battery, firmware updates
- Real-time entertainment streaming over DTLS
- The eventstream, a live feed of every change on the bridge

Every resource type has at least List and Get, and 142 of the API's 153
operations are implemented. See
[API coverage](https://karoloslykos.github.io/huesdk/api-coverage/) for the
breakdown.

## Contributing

Issues and pull requests are welcome. If you own Hue hardware beyond lights
and a dimmer (Hue Secure, motion sensors, a Tap dial, plugs), the
[hardware testing](https://karoloslykos.github.io/huesdk/hardware-testing/)
page lists what still needs trying. See
[Contributing](https://karoloslykos.github.io/huesdk/contributing/) for how
the repo is laid out and tested.

huesdk is an independent project, not affiliated with or endorsed by Philips
or Signify.

## License

[MIT](LICENSE)
