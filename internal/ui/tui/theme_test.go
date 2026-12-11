package tui

import "testing"

func TestThemeCommand_SwitchesCyclesAndRejects(t *testing.T) {
	t.Cleanup(func() { _ = SetTheme("grimoire") })
	if err := SetTheme("grimoire"); err != nil {
		t.Fatalf("reset theme: %v", err)
	}

	m, _ := newCommandModel(t)
	m.execute("theme tokyonight")
	if CurrentTheme() != "tokyonight" {
		t.Fatalf("theme = %q, want tokyonight", CurrentTheme())
	}

	m.execute("theme")
	if CurrentTheme() == "tokyonight" {
		t.Fatalf("theme did not cycle")
	}

	m.execute("theme nope")
	if !hasLogContaining(m, "unknown theme") {
		t.Fatalf("missing unknown-theme error: %v", m.logs)
	}
}

func TestSetTheme_AllThemesRender(t *testing.T) {
	t.Cleanup(func() { _ = SetTheme("grimoire") })

	for _, name := range ThemeNames() {
		if err := SetTheme(name); err != nil {
			t.Fatalf("set theme %q: %v", name, err)
		}
		m, _ := newCommandModel(t)
		m.width, m.height = 100, 30
		if out := m.View().Content; out == "" {
			t.Fatalf("theme %q rendered an empty view", name)
		}
	}
}
