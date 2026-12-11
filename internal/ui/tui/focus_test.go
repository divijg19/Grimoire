package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(m *model, msg tea.Msg) *model {
	next, _ := m.Update(msg)
	mm := next.(model)
	return &mm
}

func TestFocus_CyclesForwardAndBackward(t *testing.T) {
	m, _ := newCommandModel(t)
	if m.focus != focusInput {
		t.Fatalf("initial focus = %d, want input", m.focus)
	}

	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != focusRail {
		t.Fatalf("third focus = %d, want rail", m.focus)
	}

	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != focusInput {
		t.Fatalf("focus did not wrap to input: %d", m.focus)
	}

	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.focus != focusRail {
		t.Fatalf("shift+tab = %d, want rail", m.focus)
	}
}

func TestFocus_EscapeReturnsToInput(t *testing.T) {
	m, _ := newCommandModel(t)
	m.setFocus(focusLog)

	m = press(m, tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.focus != focusInput {
		t.Fatalf("esc focus = %d, want input", m.focus)
	}
}

func TestFocus_RailSkippedOutsidePackPanel(t *testing.T) {
	m, _ := newCommandModel(t)
	m.panel = panelShop
	m.setFocus(focusInput)

	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != focusLog {
		t.Fatalf("focus = %d, want log", m.focus)
	}
	m = press(m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.focus != focusInput {
		t.Fatalf("focus = %d, want input (no rail in shop panel)", m.focus)
	}
}

func TestPack_MoveAndOpenInventory(t *testing.T) {
	m, _ := newCommandModel(t)
	m.packRows = 5

	m.movePack(1)
	if m.packCursor != 1 {
		t.Fatalf("pack cursor = %d, want 1", m.packCursor)
	}
	m.movePack(100)
	ids := m.packItemIDs()
	if m.packCursor != len(ids)-1 {
		t.Fatalf("pack cursor = %d, want %d", m.packCursor, len(ids)-1)
	}
	m.movePack(-100)
	if m.packCursor != 0 {
		t.Fatalf("pack cursor = %d, want 0", m.packCursor)
	}

	m.packCursor = 1
	m.openInventoryFromRail()
	if m.overlay != overlayInventory {
		t.Fatalf("inventory did not open")
	}
	selected, ok := m.inventory.selectedEntry(m.state)
	if !ok || selected.ID != ids[1] {
		t.Fatalf("inventory did not focus the rail selection: %+v", selected)
	}
}

func TestMouseClick_FocusesRegions(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 24
	m.layout()

	// Log area.
	m = press(m, tea.MouseClickMsg{X: 5, Y: 10, Button: tea.MouseLeft})
	if m.focus != focusLog {
		t.Fatalf("log click focus = %d, want log", m.focus)
	}

	// Input area (above the footer).
	m = press(m, tea.MouseClickMsg{X: 5, Y: 21, Button: tea.MouseLeft})
	if m.focus != focusInput {
		t.Fatalf("input click focus = %d, want input", m.focus)
	}

	// Pack rail: first click selects, second opens the overlay.
	m = press(m, tea.MouseClickMsg{X: 90, Y: 7, Button: tea.MouseLeft})
	if m.focus != focusRail {
		t.Fatalf("rail click focus = %d, want rail", m.focus)
	}
	m = press(m, tea.MouseClickMsg{X: 90, Y: 7, Button: tea.MouseLeft})
	if m.overlay != overlayInventory {
		t.Fatalf("double click did not open the inventory")
	}
}
