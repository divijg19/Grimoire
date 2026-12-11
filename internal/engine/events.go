package engine

// ================================
// Event System
// ================================

// Event is a marker interface.
// Engine logic emits events; UI decides how to render them.
type Event interface {
	EventType() string
}

// ================================
// Core Events
// ================================

// DamageDealt is emitted when damage occurs in combat.
type DamageDealt struct {
	Source string // "player" or enemy ID
	Target string // "player" or enemy ID
	Amount int
	HPLeft int
}

// EventType implements Event.
func (DamageDealt) EventType() string { return "damage_dealt" }

// EnemyDefeated is emitted when an enemy dies.
type EnemyDefeated struct {
	EnemyID string
	XP      int
	Gold    int
}

// EventType implements Event.
func (EnemyDefeated) EventType() string { return "enemy_defeated" }

// PlayerDefeated is emitted when the player reaches 0 HP.
type PlayerDefeated struct{}

// EventType implements Event.
func (PlayerDefeated) EventType() string { return "player_defeated" }

// ================================
// Progression Events
// ================================

// XPGained is emitted when XP is awarded.
type XPGained struct {
	Amount int
}

// EventType implements Event.
func (XPGained) EventType() string { return "xp_gained" }

// LevelUp is emitted when the player levels up.
type LevelUp struct {
	NewLevel int
	NewMaxHP int
}

// EventType implements Event.
func (LevelUp) EventType() string { return "level_up" }

// ================================
// Inventory & Loot Events
// ================================

// ItemAdded is emitted when an item enters inventory.
type ItemAdded struct {
	ItemID string
	Count  int
}

// EventType implements Event.
func (ItemAdded) EventType() string { return "item_added" }

// ItemRemoved is emitted when an item is consumed or lost.
type ItemRemoved struct {
	ItemID string
	Count  int
}

// EventType implements Event.
func (ItemRemoved) EventType() string { return "item_removed" }

// LootFound is emitted after combat or exploration.
type LootFound struct {
	Items []string
}

// EventType implements Event.
func (LootFound) EventType() string { return "loot_found" }

// ================================
// Resource Events
// ================================

// GoldGained is emitted when gold is gained.
type GoldGained struct {
	Amount int
}

// EventType implements Event.
func (GoldGained) EventType() string { return "gold_gained" }

// SPSpent is emitted when SP is consumed.
type SPSpent struct {
	Amount int
}

// EventType implements Event.
func (SPSpent) EventType() string { return "sp_spent" }

// HPRestored is emitted when HP is restored.
type HPRestored struct {
	Amount int
}

// EventType implements Event.
func (HPRestored) EventType() string { return "hp_restored" }

// SPRestored is emitted when SP is restored.
type SPRestored struct {
	Amount int
}

// EventType implements Event.
func (SPRestored) EventType() string { return "sp_restored" }

// ================================
// World / Flow Events
// ================================

// EncounterStarted signals an enemy encounter.
type EncounterStarted struct {
	EnemyID   string
	Name      string
	HP        int
	AttackMin int
	AttackMax int
}

// EventType implements Event.
func (EncounterStarted) EventType() string { return "encounter_started" }

// StatusApplied is emitted when a status effect is added.
type StatusApplied struct {
	Target   string
	StatusID string
	Stacks   int
	Turns    int
}

// EventType implements Event.
func (StatusApplied) EventType() string { return "status_applied" }

// StatusTicked is emitted when a status deals damage or healing.
type StatusTicked struct {
	Target   string
	StatusID string
	Damage   int
	Heal     int
}

// EventType implements Event.
func (StatusTicked) EventType() string { return "status_ticked" }

// Fled is emitted when the player escapes an encounter.
type Fled struct {
	EnemyID string
}

// EventType implements Event.
func (Fled) EventType() string { return "fled" }

// FleeFailed is emitted when an escape attempt fails.
type FleeFailed struct {
	Chance int
}

// EventType implements Event.
func (FleeFailed) EventType() string { return "flee_failed" }

// EncounterTimedOut is emitted when the round cap ends a fight.
type EncounterTimedOut struct {
	EnemyID string
}

// EventType implements Event.
func (EncounterTimedOut) EventType() string { return "encounter_timed_out" }

// ExplorationResult is emitted for non-combat explore outcomes.
type ExplorationResult struct {
	Kind string // "nothing", "gold", "item", "treasure"
}

// EventType implements Event.
func (ExplorationResult) EventType() string { return "exploration_result" }

// ExpeditionStarted is emitted when a run map is generated.
type ExpeditionStarted struct {
	Seed   int64
	Nodes  int
	Danger int
}

// EventType implements Event.
func (ExpeditionStarted) EventType() string { return "expedition_started" }

// ExpeditionCompleted is emitted after the boss falls.
type ExpeditionCompleted struct {
	RewardGold int
	RewardXP   int
}

// EventType implements Event.
func (ExpeditionCompleted) EventType() string { return "expedition_completed" }

// NodeCleared is emitted when a map room is resolved.
type NodeCleared struct {
	NodeID string
	Name   string
	Kind   string
}

// EventType implements Event.
func (NodeCleared) EventType() string { return "node_cleared" }

// Traveled is emitted after a successful location change.
type Traveled struct {
	LocationID string
	Name       string
}

// EventType implements Event.
func (Traveled) EventType() string { return "traveled" }

// PlayerRespawned is emitted after a defeat penalty is applied.
type PlayerRespawned struct {
	LocationID string
	GoldLost   int
}

// EventType implements Event.
func (PlayerRespawned) EventType() string { return "player_respawned" }

// ================================
// Economy & Equipment Events
// ================================

// ItemPurchased is emitted when gold is spent at a shop.
type ItemPurchased struct {
	ItemID string
	Price  int
}

// EventType implements Event.
func (ItemPurchased) EventType() string { return "item_purchased" }

// ItemSold is emitted when an item is sold.
type ItemSold struct {
	ItemID string
	Price  int
}

// EventType implements Event.
func (ItemSold) EventType() string { return "item_sold" }

// ItemDropped is emitted when an item is discarded.
type ItemDropped struct {
	ItemID string
	Count  int
}

// EventType implements Event.
func (ItemDropped) EventType() string { return "item_dropped" }

// InnRested is emitted when the player pays for a full rest.
type InnRested struct {
	Cost int
}

// EventType implements Event.
func (InnRested) EventType() string { return "inn_rested" }

// ItemEquipped is emitted when gear is equipped.
type ItemEquipped struct {
	ItemID   string
	Slot     string
	Replaced string
}

// EventType implements Event.
func (ItemEquipped) EventType() string { return "item_equipped" }

// ItemUnequipped is emitted when gear returns to the inventory.
type ItemUnequipped struct {
	ItemID string
	Slot   string
}

// EventType implements Event.
func (ItemUnequipped) EventType() string { return "item_unequipped" }

// SkillPointGained is emitted when progression currency is awarded.
type SkillPointGained struct {
	Amount int
}

// EventType implements Event.
func (SkillPointGained) EventType() string { return "skill_point_gained" }

// SkillUsed is emitted when an active skill is cast.
type SkillUsed struct {
	SkillID string
	Name    string
	Cost    int
}

// EventType implements Event.
func (SkillUsed) EventType() string { return "skill_used" }

// SkillUnlocked is emitted when a tree node gains a rank.
type SkillUnlocked struct {
	SkillID string
	Name    string
	Rank    int
}

// EventType implements Event.
func (SkillUnlocked) EventType() string { return "skill_unlocked" }

// MasteryUpgraded is emitted when a move's mastery increases.
type MasteryUpgraded struct {
	SkillID string
	Name    string
	Mastery int
}

// EventType implements Event.
func (MasteryUpgraded) EventType() string { return "mastery_upgraded" }

// SkillsRespecced is emitted when the tree is reset.
type SkillsRespecced struct {
	Points int
	Gold   int
}

// EventType implements Event.
func (SkillsRespecced) EventType() string { return "skills_respecced" }

// QuestCompleted is emitted when a bounty is fulfilled.
type QuestCompleted struct {
	QuestID    string
	Name       string
	RewardGold int
	RewardXP   int
}

// EventType implements Event.
func (QuestCompleted) EventType() string { return "quest_completed" }

// ================================
// Utility
// ================================

// Events is a convenience alias.
type Events []Event
