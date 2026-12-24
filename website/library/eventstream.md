# Eventstream

`Client.Events` subscribes to the bridge's live feed of resource changes
(CLIP v2's `/eventstream/clip/v2`, server-sent events) instead of polling
`GetLights` etc. on a timer. It reconnects automatically on disconnect:

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

events, errs := client.Events(ctx)
for {
	select {
	case ev := <-events:
		for _, res := range ev.Data {
			if res.RType != "light" {
				continue
			}
			var delta huesdk.LightEvent
			if err := res.Decode(&delta); err != nil {
				continue
			}
			if delta.On != nil {
				fmt.Printf("light %s turned %v\n", res.ID, delta.On.On)
			}
		}
	case err := <-errs:
		fmt.Println("eventstream disconnected, reconnecting:", err)
	case <-ctx.Done():
		return
	}
}
```

Each resource delta (`ResourceEvent`) is sparse — it only carries the
fields that actually changed, which is why `LightEvent`/`GroupedLightEvent`
(the two typed decode targets provided so far) use pointer fields
throughout, mirroring `LightUpdate`'s own "nil = not present" convention.
Any other resource type's delta is still reachable via `ResourceEvent.Raw`.
See [API coverage](../api-coverage.md#eventstream-push-updates) for what's
been verified live against a real bridge versus not yet exercised (event
replay after a disconnect, and `add`/`delete`/`error` event types).
