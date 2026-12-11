package engine

import "testing"

func TestUnlockSkill_SpendsPointsAndRequiresPrereqs(t *testing.T) {
	state := DefaultState()
	state.Player.SkillPoints = 2

	if _, err := UnlockSkill(&state, "cleave"); err == nil {
		t.Fatalf("expected a prerequisite error")
	}
	if _, err := UnlockSkill(&state, "power_strike"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if state.Player.SkillPoints != 1 {
		t.Fatalf("points = %d, want 1", state.Player.SkillPoints)
	}
	if _, err := UnlockSkill(&state, "power_strike"); err != nil {
		t.Fatalf("second rank: %v", err)
	}
	if _, err := UnlockSkill(&state, "power_strike"); err == nil {
		t.Fatalf("expected no-points error")
	}
}

func TestUpgradeMastery_OnlyForUnlockedActiveMoves(t *testing.T) {
	state := DefaultState()
	state.Player.SkillPoints = 3

	if _, err := UpgradeMastery(&state, "keen_edge"); err == nil {
		t.Fatalf("passive should not have mastery")
	}
	if _, err := UnlockSkill(&state, "power_strike"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := UpgradeMastery(&state, "power_strike"); err != nil {
		t.Fatalf("mastery: %v", err)
	}
	if got := SkillMastery(&state.Player, "power_strike"); got != 1 {
		t.Fatalf("mastery = %d, want 1", got)
	}
}

func TestRespec_RefundsPointsForGold(t *testing.T) {
	state := DefaultState()
	state.Player.SkillPoints = 4
	state.Player.Gold = 1000

	if _, err := UnlockSkill(&state, "power_strike"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := UpgradeMastery(&state, "power_strike"); err != nil {
		t.Fatalf("mastery: %v", err)
	}
	cost := RespecCost(&state)
	pointsBefore := state.Player.SkillPoints

	events, err := RespecSkills(&state)
	if err != nil {
		t.Fatalf("respec: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if len(state.Player.Skills) != 0 {
		t.Fatalf("skills were not cleared")
	}
	if state.Player.SkillPoints != pointsBefore+2 {
		t.Fatalf("points = %d, want %d", state.Player.SkillPoints, pointsBefore+2)
	}
	if state.Player.Gold != 1000-cost {
		t.Fatalf("gold = %d, want %d", state.Player.Gold, 1000-cost)
	}
}

func TestPassiveBonuses(t *testing.T) {
	state := DefaultState()
	state.Player.SkillPoints = 8

	for i := 0; i < 2; i++ {
		if _, err := UnlockSkill(&state, "keen_edge"); err != nil {
			t.Fatalf("keen edge: %v", err)
		}
	}
	if _, err := UnlockSkill(&state, "toughness"); err != nil {
		t.Fatalf("toughness: %v", err)
	}
	if _, err := UnlockSkill(&state, "mana_well"); err != nil {
		t.Fatalf("mana well: %v", err)
	}

	if got := PassiveAttack(&state.Player); got != 2 {
		t.Fatalf("passive attack = %d, want 2", got)
	}
	if got := PassiveDefense(&state.Player); got != 1 {
		t.Fatalf("passive defense = %d, want 1", got)
	}
	if got := DefendSPGain(&state.Player); got != 2 {
		t.Fatalf("defend SP = %d, want 2", got)
	}
}

func TestCombatUseSkill_DamageCostAndCooldown(t *testing.T) {
	state := DefaultState()
	state.Player.SkillPoints = 2
	if _, err := UnlockSkill(&state, "power_strike"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := BeginEncounter(&state, Enemies["stone_troll"], &lcg{s: 1}, 1); err != nil {
		t.Fatalf("begin: %v", err)
	}
	state.Encounter.Intent = Intent{Kind: "defend", Label: "Guarding"}
	enemyBefore := state.Encounter.EnemyHP
	spBefore := state.Player.SP

	events, err := CombatUseSkill(&state, "power_strike", &lcg{s: 2})
	if err != nil {
		t.Fatalf("use skill: %v", err)
	}
	if state.Player.SP != spBefore-2 {
		t.Fatalf("SP = %d, want %d", state.Player.SP, spBefore-2)
	}
	if state.Encounter.EnemyHP >= enemyBefore {
		t.Fatalf("skill dealt no damage")
	}
	foundDamage := false
	for _, e := range events {
		if _, ok := e.(DamageDealt); ok {
			foundDamage = true
		}
	}
	if !foundDamage {
		t.Fatalf("missing damage event")
	}
	if _, err := CombatUseSkill(&state, "power_strike", &lcg{s: 3}); err == nil {
		t.Fatalf("expected a cooldown error")
	}
}

func TestSkillPoints_FromLevelUpAndItem(t *testing.T) {
	state := DefaultState()
	before := state.Player.SkillPoints
	GrantXP(&state, XPToNext(state.Player.Level))
	if state.Player.SkillPoints != before+1 {
		t.Fatalf("level-up points = %d, want %d", state.Player.SkillPoints, before+1)
	}

	AddItem(&state.Player, "tome_of_insight", 1)
	before = state.Player.SkillPoints
	if _, err := UseItem(&state, "tome_of_insight", &lcg{s: 4}); err != nil {
		t.Fatalf("use tome: %v", err)
	}
	if state.Player.SkillPoints != before+2 {
		t.Fatalf("tome points = %d, want %d", state.Player.SkillPoints, before+2)
	}
}

func TestNormalizeSkills_ClampsAndDrops(t *testing.T) {
	p := &Player{
		SkillPoints: -2,
		Skills: map[string]SkillProgress{
			"keen_edge":    {Rank: 99, Mastery: 5},
			"nope":         {Rank: 2},
			"power_strike": {Rank: 1, Mastery: 99},
		},
	}
	p.NormalizeSkills()

	if p.SkillPoints != 0 {
		t.Fatalf("points = %d, want 0", p.SkillPoints)
	}
	if p.Skills["keen_edge"].Rank != Skills["keen_edge"].MaxRank {
		t.Fatalf("keen edge rank not clamped: %d", p.Skills["keen_edge"].Rank)
	}
	if p.Skills["keen_edge"].Mastery != 0 {
		t.Fatalf("passive mastery should be cleared")
	}
	if _, ok := p.Skills["nope"]; ok {
		t.Fatalf("unknown skill survived")
	}
	if p.Skills["power_strike"].Mastery != Skills["power_strike"].MasteryMax {
		t.Fatalf("mastery not clamped: %d", p.Skills["power_strike"].Mastery)
	}
}
