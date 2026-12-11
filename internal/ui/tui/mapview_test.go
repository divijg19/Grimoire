package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/adapters"
	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ui"
)

func mapTestModel(t *testing.T) *model {
	t.Helper()
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	if _, err := engine.Embark(m.state, adapters.NewSeededMathRNG(7)); err != nil {
		t.Fatalf("embark: %v", err)
	}
	return m
}

func TestMapOverlay_OpenAndClose(t *testing.T) {
	m := mapTestModel(t)
	m.execute("map")
	if m.overlay != overlayMap {
		t.Fatalf("map did not open the overlay")
	}

	m = press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.overlay != overlayNone {
		t.Fatalf("esc did not close the map")
	}
}

func TestMapOverlay_CursorMoves(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()
	start := m.mapOverlay.cursor

	moved := false
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyUp},
		{Code: tea.KeyDown},
		{Code: tea.KeyLeft},
		{Code: tea.KeyRight},
	} {
		m = press(m, key)
		if m.mapOverlay.cursor != start {
			moved = true
		}
	}
	if !moved {
		t.Fatalf("cursor never moved from %q", start)
	}
}

func TestMapOverlay_EnterTravels(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()

	target := engine.AdjacentNodes(m.state)[0]
	m.mapOverlay.cursor = target.ID
	m = press(m, tea.KeyPressMsg{Code: tea.KeyEnter})

	if m.state.Expedition.Current != target.ID {
		t.Fatalf("current = %q, want %q", m.state.Expedition.Current, target.ID)
	}
}

func TestMapOverlay_FilterAndZoom(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()

	before := m.mapOverlay.filter
	m = press(m, tea.KeyPressMsg{Code: ']', Text: "]"})
	if m.mapOverlay.filter == before {
		t.Fatalf("] did not cycle the filter")
	}

	m = press(m, tea.KeyPressMsg{Code: '+', Text: "+"})
	if m.mapOverlay.zoom != 2 {
		t.Fatalf("zoom = %d, want 2", m.mapOverlay.zoom)
	}
	m = press(m, tea.KeyPressMsg{Code: '-', Text: "-"})
	if m.mapOverlay.zoom != 1 {
		t.Fatalf("zoom = %d, want 1", m.mapOverlay.zoom)
	}
}

func TestMapOverlay_MouseClickSelects(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()

	target := engine.AdjacentNodes(m.state)[0]
	render := renderExpeditionGrid(m.state.Expedition, m.mapOverlay.cursor, m.mapOverlay.zoom, m.mapOverlay.filter, "")
	pos, ok := render.Positions[target.ID]
	if !ok {
		t.Fatalf("adjacent node is not rendered")
	}

	originX := outerMarginLeft + 1 + 1
	originY := outerMarginTop + 1 + 3
	m = press(m, tea.MouseClickMsg{X: originX + pos[0], Y: originY + pos[1], Button: tea.MouseLeft})
	if m.mapOverlay.cursor != target.ID {
		t.Fatalf("click selected %q, want %q", m.mapOverlay.cursor, target.ID)
	}
}

func TestRenderExpeditionGrid_PositionsAndGlyphs(t *testing.T) {
	m := mapTestModel(t)
	exp := m.state.Expedition
	render := renderExpeditionGrid(exp, exp.Start, 2, 0, "")

	start := exp.Nodes[exp.Start]
	pos := render.Positions[start.ID]
	if pos[0] != start.X*render.CellW || pos[1] != start.Y {
		t.Fatalf("start position = %v, want (%d,%d)", pos, start.X*render.CellW, start.Y)
	}

	t.Cleanup(func() { _ = ui.SetGlyphs("fancy") })
	if err := ui.SetGlyphs("ascii"); err != nil {
		t.Fatalf("set glyphs: %v", err)
	}
	render = renderExpeditionGrid(exp, exp.Start, 1, 0, "")
	joined := ""
	for _, line := range render.Lines {
		joined += line
	}
	if joined == "" {
		t.Fatalf("empty map render")
	}
}

func TestMapOverlay_RendersWithinTerminal(t *testing.T) {
	t.Cleanup(func() { _ = ui.SetGlyphs("fancy") })
	for _, glyphs := range ui.GlyphNames() {
		if err := ui.SetGlyphs(glyphs); err != nil {
			t.Fatalf("set glyphs %q: %v", glyphs, err)
		}
		for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}} {
			m := mapTestModel(t)
			m.width, m.height = size[0], size[1]
			m.openMapOverlay()

			out := m.renderMapOverlay()
			if out == "" {
				t.Fatalf("empty map render at %dx%d", size[0], size[1])
			}
			if w := lipgloss.Width(out); w > size[0] {
				t.Fatalf("map width %d exceeds terminal %d", w, size[0])
			}
			if h := lipgloss.Height(out); h > size[1] {
				t.Fatalf("map height %d exceeds terminal %d", h, size[1])
			}
		}
	}
}

func TestMapOverlay_BossConfirmation(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()
	m.mapOverlay.cursor = m.state.Expedition.Boss

	m = press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mapOverlay.pendingTravel != m.state.Expedition.Boss {
		t.Fatalf("boss travel was not armed")
	}
	if !strings.Contains(m.mapOverlay.message, "Press Enter again") {
		t.Fatalf("missing confirmation message: %q", m.mapOverlay.message)
	}
}

func TestMapOverlay_LegendToggle(t *testing.T) {
	m := mapTestModel(t)
	m.openMapOverlay()

	m = press(m, tea.KeyPressMsg{Code: 'g', Text: "g"})
	if !m.mapOverlay.showLegend {
		t.Fatalf("legend did not toggle on")
	}
	m = press(m, tea.KeyPressMsg{Code: 'g', Text: "g"})
	if m.mapOverlay.showLegend {
		t.Fatalf("legend did not toggle off")
	}
}
