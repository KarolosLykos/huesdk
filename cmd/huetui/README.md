# huetui

A terminal UI for the Philips Hue API v2 (CLIP v2), built on
[github.com/karoloslykos/huesdk](https://github.com/karoloslykos/huesdk)
with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

It logs into a bridge (discovering one and walking the link-button flow
the first time, reusing the saved connection after that) and then shows
every light on the bridge with its on/off state and brightness, letting
you toggle lights without leaving the keyboard.

## Install

```sh
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
```

`huetui` is its own Go module (`cmd/huetui/go.mod`), separate from both
the `huesdk` library module and `huectl` — see
[Why a separate module?](#why-a-separate-module) below.

## Quick start

```sh
huetui
```

That's the whole interface — there are no flags or subcommands. On first
run, `huetui`:

1. looks for a bridge (mDNS, then cloud discovery as a fallback);
2. asks you to press the bridge's physical link button;
3. saves the resulting application key to a config file
   (`~/.config/huetui/config.json` on Linux, the OS-equivalent location
   elsewhere, via `os.UserConfigDir`).

Every later run reads that file and goes straight to the lights
dashboard — you only press the link button again if the saved key stops
working (revoked from the Hue app, or a bridge factory reset). If
discovery can't find a bridge, `huetui` falls back to asking for its
address directly instead of getting stuck.

This connection is separate from `huectl`'s — the two tools don't share
a config file, so logging into one doesn't log into the other.

## Using it

| Key           | Action                       |
| ------------- | ----------------------------- |
| `↑`/`k`, `↓`/`j` | move the selection           |
| `enter`, `space` | toggle the selected light on/off |
| `r`           | refresh the light list        |
| `q`, `ctrl+c` | quit                           |

The dashboard only covers lights (on/off and brightness) for now. Rooms,
zones, scenes, sensors, and everything else the library supports are
still `huectl`'s job.

## Why a separate module?

`huetui` depends on [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Bubbles](https://github.com/charmbracelet/bubbles), and
[Lip Gloss](https://github.com/charmbracelet/lipgloss), which pull in
their own dependency tree — the same reasoning that put `huectl` and its
Cobra dependency in their own module. Keeping it in its own `go.mod`
(with a `replace` pointing at the parent module during development)
means none of that ever shows up in `go.sum` for anyone who imports
`huesdk` as a library, or who only wants `huectl`.

## Testing

```sh
go test ./...
```

`internal/config` has unit tests for the saved-connection file, mirroring
`huectl`'s. The Bubble Tea model itself isn't yet covered by automated
tests — see `huectl`'s Cobra-wiring tests for the pattern this would
follow if/when it's worth adding.
