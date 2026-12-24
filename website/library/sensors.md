# Sensors and Hue Secure

## Reading Sensors

The Hue Motion Sensor exposes `motion`, `temperature`, and `light_level`
as separate services on one physical device; contact sensors, buttons,
bell buttons, rotary dials, camera motion (Hue Secure), and tamper
reports are their own resource types. Most of these are read-only in
practice — their only mutable field toggles whether the sensor is active:

```go
motionSensors, err := client.GetMotionSensors(ctx)
temperatureSensors, err := client.GetTemperatureSensors(ctx)
lightLevelSensors, err := client.GetLightLevelSensors(ctx)
contactSensors, err := client.GetContactSensors(ctx)
buttons, err := client.GetButtons(ctx)
bellButtons, err := client.GetBellButtons(ctx)
rotaries, err := client.GetRelativeRotaries(ctx)
tampers, err := client.GetTampers(ctx)
cameraMotionSensors, err := client.GetCameraMotions(ctx)

// Disable a sensor without removing it.
disabled := false
_, err = client.UpdateTemperatureSensor(ctx, temperatureSensors[0].ID, huesdk.EnabledUpdate{
	Enabled: &disabled,
})
```

`bell_button`, `relative_rotary`, and `tamper` have no mutable state at
all (their PUT body accepts no real fields), so only Get/List are
implemented for them.

A `service_group` aggregates several same-type sensors (e.g. multiple
motion sensors in one area) into a `grouped_motion` or
`grouped_light_level` service, reporting and toggling them together:

```go
groupedMotion, err := client.GetGroupedMotions(ctx)
groupedLightLevels, err := client.GetGroupedLightLevels(ctx)
```

## Hue Secure Motion Areas

A `motion_area_configuration` groups one or more cameras (`Participants`)
into a named zone, which then reports combined motion as a
`security_area_motion` or `convenience_area_motion` service:

```go
candidates, err := client.GetMotionAreaCandidates(ctx) // eligible cameras

ref, err := client.CreateMotionAreaConfiguration(ctx, huesdk.MotionAreaConfigurationCreate{
	Name:  "Front Yard",
	Group: huesdk.ResourceRef{RID: zone.ID, RType: "zone"},
	Participants: []huesdk.MotionAreaParticipantRef{
		{Resource: huesdk.ResourceRef{RID: candidates[0].ID, RType: "device"}},
	},
})

areas, err := client.GetSecurityAreaMotions(ctx)
```

`MotionAreaCandidate.Capabilities`/`.Characteristics` are `[]json.RawMessage`,
not typed structs — the official API reference never documents their
item field shapes (see [API coverage](../api-coverage.md) for details), so
huesdk passes them through unparsed rather than guessing.
