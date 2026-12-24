# Hardware testing

huetui has unit tests for every screen, and its requests are checked
against a fake bridge, but most of it has only been run against a bridge
with lights and a dimmer switch. If you own any of the hardware below,
trying the matching feature and reporting what happens (the activity log
at the bottom of the screen shows the bridge's exact error) would help a
lot. Please [open an issue](https://github.com/karoloslykos/huesdk/issues/new) with the error text, or a note that it worked.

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
