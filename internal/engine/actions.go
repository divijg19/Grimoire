// Package engine implements the pure game rules.
package engine

import (
	"errors"
	"fmt"
)

// ================================
// Explore
// ================================

// ExploreWilderness resolves the original randomized explore roll.
func ExploreWilderness(state *State, rng RNG) (Events, error) {
	events := Events{}

	if !state.Player.IsAlive() {
		return events, errors.New("player is down (HP 0)")
	}
	if state.Encounter != nil {
		return events, errors.New("finish the current encounter first")
	}

	state.Meta.CommandCount++
	roll := rng.Intn(100) + 1

	// Treasure (<=2%)
	if roll <= 2 {
		gold := 100 + rng.Intn(401) // 100–500
		events = append(events, ExplorationResult{Kind: "treasure"})
		events = append(events, GainGold(state, gold)...)

		items := []string{"healing_potion", "rusty_dagger", "torch"}
		item := items[rng.Intn(len(items))]
		events = append(events, GainItem(state, item, 1)...)
		return events, nil
	}

	// Item find (<=10%)
	if roll <= 10 {
		items := []string{"healing_potion", "torch"}
		item := items[rng.Intn(len(items))]
		events = append(events, ExplorationResult{Kind: "item"})
		events = append(events, GainItem(state, item, 1)...)
		return events, nil
	}

	// Gold find (<=30%)
	if roll <= 30 {
		gold := 5 + rng.Intn(46) // 5–50
		events = append(events, ExplorationResult{Kind: "gold"})
		events = append(events, GainGold(state, gold)...)
		return events, nil
	}

	// Enemy encounter (<=50%)
	if roll <= 50 {
		enemyID, ok := ChooseEnemy(state, 0, rng)
		if ok {
			encEvents, _ := BeginEncounter(state, Enemies[enemyID], rng, 1)
			events = append(events, encEvents...)
			return events, nil
		}
	}

	// Nothing
	events = append(events, ExplorationResult{Kind: "nothing"})
	return events, nil
}

// ================================
// Hunt
// ================================

// Hunt resolves a hunt action with optional extra SP stake.
func Hunt(state *State, extraSP int, rng RNG) (Events, error) {
	events := Events{}

	if !state.Player.IsAlive() {
		return events, errors.New("player is down (HP 0)")
	}
	if state.Encounter != nil {
		return events, errors.New("finish the current encounter first")
	}

	loc := GetLocation(state.Meta.Location)
	if len(loc.Enemies) == 0 {
		return events, fmt.Errorf("there is nothing to hunt in %s", loc.Name)
	}

	if extraSP < 0 {
		extraSP = 0
	}
	if extraSP > HuntExtraSPMax {
		extraSP = HuntExtraSPMax
	}

	cost := HuntBaseSP + extraSP
	if state.Player.SP < cost {
		return events, errors.New("not enough SP")
	}

	state.Player.SP -= cost
	state.Meta.CommandCount++
	events = append(events, SPSpent{Amount: cost})

	enemyID, ok := ChooseEnemy(state, extraSP, rng)
	if !ok {
		return events, fmt.Errorf("there is nothing to hunt in %s", loc.Name)
	}
	mult := 1.0 + 0.25*float64(extraSP)
	encEvents, _ := BeginEncounter(state, Enemies[enemyID], rng, mult)
	events = append(events, encEvents...)
	return events, nil
}

// ================================
// Rest
// ================================

// Rest converts SP into HP.
func Rest(state *State, sp int) (Events, error) {
	if sp <= 0 {
		return nil, errors.New("invalid SP amount")
	}
	if state.Player.SP < sp {
		return nil, errors.New("not enough SP")
	}
	if state.Player.HP >= state.Player.MaxHP {
		return nil, errors.New("HP is already full")
	}

	before := state.Player.HP
	state.Player.SP -= sp
	state.Player.HP += sp * RestHPPerSP
	state.Player.ClampHP()
	state.Meta.CommandCount++

	events := Events{SPSpent{Amount: sp}}
	if healed := state.Player.HP - before; healed > 0 {
		events = append(events, HPRestored{Amount: healed})
	}
	return events, nil
}

// ================================
// Use Item
// ================================

// applyItem applies item effects and consumes the item without advancing time.
func applyItem(state *State, itemID string, rng RNG) (Events, error) {
	itemID = NormalizeItemID(itemID)
	if itemID == "" {
		return nil, errors.New("invalid item id")
	}
	if !HasItem(&state.Player, itemID, 1) {
		return nil, errors.New("item not in inventory")
	}

	item, ok := Items[itemID]
	if !ok {
		return nil, errors.New("unknown item")
	}
	if item.Slot != "" {
		return nil, fmt.Errorf("%s is equipment; use 'equip %s'", item.Name, itemID)
	}

	hpBefore, spBefore := state.Player.HP, state.Player.SP

	if item.HPMax > 0 {
		hpMin, hpMax := item.HPMin, item.HPMax
		if hpMax < hpMin {
			hpMax = hpMin
		}
		state.Player.HP += hpMin + rng.Intn(hpMax-hpMin+1)
	}
	if item.SPMax > 0 {
		spMin, spMax := item.SPMin, item.SPMax
		if spMax < spMin {
			spMax = spMin
		}
		state.Player.SP = min(state.Player.MaxSP, state.Player.SP+spMin+rng.Intn(spMax-spMin+1))
	}
	state.Player.ClampHP()

	hpGain := state.Player.HP - hpBefore
	spGain := state.Player.SP - spBefore
	pointGain := max(0, item.SkillPoints)
	if hpGain == 0 && spGain == 0 && pointGain == 0 {
		return nil, errors.New("item has no effect right now")
	}

	RemoveItem(&state.Player, itemID, 1)
	state.Player.SkillPoints += pointGain

	events := Events{ItemRemoved{ItemID: itemID, Count: 1}}
	if hpGain > 0 {
		events = append(events, HPRestored{Amount: hpGain})
	}
	if spGain > 0 {
		events = append(events, SPRestored{Amount: spGain})
	}
	if pointGain > 0 {
		events = append(events, SkillPointGained{Amount: pointGain})
	}
	return events, nil
}

// UseItem applies item effects and advances the command counter.
func UseItem(state *State, itemID string, rng RNG) (Events, error) {
	events, err := applyItem(state, itemID, rng)
	if err != nil {
		return nil, err
	}
	state.Meta.CommandCount++
	return events, nil
}
