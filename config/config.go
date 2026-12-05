package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Credentials stores saved login information.
type Credentials struct {
	Username string `json:"username"`
	Token    string `json:"token"`
	UUID     string `json:"uuid"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "progress-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "session.json"), nil
}

// Save writes credentials to disk for session persistence.
func Save(creds Credentials) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// Load reads saved credentials from disk.
func Load() (Credentials, error) {
	path, err := configPath()
	if err != nil {
		return Credentials{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Credentials{}, err
	}
	var creds Credentials
	return creds, json.Unmarshal(data, &creds)
}

// Clear removes the saved session.
func Clear() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	return os.Remove(path)
}
