package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// tempHome points the config directory at a fresh temporary home.
func tempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	return filepath.Join(home, ".config", "progress-cli")
}

func TestSessionRoundTrip(t *testing.T) {
	tempHome(t)
	want := Session{Username: "202300000000", Token: "a.b.c", UUID: "00000000-0000-4000-8000-000000000001"}
	if err := SaveSession(want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSession()
	if err != nil || got != want {
		t.Fatalf("LoadSession = %+v, %v; want %+v", got, err, want)
	}
}

func TestLoadSessionMissing(t *testing.T) {
	tempHome(t)
	if _, err := LoadSession(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestClearSession(t *testing.T) {
	tempHome(t)
	if err := ClearSession(); err != nil {
		t.Fatalf("clearing without a session: %v", err)
	}
	if err := SaveSession(Session{Token: "t"}); err != nil {
		t.Fatal(err)
	}
	if err := ClearSession(); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSession(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("session still there after ClearSession: %v", err)
	}
}

// The session file holds a login token: only its owner may read it, even
// when an older file had wider permissions.
func TestSessionFileIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions")
	}
	d := tempHome(t)
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, sessionFile)
	if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SaveSession(Session{Token: "t"}); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]fs.FileMode{p: 0o600, d: 0o700} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s: mode %o, want %o", filepath.Base(path), got, want)
		}
	}
}

func TestNoTempFilesLeft(t *testing.T) {
	d := tempHome(t)
	for i := 0; i < 3; i++ {
		if err := SaveSession(Session{Token: "t"}); err != nil {
			t.Fatal(err)
		}
		if err := SaveSettings(Settings{Lang: "fr"}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("files = %v, want only session.json and settings.json", names)
	}
}

func TestSettings(t *testing.T) {
	d := tempHome(t)
	if got := LoadSettings(); got != (Settings{}) {
		t.Errorf("defaults = %+v", got)
	}
	if err := SaveSettings(Settings{Lang: "fr"}); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(); got.Lang != "fr" {
		t.Errorf("Lang = %q, want fr", got.Lang)
	}
	// A corrupt file falls back to the defaults instead of failing.
	if err := os.WriteFile(filepath.Join(d, settingsFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(); got != (Settings{}) {
		t.Errorf("corrupt file: %+v, want defaults", got)
	}
}

// Logging out removes the session but keeps the preferences.
func TestClearSessionKeepsSettings(t *testing.T) {
	tempHome(t)
	_ = SaveSettings(Settings{Lang: "fr"})
	_ = SaveSession(Session{Token: "t"})
	if err := ClearSession(); err != nil {
		t.Fatal(err)
	}
	if LoadSettings().Lang != "fr" {
		t.Error("settings lost on logout")
	}
}
