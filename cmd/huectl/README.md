# huectl

A command-line client for the Philips Hue API v2 (CLIP v2), built on
[github.com/karoloslykos/huesdk](https://github.com/karoloslykos/huesdk).

Every one of the library's 45 CLIP v2 resource types is a subcommand,
organized noun-verb (`huectl <resource> <verb>`), the same way `gh` and
`docker` are: `huectl light list`, `huectl room create --name Kitchen`,
`huectl entertainment-configuration stream <id>`.

When in doubt, run `huectl <resource> <verb> --help` — every command
that takes a non-trivial body or flags shows runnable example
invocations under its own "Examples:" section.

## Install

```sh
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
```

`huectl` is its own Go module (`cmd/huectl/go.mod`), not part of the
`huesdk` library module — see [Why a separate module?](#why-a-separate-module)
below.

## Quick start

```sh
huectl login          # discover a bridge, press its link button, save the result
huectl status          # confirm the saved connection works
huectl light list      # see what's there
huectl light update <id> --on
```

`login` only needs to run once. It saves the bridge address and
application key to a config file (`~/.config/huectl/config.json` on
Linux, the OS-equivalent location elsewhere, via `os.UserConfigDir`);
every other command reads that file automatically, so you never press
the link button again unless the saved key stops working (revoked from
the Hue app, or a bridge factory reset).

If you already have a bridge address and application key — from a
previous registration, or from one of the
[`examples/library`](../../examples/library) programs — skip discovery
entirely:

```sh
huectl login --addr 192.168.1.10 --key <application-key>
```

## Connecting

Every command that talks to a bridge resolves its connection in this
order, first value wins:

1. `--addr`/`--key` flags
2. `HUE_BRIDGE_ADDR`/`HUE_APP_KEY` environment variables
3. the config file from `huectl login`

This means `--addr 192.0.2.5 huectl light list` targets a one-off
bridge for a single command while still reusing your saved application
key, and `HUE_BRIDGE_ADDR`/`HUE_APP_KEY` env vars work for scripting
without ever touching the config file.

`huectl logout` deletes the saved config file. `huectl status` shows
what's currently configured and confirms it actually works by making one
request.

## Output

Every command prints human-readable text by default. Pass `--output
json` (or `-o json`) for machine-readable output instead — the exact
JSON the bridge returned for reads, or the resulting `ResourceRef` for
mutations:

```sh
huectl light list --output json | jq '.[] | select(.on.on) | .metadata.name'
```

Pass `--verbose`/`-v` to dump every raw HTTP request and response to
stderr instead (stdout stays clean, so it composes with `--output
json`/`jq`). This includes your application key in the
`Hue-Application-Key` header, same as `curl -v` would show an
`Authorization` header — don't paste `--verbose` output into a bug
report or chat without redacting it first. It only covers requests made
through an already-connected `*Client` (list/get/create/update/delete,
entertainment streaming's REST calls); `huectl login`'s discovery and
registration requests aren't covered.

## Reading and listing

Every resource supports `list` and `get <id>`:

```sh
huectl room list
huectl light get <id>
huectl device-power list          # read-only resources skip create/update/delete entirely
```

## Mutating

`create` and `update` take a JSON body via `--data '<json>'` or `--file
path.json`, shaped exactly like the library's own `*Create`/`*Update`
structs (see the root
[README](https://github.com/karoloslykos/huesdk#readme) for those):

```sh
huectl room create --data '{"metadata":{"name":"Kitchen"},"children":[{"rid":"<device-id>","rtype":"device"}]}'
```

For the handful of common, single-field changes, convenience flags
exist on top so you don't need to hand-write JSON for everyday use —
`--name`, `--archetype`, `--on`/`--off`, `--enable`/`--disable`, and a
few resource-specific ones (`--mode`, `--channel`, and so on; run
`huectl <resource> update --help` to see what a given resource
supports):

```sh
huectl light update <id> --on
huectl room update <id> --name "Living Room"
huectl motion update <id> --enable --sensitivity 60
```

Flags and `--data`/`--file` can be combined — flags are applied after
the JSON body is decoded, so they override or supplement specific
fields rather than replacing the whole body.

Add `--dry-run` to any `create`/`update` to print the exact request body
instead of sending it — no bridge connection needed, so it works even
without `huectl login`:

```sh
huectl room create --name Kitchen --device <device-id> --dry-run
```

`delete` takes an id and prompts for confirmation
(`Delete room <id>? [y/N]`) before sending the request. Pass `--yes`/`-y`
to skip the prompt for scripting — in a non-interactive session (stdin
isn't a terminal, e.g. piped or run from a script), `delete` refuses
outright without `--yes` rather than silently proceeding or hanging:

```sh
huectl room delete <id>          # prompts
huectl room delete <id> --yes    # no prompt
```

A few resources have one-off actions instead of (or alongside) the usual
verbs — `huectl device identify <id>`, `huectl homekit reset <id>`,
`huectl scene recall <id>`, `huectl zigbee-device-discovery search
<id>` — each documented in its own `--help`. These aren't destructive
the way `delete` is, so they don't prompt.

## Entertainment streaming

The real-time Entertainment API (DTLS/UDP color streaming) needs the
*client key* from registration, not just the application key — run
`huectl login` without `--key` to get one if you logged in with
`--addr`/`--key` directly.

```sh
# Locations must reference each light's entertainment service (not the
# light itself) -- see entertainment-configuration create --help.
huectl entertainment list
huectl entertainment-configuration create --name "Living Room TV" --type screen --data '...'

huectl entertainment-configuration stream <id>   # start, pulse colors, stop on Ctrl+C
```

`stream` handles the full flow — the start handshake, waiting for the
bridge to report the session active, opening the DTLS connection,
sending a color pulse around the hue wheel at 25Hz, and stopping +
closing on Ctrl+C or SIGTERM. A hard kill (SIGKILL, or many debuggers'
"stop" button) can't be caught by any Go program and skips that cleanup
— recover with:

```sh
huectl entertainment-configuration stop <id>
```

`stream` sends a fixed demo pulse; it's not an effects engine. Use
`huectl entertainment-configuration start`/`stop` plus the library's
`EntertainmentStream.Send` directly if you're driving your own content.

## Shell completion

`huectl` gets tab completion for free from Cobra — every subcommand,
flag, and `--output`/`--yes` value completes, nothing in this repo had
to be written for it. Try it immediately for the current shell session
only:

```sh
source <(huectl completion bash)   # or: zsh, fish
```

To install it permanently instead of re-sourcing it every session, run
`huectl completion <your-shell> --help` — it prints the exact one-time
setup command for your shell and OS (e.g. where to write the generated
script on Linux vs macOS). `bash`, `zsh`, `fish`, and `powershell` are
all supported.

## Why a separate module?

`huectl` depends on [Cobra](https://github.com/spf13/cobra), which
pulls in its own dependency tree. Keeping it in its own `go.mod` (with a
`replace` pointing at the parent module during development) means none
of that ever shows up in `go.sum` for anyone who imports `huesdk` as a
library — `go list -m all` in their project never mentions Cobra.

## Testing

```sh
go test ./...
```

Commands are tested through their Cobra wiring with fake (non-network)
callbacks — see `cmd/resource_test.go` in the source — plus unit tests
for the config file and connection-resolution precedence.

A small real-bridge integration suite also exists (`cmd/integration_test.go`,
excluded by the `integration` build tag), matching the main library
module's own pattern:

```sh
HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
    go test -tags=integration ./... -run Integration -v
```

Every test in it is read-only (list/get) — none of them create, update,
or delete anything, so it's safe to run against a bridge with real,
in-use resources. It caught a real bug the fake-callback unit tests
couldn't: the main library's `ErrNotFound` detection never actually
fired against a real bridge's 404 response — see
[API_STATUS.md](../../API_STATUS.md#errnotfound-was-broken-for-every-getx-method-until-real-hardware-testing-caught-it)
for the full story.
