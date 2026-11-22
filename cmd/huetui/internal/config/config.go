// Package config reads and writes huetui's saved bridge connection to a
// JSON file under the user's config directory.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config is the bridge connection huetui persists between runs, plus
// the few settings a user can tune by editing the file.
type Config struct {
	Addr   string `json:"addr"`
	AppKey string `json:"app_key"`

	// LogHistory is how many activity log entries huetui keeps in memory
	// (and lets you scroll back through). 0 or unset means
	// DefaultLogHistory.
	LogHistory int `json:"log_history,omitempty"`
}

// DefaultLogHistory is the activity log size when the config file
// doesn't set log_history.
const DefaultLogHistory = 500

// LogHistoryOrDefault returns the configured activity log size, or
// DefaultLogHistory if none is set. It's safe to call on a nil Config.
func (c *Config) LogHistoryOrDefault() int {
	if c == nil || c.LogHistory <= 0 {
		return DefaultLogHistory
	}
	return c.LogHistory
}

// dirName is the subdirectory this package creates under the user's
// config directory (e.g. ~/.config/huetui on Linux).
const dirName = "huetui"

// Path returns the file huetui's config is stored at.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(dir, dirName, "config.json"), nil
}

// Load reads the saved config. It returns an error wrapping
// os.ErrNotExist if huetui has never completed login.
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
