package engine

import "testing"

func TestBeginEncounter_Guards(t *testing.T) {
	state := DefaultState()
	if _, err := BeginEncounter(&state, Enemies["goblin"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := BeginEncounter(&state, Enemies["goblin"], &lcg{s: 1}, 1); err == nil {
		t.Fatalf("expected an error starting a second encounter")
	}

	state.Encounter = nil
	state.Player.HP = 0
	if _, err := BeginEncounter(&state, Enemies["goblin"], &lcg{s: 1}, 1); err == nil {
		t.Fatalf("expected an error starting an encounter while down")
	}
}

func TestCombatAttack_DamagesEnemyAndPlayer(t *testing.T) {
	state := DefaultState()
	if _, err := BeginEncounter(&state, Enemies["stone_troll"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Encounter.Intent = Intent{Kind: "attack", Label: "Attack", MinDamage: 5, MaxDamage: 5}
	enemyBefore, playerBefore := state.Encounter.EnemyHP, state.Player.HP

	events := CombatAttack(&state, &lcg{s: 2})
	if state.Encounter.EnemyHP >= enemyBefore {
		t.Fatalf("enemy took no damage")
	}
	if state.Player.HP >= playerBefore {
		t.Fatalf("player took no damage")
	}

	damageEvents := 0
	for _, e := range events {
		if _, ok := e.(DamageDealt); ok {
			damageEvents++
		}
	}
	if damageEvents < 2 {
		t.Fatalf("expected player and enemy damage events, got %d", damageEvents)
	}
}

func TestCombatDefend_HalvesDamageAndRestoresSP(t *testing.T) {
	state := DefaultState()
	if _, err := BeginEncounter(&state, Enemies["stone_troll"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Encounter.Intent = Intent{Kind: "attack", Label: "Attack", MinDamage: 10, MaxDamage: 10}
	state.Player.SP = 0

	CombatDefend(&state, &lcg{s: 3})
	if state.Player.HP != 95 {
		t.Fatalf("defended damage = %d, want 5 (HP 95)", 100-state.Player.HP)
	}
	if state.Player.SP != 1 {
		t.Fatalf("defend SP = %d, want 1", state.Player.SP)
	}
}

func TestCombatFlee(t *testing.T) {
	cases := []struct {
		name        string
		roll        int
		stillActive bool
		damage      int
		event       Event
	}{
		{name: "success", roll: 0, event: Fled{}},
		{name: "failure", roll: 99, stillActive: true, damage: 1, event: FleeFailed{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := DefaultState()
			if _, err := BeginEncounter(&state, Enemies["goblin"], &lcg{s: 1}, 1); err != nil {
				t.Fatalf("begin: %v", err)
			}
			state.Encounter.Intent = Intent{Kind: "attack", Label: "Attack", MinDamage: 1, MaxDamage: 1}
			health := state.Player.HP
			events := CombatFlee(&state, &seqRNG{ints: []int{tc.roll}})

			if active := state.Encounter != nil; active != tc.stillActive {
				t.Errorf("encounter active = %t, want %t", active, tc.stillActive)
			}
			if damage := health - state.Player.HP; damage != tc.damage {
				t.Errorf("player took %d damage, want %d", damage, tc.damage)
			}
			for _, event := range events {
				if event.EventType() == tc.event.EventType() {
					return
				}
			}
			t.Errorf("missing %s event", tc.event.EventType())
		})
	}
}

func TestCombatUseItem_ConsumesAndResolvesEnemyTurn(t *testing.T) {
	state := DefaultState()
	state.Player.HP = 10
	AddItem(&state.Player, "healing_potion", 1)
	if _, err := BeginEncounter(&state, Enemies["goblin"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Encounter.Intent = Intent{Kind: "defend", Label: "Guarding"}

	events, err := CombatUseItem(&state, "healing_potion", &lcg{s: 4})
	if err != nil {
		t.Fatalf("combat use: %v", err)
	}
	if HasItem(&state.Player, "healing_potion", 1) {
		t.Fatalf("potion was not consumed")
	}
	if state.Player.HP <= 10 {
		t.Fatalf("potion did not heal: %d", state.Player.HP)
	}
	if len(events) == 0 {
		t.Fatalf("expected events")
	}
}

func TestEndRound_TicksStatuses(t *testing.T) {
	state := DefaultState()
	if _, err := BeginEncounter(&state, Enemies["stone_troll"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	enc := state.Encounter
	enc.EnemyStatus = AddStatus(enc.EnemyStatus, "poison", 1, 3)
	before := enc.EnemyHP

	events := endRound(&state, &lcg{s: 5})
	if enc.EnemyHP != before-2 {
		t.Fatalf("poison damage = %d, want 2", before-enc.EnemyHP)
	}

	found := false
	for _, e := range events {
		if tick, ok := e.(StatusTicked); ok && tick.StatusID == "poison" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing poison tick event")
	}
}

func TestCombatAttack_DefeatRespawns(t *testing.T) {
	state := DefaultState()
	state.Meta.Location = "ashen_peaks"
	state.Player.Gold = 100
	if _, err := BeginEncounter(&state, Enemies["dragon_whelp"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Player.HP = 1
	state.Encounter.Intent = Intent{Kind: "attack", Label: "Attack", MinDamage: 999, MaxDamage: 999}

	events := CombatAttack(&state, &lcg{s: 6})
	if state.Encounter != nil {
		t.Fatalf("defeat did not clear the encounter")
	}
	if state.Player.HP <= 0 {
		t.Fatalf("player was not revived")
	}
	if state.Meta.Location != DefaultLocation {
		t.Fatalf("player did not respawn in the village")
	}

	found := false
	for _, e := range events {
		if _, ok := e.(PlayerRespawned); ok {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing PlayerRespawned event")
	}
}

func TestAutoResolve_Terminates(t *testing.T) {
	state := DefaultState()
	state.Player.Level = 5
	events := AutoResolve(&state, Enemies["stone_troll"], &lcg{s: 9}, 1)
	if state.Encounter != nil {
		t.Fatalf("auto resolve left an encounter")
	}
	if len(events) == 0 {
		t.Fatalf("auto resolve produced no events")
	}
}

func TestNormalizeEncounter_DropsInvalidState(t *testing.T) {
	state := DefaultState()
	state.Encounter = &Encounter{EnemyID: "nope", EnemyHP: 1, EnemyMaxHP: 1, Round: 1}
	state.Normalize()
	if state.Encounter != nil {
		t.Fatalf("invalid encounter survived normalization")
	}
}
