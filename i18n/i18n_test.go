package i18n

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]Lang{"fr": FR, "FR": FR, "french": FR, "fr_FR.UTF-8": FR, "en": EN, "English": EN} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %v, %v", in, got, ok)
		}
	}
	if _, ok := Parse("de"); ok {
		t.Error("unknown language should not parse")
	}
}

func TestTranslate(t *testing.T) {
	defer Set(EN)
	if got := T("Log out"); got != "Log out" {
		t.Errorf("English: %q", got)
	}
	Set(FR)
	if got := T("Log out"); got != "Se déconnecter" {
		t.Errorf("French: %q", got)
	}
	if got := T("not in the catalog"); got != "not in the catalog" {
		t.Errorf("missing translation should fall back to English: %q", got)
	}
	if got := Tf("Credits earned: %.0f", 30.0); got != "Crédits acquis : 30" {
		t.Errorf("Tf: %q", got)
	}
}
