package engine

import "errors"

// MaxCombatRounds guarantees that a fight terminates.
const MaxCombatRounds = 200

// Intent telegraphs the enemy's next action.
type Intent struct {
	Kind      string `json:"kind"` // attack, heavy, defend, status
	Label     string `json:"label"`
	MinDamage int    `json:"min_damage,omitempty"`
	MaxDamage int    `json:"max_damage,omitempty"`
	StatusID  string `json:"status_id,omitempty"`
}

// Encounter is an active fight, persisted with the save.
type Encounter struct {
	EnemyID   string `json:"enemy_id"`
	EnemyName string `json:"enemy_name"`

	EnemyHP        int `json:"enemy_hp"`
	EnemyMaxHP     int `json:"enemy_max_hp"`
	EnemyAttackMin int `json:"enemy_attack_min"`
	EnemyAttackMax int `json:"enemy_attack_max"`
	EnemyXP        int `json:"enemy_xp"`
	EnemyGold      int `json:"enemy_gold"`

	Round      int     `json:"round"`
	RewardMult float64 `json:"reward_mult,omitempty"`
	Defending  bool    `json:"defending,omitempty"`
	FleeTries  int     `json:"flee_tries,omitempty"`

	Cooldowns map[string]int `json:"cooldowns,omitempty"`
	Intent    Intent         `json:"intent"`

	PlayerStatus []StatusInstance `json:"player_status,omitempty"`
	EnemyStatus  []StatusInstance `json:"enemy_status,omitempty"`
}

// BeginEncounter starts a fight and telegraphs the first intent.
func BeginEncounter(state *State, enemy EnemyTemplate, rng RNG, rewardMult float64) (Events, error) {
	if state.Encounter != nil {
		return nil, errors.New("already in an encounter")
	}
	if !state.Player.IsAlive() {
		return nil, errors.New("player is down (HP 0)")
	}

	scaled := ScaleEnemy(enemy, state.Player.Level)
	if rewardMult <= 0 {
		rewardMult = 1
	}

	enc := &Encounter{
		EnemyID:        scaled.ID,
		EnemyName:      scaled.Name,
		EnemyHP:        scaled.HP,
		EnemyMaxHP:     scaled.HP,
		EnemyAttackMin: scaled.AttackMin,
		EnemyAttackMax: scaled.AttackMax,
		EnemyXP:        scaled.XP,
		EnemyGold:      scaled.Gold,
		Round:          1,
		RewardMult:     rewardMult,
		Cooldowns:      map[string]int{},
	}
	enc.Intent = rollIntent(enc, rng)
	state.Encounter = enc

	return Events{EncounterStarted{
		EnemyID:   scaled.ID,
		Name:      scaled.Name,
		HP:        scaled.HP,
		AttackMin: scaled.AttackMin,
		AttackMax: scaled.AttackMax,
	}}, nil
}

// CombatAttack performs a basic attack and resolves the rest of the round.
func CombatAttack(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}

	dmg := playerDamage(state, rng)
	enc.EnemyHP = max(0, enc.EnemyHP-dmg)
	events := Events{DamageDealt{
		Source: "player", Target: enc.EnemyID, Amount: dmg, HPLeft: enc.EnemyHP,
	}}

	if enc.EnemyHP == 0 {
		return append(events, finishVictory(state, rng)...)
	}

	events = append(events, enemyTurn(state, rng)...)
	if state.Player.HP <= 0 {
		return append(events, finishDefeat(state)...)
	}
	return append(events, endRound(state, rng)...)
}

// CombatDefend halves the next hit and restores 1 SP.
func CombatDefend(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}

	enc.Defending = true
	gain := DefendSPGain(&state.Player)
	state.Player.SP = min(state.Player.MaxSP, state.Player.SP+gain)
	events := Events{SPRestored{Amount: gain}}
	events = append(events, enemyTurn(state, rng)...)
	if state.Player.HP <= 0 {
		return append(events, finishDefeat(state)...)
	}
	return append(events, endRound(state, rng)...)
}

// CombatUseItem consumes a consumable and then resolves the enemy turn.
func CombatUseItem(state *State, itemID string, rng RNG) (Events, error) {
	if state.Encounter == nil {
		return nil, errors.New("no active encounter")
	}

	events, err := applyItem(state, itemID, rng)
	if err != nil {
		return nil, err
	}

	events = append(events, enemyTurn(state, rng)...)
	if state.Player.HP <= 0 {
		return append(events, finishDefeat(state)...), nil
	}
	return append(events, endRound(state, rng)...), nil
}

// CombatFlee attempts to escape; failure costs the turn.
func CombatFlee(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}

	chance := min(90, max(20, 50+state.Player.Level*2-enc.FleeTries*10))
	if rng.Intn(100) < chance {
		enemyID := enc.EnemyID
		state.Encounter = nil
		return Events{Fled{EnemyID: enemyID}}
	}

	enc.FleeTries++
	events := Events{FleeFailed{Chance: chance}}
	events = append(events, enemyTurn(state, rng)...)
	if state.Player.HP <= 0 {
		return append(events, finishDefeat(state)...)
	}
	return append(events, endRound(state, rng)...)
}

// ResolveEncounter finishes the current encounter with basic attacks.
func ResolveEncounter(state *State, rng RNG) Events {
	events := Events{}
	for state.Encounter != nil {
		events = append(events, CombatAttack(state, rng)...)
	}
	return events
}

// AutoResolve runs a complete encounter with basic attacks.
func AutoResolve(state *State, enemy EnemyTemplate, rng RNG, rewardMult float64) Events {
	events, err := BeginEncounter(state, enemy, rng, rewardMult)
	if err != nil {
		return nil
	}
	return append(events, ResolveEncounter(state, rng)...)
}

// ================================
// Internals
// ================================

func encounterEnemy(enc *Encounter) EnemyTemplate {
	if enemy, ok := Enemies[enc.EnemyID]; ok {
		return enemy
	}
	return EnemyTemplate{
		ID: enc.EnemyID, Name: enc.EnemyName,
		HP: enc.EnemyMaxHP, AttackMin: enc.EnemyAttackMin, AttackMax: enc.EnemyAttackMax,
		XP: enc.EnemyXP, Gold: enc.EnemyGold,
	}
}

func playerDamage(state *State, rng RNG) int {
	p := &state.Player
	attack := EquipmentAttack(p) + PassiveAttack(p)
	minD := 1 + p.Level + attack
	maxD := 2 + p.Level + attack

	mult := AttackMultiplier(state.Encounter.PlayerStatus)
	minD = max(1, int(float64(minD)*mult))
	maxD = max(minD, int(float64(maxD)*mult))
	return minD + rng.Intn(maxD-minD+1)
}

func enemyTurn(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}

	events := Events{}
	switch enc.Intent.Kind {
	case "defend":
		enc.EnemyStatus = AddStatus(enc.EnemyStatus, "fortify", 1, 2)
		events = append(events, StatusApplied{Target: "enemy", StatusID: "fortify", Stacks: 1, Turns: 2})

	case "attack", "heavy", "status":
		minD, maxD := enc.Intent.MinDamage, enc.Intent.MaxDamage
		if maxD < minD {
			maxD = minD
		}
		dmg := minD + rng.Intn(max(1, maxD-minD+1))
		dmg = int(float64(dmg) * AttackMultiplier(enc.EnemyStatus))
		dmg -= EquipmentDefense(&state.Player) + PassiveDefense(&state.Player)
		dmg = int(float64(dmg) * DamageTakenMultiplier(enc.PlayerStatus))
		if enc.Defending {
			dmg = (dmg + 1) / 2
		}
		if dmg < 1 {
			dmg = 1
		}

		state.Player.HP = max(0, state.Player.HP-dmg)
		events = append(events, DamageDealt{
			Source: enc.EnemyID, Target: "player", Amount: dmg, HPLeft: state.Player.HP,
		})

		if enc.Intent.Kind == "status" && enc.Intent.StatusID != "" && state.Player.HP > 0 {
			enc.PlayerStatus = AddStatus(enc.PlayerStatus, enc.Intent.StatusID, 1, 2)
			events = append(events, StatusApplied{Target: "player", StatusID: enc.Intent.StatusID, Stacks: 1, Turns: 2})
		}
	}

	if state.Player.HP > 0 {
		enc.Intent = rollIntent(enc, rng)
	}
	return events
}

func endRound(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}
	events := Events{}

	remaining, ticks := TickStatuses(enc.EnemyStatus)
	enc.EnemyStatus = remaining
	for _, tick := range ticks {
		if tick.Damage > 0 {
			enc.EnemyHP = max(0, enc.EnemyHP-tick.Damage)
			events = append(events, StatusTicked{Target: "enemy", StatusID: tick.ID, Damage: tick.Damage})
			if enc.EnemyHP == 0 {
				return append(events, finishVictory(state, rng)...)
			}
		}
	}

	remaining, ticks = TickStatuses(enc.PlayerStatus)
	enc.PlayerStatus = remaining
	for _, tick := range ticks {
		if tick.Damage > 0 {
			state.Player.HP = max(0, state.Player.HP-tick.Damage)
			events = append(events, StatusTicked{Target: "player", StatusID: tick.ID, Damage: tick.Damage})
			if state.Player.HP == 0 {
				return append(events, finishDefeat(state)...)
			}
		}
		if tick.Heal > 0 {
			before := state.Player.HP
			state.Player.HP = min(state.Player.MaxHP, state.Player.HP+tick.Heal)
			events = append(events, StatusTicked{Target: "player", StatusID: tick.ID, Heal: state.Player.HP - before})
		}
	}

	for id, cd := range enc.Cooldowns {
		if cd > 0 {
			enc.Cooldowns[id] = cd - 1
		}
	}
	enc.Defending = false
	enc.Round++

	if enc.Round > MaxCombatRounds {
		events = append(events, EncounterTimedOut{EnemyID: enc.EnemyID})
		state.Encounter = nil
	}
	return events
}

func rollIntent(enc *Encounter, rng RNG) Intent {
	enemy := encounterEnemy(enc)
	roll := rng.Intn(100)

	attack := func() Intent {
		return Intent{Kind: "attack", Label: "Attack", MinDamage: enemy.AttackMin, MaxDamage: enemy.AttackMax}
	}

	switch {
	case roll < 12:
		return Intent{Kind: "defend", Label: "Guarding"}
	case roll < 26:
		return Intent{
			Kind: "heavy", Label: "Heavy attack",
			MinDamage: enemy.AttackMax,
			MaxDamage: enemy.AttackMax + max(1, enemy.AttackMin),
		}
	case roll < 38:
		if status := signatureStatus(enemy.ID); status != "" {
			return Intent{
				Kind: "status", Label: "Crippling strike", StatusID: status,
				MinDamage: max(1, enemy.AttackMin/2+1),
				MaxDamage: max(2, enemy.AttackMax/2+1),
			}
		}
		return attack()
	default:
		return attack()
	}
}

func signatureStatus(enemyID string) string {
	switch enemyID {
	case "cave_spider":
		return "poison"
	case "wolf":
		return "bleed"
	case "ghoul":
		return "weaken"
	case "dragon_whelp":
		return "burn"
	default:
		return ""
	}
}

func finishVictory(state *State, rng RNG) Events {
	enc := state.Encounter
	if enc == nil {
		return nil
	}

	mult := enc.RewardMult
	if mult <= 0 {
		mult = 1
	}
	xp := int(float64(enc.EnemyXP) * mult)
	gold := int(float64(enc.EnemyGold) * mult)
	enemy := encounterEnemy(enc)
	state.Encounter = nil

	events := Events{EnemyDefeated{EnemyID: enemy.ID, XP: xp, Gold: gold}}
	events = append(events, GrantXP(state, xp)...)
	events = append(events, GainGold(state, gold)...)
	for _, drop := range enemy.Loot {
		if rng.Float64() < drop.Chance {
			events = append(events, GainItem(state, drop.ItemID, 1)...)
		}
	}
	events = append(events, AdvanceQuest(state, QuestKill, 1)...)

	if state.Expedition != nil {
		if node := state.Expedition.Nodes[state.Expedition.Current]; node != nil && node.Pending {
			node.Pending = false
			node.Cleared = true
			if node.Kind == NodeBoss && !state.Expedition.Complete {
				state.Expedition.Complete = true
				state.Meta.Expeditions++
				bonusGold := 100 + 25*state.Expedition.Danger
				bonusXP := 50 + 20*state.Expedition.Danger
				events = append(events, ExpeditionCompleted{RewardGold: bonusGold, RewardXP: bonusXP})
				events = append(events, GainGold(state, bonusGold)...)
				events = append(events, GrantXP(state, bonusXP)...)
			}
		}
	}
	return events
}

func finishDefeat(state *State) Events {
	state.Encounter = nil
	events := make(Events, 0, 2)
	events = append(events, PlayerDefeated{})
	return append(events, HandleDefeat(state)...)
}

// NormalizeEncounter drops or repairs a persisted encounter.
func (s *State) NormalizeEncounter() {
	enc := s.Encounter
	if enc == nil {
		return
	}
	if _, ok := Enemies[enc.EnemyID]; !ok || enc.EnemyHP <= 0 || enc.EnemyMaxHP <= 0 || enc.Round < 1 {
		s.Encounter = nil
		return
	}
	if enc.EnemyHP > enc.EnemyMaxHP {
		enc.EnemyHP = enc.EnemyMaxHP
	}
	if enc.RewardMult <= 0 {
		enc.RewardMult = 1
	}
	if enc.Cooldowns == nil {
		enc.Cooldowns = map[string]int{}
	}
	enc.PlayerStatus = normalizeStatusList(enc.PlayerStatus)
	enc.EnemyStatus = normalizeStatusList(enc.EnemyStatus)
	if enc.Intent.Kind == "" {
		enc.Intent = Intent{
			Kind: "attack", Label: "Attack",
			MinDamage: enc.EnemyAttackMin, MaxDamage: enc.EnemyAttackMax,
		}
	}
}

func normalizeStatusList(list []StatusInstance) []StatusInstance {
	out := make([]StatusInstance, 0, len(list))
	for _, s := range list {
		def, ok := Statuses[s.ID]
		if !ok || s.Turns <= 0 {
			continue
		}
		s.Stacks = min(max(1, s.Stacks), max(1, def.MaxStacks))
		out = append(out, s)
	}
	return out
}
