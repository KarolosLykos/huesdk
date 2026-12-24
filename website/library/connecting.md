# Connecting to a bridge

Finding the bridge, pairing with it, and how the client handles TLS.

## Finding Your Bridge

The library supports all three bridge-location methods documented by
Philips Hue.

### Option 1: mDNS (local network)

```go
bridges, err := huesdk.DiscoverMDNS(ctx, 5*time.Second)
```

Browses the local network for a bridge advertising itself over
mDNS/Bonjour. Fast and doesn't require internet access, but depends on
multicast UDP reaching the bridge — some VPNs, VLANs, and cloud/CI
environments block this.

### Option 2: Cloud discovery (discovery.meethue.com)

```go
bridges, err := huesdk.DiscoverCloud(ctx)
```

Queries Philips Hue's public discovery endpoint, which knows the internal
IP of any bridge that has phoned home from your network. Requires
internet access and only finds bridges already registered with the Hue
cloud service.

### Option 3: Manual IP address

```go
client := huesdk.New("192.168.1.10")
```

Skips discovery entirely. Most reliable option if you already know the
bridge's address (e.g. from your router's DHCP client list), and the only
option that works fully offline.

## Authentication (Link Button Flow)

Every Hue bridge requires proof of physical access before it will hand out
an application key: press the button on top of the bridge, then register
within about 30 seconds.

```go
// Press the link button first, then:
result, err := client.Register(ctx, "my-app", "my-laptop")
if err != nil {
	log.Fatal(err)
}
// result.Username is the application key — store it and reuse it;
// it does not expire. client is already configured to use it.
```

`Register` polls the bridge (default: every 1s, up to 60s) so you have a
window to press the button after starting the call. Override the timing
with `huesdk.WithRegisterTimeout` and `huesdk.WithRegisterInterval`:

```go
result, err := client.Register(ctx, "my-app", "my-laptop",
	huesdk.WithRegisterTimeout(2*time.Minute),
	huesdk.WithRegisterInterval(2*time.Second),
)
```

For full control over polling (e.g. custom backoff, progress reporting),
call `huesdk.RegisterOnce` directly and check `huesdk.IsLinkButtonNotPressed`
on the returned error to decide whether to retry.

Once you have an application key, reuse it across runs instead of
re-registering:

```go
client := huesdk.New(bridgeIP, huesdk.WithApplicationKey(savedKey))
```

## Security

By default, `Client` skips TLS certificate verification for requests to
the bridge's local HTTPS endpoint. Hue bridges present a certificate that
does not validate against their LAN IP address under normal Go TLS
verification, so most Hue client libraries treat this as an accepted
tradeoff for a LAN-local device you already trust.

If you need stricter verification (e.g. pinning the bridge's certificate),
supply your own `*http.Client` via `huesdk.WithHTTPClient`:

```go
client := huesdk.New(bridgeIP, huesdk.WithHTTPClient(myVerifyingClient))
```

`DiscoverCloud` always uses full TLS verification, since
`discovery.meethue.com` is backed by a normal publicly-trusted certificate.
