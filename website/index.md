# huesdk

**The complete Philips Hue developer kit for Go.** Batteries (and bulbs)
included.

huesdk talks to a Philips Hue bridge over the CLIP v2 API. It's a Go
library, plus three tools built on it, so you can pick how you want to
reach your lights:

| | What it is | Use it to |
| --- | --- | --- |
| [**huesdk**](library/index.md) | Go library | build your own app, service or automation |
| [**huectl**](huectl.md) | command-line client | script your bridge from a shell, with JSON output |
| [**huetui**](huetui.md) | terminal UI | browse and control everything from the keyboard |
| [**huemcp**](huemcp.md) | MCP server | let an AI assistant like Claude see and control your home |

## What it covers

- **All 45 CLIP v2 resource types**, with at least List and Get, and 142
  of the API's 153 operations. See [API coverage](api-coverage.md).
- **Lights, rooms, zones, scenes and smart scenes**, with create, edit and
  delete wherever the API allows it.
- **Sensors, devices and diagnostics**: motion, temperature, light level,
  buttons, dials, battery, Zigbee and Wi-Fi status, firmware updates.
- **Automations and Hue Secure**: bridge scripts, motion areas, cameras.
- **Real-time entertainment streaming** over DTLS, for effects synced to a
  screen, game or music.
- **The eventstream**: a live feed of every change on the bridge, so you
  never have to poll.

## Next steps

- [Getting started](getting-started.md): install and pair with your bridge
- [The library](library/index.md): Go API guides and examples
- [Hardware testing](hardware-testing.md): own Hue Secure, motion sensors
  or a Tap dial? Help confirm they work.

huesdk is an independent project. It isn't affiliated with or endorsed by
Philips or Signify.
