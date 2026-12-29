package api

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func jwt(t *testing.T, claims map[string]any) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
}

func TestTokenUUID(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	tests := []struct {
		name   string
		claims map[string]any
		want   string
	}{
		{"uuid claim", map[string]any{"uuid": id}, id},
		{"uuid shape wins over order", map[string]any{"sub": "202300000000", "uuid": id}, id},
		{"uuid shape in a later claim", map[string]any{"uuid": "x", "id": id}, id},
		{"first value as fallback", map[string]any{"sub": "202300000000", "id": 7}, "202300000000"},
		{"integer claim", map[string]any{"id": 42}, "42"},
		{"nothing usable", map[string]any{"exp": 1}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TokenUUID(jwt(t, tt.claims))
			if err != nil || got != tt.want {
				t.Errorf("TokenUUID = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestTokenUUIDMalformed(t *testing.T) {
	for _, tok := range []string{"", "abc", "a.!!!.c", "a." + base64.RawURLEncoding.EncodeToString([]byte("[1]")) + ".c"} {
		if _, err := TokenUUID(tok); err == nil {
			t.Errorf("TokenUUID(%q): want an error", tok)
		}
	}
}

func TestTokenExpired(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{"past", jwt(t, map[string]any{"exp": now.Add(-time.Minute).Unix()}), true},
		{"future", jwt(t, map[string]any{"exp": now.Add(time.Hour).Unix()}), false},
		{"no exp", jwt(t, map[string]any{"uuid": "x"}), false},
		{"unreadable", "not-a-jwt", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TokenExpired(tt.token, now); got != tt.want {
				t.Errorf("TokenExpired = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsUUID(t *testing.T) {
	for s, want := range map[string]bool{
		"123e4567-e89b-12d3-a456-426614174000": true,
		"123E4567-E89B-12D3-A456-426614174000": true,
		"123e4567e89b12d3a456426614174000":     false,
		"123e4567-e89b-12d3-a456-42661417400z": false,
		"202300000000":                         false,
		"":                                     false,
	} {
		if got := IsUUID(s); got != want {
			t.Errorf("IsUUID(%q) = %v, want %v", s, got, want)
		}
	}
}
