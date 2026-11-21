# huetui

A terminal UI for the Philips Hue API v2 (CLIP v2), built on
[github.com/karoloslykos/huesdk](https://github.com/karoloslykos/huesdk)
with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

It logs into a bridge (discovering one and walking the link-button flow
the first time, reusing the saved connection after that) and then opens
a dashboard: a sidebar of categories (Bridge, Rooms, Zones, Lights,
Scenes, Devices, Sensors), the selected category's table, and an
activity log. The bridge's live eventstream keeps everything current, so
changes made from the Hue app or a switch show up (and get logged) as
they happen.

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

Every later run reads that file and goes straight to the
dashboard — you only press the link button again if the saved key stops
working (revoked from the Hue app, or a bridge factory reset). If
discovery can't find a bridge, `huetui` falls back to asking for its
address directly instead of getting stuck.

This connection is separate from `huectl`'s — the two tools don't share
a config file, so logging into one doesn't log into the other.

## Using it

Move through the sidebar with `↑`/`↓`, then `enter` (or `→`) to move
into the main pane, and `esc` (or `←`) to go back. Every screen shows
its own keys at the bottom; these work everywhere:

| Key           | Action                                      |
| ------------- | -------------------------------------------- |
| `↑`/`k`, `↓`/`j` | move the selection                        |
| `i`           | info about the selected item (press again to close) |
| `r`           | refetch everything from the bridge          |
| `esc`         | back                                        |
| `q`           | quit (from the top-level dashboard)         |

What each category's keys do:

| Category | `space`              | `enter`                          | `n`        | `d`    |
| -------- | -------------------- | -------------------------------- | ---------- | ------ |
| Rooms    | toggle all its lights | its lights, with group brightness | new room   | delete |
| Zones    | toggle all its lights | its lights, with group brightness | new zone   | delete |
| Lights   | toggle               | power, brightness, color, temperature | —      | —      |
| Scenes   | recall               | detail: `r` rename, `c` save the lights' current state into it | new scene | delete |
| Devices  | identify (blink)     | —                                | —          | delete |
| Sensors  | enable/disable       | motion: sensitivity; others: info | —         | —      |

In a light's detail view, `←`/`→` adjusts the focused row: brightness,
a quick-pick color swatch, hue and saturation for any other color, or
white color temperature. Every change is sent to the bridge immediately.
Every delete asks for confirmation (`y`) first.

A new scene saves the current state of the chosen room's or zone's
lights, the same way the Hue app's "save current state" does. Set the
lights the way you want, then press `n` on Scenes. `c` on an existing
scene overwrites it with the group's current state.

The rest of the API (automations, entertainment areas, connectivity
diagnostics, HomeKit/Matter, and so on) is still `huectl`'s job.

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
`huectl`'s. `internal/ui` tests the dashboard by driving pages with key
messages and checking the result: the snapshot, the activity log, and
the rendered view. That includes regression tests for the layout and
table-cell width problems this project has already hit.
