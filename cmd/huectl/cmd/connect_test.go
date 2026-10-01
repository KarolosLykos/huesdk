package cmd

import (
	"strings"
	"testing"

	"github.com/karoloslykos/huesdk/cmd/huectl/internal/config"
)

func TestResolveConnection_FlagsTakePrecedence(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HUE_BRIDGE_ADDR", "env-addr")
	t.Setenv("HUE_APP_KEY", "env-key")
	if err := config.Save(&config.Config{Addr: "config-addr", AppKey: "config-key"}); err != nil {
		t.Fatalf("config.Save() error = %v", err)
	}

	conn, err := resolveConnection("flag-addr", "flag-key")
	if err != nil {
		t.Fatalf("resolveConnection() error = %v", err)
	}
	if conn.Addr != "flag-addr" || conn.AppKey != "flag-key" {
		t.Errorf("conn = %+v, want flag values", conn)
	}
}

func TestResolveConnection_EnvTakesPrecedenceOverConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HUE_BRIDGE_ADDR", "env-addr")
	t.Setenv("HUE_APP_KEY", "env-key")
	if err := config.Save(&config.Config{Addr: "config-addr", AppKey: "config-key"}); err != nil {
		t.Fatalf("config.Save() error = %v", err)
	}

	conn, err := resolveConnection("", "")
	if err != nil {
		t.Fatalf("resolveConnection() error = %v", err)
	}
	if conn.Addr != "env-addr" || conn.AppKey != "env-key" {
		t.Errorf("conn = %+v, want env values", conn)
	}
}

func TestResolveConnection_FallsBackToConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.Save(&config.Config{Addr: "config-addr", AppKey: "config-key", ClientKey: "config-client-key"}); err != nil {
		t.Fatalf("config.Save() error = %v", err)
	}

	conn, err := resolveConnection("", "")
	if err != nil {
		t.Fatalf("resolveConnection() error = %v", err)
	}
	if conn.Addr != "config-addr" || conn.AppKey != "config-key" || conn.ClientKey != "config-client-key" {
		t.Errorf("conn = %+v, want config values", conn)
	}
}

func TestResolveConnection_MixesSourcesPerField(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.Save(&config.Config{Addr: "config-addr", AppKey: "config-key"}); err != nil {
		t.Fatalf("config.Save() error = %v", err)
	}

	conn, err := resolveConnection("flag-addr", "")
	if err != nil {
		t.Fatalf("resolveConnection() error = %v", err)
	}
	if conn.Addr != "flag-addr" || conn.AppKey != "config-key" {
		t.Errorf("conn = %+v, want addr from flag and key from config", conn)
	}
}

func TestResolveConnection_NoneConfiguredReturnsHelpfulError(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	_, err := resolveConnection("", "")
	if err == nil {
		t.Fatal("resolveConnection() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "huectl login") {
		t.Errorf("error = %q, want it to mention \"huectl login\"", err.Error())
	}
}
