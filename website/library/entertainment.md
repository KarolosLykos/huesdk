# Entertainment

An `entertainment_configuration` maps light positions in 3D space to
streaming channels, for effects synced to a screen, game, or music.
huesdk implements the full flow: the REST resource, the start/stop
handshake, and the real-time DTLS/UDP streaming connection itself.

```go
// Service must reference the light's "entertainment" resource, not the
// light resource itself — find it by matching Owner.RID (the owning
// device) between GetLights and GetEntertainments; only devices with a
// renderer-capable entertainment resource support streaming.
ref, err := client.CreateEntertainmentConfiguration(ctx, huesdk.EntertainmentConfigurationCreate{
	Metadata:          huesdk.EntertainmentMetadata{Name: "Living Room TV"},
	ConfigurationType: "screen",
	Locations: huesdk.EntertainmentLocations{
		ServiceLocations: []huesdk.EntertainmentServiceLocation{{
			Service:   huesdk.ResourceRef{RID: entertainment.ID, RType: "entertainment"},
			Positions: []huesdk.Position{{X: 0, Y: 1, Z: 0}},
		}},
	},
})
```

## Streaming

```go
// 1. Tell the bridge a client is about to stream, and wait for it to
//    report the configuration as active.
_, err = client.StartEntertainmentStream(ctx, ref.RID)
for {
	config, err := client.GetEntertainmentConfiguration(ctx, ref.RID)
	if err != nil || config.Status == "active" {
		break
	}
	time.Sleep(100 * time.Millisecond)
}

// 2. Open the DTLS session. clientKey is the RegistrationResult.ClientKey
//    from Register — save it alongside the application key; the bridge
//    cannot re-issue a lost one.
stream, err := client.DialEntertainmentStream(ctx, clientKey)
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

// 3. Stream frames continuously (50-60Hz recommended) for as long as
//    you're playing effects. The bridge times out the session after 10s
//    of no frames, and UDP delivery isn't guaranteed, so repeating
//    unchanged frames is normal, not wasteful.
ticker := time.NewTicker(20 * time.Millisecond)
defer ticker.Stop()
for range ticker.C {
	err := stream.Send(ref.RID, huesdk.EntertainmentColorSpaceRGB, []huesdk.EntertainmentChannelColor{
		{ChannelID: 0, C1: 0xffff, C2: 0x0000, C3: 0x0000}, // channel 0: red
	})
	if err != nil {
		log.Println(err)
		break
	}
}

// 4. Clean up.
stream.Close()
_, err = client.StopEntertainmentStream(ctx, ref.RID)
```

huesdk does not implement anything above the raw streaming
transport — no effect rendering, easing, or spatial mapping engine (that's
what the official EDK's effect engine is for). See
[API coverage](../api-coverage.md#entertainment-streaming) for protocol
details and what's deliberately out of scope (e.g. context cancellation
mid-handshake).

See [`examples/library/entertainment-streaming`](https://github.com/karoloslykos/huesdk/tree/main/examples/library/entertainment-streaming)
for a complete, runnable version of this flow: finding entertainment-capable
lights, and streaming a color pulse around the hue wheel until Ctrl+C,
which restores each light's pre-stream state and deletes the
entertainment_configuration it created. A hard kill (SIGKILL, or many
debuggers' "stop" button) can't be caught by any Go program and skips
that cleanup — recover with
`go run ./examples/library/entertainment-streaming -cleanup [bridge-ip]`.
