package engine

import "testing"

func TestEventTypes_NonEmpty(t *testing.T) {
	events := []Event{
		DamageDealt{}, EnemyDefeated{}, PlayerDefeated{},
		XPGained{}, LevelUp{},
		ItemAdded{}, ItemRemoved{}, LootFound{},
		GoldGained{}, SPSpent{}, HPRestored{}, SPRestored{},
		EncounterStarted{}, ExplorationResult{},
		Traveled{}, PlayerRespawned{},
		ItemPurchased{}, ItemSold{}, ItemDropped{}, InnRested{},
		StatusApplied{}, StatusTicked{}, Fled{}, FleeFailed{}, EncounterTimedOut{},
		SkillPointGained{}, SkillUsed{}, SkillUnlocked{}, MasteryUpgraded{}, SkillsRespecced{},
		ExpeditionStarted{}, ExpeditionCompleted{}, NodeCleared{},
		ItemEquipped{}, ItemUnequipped{}, QuestCompleted{},
	}
	for _, e := range events {
		if e.EventType() == "" {
			t.Fatalf("%T has an empty event type", e)
		}
	}
}

func TestDevActions(t *testing.T) {
	state := DefaultState()
	state.Player.HP = 1

	if events := DevHeal(&state); len(events) == 0 || state.Player.HP != state.Player.MaxHP {
		t.Fatalf("DevHeal failed: hp=%d events=%d", state.Player.HP, len(events))
	}
	if events := DevXP(&state, 100); len(events) == 0 {
		t.Fatalf("DevXP emitted nothing")
	}
	gold := state.Player.Gold
	DevGold(&state, 25)
	if state.Player.Gold != gold+25 {
		t.Fatalf("DevGold = %d, want %d", state.Player.Gold, gold+25)
	}

	if _, err := DevGrant(&state, "healing_potion", 2); err != nil {
		t.Fatalf("DevGrant: %v", err)
	}
	if !HasItem(&state.Player, "healing_potion", 2) {
		t.Fatalf("DevGrant did not add items")
	}
	if _, err := DevGrant(&state, "nope", 1); err == nil {
		t.Fatalf("expected an unknown-item error")
	}

	state.Meta.Location = "whispering_woods"
	state.Player.Level = 5
	state.Player.HP = state.Player.MaxHP
	if events, err := DevSpawn(&state, "goblin", &lcg{s: 1}); err != nil || len(events) == 0 {
		t.Fatalf("DevSpawn: events=%d err=%v", len(events), err)
	}
	if _, err := DevSpawn(&state, "nope", &lcg{}); err == nil {
		t.Fatalf("expected an unknown-enemy error")
	}
}

func TestRest_RejectsFullHPAndInvalidAmounts(t *testing.T) {
	state := DefaultState()
	if _, err := Rest(&state, 1); err == nil {
		t.Fatalf("rest at full HP should fail")
	}
	if _, err := Rest(&state, 0); err == nil {
		t.Fatalf("rest with 0 SP should fail")
	}
	state.Player.HP = 50
	state.Player.SP = 0
	if _, err := Rest(&state, 1); err == nil {
		t.Fatalf("rest without SP should fail")
	}
}

func TestUseItem_RejectsEquipmentAndNoEffect(t *testing.T) {
	state := DefaultState()
	if _, err := UseItem(&state, "rusty_dagger", &lcg{}); err == nil {
		t.Fatalf("using equipment should fail")
	}

	AddItem(&state.Player, "bread", 1)
	if _, err := UseItem(&state, "bread", &lcg{}); err == nil {
		t.Fatalf("bread at full HP should have no effect")
	}
	if !HasItem(&state.Player, "bread", 1) {
		t.Fatalf("no-effect item was consumed")
	}
}

func TestHunt_RequiresWildLocation(t *testing.T) {
	state := DefaultState()
	sp := state.Player.SP
	if _, err := Hunt(&state, 0, &lcg{}); err == nil {
		t.Fatalf("hunting in the village should fail")
	}
	if state.Player.SP != sp {
		t.Fatalf("failed hunt spent SP")
	}
}

func TestShopAndInn_ErrorPaths(t *testing.T) {
	state := DefaultState()
	if _, err := BuyItem(&state, "dragon_scale"); err == nil {
		t.Fatalf("expected out-of-stock error")
	}
	state.Meta.Location = "whispering_woods"
	if _, err := BuyItem(&state, "bread"); err == nil {
		t.Fatalf("expected no-shop error")
	}
	if _, err := SellItem(&state, "torch"); err == nil {
		t.Fatalf("expected sell error without a shop")
	}
	if _, err := InnRest(&state); err == nil {
		t.Fatalf("expected no-inn error")
	}

	state.Meta.Location = "starting_village"
	state.Player.Gold = 0
	if _, err := BuyItem(&state, ShopStock(&state)[0]); err == nil {
		t.Fatalf("expected not-enough-gold error")
	}
	if _, err := InnRest(&state); err == nil {
		t.Fatalf("expected inn gold error")
	}
	if _, err := SellItem(&state, "dragon_scale"); err == nil {
		t.Fatalf("expected missing-item error")
	}
}

func TestEquipment_ErrorPaths(t *testing.T) {
	state := DefaultState()
	if _, err := EquipItem(&state, "nope"); err == nil {
		t.Fatalf("expected unknown item error")
	}
	if _, err := EquipItem(&state, "torch"); err == nil {
		t.Fatalf("expected non-equipment error")
	}
	if _, err := EquipItem(&state, "iron_sword"); err == nil {
		t.Fatalf("expected not-owned error")
	}
	if _, err := UnequipItem(&state, "weapon"); err == nil {
		t.Fatalf("expected empty-slot error")
	}
}

func TestHandleDefeat_NoopWhenAlive(t *testing.T) {
	state := DefaultState()
	if events := HandleDefeat(&state); events != nil {
		t.Fatalf("expected no events while alive")
	}
}

func TestTravel_SameLocationDoesNotAdvance(t *testing.T) {
	state := DefaultState()
	before := state.Meta.CommandCount
	if _, err := Travel(&state, DefaultLocation); err != nil {
		t.Fatalf("travel: %v", err)
	}
	if state.Meta.CommandCount != before {
		t.Fatalf("no-op travel advanced the command count")
	}
}

func TestNormalize_DefaultsLocationAndEquipment(t *testing.T) {
	state := State{
		Player: Player{
			HP:        500,
			MaxHP:     100,
			Level:     0,
			Weapon:    "torch",
			Armor:     "nope",
			Inventory: map[string]int{"Torch": 2, "bad": -1},
		},
		Meta: Meta{Location: "somewhere_else", CommandCount: -1},
	}
	state.Normalize()

	if state.Version != SaveVersion {
		t.Fatalf("version = %d", state.Version)
	}
	if state.Player.HP != 100 || state.Player.Level != 1 {
		t.Fatalf("player not normalized: %+v", state.Player)
	}
	if state.Player.Weapon != "" || state.Player.Armor != "" {
		t.Fatalf("invalid equipment survived: %+v", state.Player)
	}
	if state.Meta.Location != DefaultLocation {
		t.Fatalf("location = %q", state.Meta.Location)
	}
	if state.Player.Inventory["torch"] != 2 {
		t.Fatalf("inventory not normalized: %+v", state.Player.Inventory)
	}
}

func TestDropItem(t *testing.T) {
	state := DefaultState()
	events, err := DropItem(&state, "Torch")
	if err != nil {
		t.Fatalf("drop: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if HasItem(&state.Player, "torch", 1) {
		t.Fatalf("torch was not dropped")
	}
	if _, err := DropItem(&state, "torch"); err == nil {
		t.Fatalf("expected an error dropping a missing item")
	}
}

func TestNormalize_UpgradesOlderSchema(t *testing.T) {
	state := DefaultState()
	state.Version = 1
	state.Normalize()
	if state.Version != SaveVersion {
		t.Fatalf("version = %d, want %d", state.Version, SaveVersion)
	}
}

func TestMaxSP_LevelUpAndClamp(t *testing.T) {
	state := DefaultState()
	maxBefore := state.Player.MaxSP

	GrantXP(&state, XPToNext(state.Player.Level))
	if state.Player.MaxSP != maxBefore+MaxSPPerLevel {
		t.Fatalf("max SP = %d, want %d", state.Player.MaxSP, maxBefore+MaxSPPerLevel)
	}

	state.Player.SP = 999
	state.Normalize()
	if state.Player.SP != state.Player.MaxSP {
		t.Fatalf("SP = %d, want clamp to %d", state.Player.SP, state.Player.MaxSP)
	}
}
