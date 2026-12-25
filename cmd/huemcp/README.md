# huemcp

An [MCP](https://modelcontextprotocol.io) server for the Philips Hue CLIP v2
API, built on [huesdk](https://github.com/karoloslykos/huesdk). AI assistants
such as Claude Desktop, Claude Code and VS Code use it to see and control
your lights, scenes, automations and sensors.

📖 **Full documentation: [karoloslykos.github.io/huesdk/huemcp](https://karoloslykos.github.io/huesdk/huemcp/)**

## Install

```sh
go install github.com/karoloslykos/huesdk/cmd/huemcp@latest
```

Or with Homebrew: `brew install --cask karoloslykos/tap/huemcp`.

## Quick start

```sh
huemcp login                              # skip if you've logged in with huectl or huetui
claude mcp add hue --scope user -- huemcp # or add "huemcp" to your client's MCP config
```

Then ask your assistant: "turn the kitchen lights warm white at 40%".

Tools for lights, rooms, zones, scenes, sensors and automations, plus
low-level access to every resource type, ready-made prompts like
`goodnight` and `set_mood`, and `hue://` resources. Deletes are off unless
you pass `--allow-delete`; `--read-only` turns off every change.
