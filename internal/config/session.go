package config

import (
	"errors"
	"io/fs"
	"os"
)

const sessionFile = "session.json"

// Session is what is kept between runs to skip the login form. It holds the
// token the server issued, never the password.
type Session struct {
	Username string `json:"username"`
	Token    string `json:"token"`
	UUID     string `json:"uuid"`
}

// SaveSession writes the session to disk.
func SaveSession(s Session) error {
	return writeJSON(sessionFile, s)
}

// LoadSession reads the saved session. The error wraps fs.ErrNotExist when
// there is none.
func LoadSession() (Session, error) {
	var s Session
	err := readJSON(sessionFile, &s)
	return s, err
}

// ClearSession removes the saved session. Having none is not an error.
func ClearSession() error {
	p, err := path(sessionFile)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
