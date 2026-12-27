//go:build demo

package api

import "os"

// In demo builds (go build -tags demo), PROGRESS_DEMO_API points the client
// at the local fake server in demo/server instead of the real PROGRES API.
// Release builds never include this file.
func init() {
	if url := os.Getenv("PROGRESS_DEMO_API"); url != "" {
		defaultHosts = []string{url}
	}
}
