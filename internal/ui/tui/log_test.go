package tui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestLog_FilterByKind(t *testing.T) {
	m, _ := newCommandModel(t)
	m.addEvent(engine.GoldGained{Amount: 5})
	m.addEvent(engine.DamageDealt{Source: "player", Target: "goblin", Amount: 1, HPLeft: 1})
	m.addLines("system note")

	if got := len(m.visibleLogLines()); got != 5 { // 2 welcome + 3
		t.Fatalf("all entries = %d, want 5", got)
	}

	m.logFilter = LogFilterCombat
	if got := len(m.visibleLogLines()); got != 1 {
		t.Fatalf("combat entries = %d, want 1", got)
	}

	m.logFilter = LogFilterLoot
	if got := len(m.visibleLogLines()); got != 1 {
		t.Fatalf("loot entries = %d, want 1 (economy is loot)", got)
	}

	m.logFilter = LogFilterSystem
	if got := len(m.visibleLogLines()); got != 3 {
		t.Fatalf("system entries = %d, want 3", got)
	}
}

func TestLog_FollowPausesAndResumes(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 40
	for i := 0; i < 200; i++ {
		m.addLines(fmt.Sprintf("line %d", i))
	}
	m.layout()

	if !m.logFollow {
		t.Fatalf("log should start in follow mode")
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgUp})
	mm := next.(model)
	if mm.logFollow {
		t.Fatalf("scrolling up should pause follow mode")
	}

	next, _ = mm.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	mm = next.(model)
	if !mm.logFollow {
		t.Fatalf("End should resume follow mode")
	}
}

func TestLog_CtrlFTogglesFilter(t *testing.T) {
	m, _ := newCommandModel(t)
	before := m.logFilter

	next, _ := m.Update(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	mm := next.(model)
	if mm.logFilter == before {
		t.Fatalf("ctrl+f did not change the filter")
	}
	if !mm.logFollow {
		t.Fatalf("changing the filter should resume follow mode")
	}
}
