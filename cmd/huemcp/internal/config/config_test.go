package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// isolate points the user config directory at a temp dir and clears the
// env vars, so tests never see the real machine's configs.
func isolate(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("relies on XDG_CONFIG_HOME, which os.UserConfigDir only honors on Linux")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv(EnvAddr, "")
	t.Setenv(EnvKey, "")
	return dir
}

func write(t *testing.T, dir, tool, body string) {
	t.Helper()
	path := filepath.Join(dir, tool, "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFind_Order(t *testing.T) {
	dir := isolate(t)

	if _, _, err := Find(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Find() with nothing = %v, want ErrNotFound", err)
	}

	write(t, dir, "huetui", `{"addr":"10.0.0.3","app_key":"tui","log_history":900}`)
	assertFind(t, "10.0.0.3", "tui", SourceHuetui)

	write(t, dir, "huectl", `{"addr":"10.0.0.2","app_key":"ctl","client_key":"x"}`)
	assertFind(t, "10.0.0.2", "ctl", SourceHuectl)

	write(t, dir, "huemcp", `{"addr":"10.0.0.1","app_key":"mcp"}`)
	assertFind(t, "10.0.0.1", "mcp", SourceHuemcp)

	t.Setenv(EnvAddr, "10.0.0.9")
	assertFind(t, "10.0.0.1", "mcp", SourceHuemcp) // env needs both values
	t.Setenv(EnvKey, "env")
	assertFind(t, "10.0.0.9", "env", SourceEnv)
}

func TestFind_SkipsIncompleteConfigs(t *testing.T) {
	dir := isolate(t)
	write(t, dir, "huemcp", `{"addr":"10.0.0.1"}`)
	write(t, dir, "huectl", `{"addr":"10.0.0.2","app_key":"ctl"}`)
	assertFind(t, "10.0.0.2", "ctl", SourceHuectl)
}

func TestFind_BrokenConfigIsAnError(t *testing.T) {
	dir := isolate(t)
	write(t, dir, "huemcp", `{not json`)
	if _, _, err := Find(); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("Find() = %v, want a parse error", err)
	}
}

func TestSave(t *testing.T) {
	dir := isolate(t)
	write(t, dir, "huectl", `{"addr":"10.0.0.2","app_key":"ctl"}`)

	path, err := Save(Connection{Addr: "10.0.0.1", AppKey: "new"})
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "huemcp", "config.json"); path != want {
		t.Errorf("saved to %s, want %s", path, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config permissions = %o, want 600", perm)
	}
	assertFind(t, "10.0.0.1", "new", SourceHuemcp)

	// huectl's file is untouched.
	data, _ := os.ReadFile(filepath.Join(dir, "huectl", "config.json"))
	if string(data) != `{"addr":"10.0.0.2","app_key":"ctl"}` {
		t.Errorf("huectl config changed: %s", data)
	}
}

func assertFind(t *testing.T, addr, key string, source Source) {
	t.Helper()
	conn, src, err := Find()
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}
	if conn.Addr != addr || conn.AppKey != key || src != source {
		t.Errorf("Find() = %+v from %q, want %s/%s from %q", conn, src, addr, key, source)
	}
}
