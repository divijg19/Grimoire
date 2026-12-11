package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestUpdate_EscapeReturnsToPackPanel(t *testing.T) {
	m, _ := newCommandModel(t)
	m.panel = panelShop

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	mm := next.(model)
	if mm.panel != panelPack {
		t.Fatalf("esc left panel at %d", mm.panel)
	}
}

func TestUpdate_HistoryNavigation(t *testing.T) {
	m, _ := newCommandModel(t)
	m.history = []string{"first", "second"}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	mm := next.(model)
	if mm.input.Value() != "second" {
		t.Fatalf("up = %q, want second", mm.input.Value())
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	mm = next.(model)
	if mm.input.Value() != "first" {
		t.Fatalf("second up = %q, want first", mm.input.Value())
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	mm = next.(model)
	if mm.input.Value() != "second" {
		t.Fatalf("down = %q, want second", mm.input.Value())
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	mm = next.(model)
	if mm.input.Value() != "" {
		t.Fatalf("down past the end = %q, want empty", mm.input.Value())
	}
}

func TestView_ZeroSizeAndQuitting(t *testing.T) {
	state := engine.DefaultState()
	m := newModel(&state, nil, fixedRNG{})
	if got := m.View().Content; got != "Loading..." {
		t.Fatalf("zero-size view = %q", got)
	}

	m.quitting = true
	if got := m.View().Content; got != "" {
		t.Fatalf("quitting view = %q", got)
	}
}

func TestTruncateText_Edges(t *testing.T) {
	cases := map[string]struct {
		in    string
		width int
		want  string
	}{
		"zero":    {"abc", 0, ""},
		"one":     {"abc", 1, "…"},
		"exact":   {"abc", 3, "abc"},
		"shorter": {"abcdef", 4, "abc…"},
	}
	for name, tc := range cases {
		if got := truncateText(tc.in, tc.width); got != tc.want {
			t.Fatalf("%s: truncateText(%q,%d) = %q, want %q", name, tc.in, tc.width, got, tc.want)
		}
	}
}

func TestBars_ZeroAndOverflow(t *testing.T) {
	if got := simpleBar(0, 0, 4); got != "[    ]" {
		t.Fatalf("simpleBar zero max = %q", got)
	}
	if got := ratioBar(200, 100, 10); strings.Count(got, "█") != 10 {
		t.Fatalf("ratioBar overflow not clamped: %q", got)
	}
	if got := simpleBar(-5, 10, 10); strings.Contains(got, "●") {
		t.Fatalf("simpleBar negative not clamped: %q", got)
	}
}

func TestAddLines_CapsLog(t *testing.T) {
	m, _ := newCommandModel(t)
	lines := make([]string, 350)
	for i := range lines {
		lines[i] = "line"
	}
	m.addLines(lines...)
	if len(m.logs) != 300 {
		t.Fatalf("log length = %d, want 300", len(m.logs))
	}
}

func TestLayout_LogGetsUsableHeightAtStandardTerminal(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 24
	m.layout()

	if m.viewport.Height() < 5 {
		t.Fatalf("event log height = %d, want at least 5 at 100x24", m.viewport.Height())
	}
}

func TestSimpleBar_SinglePointShowsCell(t *testing.T) {
	if got := simpleBar(1, 12, 10); !strings.Contains(got, "●") {
		t.Fatalf("single SP point rendered no symbol: %q", got)
	}
	if got := ratioBar(1, 100, 10); !strings.Contains(got, "█") {
		t.Fatalf("single HP point rendered no symbol: %q", got)
	}
}
