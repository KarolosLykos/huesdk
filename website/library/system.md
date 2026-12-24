# Diagnostics and system

## Network and Device Diagnostics

Connectivity, power, and firmware status are read-only; a few
device-configuration resources support Update:

```go
devicePowers, err := client.GetDevicePowers(ctx)           // battery level/state
zigbeeLinks, err := client.GetZigbeeConnectivities(ctx)     // Zigbee mesh health
wifi, err := client.GetWifiConnectivities(ctx)              // bridge Wi-Fi status
updates, err := client.GetDeviceSoftwareUpdates(ctx)        // pending firmware updates

// Put the bridge into Zigbee commissioning mode to pair a new device.
_, err = client.SearchForZigbeeDevices(ctx, discovery.ID, huesdk.ZigbeeDeviceSearchAction{
	ActionType: "search",
})

// Set the bridge's location, used for sunset-based automations.
_, err = client.UpdateGeolocation(ctx, geo.ID, huesdk.GeolocationUpdate{
	Latitude: 52.37, Longitude: 4.895,
})

// Change a Hue Wall Switch Module's button layout, or a smart plug's
// power-output behavior.
_, err = client.UpdateSwitchInputConfiguration(ctx, switchConfig.ID, huesdk.SwitchInputConfigurationUpdate{
	SwitchMode: &huesdk.SwitchModeUpdate{Mode: "switch_single_rocker"},
})
_, err = client.UpdatePowerOutputConfiguration(ctx, powerConfig.ID, huesdk.PowerOutputConfigurationUpdate{
	OutputMode: &huesdk.PowerOutputModeUpdate{Mode: "always_on"},
})
```

## Geofence Clients

A `geofence_client` registers a device (e.g. a phone) for presence-based
automation:

```go
ref, err := client.CreateGeofenceClient(ctx, huesdk.GeofenceClientCreate{Name: "My Phone"})

isAtHome := true
_, err = client.UpdateGeofenceClient(ctx, ref.RID, huesdk.GeofenceClientUpdate{IsAtHome: &isAtHome})

_, err = client.DeleteGeofenceClient(ctx, ref.RID)
```

## Smart-Home Bridging

Check HomeKit/Matter pairing status, or reset them to re-pair:

```go
homekits, err := client.GetHomekits(ctx)
_, err = client.ResetHomekit(ctx, homekits[0].ID)

matters, err := client.GetMatters(ctx)
fabrics, err := client.GetMatterFabrics(ctx) // paired ecosystems, e.g. Apple Home
_, err = client.DeleteMatterFabric(ctx, fabrics[0].ID) // unpair one
```
