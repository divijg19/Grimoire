package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestWideLayout_UsesThreeColumns(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 140, 40
	availW, availH := renderArea(m.width, m.height)

	left, center, right, wide := m.columns(availW)
	if !wide {
		t.Fatalf("140 columns should use the wide layout")
	}
	if left+center+right+2*wideGapCols != availW {
		t.Fatalf("columns do not fill the width: %d+%d+%d != %d", left, center, right, availW)
	}
	if left < 20 || center < 40 || right < 28 {
		t.Fatalf("unusable wide columns: left=%d center=%d right=%d", left, center, right)
	}

	m.layout()
	if m.viewport.Width() < 40 {
		t.Fatalf("wide viewport width = %d", m.viewport.Width())
	}

	out := m.View().Content
	if w := lipgloss.Width(out); w > m.width {
		t.Fatalf("wide view width %d exceeds terminal %d", w, m.width)
	}
	if h := lipgloss.Height(out); h > m.height {
		t.Fatalf("wide view height %d exceeds terminal %d", h, m.height)
	}
	if availH < 40 {
		t.Fatalf("unexpected render area height %d", availH)
	}
}

func TestWideLayout_MouseClickFocusesRail(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 140, 40
	m.layout()

	availW, _ := renderArea(m.width, m.height)
	left, center, _, _ := m.columns(availW)
	railStart := 1 + left + wideGapCols + center + wideGapCols

	next, _ := m.Update(tea.MouseClickMsg{X: railStart + 5, Y: 7, Button: tea.MouseLeft})
	mm := next.(model)
	if mm.focus != focusRail {
		t.Fatalf("wide rail click focus = %d, want rail", mm.focus)
	}
}

func TestCompactLayout_SingleColumn(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 70, 24
	m.layout()

	if m.viewport.Width() < 50 {
		t.Fatalf("compact viewport width = %d", m.viewport.Width())
	}
	targets := m.focusTargets()
	if len(targets) != 2 {
		t.Fatalf("compact focus targets = %v, want input and log only", targets)
	}

	out := m.View().Content
	if w := lipgloss.Width(out); w > m.width {
		t.Fatalf("compact view width %d exceeds terminal %d", w, m.width)
	}
	if h := lipgloss.Height(out); h > m.height {
		t.Fatalf("compact view height %d exceeds terminal %d", h, m.height)
	}
}
