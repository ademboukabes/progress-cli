// Package config stores the app's files in ~/.config/progress-cli:
// session.json (the login token, never the password) and settings.json
// (preferences). Both are readable by their owner only.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// dir returns the config directory, creating it when needed.
func dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(home, ".config", "progress-cli")
	if err := os.MkdirAll(d, 0o700); err != nil {
		return "", err
	}
	return d, nil
}

// path returns the full path of a file in the config directory.
func path(name string) (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, name), nil
}

// writeJSON saves v as indented JSON with mode 0600. It writes a temporary
// file and renames it, so a crash never leaves a half-written file and an
// existing file with wider permissions is replaced, not reused.
func writeJSON(name string, v any) error {
	p, err := path(name)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), name+".*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // fails harmlessly once renamed
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// readJSON loads a file of the config directory into v.
func readJSON(name string, v any) error {
	p, err := path(name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
