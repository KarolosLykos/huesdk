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
	"reflect"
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

// resourceID extracts v's "ID" field via reflection, so
// testListAndGetFirst can work generically across every resource type's
// identically-shaped ID string field.
func resourceID(v any) string {
	f := reflect.ValueOf(v).FieldByName("ID")
	if !f.IsValid() || f.Kind() != reflect.String {
		return ""
	}
	return f.String()
}

// testListAndGetFirst calls list, then Get on the first result (if any),
// against a real bridge. It only exercises read operations, so it's safe
// to run against a bridge with real, in-use resources.
func testListAndGetFirst[T any](t *testing.T, ctx context.Context, list func(context.Context) ([]T, error), get func(context.Context, string) (*T, error)) {
	t.Helper()
	items, err := list(ctx)
	if err != nil {
		t.Fatalf("List error = %v", err)
	}
	t.Logf("found %d", len(items))
	if len(items) == 0 {
		return
	}

	id := resourceID(items[0])
	if id == "" {
		t.Fatal("first item has no readable ID field")
	}
	got, err := get(ctx, id)
	if err != nil {
		t.Fatalf("Get(%q) error = %v", id, err)
	}
	t.Logf("got: %+v", got)
}

// TestIntegration_AllResources exercises List and Get (on the bridge's
// first result, if any) for every read-supporting CLIP v2 resource type
// this SDK implements, beyond the bridge/light coverage above. It's
// read-only throughout, so it's safe to run against a bridge with real
// rooms, scenes, and devices already configured — it never creates,
// updates, or deletes anything.
func TestIntegration_AllResources(t *testing.T) {
	c := integrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("Rooms", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetRooms, c.GetRoom) })
	t.Run("Zones", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetZones, c.GetZone) })
	t.Run("Devices", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetDevices, c.GetDevice) })
	t.Run("Scenes", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetScenes, c.GetScene) })
	t.Run("GroupedLights", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetGroupedLights, c.GetGroupedLight) })
	t.Run("BridgeHomes", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetBridgeHomes, c.GetBridgeHome) })
	t.Run("ServiceGroups", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetServiceGroups, c.GetServiceGroup) })
	t.Run("SmartScenes", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetSmartScenes, c.GetSmartScene) })
	t.Run("MotionSensors", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetMotionSensors, c.GetMotionSensor) })
	t.Run("TemperatureSensors", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetTemperatureSensors, c.GetTemperatureSensor) })
	t.Run("LightLevelSensors", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetLightLevelSensors, c.GetLightLevelSensor) })
	t.Run("ContactSensors", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetContactSensors, c.GetContactSensor) })
	t.Run("Buttons", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetButtons, c.GetButton) })
	t.Run("Tampers", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetTampers, c.GetTamper) })
	t.Run("BellButtons", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetBellButtons, c.GetBellButton) })
	t.Run("RelativeRotaries", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetRelativeRotaries, c.GetRelativeRotary) })
	t.Run("GroupedMotions", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetGroupedMotions, c.GetGroupedMotion) })
	t.Run("GroupedLightLevels", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetGroupedLightLevels, c.GetGroupedLightLevel) })
	t.Run("CameraMotions", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetCameraMotions, c.GetCameraMotion) })
	t.Run("DevicePowers", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetDevicePowers, c.GetDevicePower) })
	t.Run("ZgpConnectivities", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetZgpConnectivities, c.GetZgpConnectivity) })
	t.Run("WifiConnectivities", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetWifiConnectivities, c.GetWifiConnectivity) })
	t.Run("DeviceSoftwareUpdates", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetDeviceSoftwareUpdates, c.GetDeviceSoftwareUpdate) })
	t.Run("ClipResources", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetClipResources, c.GetClipResource) })
	t.Run("ZigbeeConnectivities", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetZigbeeConnectivities, c.GetZigbeeConnectivity) })
	t.Run("ZigbeeDeviceDiscoveries", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetZigbeeDeviceDiscoveries, c.GetZigbeeDeviceDiscovery)
	})
	t.Run("Geolocations", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetGeolocations, c.GetGeolocation) })
	t.Run("SwitchInputConfigurations", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetSwitchInputConfigurations, c.GetSwitchInputConfiguration)
	})
	t.Run("PowerOutputConfigurations", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetPowerOutputConfigurations, c.GetPowerOutputConfiguration)
	})
	t.Run("GeofenceClients", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetGeofenceClients, c.GetGeofenceClient) })
	t.Run("Homekits", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetHomekits, c.GetHomekit) })
	t.Run("Matters", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetMatters, c.GetMatter) })
	t.Run("MatterFabrics", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetMatterFabrics, c.GetMatterFabric) })
	t.Run("Speakers", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetSpeakers, c.GetSpeaker) })
	t.Run("BehaviorScripts", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetBehaviorScripts, c.GetBehaviorScript) })
	t.Run("BehaviorScriptFormulas", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetBehaviorScriptFormulas, c.GetBehaviorScriptFormula)
	})
	t.Run("BehaviorInstances", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetBehaviorInstances, c.GetBehaviorInstance) })
	t.Run("SecurityAreaMotions", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetSecurityAreaMotions, c.GetSecurityAreaMotion) })
	t.Run("ConvenienceAreaMotions", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetConvenienceAreaMotions, c.GetConvenienceAreaMotion)
	})
	t.Run("MotionAreaConfigurations", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetMotionAreaConfigurations, c.GetMotionAreaConfiguration)
	})
	t.Run("MotionAreaCandidates", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetMotionAreaCandidates, c.GetMotionAreaCandidate) })
	t.Run("Entertainments", func(t *testing.T) { testListAndGetFirst(t, ctx, c.GetEntertainments, c.GetEntertainment) })
	t.Run("EntertainmentConfigurations", func(t *testing.T) {
		testListAndGetFirst(t, ctx, c.GetEntertainmentConfigurations, c.GetEntertainmentConfiguration)
	})
}
