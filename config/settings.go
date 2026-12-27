package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings are user preferences. They live apart from the session so that
// logging out keeps them.
type Settings struct {
	Lang string `json:"lang,omitempty"`
}

func settingsPath() (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "settings.json"), nil
}

// LoadSettings reads the saved preferences; a missing file gives defaults.
func LoadSettings() Settings {
	var s Settings
	path, err := settingsPath()
	if err != nil {
		return s
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

// SaveSettings writes the preferences.
func SaveSettings(s Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
