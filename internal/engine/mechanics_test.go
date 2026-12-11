package engine

import "testing"

type seqRNG struct {
	ints   []int
	floats []float64
	i      int
	f      int
}

func (r *seqRNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	if r.i >= len(r.ints) {
		return 0
	}
	v := r.ints[r.i]
	r.i++
	if v < 0 {
		v = -v
	}
	return v % n
}

func (r *seqRNG) Float64() float64 {
	if r.f >= len(r.floats) {
		return 0
	}
	v := r.floats[r.f]
	r.f++
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func useTestArena(t *testing.T, enemies ...string) {
	t.Helper()
	Locations["test_arena"] = Location{
		ID: "test_arena", Name: "Test Arena", MinLevel: 1, Enemies: enemies,
	}
	t.Cleanup(func() { delete(Locations, "test_arena") })
}

func TestRest_SpendsSPAndClampsHP(t *testing.T) {
	state := DefaultState()
	state.Player.HP = 80
	state.Player.SP = 3

	events, err := Rest(&state, 2)
	if err != nil {
		t.Fatalf("Rest returned error: %v", err)
	}
	if state.Player.SP != 1 {
		t.Fatalf("expected SP=1, got %d", state.Player.SP)
	}
	if state.Player.HP != state.Player.MaxHP {
		t.Fatalf("expected HP clamped to max=%d, got %d", state.Player.MaxHP, state.Player.HP)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
}

func TestRest_NotEnoughSP(t *testing.T) {
	state := DefaultState()
	state.Player.SP = 0

	_, err := Rest(&state, 1)
	if err == nil {
		t.Fatalf("expected error when SP is insufficient")
	}
}

func TestGrantXP(t *testing.T) {
	cases := []struct {
		name      string
		amount    int
		level, xp int
		hp, maxHP int
		events    int
	}{
		{name: "negative award", amount: -1, level: 1, hp: 90, maxHP: 100},
		{name: "zero award", level: 1, hp: 90, maxHP: 100},
		{name: "below threshold", amount: 99, level: 1, xp: 99, hp: 90, maxHP: 100, events: 1},
		{name: "exact threshold", amount: 100, level: 2, hp: 100, maxHP: 110, events: 3},
		{name: "multiple levels", amount: 350, level: 3, xp: 50, hp: 110, maxHP: 120, events: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := DefaultState()
			state.Player.HP = 90

			events := GrantXP(&state, tc.amount)
			if len(events) != tc.events {
				t.Errorf("got %d events, want %d", len(events), tc.events)
			}
			player := &state.Player
			if player.Level != tc.level || player.XP != tc.xp {
				t.Errorf("got level %d and XP %d, want level %d and XP %d", player.Level, player.XP, tc.level, tc.xp)
			}
			if player.HP != tc.hp || player.MaxHP != tc.maxHP {
				t.Errorf("got HP %d/%d, want %d/%d", player.HP, player.MaxHP, tc.hp, tc.maxHP)
			}
		})
	}
}

func TestEncounter_WinGrantsRewardsAndLoot(t *testing.T) {
	state := DefaultState()
	state.Player.Level = 10
	state.Player.HP = state.Player.MaxHP

	events, err := BeginEncounter(&state, Enemies["goblin"], &seqRNG{ints: []int{50}}, 1)
	if err != nil {
		t.Fatalf("begin encounter: %v", err)
	}
	if state.Encounter == nil {
		t.Fatalf("encounter was not created")
	}
	state.Encounter.EnemyHP = 1

	events = append(events, CombatAttack(&state, &seqRNG{ints: []int{0}, floats: []float64{0}})...)
	if state.Encounter != nil {
		t.Fatalf("encounter did not end")
	}

	defeated := false
	for _, e := range events {
		if _, ok := e.(EnemyDefeated); ok {
			defeated = true
		}
	}
	if !defeated {
		t.Fatalf("missing EnemyDefeated event")
	}
	if !HasItem(&state.Player, "rusty_dagger", 2) {
		t.Fatalf("expected deterministic loot drop")
	}
	if state.Player.Gold <= 50 {
		t.Fatalf("victory did not grant gold: %d", state.Player.Gold)
	}
}

func TestHunt_UsesExtraSPAndAppliesMultiplier(t *testing.T) {
	useTestArena(t, "goblin")
	state := DefaultState()
	state.Meta.Location = "test_arena"
	state.Player.Level = 1
	state.Player.XP = 0
	state.Player.SP = 10
	state.Player.Gold = 0

	rng := &seqRNG{ints: []int{0, 0}, floats: []float64{1, 1}}
	events, err := Hunt(&state, 2, rng)
	if err != nil {
		t.Fatalf("Hunt returned error: %v", err)
	}
	if len(events) == 0 {
		t.Fatalf("expected hunt events")
	}

	if state.Player.SP != 7 {
		t.Fatalf("expected SP 7 after spending 3, got %d", state.Player.SP)
	}
	if state.Encounter == nil {
		t.Fatalf("hunt did not start an encounter")
	}
	if state.Encounter.RewardMult != 1.5 {
		t.Fatalf("reward multiplier = %v, want 1.5", state.Encounter.RewardMult)
	}
	ResolveEncounter(&state, &lcg{s: 1})
	if state.Player.XP != 7 {
		t.Fatalf("expected XP 7 (5 * 1.5), got %d", state.Player.XP)
	}
	if state.Player.Gold != 4 {
		t.Fatalf("expected Gold 4 (3 * 1.5), got %d", state.Player.Gold)
	}
}

func TestHunt_ClampsExtraSPToMax(t *testing.T) {
	useTestArena(t, "goblin")
	state := DefaultState()
	state.Meta.Location = "test_arena"
	state.Player.Level = 1
	state.Player.SP = 20

	rng := &seqRNG{ints: []int{0, 0}, floats: []float64{1, 1}}
	_, err := Hunt(&state, 99, rng)
	if err != nil {
		t.Fatalf("Hunt returned error: %v", err)
	}

	wantSpent := HuntBaseSP + HuntExtraSPMax
	if state.Player.SP != 20-wantSpent {
		t.Fatalf("expected SP %d, got %d", 20-wantSpent, state.Player.SP)
	}
}

func TestExplore_TreasurePath(t *testing.T) {
	state := DefaultState()
	state.Player.Gold = 0

	rng := &seqRNG{ints: []int{0, 0, 1}}
	events, err := ExploreWilderness(&state, rng)
	if err != nil {
		t.Fatalf("Explore returned error: %v", err)
	}

	if state.Meta.CommandCount != 1 {
		t.Fatalf("expected command count incremented, got %d", state.Meta.CommandCount)
	}
	if state.Player.Gold != 100 {
		t.Fatalf("expected 100 gold from deterministic treasure roll, got %d", state.Player.Gold)
	}
	if !HasItem(&state.Player, "rusty_dagger", 2) {
		t.Fatalf("expected rusty_dagger incremented from treasure item roll")
	}
	if len(events) < 3 {
		t.Fatalf("expected treasure, gold, and item events; got %d", len(events))
	}
}

func TestExplore_PlayerDownReturnsError(t *testing.T) {
	state := DefaultState()
	state.Player.HP = 0

	_, err := ExploreWilderness(&state, &seqRNG{})
	if err == nil {
		t.Fatalf("expected error when player HP is 0")
	}
}
