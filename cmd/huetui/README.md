# huetui

A terminal UI for the Philips Hue API v2 (CLIP v2), built on
[github.com/karoloslykos/huesdk](https://github.com/karoloslykos/huesdk)
with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

It logs into a bridge (discovering one and walking the link-button flow
the first time, reusing the saved connection after that) and then opens
a dashboard: a sidebar of categories (Bridge, Rooms, Zones, Lights,
Scenes, Devices, Sensors, Automations, Entertainment, Security, System),
the selected category's table, and an activity log. The bridge's live
eventstream keeps everything current, so changes made from the Hue app
or a switch show up (and get logged) as they happen.

It needs a terminal of at least 105×36.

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
| `tab`         | move focus: sidebar → main pane → activity log |

What each category's keys do:

| Category      | `space`               | `enter`                                   | `n`                        | `d`    |
| ------------- | --------------------- | ----------------------------------------- | -------------------------- | ------ |
| Rooms         | toggle all its lights | its lights, with group brightness         | new room                   | delete |
| Zones         | toggle all its lights | its lights, with group brightness         | new zone                   | delete |
| Lights        | toggle                | power, brightness, color, temperature     | —                          | —      |
| Scenes        | recall                | `r` rename, `c` save the lights' current state into it | new scene     | delete |
| Devices       | identify (blink)      | `r` rename; switch mode, plug power-on behavior, chime/alarm sounds | — | delete |
| Sensors       | enable/disable        | sensitivity (motion, cameras); others: info | —                        | —      |
| Automations   | on/off                | `r` rename, `e` edit schedule or configuration | smart scene or automation | delete |
| Entertainment | —                     | `r` rename, type, lights and their positions | new area                | delete |
| Security      | enable/disable        | area: `r` rename, room, cameras; area motion: sensitivity | new motion area | delete (areas) |
| System        | —                     | location, geofence client, service group; others: info | geofence client or service group | delete (clients, groups) |

In a light's detail view, `←`/`→` adjusts the focused row: brightness,
a quick-pick color swatch, hue and saturation for any other color, or
white color temperature. Every change is sent to the bridge immediately.
Every delete asks for confirmation (`y`) first.

A new scene saves the current state of the chosen room's or zone's
lights, the same way the Hue app's "save current state" does. Set the
lights the way you want, then press `n` on Scenes. `c` on an existing
scene overwrites it with the group's current state.

### Activity log

The strip at the bottom shows the newest events: your own actions and
changes made elsewhere (the Hue app, a switch). `tab` into it to scroll
back: `↑`/`↓` by entry, `pgup`/`pgdn` by page, `home`/`end` to the
oldest/newest. While you're scrolled back, new events don't move the
view; the title counts how many are waiting below. `enter` opens the
whole history in the main pane, with much more on screen at once.

The history lives in memory only (it starts empty each run) and keeps
the newest 500 entries. To keep more or fewer, add `log_history` to the
config file (`~/.config/huetui/config.json` on Linux):

```json
{
  "addr": "192.168.1.8",
  "app_key": "...",
  "log_history": 2000
}
```

Logging in again keeps this setting.

### Automations

Two kinds share this category. A **smart scene** is a weekly schedule
for one room or zone: sets of weekdays, each with start times (a clock
time or sunset) and the scene to switch to then. `n` → smart scene picks
the room/zone and a name, then opens the schedule editor, which `e`
reopens later. In the editor, `←`/`→` and `space` choose the days, `enter`
on a start time edits it (`←`/`→` in 15-minute steps, `space` for sunset,
the scene on the row below), `d` removes the row under the cursor, and
`s` saves. Nothing is sent until `s`.

An **automation** is a configured run of one of the bridge's own scripts
(wake up, timers, and so on). `n` → automation picks the script and a
name, then opens a JSON editor for its configuration (`tab` shows the
script's schema, `ctrl+s` saves); `e` reopens it later. The shape of the
configuration is defined by each script, so it's edited as JSON rather
than a form.

### Entertainment

An entertainment area is a set of lights placed in a room for Hue Sync
and similar apps. New lights start spread evenly left to right; `enter`
on a light opens its position (X left/right, Y front/back, Z down/up,
`←`/`→` in steps of 0.1). Starting a stream is left to
`huectl entertainment-configuration stream`, since a stream needs a client sending
frames.

### What's left to `huectl`

The operations that can lock you out or disrupt every device on the
bridge are deliberately not in huetui: HomeKit and Matter resets,
removing a Matter fabric, changing the Zigbee channel, and starting a
Zigbee device search. huetui shows their state; `huectl` does them.

Any category whose data a bridge can't provide (an older firmware without
Matter, say) shows a "couldn't load" note under its table instead of
blocking the rest of the dashboard.

## Help wanted: testing on real hardware

huetui has unit tests for every screen, and its requests are checked
against a fake bridge, but most of it has only been run against a bridge
with lights and a dimmer switch. If you own any of the hardware below,
trying the matching feature and reporting what happens (the activity log
at the bottom of the screen shows the bridge's exact error) would help a
lot. Please open an issue with the error text, or a note that it worked.

Confirmed working on a real bridge:

- [x] Rooms, zones, lights, and scenes
- [x] Devices, with lights and a dimmer switch
- [x] Automations: browse, enable/disable, create from a bridge script,
      edit the configuration
- [x] Smart scenes: create with a clock start time, edit an existing
      schedule, start/stop, delete
- [x] Entertainment areas: create, rename, change type, change lights,
      move a light's position, delete, and streaming to them with
      `huectl entertainment-configuration stream`
- [x] Matter and HomeKit status (read-only)

Not yet tested on real hardware:

**Hue Secure**

- [ ] Cameras: enable/disable and sensitivity (Sensors)
- [ ] Motion areas: create, rename, change room/zone, change cameras,
      delete (Security). Which reference a camera is added with
      (`motion_area_candidate`) is a best guess from the API docs.
- [ ] Security and convenience area motion: enable/disable, sensitivity
- [ ] Contact sensors: open/closed reading, enable/disable
- [ ] Tamper alerts: reading
- [ ] Video doorbell: button presses (Sensors)
- [ ] Siren/chime speakers: chime and alarm sounds, mute/unmute (device
      detail). It's not confirmed whether setting a sound plays it or
      just selects it.

**Sensors and switches**

- [ ] Hue motion sensor: motion, temperature, and light level readings;
      enable/disable; sensitivity
- [ ] Room motion and room light level (a room's combined sensors):
      enable/disable
- [ ] Hue Tap dial switch: dial turns (Sensors)
- [ ] Service groups: create, edit, delete (needs motion or light-level
      sensors)

**Plugs and modules**

- [ ] Smart plug: power-on behavior (device detail)
- [ ] Wall switch module: switch mode (device detail)

**Lights and the bridge**

- [ ] Smart scenes: sunset start times
- [ ] Bridge location (System)
- [ ] Geofence clients: create, rename, at home/away, delete
- [ ] A bridge that's missing some resource types (older firmware, no
      Matter): the category should show a "couldn't load" note rather
      than an error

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
