package engine

import (
	"strings"
	"testing"
)

// lcg is a deterministic RNG for long-running invariant tests.
type lcg struct{ s uint64 }

func (r *lcg) next() uint64 {
	r.s = r.s*6364136223846793005 + 1442695040888963407
	return r.s
}

func (r *lcg) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() >> 33 % uint64(n))
}

func (r *lcg) Float64() float64 {
	return float64(r.next()>>11) / float64(1<<53)
}

func TestCatalogIntegrity(t *testing.T) {
	for id, item := range Items {
		if NormalizeItemID(id) != id {
			t.Errorf("item key %q is not canonical", id)
		}
		if item.ID != id {
			t.Errorf("item %q has ID %q", id, item.ID)
		}
		if item.HPMax < item.HPMin {
			t.Errorf("item %q has inverted HP range", id)
		}
		if item.SPMax < item.SPMin {
			t.Errorf("item %q has inverted SP range", id)
		}
		if item.Slot != "" && item.Slot != SlotWeapon && item.Slot != SlotArmor {
			t.Errorf("item %q has invalid slot %q", id, item.Slot)
		}
		if item.Price < 0 {
			t.Errorf("item %q has negative price", id)
		}
	}

	for id, enemy := range Enemies {
		if NormalizeID(id) != id {
			t.Errorf("enemy key %q is not canonical", id)
		}
		if enemy.ID != id {
			t.Errorf("enemy %q has ID %q", id, enemy.ID)
		}
		if enemy.HP <= 0 || enemy.AttackMin <= 0 || enemy.AttackMax < enemy.AttackMin {
			t.Errorf("enemy %q has invalid stats: %+v", id, enemy)
		}
		for _, loot := range enemy.Loot {
			if _, ok := Items[loot.ItemID]; !ok {
				t.Errorf("enemy %q drops unknown item %q", id, loot.ItemID)
			}
			if loot.Chance < 0 || loot.Chance > 1 {
				t.Errorf("enemy %q has invalid loot chance %v", id, loot.Chance)
			}
		}
	}

	for id, loc := range Locations {
		if NormalizeID(id) != id {
			t.Errorf("location key %q is not canonical", id)
		}
		for _, enemyID := range loc.Enemies {
			if _, ok := Enemies[enemyID]; !ok {
				t.Errorf("location %q references unknown enemy %q", id, enemyID)
			}
		}
	}
}

func TestTravel_LevelGateAndNormalization(t *testing.T) {
	state := DefaultState()

	if _, err := Travel(&state, "ember_caverns"); err == nil {
		t.Fatalf("expected a level gate for ember caverns")
	}

	state.Player.Level = 5
	events, err := Travel(&state, "Ember Caverns")
	if err != nil {
		t.Fatalf("travel: %v", err)
	}
	if state.Meta.Location != "ember_caverns" {
		t.Fatalf("unexpected location %q", state.Meta.Location)
	}
	if len(events) != 1 {
		t.Fatalf("expected one travel event, got %d", len(events))
	}

	if _, err := Travel(&state, "nowhere"); err == nil {
		t.Fatalf("expected an error for an unknown location")
	}
}

func TestChooseEnemy_StaysInPoolAndRespectsStake(t *testing.T) {
	state := DefaultState()
	state.Meta.Location = "whispering_woods"
	rng := &lcg{s: 7}

	for i := 0; i < 200; i++ {
		id, ok := ChooseEnemy(&state, 0, rng)
		if !ok {
			t.Fatalf("expected an enemy in the woods")
		}
		if !containsString(Locations["whispering_woods"].Enemies, id) {
			t.Fatalf("enemy %q is outside the location pool", id)
		}
	}

	state.Meta.Location = "starting_village"
	if _, ok := ChooseEnemy(&state, 0, rng); ok {
		t.Fatalf("the starting village should have no enemies")
	}
}

func TestShop_BuySellInnAndRestock(t *testing.T) {
	state := DefaultState()
	state.Meta.Location = "starting_village"
	state.Player.Gold = 500
	state.Player.HP = 10
	state.Player.SP = 0

	stock := ShopStock(&state)
	if len(stock) == 0 {
		t.Fatalf("expected shop stock in the village")
	}

	itemID := stock[0]
	item := Items[itemID]
	goldBefore := state.Player.Gold
	if _, err := BuyItem(&state, itemID); err != nil {
		t.Fatalf("buy: %v", err)
	}
	if state.Player.Gold != goldBefore-item.Price {
		t.Fatalf("gold after buy = %d, want %d", state.Player.Gold, goldBefore-item.Price)
	}
	if !HasItem(&state.Player, itemID, 1) {
		t.Fatalf("bought item missing from inventory")
	}

	sellGold := max(1, item.Price/2)
	goldBefore = state.Player.Gold
	if _, err := SellItem(&state, itemID); err != nil {
		t.Fatalf("sell: %v", err)
	}
	if state.Player.Gold != goldBefore+sellGold {
		t.Fatalf("gold after sell = %d, want %d", state.Player.Gold, goldBefore+sellGold)
	}

	goldBefore = state.Player.Gold
	if _, err := InnRest(&state); err != nil {
		t.Fatalf("inn: %v", err)
	}
	if state.Player.HP != state.Player.MaxHP {
		t.Fatalf("inn did not fully heal: %d/%d", state.Player.HP, state.Player.MaxHP)
	}
	if state.Player.SP != InnSPRestore {
		t.Fatalf("inn SP = %d, want %d", state.Player.SP, InnSPRestore)
	}
	if state.Player.Gold != goldBefore-InnCost {
		t.Fatalf("inn gold = %d, want %d", state.Player.Gold, goldBefore-InnCost)
	}

	stockBefore := strings.Join(ShopStock(&state), ",")
	state.Meta.CommandCount += RestockInterval
	if strings.Join(ShopStock(&state), ",") == stockBefore {
		t.Fatalf("stock did not rotate after a restock interval")
	}
	if RestockIn(&state) < 1 || RestockIn(&state) > RestockInterval {
		t.Fatalf("restock countdown out of range: %d", RestockIn(&state))
	}
}

func TestQuests_ProgressAcrossRotation(t *testing.T) {
	state := DefaultState()

	// First bounty: kills.
	q, _, target := ActiveQuest(&state)
	if q.Kind != QuestKill {
		t.Fatalf("expected kill bounty first, got %q", q.Kind)
	}
	if events := AdvanceQuest(&state, QuestKill, target-1); len(events) != 0 {
		t.Fatalf("bounty completed too early")
	}
	events := AdvanceQuest(&state, QuestKill, 1)
	if state.Meta.QuestsCompleted != 1 {
		t.Fatalf("expected one completed bounty, got %d", state.Meta.QuestsCompleted)
	}
	if len(events) == 0 {
		t.Fatalf("expected completion events")
	}

	// Second bounty: gold.
	q, _, target = ActiveQuest(&state)
	if q.Kind != QuestGold {
		t.Fatalf("expected gold bounty second, got %q", q.Kind)
	}
	AdvanceQuest(&state, QuestGold, target)
	if state.Meta.QuestsCompleted != 2 {
		t.Fatalf("expected two completed bounties, got %d", state.Meta.QuestsCompleted)
	}

	// Third bounty: items.
	q, _, target = ActiveQuest(&state)
	if q.Kind != QuestItems {
		t.Fatalf("expected item bounty third, got %q", q.Kind)
	}
	AdvanceQuest(&state, QuestItems, target)
	if state.Meta.QuestsCompleted != 3 {
		t.Fatalf("expected three completed bounties, got %d", state.Meta.QuestsCompleted)
	}

	// Wrong kind does not advance.
	progress := state.Meta.QuestProgress
	AdvanceQuest(&state, "unknown", 100)
	if state.Meta.QuestProgress != progress {
		t.Fatalf("wrong quest kind changed progress")
	}
}

func TestEquipment_EquipSwapUnequip(t *testing.T) {
	state := DefaultState()
	AddItem(&state.Player, "iron_sword", 1)
	AddItem(&state.Player, "bone_shield", 1)

	if _, err := EquipItem(&state, "iron_sword"); err != nil {
		t.Fatalf("equip sword: %v", err)
	}
	if state.Player.Weapon != "iron_sword" || EquipmentAttack(&state.Player) != 3 {
		t.Fatalf("sword not equipped correctly")
	}
	if HasItem(&state.Player, "iron_sword", 1) {
		t.Fatalf("equipped item remained in inventory")
	}

	if _, err := EquipItem(&state, "bone_shield"); err != nil {
		t.Fatalf("equip shield: %v", err)
	}
	if state.Player.Armor != "bone_shield" || EquipmentDefense(&state.Player) != 1 {
		t.Fatalf("shield not equipped correctly")
	}

	// Equipping the default dagger swaps the sword back into the bag.
	if _, err := EquipItem(&state, "rusty_dagger"); err != nil {
		t.Fatalf("equip dagger: %v", err)
	}
	if state.Player.Weapon != "rusty_dagger" {
		t.Fatalf("dagger did not replace the sword")
	}
	if !HasItem(&state.Player, "iron_sword", 1) {
		t.Fatalf("replaced sword was not returned to inventory")
	}

	if _, err := UnequipItem(&state, "weapon"); err != nil {
		t.Fatalf("unequip: %v", err)
	}
	if state.Player.Weapon != "" || !HasItem(&state.Player, "rusty_dagger", 1) {
		t.Fatalf("unequip did not return the dagger")
	}

	if _, err := EquipItem(&state, "torch"); err == nil {
		t.Fatalf("expected an error equipping a non-equipment item")
	}
}

func TestCombat_UsesEquipmentBonuses(t *testing.T) {
	state := DefaultState()
	state.Player.Level = 1
	state.Player.Weapon = "iron_sword"
	state.Player.Armor = "bone_shield"

	if _, err := BeginEncounter(&state, Enemies["stone_troll"], &seqRNG{ints: []int{50}}, 1); err != nil {
		t.Fatalf("begin encounter: %v", err)
	}

	events := CombatAttack(&state, &seqRNG{ints: []int{0}})
	found := false
	for _, e := range events {
		if dmg, ok := e.(DamageDealt); ok && dmg.Source == "player" {
			found = true
			// min damage = 1 + level + weapon attack = 5 with rng 0.
			if dmg.Amount != 5 {
				t.Fatalf("player damage = %d, want 5", dmg.Amount)
			}
			break
		}
	}
	if !found {
		t.Fatalf("no player damage event")
	}
}

func TestDefeat_RespawnsAndPenalizesGold(t *testing.T) {
	state := DefaultState()
	state.Player.HP = 0
	state.Player.Gold = 100
	state.Meta.Location = "ember_caverns"

	events := HandleDefeat(&state)
	if state.Player.HP <= 0 {
		t.Fatalf("player was not revived")
	}
	if state.Meta.Location != DefaultLocation {
		t.Fatalf("player was not returned to the starting village")
	}
	if state.Player.Gold != 80 {
		t.Fatalf("gold after defeat = %d, want 80", state.Player.Gold)
	}
	if len(events) != 1 {
		t.Fatalf("expected one respawn event, got %d", len(events))
	}
}

func TestScaleEnemy_GrowsWithLevel(t *testing.T) {
	base := Enemies["goblin"]
	scaled := ScaleEnemy(base, 6)
	if scaled.HP <= base.HP || scaled.AttackMax <= base.AttackMax || scaled.XP <= base.XP || scaled.Gold <= base.Gold {
		t.Fatalf("scaled enemy did not grow: base=%+v scaled=%+v", base, scaled)
	}
	got := ScaleEnemy(base, 1)
	if got.HP != base.HP || got.AttackMin != base.AttackMin || got.AttackMax != base.AttackMax || got.XP != base.XP || got.Gold != base.Gold {
		t.Fatalf("level 1 should not scale the template: base=%+v got=%+v", base, got)
	}
}

func TestDevSet_UpdatesKnownFields(t *testing.T) {
	state := DefaultState()
	if err := DevSet(&state, "player.hp", "42"); err != nil {
		t.Fatalf("set hp: %v", err)
	}
	if state.Player.HP != 42 {
		t.Fatalf("hp = %d, want 42", state.Player.HP)
	}
	if err := DevSet(&state, "meta.location", "whispering_woods"); err != nil {
		t.Fatalf("set location: %v", err)
	}
	if state.Meta.Location != "whispering_woods" {
		t.Fatalf("location = %q", state.Meta.Location)
	}
	if err := DevSet(&state, "player.hp", "not-an-int"); err == nil {
		t.Fatalf("expected an error for a bad integer")
	}
	if err := DevSet(&state, "player.nope", "1"); err == nil {
		t.Fatalf("expected an error for an unknown field")
	}
}

func TestRandomPlaythrough_Invariants(t *testing.T) {
	state := DefaultState()
	state.Player.Gold = 1000
	state.Meta.Location = "whispering_woods"
	rng := &lcg{s: 42}

	itemIDs := make([]string, 0, len(Items))
	for id := range Items {
		itemIDs = append(itemIDs, id)
	}
	locationIDs := append([]string{}, LocationOrder...)

	for i := 0; i < 3000; i++ {
		if state.Encounter != nil {
			ResolveEncounter(&state, rng)
		}
		switch i % 8 {
		case 0:
			_, _ = ExploreWilderness(&state, rng)
		case 1:
			_, _ = Hunt(&state, i%6, rng)
		case 2:
			_, _ = Rest(&state, 1)
		case 3:
			_, _ = UseItem(&state, itemIDs[i%len(itemIDs)], rng)
		case 4:
			_, _ = Travel(&state, locationIDs[i%len(locationIDs)])
		case 5:
			if stock := ShopStock(&state); len(stock) > 0 {
				_, _ = BuyItem(&state, stock[i%len(stock)])
			}
		case 6:
			_, _ = InnRest(&state)
		case 7:
			_, _ = EquipItem(&state, itemIDs[i%len(itemIDs)])
		}

		if state.Player.HP < 0 || state.Player.HP > state.Player.MaxHP {
			t.Fatalf("step %d: HP out of bounds: %d/%d", i, state.Player.HP, state.Player.MaxHP)
		}
		if state.Player.SP < 0 || state.Player.Gold < 0 || state.Player.Level < 1 || state.Player.XP < 0 {
			t.Fatalf("step %d: invalid player values: %+v", i, state.Player)
		}
		for id, count := range state.Player.Inventory {
			if count <= 0 {
				t.Fatalf("step %d: non-positive inventory entry %q=%d", i, id, count)
			}
			if NormalizeItemID(id) != id {
				t.Fatalf("step %d: non-canonical inventory key %q", i, id)
			}
		}
		if _, ok := Locations[state.Meta.Location]; !ok {
			t.Fatalf("step %d: invalid location %q", i, state.Meta.Location)
		}
		if state.Meta.QuestProgress < 0 || state.Meta.QuestsCompleted < 0 {
			t.Fatalf("step %d: negative quest values", i)
		}
		state.Player.NormalizeEquipment()
	}
}

func FuzzNormalizeItemID(f *testing.F) {
	f.Add("Healing Potion")
	f.Add("rusty-dagger")
	f.Add("")

	f.Fuzz(func(t *testing.T, raw string) {
		id := NormalizeItemID(raw)
		if strings.Contains(id, " ") || strings.Contains(id, "-") || id != strings.ToLower(id) {
			t.Fatalf("normalized ID is not canonical: %q -> %q", raw, id)
		}
		NormalizeInventory(map[string]int{raw: 1})
	})
}
