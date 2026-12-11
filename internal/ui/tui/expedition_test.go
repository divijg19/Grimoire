package tui

import (
	"strings"
	"testing"

	"github.com/divijg19/Grimoire/internal/adapters"
	"github.com/divijg19/Grimoire/internal/engine"
)

func TestMapPanel_RendersExpedition(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 140, 40
	if _, err := engine.Embark(m.state, adapters.NewSeededMathRNG(1)); err != nil {
		t.Fatalf("embark: %v", err)
	}

	out := renderMapPanel(m.state, 30, 20)
	if out == "" {
		t.Fatalf("empty map render")
	}
	for _, want := range []string{"Expedition", "@", "bare"} {
		if !strings.Contains(out, want) {
			t.Fatalf("map render missing %q:\n%s", want, out)
		}
	}
}

func TestTravelPicker_UsesAdjacentNodes(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	if _, err := engine.Embark(m.state, adapters.NewSeededMathRNG(2)); err != nil {
		t.Fatalf("embark: %v", err)
	}

	m.openPickerFor("travel")
	entries := m.picker.filtered()
	adjacent := engine.AdjacentNodes(m.state)
	if len(entries) != len(adjacent) {
		t.Fatalf("picker entries = %d, adjacent = %d", len(entries), len(adjacent))
	}
	for _, e := range entries {
		if m.state.Expedition.Nodes[e.ID] == nil {
			t.Fatalf("picker entry %q is not a map node", e.ID)
		}
	}
}

func TestTravelCommand_MovesOnExpedition(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	if _, err := engine.Embark(m.state, adapters.NewSeededMathRNG(3)); err != nil {
		t.Fatalf("embark: %v", err)
	}

	target := engine.AdjacentNodes(m.state)[0]
	m.execute("travel " + target.Name)
	if m.state.Expedition.Current != target.ID {
		t.Fatalf("current = %q, want %q", m.state.Expedition.Current, target.ID)
	}
}

func TestExploreCommand_StartsExpedition(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30

	m.execute("explore")
	if m.state.Expedition == nil {
		t.Fatalf("explore did not embark")
	}
}
