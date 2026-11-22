package config

import (
	"errors"
	"os"
	"testing"
)

func TestSaveLoadClear(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if _, err := Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load() before Save() error = %v, want os.ErrNotExist", err)
	}

	want := &Config{Addr: "192.168.1.10", AppKey: "app-key"}
	if err := Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if *got != *want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}

	if err := Clear(); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}
	if _, err := Load(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load() after Clear() error = %v, want os.ErrNotExist", err)
	}

	if err := Clear(); err != nil {
		t.Errorf("Clear() on an already-cleared config error = %v, want nil", err)
	}
}

func TestLogHistoryOrDefault(t *testing.T) {
	var nilCfg *Config
	if got := nilCfg.LogHistoryOrDefault(); got != DefaultLogHistory {
		t.Errorf("nil config = %d, want %d", got, DefaultLogHistory)
	}
	if got := (&Config{}).LogHistoryOrDefault(); got != DefaultLogHistory {
		t.Errorf("unset = %d, want %d", got, DefaultLogHistory)
	}
	if got := (&Config{LogHistory: 2000}).LogHistoryOrDefault(); got != 2000 {
		t.Errorf("set = %d, want 2000", got)
	}
}

func TestSave_FilePermissions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := Save(&Config{Addr: "a", AppKey: "b"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	path, err := Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file permissions = %o, want 0600", perm)
	}
}

func TestSave_OverwritesExisting(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if err := Save(&Config{Addr: "first", AppKey: "key1"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if err := Save(&Config{Addr: "second", AppKey: "key2"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if want := (&Config{Addr: "second", AppKey: "key2"}); *got != *want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}
