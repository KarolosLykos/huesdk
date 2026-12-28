# huectl

A command-line client for the Philips Hue CLIP v2 API, built on
[huesdk](https://github.com/karoloslykos/huesdk). Every one of the 45
CLIP v2 resource types is a subcommand, organized noun-verb:
`huectl light list`, `huectl room create --name Kitchen`,
`huectl entertainment-configuration stream <id>`.

📖 **Full documentation: [karoloslykos.github.io/huesdk/huectl](https://karoloslykos.github.io/huesdk/huectl/)**

![huectl listing lights, turning one on and filtering JSON output with jq](../../website/assets/huectl.gif)

## Install

```sh
go install github.com/karoloslykos/huesdk/cmd/huectl@latest
```

Or with Homebrew: `brew install --cask karoloslykos/tap/huectl`.

## Quick start

```sh
huectl login                     # find the bridge, press its link button, save the key
huectl status                    # confirm the saved connection works
huectl light list
huectl light update <id> --on
huectl room list -o json | jq '.[].metadata.name'
```

Run `huectl <resource> <verb> --help` for examples of any command.
