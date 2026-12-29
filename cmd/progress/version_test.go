package main

import "testing"

func TestModuleVersion(t *testing.T) {
	for in, want := range map[string]string{
		"v1.1.2":                               "v1.1.2",
		"v1.1.3-0.20261229110817-9c838a3cc9b3": "v1.1.3-0.20261229110817-9c838a3cc9b3",
		"(devel)":                              "dev",
		"":                                     "dev",
	} {
		if got := moduleVersion(in); got != want {
			t.Errorf("moduleVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildVersionPrefersLdflags(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })
	version = "v9.9.9"
	if got := buildVersion(); got != "v9.9.9" {
		t.Errorf("buildVersion = %q, want the -ldflags value", got)
	}
}
