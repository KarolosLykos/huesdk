# Contributing

Issues and pull requests are welcome on [GitHub](https://github.com/karoloslykos/huesdk). If you own Hue
hardware that isn't tested yet, [Hardware testing](hardware-testing.md)
lists what needs trying.

## Repository layout

The repository holds three Go modules:

| Path | Module | What it is |
| --- | --- | --- |
| `/` | `github.com/karoloslykos/huesdk` | the library |
| `cmd/huectl` | `github.com/karoloslykos/huesdk/cmd/huectl` | the CLI |
| `cmd/huetui` | `github.com/karoloslykos/huesdk/cmd/huetui` | the terminal UI |

Each tool is its own module so that its dependencies (Cobra for huectl;
Bubble Tea, Bubbles and Lip Gloss for huetui) never show up in `go.sum`
for anyone who only imports the library.

Every change should pass, in each module:

```sh
go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... -race && golangci-lint run ./...
```

## Library

mDNS discovery isn't exercised by the default test suite since it requires
real multicast UDP and a responding bridge; `discoverMDNS`'s parsing and
cancellation logic is instead covered with an injected fake query
function. End-to-end tests against a real bridge live behind the
`integration` build tag:

```sh
HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
    go test -tags=integration ./...
```

`HUE_BRIDGE_ADDR` is required for all integration tests. `HUE_APP_KEY` is
required for the tests that read resources; the registration test doesn't
need it but does require pressing the bridge's physical link button when
prompted.


## huectl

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
[API coverage](api-coverage.md#errnotfound-was-broken-for-every-getx-method-until-real-hardware-testing-caught-it)
for the full story.

## huetui

`internal/config` has unit tests for the saved-connection file, mirroring
`huectl`'s. `internal/ui` tests the dashboard by driving pages with key
messages and checking the result: the snapshot, the activity log, and
the rendered view. That includes regression tests for the layout and
table-cell width problems this project has already hit.
