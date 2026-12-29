package api

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The PROGRES token is a JWT. The client never verifies its signature (the
// server does); it only reads two claims: the student's uuid, which the API
// paths need, and exp, to skip a request that would get a 401.

// uuidClaims lists the claims that may hold the student's uuid, most likely
// first. Current tokens use "uuid"; the others are kept for older ones.
var uuidClaims = []string{"uuid", "sub", "identifiant", "userId", "user_id", "uid", "id"}

// parseClaims decodes the payload of a JWT.
func parseClaims(token string) (map[string]json.RawMessage, error) {
	parts := strings.SplitN(token, ".", 3)
	if len(parts) != 3 {
		return nil, errors.New("malformed JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decoding JWT: %w", err)
	}
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("parsing JWT: %w", err)
	}
	return claims, nil
}

// TokenUUID returns the student uuid stored in the token. A uuid-shaped
// value wins over any other candidate claim; otherwise the first non-empty
// one is returned.
func TokenUUID(token string) (string, error) {
	claims, err := parseClaims(token)
	if err != nil {
		return "", err
	}
	return uuidFromClaims(claims), nil
}

func uuidFromClaims(claims map[string]json.RawMessage) string {
	var first string
	for _, key := range uuidClaims {
		v := claimString(claims[key])
		if v == "" {
			continue
		}
		if IsUUID(v) {
			return v
		}
		if first == "" {
			first = v
		}
	}
	return first
}

// claimString reads a string or integer claim; anything else gives "".
func claimString(raw json.RawMessage) string {
	if raw == nil {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil && n != 0 {
		return strconv.FormatInt(n, 10)
	}
	return ""
}

// TokenExpired reports whether the token's exp claim is before now. A token
// whose expiry cannot be read is not considered expired: the server decides.
func TokenExpired(token string, now time.Time) bool {
	claims, err := parseClaims(token)
	if err != nil {
		return false
	}
	var exp float64
	if json.Unmarshal(claims["exp"], &exp) != nil || exp == 0 {
		return false
	}
	return now.After(time.Unix(int64(exp), 0))
}

// IsUUID reports whether s has the canonical 8-4-4-4-12 uuid layout.
func IsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return false
			}
		}
	}
	return true
}
