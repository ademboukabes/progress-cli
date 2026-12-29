package config

const settingsFile = "settings.json"

// Settings are user preferences. They live apart from the session so that
// logging out keeps them.
type Settings struct {
	Lang string `json:"lang,omitempty"`
}

// LoadSettings reads the saved preferences. A missing or unreadable file
// gives the defaults: preferences are never worth failing for.
func LoadSettings() Settings {
	var s Settings
	if err := readJSON(settingsFile, &s); err != nil {
		return Settings{}
	}
	return s
}

// SaveSettings writes the preferences.
func SaveSettings(s Settings) error {
	return writeJSON(settingsFile, s)
}
