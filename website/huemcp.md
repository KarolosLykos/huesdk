# huemcp

huemcp is a [Model Context Protocol](https://modelcontextprotocol.io) server
for your Hue bridge, built on huesdk. AI assistants that speak MCP, such as
Claude Desktop, Claude Code and VS Code, start it and use it to see and
control your lights. Ask in plain language:

- "Dim the living room to 30% and make it warm."
- "Which lights are still on?"
- "Is the back door closed? How's the battery on the hallway sensor?"
- "Make the bedroom look like a sunset and save it as a scene."
- "Turn off the wake-up automation."

!!! note "Hardware testing"
    huemcp is new. It's been checked against the MCP protocol, but not yet
    used against many real bridges. If something doesn't work, please
    [open an issue](https://github.com/karoloslykos/huesdk/issues/new/choose)
    with the error your assistant shows.

## Install

```sh
brew install --cask karoloslykos/tap/huemcp        # macOS and Linux
go install github.com/karoloslykos/huesdk/cmd/huemcp@latest   # or with Go
```

Or download an archive for your OS from the
[GitHub releases](https://github.com/karoloslykos/huesdk/releases).

Clients that install MCP bundles, such as Claude Desktop, can use
`huemcp.mcpb` from the same page instead. It holds the binaries for Linux,
macOS and Windows, and has settings for the bridge address, application
key, read-only mode and deletes. Leave the address and key empty to reuse
an existing pairing. The bundle is also listed in the
[MCP registry](https://registry.modelcontextprotocol.io) as
`io.github.KarolosLykos/huemcp`.

## Pair with your bridge

**If you already use huectl or huetui, skip this:** huemcp reuses their
pairing. It looks for a connection in this order:

1. the `HUE_BRIDGE_ADDR` and `HUE_APP_KEY` environment variables
2. its own config (`~/.config/huemcp/config.json` on Linux)
3. huectl's config
4. huetui's config

It only reads the other tools' files, never changes them.

Otherwise, run this once in a terminal and press the bridge's link button
when asked:

```sh
huemcp login              # finds the bridge on your network
huemcp login --addr 192.168.1.10   # or give its address
huemcp status             # shows which connection huemcp will use
```

## Add it to your assistant

=== "Claude Code"

    ```sh
    claude mcp add hue --scope user -- huemcp
    ```

=== "Claude Desktop"

    Settings → Developer → Edit Config, then add huemcp to
    `claude_desktop_config.json` and restart Claude Desktop:

    ```json
    {
      "mcpServers": {
        "hue": {
          "command": "huemcp"
        }
      }
    }
    ```

    If Claude Desktop can't find it, use the full path from
    `which huemcp` (on Windows, `where huemcp`).

=== "VS Code"

    Add it to `.vscode/mcp.json` in a workspace, or to your user
    configuration with **MCP: Open User Configuration**:

    ```json
    {
      "servers": {
        "hue": {
          "type": "stdio",
          "command": "huemcp"
        }
      }
    }
    ```

=== "Other clients"

    Any MCP client that can start a stdio server works. The command is
    `huemcp`, with no arguments. To pass the connection explicitly
    instead of pairing, set `HUE_BRIDGE_ADDR` and `HUE_APP_KEY` in the
    server's environment.

If huemcp starts without a connection, it still starts, and every tool
replies with a message asking you to run `huemcp login`.

## Options

| Flag | Effect |
| --- | --- |
| `--read-only` | Only tools that look, never change anything. |
| `--allow-delete` | Adds the `delete_resource` tool. Off by default, so a misunderstood request can't delete a room or a scene. |

Add flags after the command, e.g. `claude mcp add hue --scope user -- huemcp --read-only`,
or `"args": ["--allow-delete"]` in a JSON config.

## Tools

Everyday tools take names ("kitchen", "desk lamp") as well as IDs. If a
name matches more than one thing, the tool says so and lists the options
instead of guessing.

| Tool | What it does |
| --- | --- |
| `get_home` | Every room, zone and light, with on/off, brightness, color and whether each light is reachable |
| `set_lights` | On/off, brightness, color (a name like `warm white` or `#ff8800`) or color temperature, for a light, a room, a zone or `all` |
| `identify` | Blink a light or device so you can find it |
| `list_scenes` | Saved scenes, per room or zone, and which is active |
| `recall_scene` | Activate a scene, optionally at a brightness |
| `save_scene` | Save a room's current lights as a new scene, or overwrite one |
| `get_sensors` | Motion, temperature, light level, door and window contacts, button presses, batteries |
| `list_automations` | Smart scenes and automations, and whether each is on |
| `set_automation` | Turn a smart scene or automation on or off |
| `get_resource` | Low-level: any of the bridge's resource types as raw JSON |
| `update_resource` | Low-level: change any resource with its API body |
| `create_resource` | Low-level: create a room, zone, geofence client and so on |
| `delete_resource` | Low-level: delete a resource (only with `--allow-delete`) |

Read-only tools are marked as such, and `save_scene`, `update_resource`
and `delete_resource` are marked destructive, so clients that ask before
running tools can tell them apart.

## Prompts

Prompts are ready-made requests your client may show in a menu (in Claude
Code, type `/` to see them):

| Prompt | What it does |
| --- | --- |
| `home_report` | Lights left on, open doors, low batteries, unreachable lights, what's scheduled |
| `set_mood` | Light a room for a mood or activity, then offer to save it as a scene |
| `goodnight` | Turn everything off (optionally leaving one room dimly on) and check doors and windows |
| `create_scene` | Design a scene from a description and save it |
| `troubleshoot_light` | Work out why a light isn't responding |
| `battery_check` | Battery-powered devices, lowest first |

## Resources

For clients that attach context rather than call tools:

| URI | Contents |
| --- | --- |
| `hue://home` | The `get_home` overview |
| `hue://sensors` | The `get_sensors` readings |
| `hue://automations` | Smart scenes and automations |
| `hue://resource/{type}` | Every resource of a type, as raw JSON |
| `hue://resource/{type}/{id}` | One resource, as raw JSON |

## Safety

- **Never available:** resetting HomeKit or Matter, removing a Matter
  fabric, changing the Zigbee channel, starting a Zigbee device search,
  and removing the bridge. These can disconnect devices or lock you out,
  so they're left to the Hue app and huectl, the same as in huetui.
- **Deletes are off** unless you start huemcp with `--allow-delete`.
- **Rate limiting:** huemcp spaces out commands to about 10 a second for
  single lights and 1 a second for rooms, zones and scenes, the limits
  the bridge handles. A request like "every light, one at a time" is
  slowed down instead of having the bridge drop commands.
- **Unreachable lights:** when the bridge accepts a command but a light
  doesn't confirm it, the tool reports a warning (the light is probably
  switched off at the wall) rather than a failure.
- **No network listener:** huemcp only talks over stdio to the client
  that started it.
