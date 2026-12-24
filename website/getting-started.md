# Getting started

## Install

!!! note "First release coming soon"
    There's no tagged release yet, so prebuilt binaries and
    `go install ...@latest` don't work until the first one is out. Until
    then, [build from source](#from-source).

### The library

```sh
go get github.com/karoloslykos/huesdk
```

Requires Go 1.25 or later.

### The tools

Once released, each tool can be installed with Go:

```sh
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
go install github.com/karoloslykos/huesdk/cmd/huetui@latest
```

Prebuilt binaries for Linux, macOS and Windows will be attached to each
[GitHub release](https://github.com/karoloslykos/huesdk/releases), with
Homebrew and AUR packages to follow.

### From source

```sh
git clone https://github.com/karoloslykos/huesdk
cd huesdk/cmd/huetui && go install .   # or cmd/huectl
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
