//go:build integration

// These tests exercise huesdk against a real Hue Bridge on the local
// network. They are excluded from `go test ./...` by the "integration"
// build tag and must be run explicitly:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go test -tags=integration ./... -run Integration -v
//
// HUE_BRIDGE_ADDR is required for all integration tests. HUE_APP_KEY is
// required for tests that read resources (TestIntegration_GetBridges,
// TestIntegration_GetLights); TestIntegration_Register is run separately
// since it requires pressing the bridge's physical link button and does
// not need an existing key.

package huesdk

import (
	"context"
	"os"
	"testing"
	"time"
)

func integrationBridgeAddr(t *testing.T) string {
	t.Helper()
	addr := os.Getenv("HUE_BRIDGE_ADDR")
	if addr == "" {
		t.Skip("HUE_BRIDGE_ADDR not set; skipping integration test")
	}
	return addr
}

func integrationClient(t *testing.T) *Client {
	t.Helper()
	addr := integrationBridgeAddr(t)
	appKey := os.Getenv("HUE_APP_KEY")
	if appKey == "" {
		t.Skip("HUE_APP_KEY not set; skipping integration test")
	}
	return New(addr, WithApplicationKey(appKey))
}

func TestIntegration_DiscoverCloud(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bridges, err := DiscoverCloud(ctx)
	if err != nil {
		t.Fatalf("DiscoverCloud() error = %v", err)
	}
	t.Logf("found %d bridge(s) via cloud discovery: %+v", len(bridges), bridges)
}

func TestIntegration_DiscoverMDNS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bridges, err := DiscoverMDNS(ctx, 5*time.Second)
	if err != nil {
		t.Fatalf("DiscoverMDNS() error = %v", err)
	}
	t.Logf("found %d bridge(s) via mDNS: %+v", len(bridges), bridges)
}

// TestIntegration_Register requires the bridge's physical link button to
// be pressed within the timeout below. Run this test in isolation:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 go test -tags=integration ./... -run TestIntegration_Register -v
func TestIntegration_Register(t *testing.T) {
	addr := integrationBridgeAddr(t)

	t.Log("press the link button on your Hue Bridge now")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := Register(ctx, addr, "huesdk-integration-test", "test-runner")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if result.Username == "" {
		t.Error("Register() returned an empty application key")
	}
	t.Logf("registered application key: %s", result.Username)
}

func TestIntegration_GetBridges(t *testing.T) {
	c := integrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bridges, err := c.GetBridges(ctx)
	if err != nil {
		t.Fatalf("GetBridges() error = %v", err)
	}
	if len(bridges) == 0 {
		t.Fatal("GetBridges() returned no bridges")
	}

	bridge, err := c.GetBridge(ctx, bridges[0].ID)
	if err != nil {
		t.Fatalf("GetBridge(%q) error = %v", bridges[0].ID, err)
	}
	t.Logf("bridge: %+v", bridge)
}

func TestIntegration_GetLights(t *testing.T) {
	c := integrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	lights, err := c.GetLights(ctx)
	if err != nil {
		t.Fatalf("GetLights() error = %v", err)
	}
	t.Logf("found %d light(s)", len(lights))

	if len(lights) > 0 {
		light, err := c.GetLight(ctx, lights[0].ID)
		if err != nil {
			t.Fatalf("GetLight(%q) error = %v", lights[0].ID, err)
		}
		t.Logf("light: %+v", light)
	}
}
