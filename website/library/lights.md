# Lights, rooms, zones and devices

## Fetching Bridge and Light Information

```go
bridges, err := client.GetBridges(ctx)
bridge, err := client.GetBridge(ctx, bridges[0].ID)

lights, err := client.GetLights(ctx)
light, err := client.GetLight(ctx, lights[0].ID)
```

## Updating Lights

`UpdateLight` sends a partial update — only the fields you set are sent to
the bridge, so unrelated light properties are left untouched:

```go
// Turn a light on and set its brightness.
_, err := client.UpdateLight(ctx, light.ID, huesdk.LightUpdate{
	On:      &huesdk.OnState{On: true},
	Dimming: &huesdk.Dimming{Brightness: 80},
})

// Set a warm-white color temperature (mirek: lower = cooler, higher = warmer).
_, err = client.UpdateLight(ctx, light.ID, huesdk.LightUpdate{
	ColorTemperature: &huesdk.LightColorTemperatureUpdate{Mirek: 366},
})
```

## Managing Grouped Lights

Every room and zone exposes a `grouped_light` service (listed in its
`Services` field) that controls all of its lights as one — turn a whole
room on/off or dim it in a single request instead of looping over
individual lights:

```go
for _, svc := range room.Services {
	if svc.RType != "grouped_light" {
		continue
	}
	_, err := client.UpdateGroupedLight(ctx, svc.RID, huesdk.GroupedLightUpdate{
		On:      &huesdk.OnState{On: true},
		Dimming: &huesdk.Dimming{Brightness: 100},
	})
}
```

## Managing Rooms

Rooms group devices by physical space (e.g. "Kitchen"); unlike zones,
each device belongs to at most one room. The API shape is identical to
zones:

```go
rooms, err := client.GetRooms(ctx)
room, err := client.GetRoom(ctx, rooms[0].ID)

ref, err := client.CreateRoom(ctx, huesdk.RoomCreate{
	Children: []huesdk.ResourceRef{{RID: device.ID, RType: "device"}},
	Metadata: huesdk.Metadata{Name: "Kitchen", Archetype: "kitchen"},
})

_, err = client.UpdateRoom(ctx, ref.RID, huesdk.RoomUpdate{
	Metadata: &huesdk.Metadata{Name: "Dining Room"},
})

_, err = client.DeleteRoom(ctx, ref.RID)
```

## Managing Zones

Zones group lights and other services together (e.g. "Living Room",
"TV Zone") independently of physical rooms:

```go
zones, err := client.GetZones(ctx)
zone, err := client.GetZone(ctx, zones[0].ID)

ref, err := client.CreateZone(ctx, huesdk.ZoneCreate{
	Children: []huesdk.ResourceRef{{RID: light.ID, RType: "light"}},
	Metadata: huesdk.Metadata{Name: "TV Zone", Archetype: "tv"},
})

_, err = client.UpdateZone(ctx, ref.RID, huesdk.ZoneUpdate{
	Metadata: &huesdk.Metadata{Name: "Media Room"},
})

_, err = client.DeleteZone(ctx, ref.RID)
```

## Managing Devices

Devices are physical hardware (a bulb, the bridge itself, a sensor); a
device exposes one or more services (e.g. a `light` service) via its
`Services` field:

```go
devices, err := client.GetDevices(ctx)
device, err := client.GetDevice(ctx, devices[0].ID)

_, err = client.UpdateDevice(ctx, device.ID, huesdk.DeviceUpdate{
	Metadata: &huesdk.DeviceMetadataUpdate{Name: "New Name"},
})

// Deregisters the device from the bridge; does not factory-reset it.
_, err = client.DeleteDevice(ctx, device.ID)
```
