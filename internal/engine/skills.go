package engine

import (
	"errors"
	"fmt"
	"sort"
)

// Skill kinds.
const (
	SkillActive  = "active"
	SkillBuff    = "buff"
	SkillPassive = "passive"
)

// Skill effect kinds.
const (
	EffectDamage         = "damage"
	EffectHeal           = "heal"
	EffectStatus         = "status"
	EffectPassiveAttack  = "passive_attack"
	EffectPassiveDefense = "passive_defense"
	EffectDefendSP       = "defend_sp"
)

// SkillEffect is one resolvable part of a skill.
type SkillEffect struct {
	Kind     string
	Power    float64
	Target   string // self, enemy
	StatusID string
	Turns    int
	Chance   float64
}

// Skill is a tree node and, for active/buff skills, a usable move.
type Skill struct {
	ID          string
	Name        string
	Description string
	Kind        string
	Branch      string
	Tier        int

	PointCost int // skill points per rank
	Cost      int // stamina SP per use
	Cooldown  int

	MaxRank    int
	MasteryMax int

	Requires []string
	Effects  []SkillEffect
}

// SkillProgress is a player's investment in one skill.
type SkillProgress struct {
	Rank    int `json:"rank"`
	Mastery int `json:"mastery,omitempty"`
}

// Skills is the initial tree catalog.
var Skills = map[string]Skill{
	"keen_edge": {
		ID: "keen_edge", Name: "Keen Edge", Description: "Passive: +1 attack per rank.",
		Kind: SkillPassive, Branch: "Blade", Tier: 1, PointCost: 1, MaxRank: 3,
		Effects: []SkillEffect{{Kind: EffectPassiveAttack, Power: 1}},
	},
	"power_strike": {
		ID: "power_strike", Name: "Power Strike", Description: "Active: a heavy blow at 150% damage.",
		Kind: SkillActive, Branch: "Blade", Tier: 1, PointCost: 1, Cost: 2, Cooldown: 1,
		MaxRank: 5, MasteryMax: 5,
		Effects: []SkillEffect{{Kind: EffectDamage, Power: 1.5}},
	},
	"riposte": {
		ID: "riposte", Name: "Riposte", Description: "Buff: Battle Focus for 3 turns.",
		Kind: SkillBuff, Branch: "Blade", Tier: 2, PointCost: 1, Cost: 2, Cooldown: 3, MaxRank: 2,
		Requires: []string{"keen_edge"},
		Effects:  []SkillEffect{{Kind: EffectStatus, Target: "self", StatusID: "battle_focus", Turns: 3, Chance: 1}},
	},
	"cleave": {
		ID: "cleave", Name: "Cleave", Description: "Active: a wide swing at 200% damage.",
		Kind: SkillActive, Branch: "Blade", Tier: 2, PointCost: 1, Cost: 3, Cooldown: 2,
		MaxRank: 3, MasteryMax: 3,
		Requires: []string{"power_strike"},
		Effects:  []SkillEffect{{Kind: EffectDamage, Power: 2.0}},
	},

	"toughness": {
		ID: "toughness", Name: "Toughness", Description: "Passive: +1 defense per rank.",
		Kind: SkillPassive, Branch: "Ward", Tier: 1, PointCost: 1, MaxRank: 3,
		Effects: []SkillEffect{{Kind: EffectPassiveDefense, Power: 1}},
	},
	"iron_skin": {
		ID: "iron_skin", Name: "Iron Skin", Description: "Buff: Fortified for 2 turns.",
		Kind: SkillBuff, Branch: "Ward", Tier: 1, PointCost: 1, Cost: 2, Cooldown: 3, MaxRank: 3,
		Effects: []SkillEffect{{Kind: EffectStatus, Target: "self", StatusID: "fortify", Turns: 2, Chance: 1}},
	},
	"second_wind": {
		ID: "second_wind", Name: "Second Wind", Description: "Active: recover 25% max HP.",
		Kind: SkillActive, Branch: "Ward", Tier: 2, PointCost: 1, Cost: 3, Cooldown: 4,
		MaxRank: 3, MasteryMax: 3,
		Requires: []string{"toughness"},
		Effects:  []SkillEffect{{Kind: EffectHeal, Power: 0.25}},
	},

	"mana_well": {
		ID: "mana_well", Name: "Mana Well", Description: "Passive: defending restores +1 SP per rank.",
		Kind: SkillPassive, Branch: "Arcana", Tier: 1, PointCost: 1, MaxRank: 3,
		Effects: []SkillEffect{{Kind: EffectDefendSP, Power: 1}},
	},
	"firebolt": {
		ID: "firebolt", Name: "Firebolt", Description: "Active: 120% damage with a burn chance.",
		Kind: SkillActive, Branch: "Arcana", Tier: 1, PointCost: 1, Cost: 2, Cooldown: 1,
		MaxRank: 5, MasteryMax: 5,
		Effects: []SkillEffect{
			{Kind: EffectDamage, Power: 1.2},
			{Kind: EffectStatus, Target: "enemy", StatusID: "burn", Turns: 2, Chance: 0.25},
		},
	},
	"frost_nova": {
		ID: "frost_nova", Name: "Frost Nova", Description: "Active: 80% damage and a weaken chance.",
		Kind: SkillActive, Branch: "Arcana", Tier: 2, PointCost: 1, Cost: 3, Cooldown: 3,
		MaxRank: 3, MasteryMax: 3,
		Requires: []string{"firebolt"},
		Effects: []SkillEffect{
			{Kind: EffectDamage, Power: 0.8},
			{Kind: EffectStatus, Target: "enemy", StatusID: "weaken", Turns: 2, Chance: 0.5},
		},
	},
	"regeneration": {
		ID: "regeneration", Name: "Regeneration", Description: "Buff: Regeneration for 3 turns.",
		Kind: SkillBuff, Branch: "Arcana", Tier: 2, PointCost: 1, Cost: 2, Cooldown: 4, MaxRank: 2,
		Requires: []string{"mana_well"},
		Effects:  []SkillEffect{{Kind: EffectStatus, Target: "self", StatusID: "regen", Turns: 3, Chance: 1}},
	},
}

// SkillBranchOrder is the canonical tree tab order.
var SkillBranchOrder = []string{"Blade", "Ward", "Arcana"}

// SkillRank returns the player's rank in a skill.
func SkillRank(p *Player, id string) int {
	if p.Skills == nil {
		return 0
	}
	return p.Skills[id].Rank
}

// SkillMastery returns the player's mastery in a skill.
func SkillMastery(p *Player, id string) int {
	if p.Skills == nil {
		return 0
	}
	return p.Skills[id].Mastery
}

// SkillsByBranch returns a branch's nodes in tier order.
func SkillsByBranch(branch string) []Skill {
	out := make([]Skill, 0, len(Skills))
	for _, s := range Skills {
		if s.Branch == branch {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tier != out[j].Tier {
			return out[i].Tier < out[j].Tier
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// NormalizeSkills clamps persisted skill data.
func (p *Player) NormalizeSkills() {
	if p.SkillPoints < 0 {
		p.SkillPoints = 0
	}
	if p.Skills == nil {
		p.Skills = map[string]SkillProgress{}
		return
	}
	for id, prog := range p.Skills {
		skill, ok := Skills[id]
		if !ok || prog.Rank <= 0 {
			delete(p.Skills, id)
			continue
		}
		prog.Rank = min(prog.Rank, skill.MaxRank)
		if skill.Kind == SkillActive {
			prog.Mastery = min(max(0, prog.Mastery), skill.MasteryMax)
		} else {
			prog.Mastery = 0
		}
		p.Skills[id] = prog
	}
}

func passiveTotal(p *Player, kind string) int {
	total := 0
	for id, prog := range p.Skills {
		skill, ok := Skills[id]
		if !ok {
			continue
		}
		for _, eff := range skill.Effects {
			if eff.Kind == kind {
				total += int(eff.Power) * prog.Rank
			}
		}
	}
	return total
}

// PassiveAttack returns the tree's flat attack bonus.
func PassiveAttack(p *Player) int { return passiveTotal(p, EffectPassiveAttack) }

// PassiveDefense returns the tree's flat defense bonus.
func PassiveDefense(p *Player) int { return passiveTotal(p, EffectPassiveDefense) }

// DefendSPGain returns SP restored by defending.
func DefendSPGain(p *Player) int { return 1 + passiveTotal(p, EffectDefendSP) }

// CanUnlockSkill validates a tree purchase.
func CanUnlockSkill(state *State, id string) error {
	skill, ok := Skills[id]
	if !ok {
		return fmt.Errorf("unknown skill %q", id)
	}
	prog := state.Player.Skills[id]
	if prog.Rank >= skill.MaxRank {
		return fmt.Errorf("%s is at max rank", skill.Name)
	}
	if state.Player.SkillPoints < max(1, skill.PointCost) {
		return errors.New("no skill points")
	}
	for _, req := range skill.Requires {
		if SkillRank(&state.Player, req) < 1 {
			return fmt.Errorf("requires %s", Skills[req].Name)
		}
	}
	return nil
}

// UnlockSkill spends points on a tree node.
func UnlockSkill(state *State, id string) (Events, error) {
	if err := CanUnlockSkill(state, id); err != nil {
		return nil, err
	}
	skill := Skills[id]
	cost := max(1, skill.PointCost)

	state.Player.SkillPoints -= cost
	prog := state.Player.Skills[id]
	prog.Rank++
	if state.Player.Skills == nil {
		state.Player.Skills = map[string]SkillProgress{}
	}
	state.Player.Skills[id] = prog

	return Events{SkillUnlocked{SkillID: id, Name: skill.Name, Rank: prog.Rank}}, nil
}

// UpgradeMastery spends one point on an unlocked active move.
func UpgradeMastery(state *State, id string) (Events, error) {
	skill, ok := Skills[id]
	if !ok {
		return nil, fmt.Errorf("unknown skill %q", id)
	}
	if skill.Kind != SkillActive || skill.MasteryMax == 0 {
		return nil, fmt.Errorf("%s has no mastery", skill.Name)
	}
	prog := state.Player.Skills[id]
	if prog.Rank < 1 {
		return nil, fmt.Errorf("unlock %s first", skill.Name)
	}
	if prog.Mastery >= skill.MasteryMax {
		return nil, fmt.Errorf("%s mastery is maxed", skill.Name)
	}
	if state.Player.SkillPoints < 1 {
		return nil, errors.New("no skill points")
	}

	state.Player.SkillPoints--
	prog.Mastery++
	state.Player.Skills[id] = prog
	return Events{MasteryUpgraded{SkillID: id, Name: skill.Name, Mastery: prog.Mastery}}, nil
}

// RespecCost returns the gold cost of resetting the tree.
func RespecCost(state *State) int {
	return 50 * max(1, state.Player.Level)
}

// RespecSkills refunds all invested points for gold.
func RespecSkills(state *State) (Events, error) {
	if len(state.Player.Skills) == 0 {
		return nil, errors.New("no skills to reset")
	}
	cost := RespecCost(state)
	if state.Player.Gold < cost {
		return nil, fmt.Errorf("respec costs %d gold", cost)
	}

	refund := 0
	for id, prog := range state.Player.Skills {
		skill := Skills[id]
		refund += prog.Rank*max(1, skill.PointCost) + prog.Mastery
	}

	state.Player.Gold -= cost
	state.Player.SkillPoints += refund
	state.Player.Skills = map[string]SkillProgress{}
	return Events{SkillsRespecced{Points: refund, Gold: cost}}, nil
}

// CombatUseSkill casts an active skill and resolves the round.
func CombatUseSkill(state *State, skillID string, rng RNG) (Events, error) {
	enc := state.Encounter
	if enc == nil {
		return nil, errors.New("no active encounter")
	}

	skillID = NormalizeID(skillID)
	skill, ok := Skills[skillID]
	if !ok {
		return nil, fmt.Errorf("unknown skill %q", skillID)
	}
	if skill.Kind != SkillActive {
		return nil, fmt.Errorf("%s is not an active move", skill.Name)
	}

	prog := state.Player.Skills[skillID]
	if prog.Rank < 1 {
		return nil, fmt.Errorf("%s is not unlocked", skill.Name)
	}
	if cd := enc.Cooldowns[skillID]; cd > 0 {
		return nil, fmt.Errorf("%s is on cooldown (%d)", skill.Name, cd)
	}
	if state.Player.SP < skill.Cost {
		return nil, errors.New("not enough SP")
	}

	state.Player.SP -= skill.Cost
	enc.Cooldowns[skillID] = skill.Cooldown + 1

	events := Events{SkillUsed{SkillID: skillID, Name: skill.Name, Cost: skill.Cost}}
	masteryMult := 1 + 0.10*float64(prog.Mastery)

	for _, eff := range skill.Effects {
		switch eff.Kind {
		case EffectDamage:
			dmg := max(1, int(float64(playerDamage(state, rng))*eff.Power*masteryMult))
			enc.EnemyHP = max(0, enc.EnemyHP-dmg)
			events = append(events, DamageDealt{Source: "player", Target: enc.EnemyID, Amount: dmg, HPLeft: enc.EnemyHP})

		case EffectHeal:
			before := state.Player.HP
			amount := int(float64(state.Player.MaxHP) * eff.Power * masteryMult)
			state.Player.HP = min(state.Player.MaxHP, state.Player.HP+amount)
			if gained := state.Player.HP - before; gained > 0 {
				events = append(events, HPRestored{Amount: gained})
			}

		case EffectStatus:
			chance := eff.Chance + 0.05*float64(prog.Mastery)
			if rng.Float64() >= chance {
				continue
			}
			if eff.Target == "self" {
				enc.PlayerStatus = AddStatus(enc.PlayerStatus, eff.StatusID, 1, eff.Turns)
				events = append(events, StatusApplied{Target: "player", StatusID: eff.StatusID, Stacks: 1, Turns: eff.Turns})
			} else {
				enc.EnemyStatus = AddStatus(enc.EnemyStatus, eff.StatusID, 1, eff.Turns)
				events = append(events, StatusApplied{Target: "enemy", StatusID: eff.StatusID, Stacks: 1, Turns: eff.Turns})
			}
		}
	}

	if enc.EnemyHP == 0 {
		return append(events, finishVictory(state, rng)...), nil
	}
	events = append(events, enemyTurn(state, rng)...)
	if state.Player.HP <= 0 {
		return append(events, finishDefeat(state)...), nil
	}
	return append(events, endRound(state, rng)...), nil
}
