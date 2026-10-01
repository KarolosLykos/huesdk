// Package config reads and writes huectl's saved bridge connection —
// the result of "huectl login" — to a JSON file under the user's config
// directory.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the bridge connection huectl persists between runs.
type Config struct {
	Addr   string `json:"addr"`
	AppKey string `json:"app_key"`
	// ClientKey is the DTLS pre-shared key for entertainment streaming
	// (see huesdk.RegistrationResult.ClientKey). Empty when the
	// connection was saved via "huectl login --addr --key" rather than
	// a fresh registration, since the bridge can't re-issue a lost
	// client key.
	ClientKey string `json:"client_key,omitempty"`
}

// dirName is the subdirectory this package creates under the user's
// config directory (e.g. ~/.config/huectl on Linux).
const dirName = "huectl"

// Path returns the file huectl's config is stored at.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(dir, dirName, "config.json"), nil
}

// Load reads the saved config. It returns an error wrapping
// os.ErrNotExist if "huectl login" has never been run (check with
// errors.Is(err, os.ErrNotExist)).
func Load() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &cfg, nil
}

// Save writes cfg to the config file, creating its parent directory if
// needed. The file is created with 0600 permissions, since it holds a
// live application key.
func Save(cfg *Config) error {
	path, err := Path()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// Clear removes the saved config file. It is not an error if one
// doesn't exist.
func Clear() error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
