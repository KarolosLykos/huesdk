# Scenes, smart scenes and automations

## Managing Scenes

A scene stores a light state (on/off, brightness, color) per target and
recalls them together:

```go
scenes, err := client.GetScenes(ctx)

ref, err := client.CreateScene(ctx, huesdk.SceneCreate{
	Actions: []huesdk.SceneAction{{
		Target: huesdk.ResourceRef{RID: light.ID, RType: "light"},
		Action: huesdk.SceneActionState{
			On:      &huesdk.OnState{On: true},
			Dimming: &huesdk.Dimming{Brightness: 40},
		},
	}},
	Metadata: huesdk.SceneMetadata{Name: "Relax"},
	Group:    huesdk.ResourceRef{RID: room.ID, RType: "room"},
})

// Activate the scene, applying its stored states to the target lights.
_, err = client.RecallScene(ctx, ref.RID, huesdk.SceneRecall{Action: "active"})

_, err = client.DeleteScene(ctx, ref.RID)
```

## Managing Smart Scenes

A smart scene automatically recalls different scenes on a weekly
schedule (e.g. a "wake up" scene on weekday mornings):

```go
ref, err := client.CreateSmartScene(ctx, huesdk.SmartSceneCreate{
	Metadata: huesdk.SceneMetadata{Name: "Weekday Routine"},
	Group:    huesdk.ResourceRef{RID: room.ID, RType: "room"},
	WeekTimeslots: []huesdk.SmartSceneDayTimeslots{{
		Timeslots: []huesdk.SmartSceneTimeslot{{
			StartTime: huesdk.SmartSceneTimePoint{
				Kind: "time",
				Time: &huesdk.SmartSceneClockTime{Hour: 7, Minute: 0},
			},
			Target: huesdk.ResourceRef{RID: wakeUpScene.ID, RType: "scene"},
		}},
		Recurrence: []string{"monday", "tuesday", "wednesday", "thursday", "friday"},
	}},
})

// Turn the weekly schedule on or off.
_, err = client.RecallSmartScene(ctx, ref.RID, huesdk.SmartSceneRecall{Action: "activate"})

_, err = client.DeleteSmartScene(ctx, ref.RID)
```

## Automations

A `behavior_instance` is a configured automation running one of the
bridge's built-in `behavior_script`s (e.g. wake-up routines). Each
script defines its own `configuration`/`state` shape, so those fields
are passed through as raw JSON:

```go
scripts, err := client.GetBehaviorScripts(ctx)

ref, err := client.CreateBehaviorInstance(ctx, huesdk.BehaviorInstanceCreate{
	ScriptID:      scripts[0].ID,
	Enabled:       true,
	Configuration: json.RawMessage(`{"wake_time":"07:00"}`),
})

enabled := false
_, err = client.UpdateBehaviorInstance(ctx, ref.RID, huesdk.BehaviorInstanceUpdate{Enabled: &enabled})

_, err = client.DeleteBehaviorInstance(ctx, ref.RID)
```
