package engine

import "testing"

func BenchmarkExplore(b *testing.B) {
	state := DefaultState()
	state.Meta.Location = "whispering_woods"
	rng := &lcg{s: 1}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ExploreWilderness(&state, rng)
		if state.Player.HP <= 0 {
			state = DefaultState()
			state.Meta.Location = "whispering_woods"
		}
	}
}

func BenchmarkEncounter(b *testing.B) {
	state := DefaultState()
	state.Player.Level = 10
	rng := &lcg{s: 2}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.Player.HP = state.Player.MaxHP
		state.Encounter = nil
		_ = AutoResolve(&state, Enemies["orc"], rng, 1)
	}
}

func BenchmarkChooseEnemy(b *testing.B) {
	state := DefaultState()
	state.Meta.Location = "ember_caverns"
	rng := &lcg{s: 3}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ChooseEnemy(&state, 2, rng)
	}
}
