package tui

import (
	"strings"
	"testing"

	"github.com/divijg19/Grimoire/internal/engine"
)

type memStore struct {
	state *engine.State
	saves int
}

func (s *memStore) Load() (*engine.State, error) { return s.state, nil }

func (s *memStore) Save(state *engine.State) error {
	s.state = state
	s.saves++
	return nil
}

type fixedRNG struct{}

func (fixedRNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return 0
}

func (fixedRNG) Float64() float64 { return 0.99 }

func newCommandModel(t *testing.T) (*model, *memStore) {
	t.Helper()
	state := engine.DefaultState()
	store := &memStore{state: &state}
	m := newModel(&state, store, fixedRNG{})
	return &m, store
}

func TestExecute_RejectsBadInteger(t *testing.T) {
	m, _ := newCommandModel(t)
	if quit := m.execute("hunt abc"); quit {
		t.Fatalf("hunt should not quit")
	}
	if !hasLogContaining(m, "hunt expects an integer") {
		t.Fatalf("missing parse error in log: %v", m.logs)
	}
}

func TestExecute_ArcanaGatesDevCommands(t *testing.T) {
	m, _ := newCommandModel(t)

	m.execute("set player.hp 10")
	if m.state.Player.HP == 10 {
		t.Fatalf("dev command ran while sealed")
	}

	m.execute("arcana")
	if !m.dev {
		t.Fatalf("arcana did not unlock the console")
	}
	m.execute("set player.hp 10")
	if m.state.Player.HP != 10 {
		t.Fatalf("set did not update HP: %d", m.state.Player.HP)
	}

	m.execute("lock")
	if m.dev {
		t.Fatalf("lock did not close the console")
	}
}

func TestExecute_ExitSavesAndQuits(t *testing.T) {
	m, store := newCommandModel(t)
	if quit := m.execute("exit"); !quit {
		t.Fatalf("exit should quit")
	}
	if store.saves == 0 {
		t.Fatalf("exit did not save")
	}
}

func TestFormatEvent_EveryEventTypeRenders(t *testing.T) {
	events := []engine.Event{
		engine.DamageDealt{Source: "player", Target: "goblin", Amount: 2, HPLeft: 4},
		engine.EnemyDefeated{EnemyID: "goblin", XP: 5, Gold: 3},
		engine.PlayerDefeated{},
		engine.XPGained{Amount: 5},
		engine.LevelUp{NewLevel: 2, NewMaxHP: 110},
		engine.ItemAdded{ItemID: "torch", Count: 1},
		engine.ItemRemoved{ItemID: "torch", Count: 1},
		engine.LootFound{Items: []string{"torch"}},
		engine.GoldGained{Amount: 3},
		engine.SPSpent{Amount: 1},
		engine.HPRestored{Amount: 5},
		engine.SPRestored{Amount: 5},
		engine.EncounterStarted{EnemyID: "goblin"},
		engine.ExplorationResult{Kind: "nothing"},
		engine.Traveled{LocationID: "whispering_woods", Name: "Whispering Woods"},
		engine.PlayerRespawned{LocationID: "starting_village", GoldLost: 5},
		engine.ItemPurchased{ItemID: "torch", Price: 5},
		engine.ItemSold{ItemID: "torch", Price: 2},
		engine.ItemDropped{ItemID: "torch", Count: 1},
		engine.InnRested{Cost: 10},
		engine.ItemEquipped{ItemID: "iron_sword", Slot: "weapon"},
		engine.ItemUnequipped{ItemID: "iron_sword", Slot: "weapon"},
		engine.QuestCompleted{QuestID: "q", Name: "Quest", RewardGold: 5, RewardXP: 5},
		engine.StatusApplied{Target: "player", StatusID: "poison", Stacks: 1, Turns: 2},
		engine.StatusTicked{Target: "enemy", StatusID: "poison", Damage: 2},
		engine.Fled{EnemyID: "goblin"},
		engine.FleeFailed{Chance: 50},
		engine.EncounterTimedOut{EnemyID: "goblin"},
		engine.SkillPointGained{Amount: 1},
		engine.SkillUsed{SkillID: "power_strike", Name: "Power Strike", Cost: 2},
		engine.SkillUnlocked{SkillID: "power_strike", Name: "Power Strike", Rank: 1},
		engine.MasteryUpgraded{SkillID: "power_strike", Name: "Power Strike", Mastery: 1},
		engine.SkillsRespecced{Points: 2, Gold: 50},
		engine.ExpeditionStarted{Seed: 1, Nodes: 10, Danger: 2},
		engine.ExpeditionCompleted{RewardGold: 100, RewardXP: 50},
		engine.NodeCleared{NodeID: "n_0_0", Name: "Hollow", Kind: "chest"},
	}
	for _, e := range events {
		if got := formatEvent(e); got == "" {
			t.Fatalf("event %T rendered empty", e)
		}
	}
}

func TestRenderInventoryPanel_ShowsGearAndItems(t *testing.T) {
	state := engine.DefaultState()
	state.Player.Weapon = "rusty_dagger"
	state.Player.Armor = "bone_shield"
	state.Player.Inventory = map[string]int{"healing_potion": 2}

	m := newModel(&state, nil, fixedRNG{})
	out := m.renderPackPanel(30, 10)
	if out == "" {
		t.Fatalf("expected inventory output")
	}
}

func hasLogContaining(m *model, want string) bool {
	for _, entry := range m.logs {
		if strings.Contains(entry.Text, want) {
			return true
		}
	}
	return false
}

func TestExecute_OpensPanelsAndPickers(t *testing.T) {
	m, _ := newCommandModel(t)
	m.width, m.height = 100, 30

	m.execute("quest")
	if m.panel != panelQuest || m.renderSidePanel(30, 10) == "" {
		t.Fatalf("quest did not open its panel")
	}

	m.execute("arcana")
	if m.panel != panelArcana || !m.dev {
		t.Fatalf("arcana did not open its panel")
	}

	m.execute("shop")
	if m.overlay != overlayPicker || m.picker.action != "buy" {
		t.Fatalf("shop did not open the buy picker")
	}
	if m.renderPickerOverlay() == "" {
		t.Fatalf("picker rendered empty")
	}

	m.execute("travel")
	if m.overlay != overlayPicker || m.picker.action != "travel" {
		t.Fatalf("travel did not open the travel picker")
	}

	m.execute("lock")
	if m.panel != panelPack || m.dev {
		t.Fatalf("lock did not close the Arcane Console")
	}
}
