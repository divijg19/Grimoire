package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestPicker_TravelSelectsAndTravels(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30

	m.openPickerFor("travel")
	if m.overlay != overlayPicker || m.picker.action != "travel" {
		t.Fatalf("travel picker did not open")
	}

	m.picker.cursor = 1 // whispering_woods
	m.activatePicker()
	if m.state.Meta.Location != "whispering_woods" {
		t.Fatalf("location = %q, want whispering_woods", m.state.Meta.Location)
	}
	if m.overlay != overlayNone {
		t.Fatalf("picker did not close after travel")
	}
}

func TestPicker_TravelBlocksLockedLocation(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Player.Level = 1

	m.openPickerFor("travel")
	for i, e := range m.picker.filtered() {
		if e.ID == "ember_caverns" {
			m.picker.cursor = i
		}
	}
	m.activatePicker()

	if m.state.Meta.Location == "ember_caverns" {
		t.Fatalf("locked location was entered")
	}
	if !strings.Contains(m.picker.message, "Requires level") {
		t.Fatalf("missing lock message: %q", m.picker.message)
	}
}

func TestPicker_UseConsumable(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Player.HP = 10
	m.state.Player.Inventory["healing_potion"] = 1

	m.openPickerFor("use")
	m.picker.cursor = 0
	m.activatePicker()

	if engine.HasItem(&m.state.Player, "healing_potion", 1) {
		t.Fatalf("potion was not consumed")
	}
	if m.state.Player.HP <= 10 {
		t.Fatalf("potion did not heal: %d", m.state.Player.HP)
	}
}

func TestPicker_BuyKeepsOpenAndRefreshes(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Meta.Location = "starting_village"
	m.state.Player.Gold = 500

	m.openPickerFor("buy")
	id := m.picker.filtered()[0].ID
	m.picker.cursor = 0
	m.activatePicker()

	if m.overlay != overlayPicker {
		t.Fatalf("buy picker should stay open")
	}
	if !engine.HasItem(&m.state.Player, id, 1) {
		t.Fatalf("bought item missing from inventory")
	}
}

func TestPicker_SearchFiltersEntries(t *testing.T) {
	o := newPickerOverlay()
	o.open("Test", "x", []pickerEntry{
		{ID: "alpha", Name: "Alpha"},
		{ID: "beta", Name: "Beta"},
	})
	o.search.SetValue("bet")

	got := o.filtered()
	if len(got) != 1 || got[0].ID != "beta" {
		t.Fatalf("filtered = %+v", got)
	}
}

func TestPicker_RendersWithinTerminal(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}} {
		m, _ := newCommandModel(t)
		m.width, m.height = size[0], size[1]
		m.openPickerFor("travel")

		out := m.renderPickerOverlay()
		if out == "" {
			t.Fatalf("empty picker render at %dx%d", size[0], size[1])
		}
		if w := lipgloss.Width(out); w > size[0] {
			t.Fatalf("picker width %d exceeds terminal %d", w, size[0])
		}
		if h := lipgloss.Height(out); h > size[1] {
			t.Fatalf("picker height %d exceeds terminal %d", h, size[1])
		}
	}
}
