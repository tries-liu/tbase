package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config is the per-user app configuration (remembered workspaces).
type Config struct {
	Recent []string `json:"recent"`
	Last   string   `json:"last,omitempty"` // most recently opened workspace
}

// ConfigDir returns %AppData%\tbase.
func ConfigDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "tbase")
}

func configPath() string { return filepath.Join(ConfigDir(), "config.json") }

// LoadConfig reads the config file, returning an empty config if missing.
func LoadConfig() Config {
	var c Config
	if data, err := os.ReadFile(configPath()); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	return c
}

// Remember moves root to the front of the recent list and saves the config.
func (c *Config) Remember(root string) {
	out := []string{root}
	for _, r := range c.Recent {
		if !strings.EqualFold(r, root) {
			out = append(out, r)
		}
	}
	if len(out) > 8 {
		out = out[:8]
	}
	c.Recent = out
	c.Last = root
	_ = c.Save()
}

// Save writes the config back to disk.
func (c Config) Save() error {
	if err := os.MkdirAll(ConfigDir(), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0o644)
}
