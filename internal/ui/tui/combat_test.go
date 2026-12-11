package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func startTestEncounter(t *testing.T, m *model, enemyID string) {
	t.Helper()
	if _, err := engine.BeginEncounter(m.state, engine.Enemies[enemyID], fixedRNG{}, 1); err != nil {
		t.Fatalf("begin encounter: %v", err)
	}
}

func TestCombatView_RendersEncounter(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")
	m.layout()

	out := m.View().Content
	for _, want := range []string{"Goblin", "Round 1", "Attack", "Defend", "Flee"} {
		if !strings.Contains(out, want) {
			t.Fatalf("combat view missing %q:\n%s", want, out)
		}
	}
}

func TestCombatAttackAction_Progresses(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")
	hp := m.state.Encounter.EnemyHP

	m.combatCursor = 0
	m.activateCombatAction()
	if m.state.Encounter != nil && m.state.Encounter.EnemyHP >= hp {
		t.Fatalf("attack did not damage the enemy: %d -> %d", hp, m.state.Encounter.EnemyHP)
	}
}

func TestCombatDefendAction_RestoresSP(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")
	m.state.Player.SP = 0

	m.combatCursor = 3
	m.activateCombatAction()
	if m.state.Player.SP != 1 {
		t.Fatalf("defend SP = %d, want 1", m.state.Player.SP)
	}
}

func TestCombatFleeAction_EndsEncounter(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")

	m.combatCursor = 4
	m.activateCombatAction()
	if m.state.Encounter != nil {
		t.Fatalf("flee did not end the encounter with a zero roll")
	}
}

func TestCombatInventoryUse_UsesCombatAction(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Player.HP = 10
	m.state.Player.Inventory["healing_potion"] = 1
	startTestEncounter(t, m, "goblin")

	m.openInventory()
	m.inventory.category = invConsumables
	m.inventory.cursor = 0
	m.inventoryAction("use")

	if engine.HasItem(&m.state.Player, "healing_potion", 1) {
		t.Fatalf("potion was not consumed")
	}
	if m.state.Player.HP <= 10 {
		t.Fatalf("potion did not heal: %d", m.state.Player.HP)
	}
}

func TestCombatInventory_BlocksEquipmentInCombat(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")

	m.openInventory()
	m.inventory.category = invWeapons
	m.inventory.cursor = 0
	weapon := m.state.Player.Weapon
	m.inventoryAction("equip")
	if m.state.Player.Weapon != weapon {
		t.Fatalf("equipment changed mid-combat")
	}
	if !strings.Contains(m.inventory.message, "Not available") {
		t.Fatalf("missing combat restriction message: %q", m.inventory.message)
	}
}

func TestCombatMouseClickAction(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")
	m.layout()
	hp := m.state.Encounter.EnemyHP

	// The action row is the second-to-last content row, plus the top border.
	actionY := 1 + 28 - 2
	next, _ := m.Update(tea.MouseClickMsg{X: 4, Y: actionY, Button: tea.MouseLeft})
	mm := next.(model)

	if mm.state.Encounter != nil && mm.state.Encounter.EnemyHP >= hp {
		t.Fatalf("mouse click did not trigger an attack: %d -> %d", hp, mm.state.Encounter.EnemyHP)
	}
}

func TestCombatActionAt_MapsLabels(t *testing.T) {
	if got := combatActionAt(0); got != 0 {
		t.Fatalf("combatActionAt(0) = %d, want 0", got)
	}
	if got := combatActionAt(1000); got != -1 {
		t.Fatalf("combatActionAt(1000) = %d, want -1", got)
	}
}
