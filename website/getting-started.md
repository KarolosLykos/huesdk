# Getting started

## Install

### The library

```sh
go get github.com/karoloslykos/huesdk
```

Requires Go 1.26 or later.

### The tools

With Homebrew, on macOS or Linux:

```sh
brew install --cask karoloslykos/tap/huectl
brew install --cask karoloslykos/tap/huetui
brew install --cask karoloslykos/tap/huemcp
```

The binaries aren't signed by Apple, so on macOS the Homebrew install clears
the quarantine flag that would stop them from running.

Or with Go:

```sh
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
go install github.com/karoloslykos/huesdk/cmd/huemcp@latest
```

Or download a prebuilt archive for Linux, macOS or Windows (amd64 or
arm64) from the [GitHub releases](https://github.com/karoloslykos/huesdk/releases).
AUR packages are coming.

### From source

```sh
git clone https://github.com/karoloslykos/huesdk
cd huesdk/cmd/huetui && go install .   # or cmd/huectl, cmd/huemcp
```

## Pair with your bridge

The bridge only hands out an application key to someone who can press
its physical link button. Every tool walks you through it the first time
and saves the result, so you only do this once per tool.

=== "huetui"

    ```sh
    huetui
    ```

    It finds the bridge, asks you to press the link button, then opens
    the dashboard.

=== "huectl"

    ```sh
    huectl login       # find the bridge, press the link button, save the key
    huectl light list
    ```

    Already have an address and key? `huectl login --addr <ip> --key <key>`.

=== "Library"

    ```go
    client := huesdk.New(bridgeIP)

    // Press the link button first, then:
    result, err := client.Register(ctx, "my-app", "my-laptop")
    // Save result.Username (the application key) and reuse it:
    client = huesdk.New(bridgeIP, huesdk.WithApplicationKey(savedKey))
    ```

    See [Connecting to a bridge](library/connecting.md) for discovery
    options and timing.

The saved key doesn't expire. You only pair again if it's revoked from
the Hue app or the bridge is factory reset.

## Where next

- [The library](library/index.md) for the Go API
- [huectl](huectl.md) for the command reference
- [huetui](huetui.md) for keys and screens
- [huemcp](huemcp.md) to connect an AI assistant
