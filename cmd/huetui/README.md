# huetui

A terminal UI for the Philips Hue CLIP v2 API, built on
[huesdk](https://github.com/karoloslykos/huesdk) with
[Bubble Tea](https://github.com/charmbracelet/bubbletea). A live dashboard
of lights, rooms, zones, scenes, devices, sensors, automations,
entertainment areas, Hue Secure and system settings, kept current by the
bridge's eventstream, with create, edit and delete wherever the API
allows it.

📖 **Full documentation: [karoloslykos.github.io/huesdk/huetui](https://karoloslykos.github.io/huesdk/huetui/)**

![huetui browsing lights, changing a color and activating a scene](../../website/assets/huetui.gif)

## Install

```sh
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
```

Or with Homebrew: `brew install --cask karoloslykos/tap/huetui`.

## Quick start

```sh
huetui
```

On first run it finds your bridge, asks you to press the link button, and
saves the connection. Later runs go straight to the dashboard. It needs a
terminal of at least 105×36.

Move with the arrow keys, `enter` to open, `esc` to go back, `tab` to
scroll the activity log, `q` to quit. Every screen shows its own keys at
the bottom.

Own Hue hardware beyond lights and a dimmer? The
[hardware testing](https://karoloslykos.github.io/huesdk/hardware-testing/)
page lists what still needs trying.
