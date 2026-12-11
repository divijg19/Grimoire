package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestSkillTree_OpenUnlockAndRespec(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Player.SkillPoints = 3
	m.state.Player.Gold = 1000

	m.execute("skills")
	if m.overlay != overlaySkillTree {
		t.Fatalf("skills did not open the tree overlay")
	}

	m = press(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if engine.SkillRank(&m.state.Player, "keen_edge") != 1 {
		t.Fatalf("enter did not unlock the first node")
	}
	if m.state.Player.SkillPoints != 2 {
		t.Fatalf("points = %d, want 2", m.state.Player.SkillPoints)
	}

	m = press(m, tea.KeyPressMsg{Code: 'm', Text: "m"})
	if !strings.Contains(m.skillTree.message, "no mastery") {
		t.Fatalf("passive mastery message = %q", m.skillTree.message)
	}

	gold := m.state.Player.Gold
	m = press(m, tea.KeyPressMsg{Code: 'r', Text: "r"})
	if !m.skillTree.respecArmed {
		t.Fatalf("first r did not arm respec")
	}
	m = press(m, tea.KeyPressMsg{Code: 'r', Text: "r"})
	if len(m.state.Player.Skills) != 0 {
		t.Fatalf("respec did not clear skills")
	}
	if m.state.Player.Gold >= gold {
		t.Fatalf("respec did not cost gold: %d -> %d", gold, m.state.Player.Gold)
	}
	if m.state.Player.SkillPoints != 3 {
		t.Fatalf("respec points = %d, want 3", m.state.Player.SkillPoints)
	}
}

func TestSkillTree_RendersWithinTerminal(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}} {
		m, _ := newCommandModel(t)
		m.width, m.height = size[0], size[1]
		m.state.Player.SkillPoints = 2
		m.openSkillTree()

		out := m.renderSkillTreeOverlay()
		if out == "" {
			t.Fatalf("empty tree render at %dx%d", size[0], size[1])
		}
		if w := lipgloss.Width(out); w > size[0] {
			t.Fatalf("tree width %d exceeds terminal %d", w, size[0])
		}
		if h := lipgloss.Height(out); h > size[1] {
			t.Fatalf("tree height %d exceeds terminal %d", h, size[1])
		}
	}
}

func TestCombatSkillMenu_CastsSkill(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	m.state.Player.SkillPoints = 2
	if _, err := engine.UnlockSkill(m.state, "power_strike"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	startTestEncounter(t, m, "stone_troll")
	m.state.Encounter.Intent = engine.Intent{Kind: "defend", Label: "Guarding"}

	m.combatCursor = 1
	m.activateCombatAction()
	if m.combatMenu != combatSkillMenu {
		t.Fatalf("skills action did not open the skill menu")
	}

	sp := m.state.Player.SP
	hp := m.state.Encounter.EnemyHP
	m.castCombatSkill("power_strike")
	if m.state.Player.SP != sp-2 {
		t.Fatalf("SP = %d, want %d", m.state.Player.SP, sp-2)
	}
	if m.state.Encounter.EnemyHP >= hp {
		t.Fatalf("skill did not damage the enemy")
	}
}

func TestExecute_SkillsBlockedInCombat(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30
	startTestEncounter(t, m, "goblin")

	m.execute("skills")
	if m.overlay != overlayNone {
		t.Fatalf("skills opened an overlay during combat")
	}
	if !hasLogContaining(m, "sealed during an encounter") {
		t.Fatalf("missing combat restriction message")
	}
}
