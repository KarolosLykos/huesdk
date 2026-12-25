// Package config finds huemcp's bridge connection and saves the one
// "huemcp login" creates.
//
// huemcp reuses a pairing that already exists rather than asking for its
// own. It looks, in order, at:
//
//  1. the HUE_BRIDGE_ADDR and HUE_APP_KEY environment variables
//  2. its own config file (~/.config/huemcp/config.json on Linux)
//  3. huectl's config file
//  4. huetui's config file
//
// It only ever reads huectl's and huetui's files, never writes them.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Connection is a bridge address and application key.
type Connection struct {
	Addr   string `json:"addr"`
	AppKey string `json:"app_key"`
}

// Source says where a Connection came from, for "huemcp status" and for
// error messages.
type Source string

// The places a connection can come from.
const (
	SourceEnv    Source = "environment (HUE_BRIDGE_ADDR, HUE_APP_KEY)"
	SourceHuemcp Source = "huemcp config"
	SourceHuectl Source = "huectl config"
	SourceHuetui Source = "huetui config"
)

// Env var names, the same ones huectl and the integration tests use.
const (
	EnvAddr = "HUE_BRIDGE_ADDR"
	EnvKey  = "HUE_APP_KEY"
)

// ErrNotFound means no connection was found anywhere.
var ErrNotFound = errors.New("no Hue bridge connection found")

// Path returns the path of a tool's config file under the user config
// directory, e.g. ~/.config/huemcp/config.json for "huemcp".
func Path(tool string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config directory: %w", err)
	}
	return filepath.Join(dir, tool, "config.json"), nil
}

// Find returns the first usable connection in lookup order, and where it
// came from. It returns ErrNotFound if there's none.
func Find() (Connection, Source, error) {
	if addr, key := os.Getenv(EnvAddr), os.Getenv(EnvKey); addr != "" && key != "" {
		return Connection{Addr: addr, AppKey: key}, SourceEnv, nil
	}
	for _, c := range []struct {
		tool   string
		source Source
	}{
		{"huemcp", SourceHuemcp},
		{"huectl", SourceHuectl},
		{"huetui", SourceHuetui},
	} {
		conn, err := load(c.tool)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return Connection{}, "", err
		}
		if conn.Addr != "" && conn.AppKey != "" {
			return conn, c.source, nil
		}
	}
	return Connection{}, "", ErrNotFound
}

func load(tool string) (Connection, error) {
	path, err := Path(tool)
	if err != nil {
		return Connection{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Connection{}, err
	}
	var conn Connection
	if err := json.Unmarshal(data, &conn); err != nil {
		return Connection{}, fmt.Errorf("read %s: %w", path, err)
	}
	return conn, nil
}

// Save writes conn to huemcp's own config file, readable only by the
// current user.
func Save(conn Connection) (string, error) {
	path, err := Path("huemcp")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(conn, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
