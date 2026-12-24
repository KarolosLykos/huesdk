# huemcp

!!! info "Planned"
    huemcp isn't built yet. This page describes what's planned and will
    change as it's built.

huemcp will be a [Model Context Protocol](https://modelcontextprotocol.io)
server built on huesdk. MCP clients such as Claude Desktop, Claude Code
and other AI assistants start it and talk to it over stdio, so you can
ask in plain language: "dim the living room to 30%", "which lights are
still on?", "start the relax scene in the bedroom".

## Planned behavior

- **Reuses an existing pairing.** It looks for a connection in this
  order: the `HUE_BRIDGE_ADDR` and `HUE_APP_KEY` environment variables,
  its own config, then huectl's, then huetui's. If none exists,
  `huemcp login` pairs the same way the other tools do. It only reads
  the other tools' config files, never writes them.
- **Everyday tools first**: lights, rooms, zones, scenes and smart
  scenes, plus reading sensors and device status.
- **Careful with destructive actions.** Resets, Matter fabric removal and
  Zigbee channel changes stay out, as they do in huetui.
