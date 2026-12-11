package tui

import "github.com/divijg19/Grimoire/internal/engine"

// LogKind classifies a log entry for filtering and coloring.
type LogKind int

// Log kinds.
const (
	LogSystem LogKind = iota
	LogCombat
	LogLoot
	LogQuest
	LogTravel
	LogEconomy
	LogError
)

// LogEntry is one structured message in the event log.
type LogEntry struct {
	Kind LogKind
	Text string
}

// LogFilter selects which kinds are visible.
type LogFilter int

// Log filters.
const (
	LogAll LogFilter = iota
	LogFilterCombat
	LogFilterLoot
	LogFilterSystem
	logFilterCount
)

var logFilterNames = []string{"All", "Combat", "Loot", "System"}

func (f LogFilter) matches(kind LogKind) bool {
	switch f {
	case LogFilterCombat:
		return kind == LogCombat
	case LogFilterLoot:
		return kind == LogLoot || kind == LogEconomy
	case LogFilterSystem:
		return kind == LogSystem || kind == LogTravel || kind == LogQuest
	default:
		return true
	}
}

// eventKind maps an engine event to a log category.
func eventKind(e engine.Event) LogKind {
	switch e.(type) {
	case engine.DamageDealt, engine.EnemyDefeated, engine.PlayerDefeated, engine.EncounterStarted,
		engine.StatusApplied, engine.StatusTicked, engine.Fled, engine.FleeFailed, engine.EncounterTimedOut:
		return LogCombat
	case engine.ItemAdded, engine.ItemRemoved, engine.LootFound, engine.ItemDropped,
		engine.ItemEquipped, engine.ItemUnequipped:
		return LogLoot
	case engine.GoldGained, engine.SPSpent, engine.HPRestored, engine.SPRestored,
		engine.ItemPurchased, engine.ItemSold, engine.InnRested:
		return LogEconomy
	case engine.SkillUsed:
		return LogCombat
	case engine.XPGained, engine.LevelUp, engine.QuestCompleted,
		engine.SkillPointGained, engine.SkillUnlocked, engine.MasteryUpgraded, engine.SkillsRespecced:
		return LogQuest
	case engine.Traveled, engine.PlayerRespawned, engine.ExpeditionStarted:
		return LogTravel
	case engine.ExpeditionCompleted, engine.NodeCleared:
		return LogQuest
	default:
		return LogSystem
	}
}
