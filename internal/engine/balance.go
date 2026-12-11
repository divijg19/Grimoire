package engine

// Defeat recovery tuning.
const (
	DefeatHPPercent = 25
	DefeatSPFloor   = 5
)

// ScaleEnemy keeps fixed templates relevant as the player levels.
func ScaleEnemy(e EnemyTemplate, level int) EnemyTemplate {
	if level <= 1 {
		return e
	}
	tier := level - 1
	e.HP += tier * 2
	e.AttackMin += tier / 3
	e.AttackMax += tier
	e.XP += tier * 2
	e.Gold += tier
	return e
}

// HandleDefeat applies the respawn penalty when the player is at 0 HP.
func HandleDefeat(state *State) Events {
	if state.Player.HP > 0 {
		return nil
	}

	lost := state.Player.Gold * DefeatGoldLoss / 100
	state.Player.Gold -= lost

	state.Player.HP = max(1, state.Player.MaxHP*DefeatHPPercent/100)
	if state.Player.SP < DefeatSPFloor {
		state.Player.SP = min(state.Player.MaxSP, DefeatSPFloor)
	}
	state.Meta.Location = DefaultLocation
	if state.Expedition != nil {
		if node := state.Expedition.Nodes[state.Expedition.Current]; node != nil {
			node.Pending = false
		}
		state.Expedition.Current = state.Expedition.Start
		if start := state.Expedition.Nodes[state.Expedition.Start]; start != nil && start.Location != "" {
			state.Meta.Location = start.Location
		}
	}

	return Events{PlayerRespawned{LocationID: DefaultLocation, GoldLost: lost}}
}
