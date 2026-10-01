//go:build integration

// These tests exercise huectl's actual Cobra command execution against a
// real Hue bridge, proving the HTTP requests behave as expected beyond
// what the fake-callback unit tests in resource_test.go can prove. They
// are excluded from `go test ./...` by the "integration" build tag and
// must be run explicitly:
//
//	HUE_BRIDGE_ADDR=192.168.1.10 HUE_APP_KEY=your-app-key \
//	    go test -tags=integration ./... -run Integration -v
//
// Every test here is read-only (list/get); none of them create, update,
// or delete anything on the real bridge, so it's safe to run against a
// bridge with real, in-use resources. "huectl login"'s discovery and
// link-button registration flow isn't covered here -- it can't be
// automated, and the main huesdk library's own integration tests already
// cover discovery/registration directly.
package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk"
)

// integrationEnv skips the test if HUE_BRIDGE_ADDR/HUE_APP_KEY aren't
// set, and isolates the test from any real ~/.config/huectl/config.json
// on the machine running it -- these tests must only ever reach the
// bridge via the env vars above, never a saved config file.
func integrationEnv(t *testing.T) {
	t.Helper()
	if os.Getenv("HUE_BRIDGE_ADDR") == "" || os.Getenv("HUE_APP_KEY") == "" {
		t.Skip("HUE_BRIDGE_ADDR and HUE_APP_KEY not set; skipping integration test")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	// rootCmd is a package singleton every test here reuses; pflag
	// doesn't reset a flag to its default when a later Execute() call
	// doesn't mention it, so reset the globals it's bound to explicitly
	// between tests.
	prevAddr, prevKey, prevOutput, prevVerbose := flagAddr, flagKey, flagOutput, flagVerbose
	flagAddr, flagKey, flagOutput, flagVerbose = "", "", "text", false
	t.Cleanup(func() { flagAddr, flagKey, flagOutput, flagVerbose = prevAddr, prevKey, prevOutput, prevVerbose })
}

// execRootCmd runs huectl's real root command (the same one main() runs)
// with args, failing the test on error.
func execRootCmd(t *testing.T, args ...string) string {
	t.Helper()
	out, err := execRootCmdAllowError(t, args...)
	if err != nil {
		t.Fatalf("Execute(%v) error = %v, output = %q", args, err, out)
	}
	return out
}

// execRootCmdAllowError is like execRootCmd but returns the error
// instead of failing the test, for tests exercising an expected-failure
// path.
func execRootCmdAllowError(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs(args)
	t.Cleanup(func() { rootCmd.SetArgs(nil) })
	err := rootCmd.Execute()
	return buf.String(), err
}

func TestIntegration_Status(t *testing.T) {
	integrationEnv(t)

	out := execRootCmd(t, "status")
	if !strings.Contains(out, "bridge address:") {
		t.Errorf("status output = %q, want it to report the bridge address", out)
	}
}

func TestIntegration_LightList(t *testing.T) {
	integrationEnv(t)

	out := execRootCmd(t, "light", "list")
	t.Logf("light list output:\n%s", out)
}

func TestIntegration_LightListJSON(t *testing.T) {
	integrationEnv(t)

	out := execRootCmd(t, "light", "list", "--output", "json")
	var lights []huesdk.Light
	if err := json.Unmarshal([]byte(out), &lights); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; output = %q", err, out)
	}
	t.Logf("found %d light(s)", len(lights))

	if len(lights) > 0 {
		out := execRootCmd(t, "light", "get", lights[0].ID, "--output", "json")
		var got huesdk.Light
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v; output = %q", err, out)
		}
		if got.ID != lights[0].ID {
			t.Errorf("light get %s: got ID %q", lights[0].ID, got.ID)
		}
	}
}

func TestIntegration_RoomList(t *testing.T) {
	integrationEnv(t)

	execRootCmd(t, "room", "list")
}

// TestIntegration_NotFoundHint verifies wrapBridgeError's "run huectl
// light list" hint actually fires against the real bridge's ErrNotFound
// response shape (data: [] with a 2xx status), not just the synthetic
// errors the unit tests in errors_test.go construct.
func TestIntegration_NotFoundHint(t *testing.T) {
	integrationEnv(t)

	_, err := execRootCmdAllowError(t, "light", "get", "00000000-0000-0000-0000-000000000000")
	if err == nil {
		t.Fatal("Execute() error = nil, want error for a nonexistent light id")
	}
	if !strings.Contains(err.Error(), "huectl light list") {
		t.Errorf("error = %q, want it to mention \"huectl light list\"", err.Error())
	}
}
