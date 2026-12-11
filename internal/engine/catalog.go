package engine

// ================================
// Item Catalog
// ================================

// Item represents a usable, equippable or collectible item.
// Behavior is defined elsewhere (rules), not here.
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`

	// Optional use-effects (used by rules)
	HPMin int `json:"hp_min,omitempty"`
	HPMax int `json:"hp_max,omitempty"`
	SPMin int `json:"sp_min,omitempty"`
	SPMax int `json:"sp_max,omitempty"`

	// Equipment
	Slot    string `json:"slot,omitempty"` // SlotWeapon or SlotArmor
	Attack  int    `json:"attack,omitempty"`
	Defense int    `json:"defense,omitempty"`

	// Progression
	SkillPoints int `json:"skill_points,omitempty"`

	// Economy
	Price int `json:"price,omitempty"`
}

// Items is the global item registry.
var Items = map[string]Item{
	"healing_potion": {
		ID: "healing_potion", Name: "Healing Potion",
		HPMin: 10, HPMax: 25, SPMin: 1, SPMax: 3, Price: 25,
	},
	"greater_healing_potion": {
		ID: "greater_healing_potion", Name: "Greater Healing Potion",
		HPMin: 30, HPMax: 50, SPMin: 2, SPMax: 4, Price: 60,
	},
	"bread": {
		ID: "bread", Name: "Bread",
		HPMin: 5, HPMax: 5, Price: 6,
	},
	"elixir": {
		ID: "elixir", Name: "Elixir",
		SPMin: 4, SPMax: 6, Price: 20,
	},
	"essence_shard": {
		ID: "essence_shard", Name: "Essence Shard",
		SkillPoints: 1, Price: 60,
	},
	"tome_of_insight": {
		ID: "tome_of_insight", Name: "Tome of Insight",
		SkillPoints: 2, Price: 200,
	},
	"meat": {
		ID: "meat", Name: "Meat",
		HPMin: 40, HPMax: 40, SPMin: 2, SPMax: 2, Price: 12,
	},
	"torch":         {ID: "torch", Name: "Torch", Price: 5},
	"rusty_dagger":  {ID: "rusty_dagger", Name: "Rusty Dagger", Slot: SlotWeapon, Attack: 1, Price: 15},
	"bone_shield":   {ID: "bone_shield", Name: "Bone Shield", Slot: SlotArmor, Defense: 1, Price: 20},
	"iron_sword":    {ID: "iron_sword", Name: "Iron Sword", Slot: SlotWeapon, Attack: 3, Price: 50},
	"leather_armor": {ID: "leather_armor", Name: "Leather Armor", Slot: SlotArmor, Defense: 2, Price: 40},
	"orcish_blade":  {ID: "orcish_blade", Name: "Orcish Blade", Slot: SlotWeapon, Attack: 5, Price: 80},
	"troll_hide":    {ID: "troll_hide", Name: "Troll Hide", Slot: SlotArmor, Defense: 4, Price: 90},
	"ancient_coin":  {ID: "ancient_coin", Name: "Ancient Coin", Price: 10},
	"coin_pouch":    {ID: "coin_pouch", Name: "Coin Pouch", Price: 15},
	"wolf_pelt":     {ID: "wolf_pelt", Name: "Wolf Pelt", Price: 8},
	"bear_claw":     {ID: "bear_claw", Name: "Bear Claw", Price: 10},
	"troll_tooth":   {ID: "troll_tooth", Name: "Troll Tooth", Price: 18},
	"dragon_scale":  {ID: "dragon_scale", Name: "Dragon Scale", Price: 50},
}

// ================================
// Enemy Catalog
// ================================

// LootEntry represents a probabilistic drop.
type LootEntry struct {
	ItemID string  `json:"item_id"`
	Chance float64 `json:"chance"` // 0.0–1.0
}

// EnemyTemplate defines a combat archetype.
type EnemyTemplate struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	HP        int         `json:"hp"`
	AttackMin int         `json:"attack_min"`
	AttackMax int         `json:"attack_max"`
	XP        int         `json:"xp"`
	Gold      int         `json:"gold"`
	Weight    int         `json:"weight,omitempty"`
	Loot      []LootEntry `json:"loot"`
}

// Enemies is the global enemy registry.
var Enemies = map[string]EnemyTemplate{
	"giant_rat": {
		ID: "giant_rat", Name: "Giant Rat",
		HP: 6, AttackMin: 1, AttackMax: 2, XP: 3, Gold: 2,
		Loot: []LootEntry{{ItemID: "bread", Chance: 0.25}},
	},
	"goblin": {
		ID: "goblin", Name: "Goblin",
		HP: 8, AttackMin: 1, AttackMax: 3, XP: 5, Gold: 3,
		Loot: []LootEntry{
			{ItemID: "rusty_dagger", Chance: 0.20},
			{ItemID: "healing_potion", Chance: 0.10},
		},
	},
	"skeleton": {
		ID: "skeleton", Name: "Skeleton",
		HP: 10, AttackMin: 2, AttackMax: 4, XP: 8, Gold: 5,
		Loot: []LootEntry{
			{ItemID: "bone_shield", Chance: 0.10},
			{ItemID: "ancient_coin", Chance: 0.25},
		},
	},
	"cave_spider": {
		ID: "cave_spider", Name: "Cave Spider",
		HP: 11, AttackMin: 2, AttackMax: 4, XP: 7, Gold: 4,
		Loot: []LootEntry{{ItemID: "elixir", Chance: 0.15}},
	},
	"bandit": {
		ID: "bandit", Name: "Bandit",
		HP: 12, AttackMin: 2, AttackMax: 5, XP: 10, Gold: 8,
		Loot: []LootEntry{
			{ItemID: "coin_pouch", Chance: 0.30},
			{ItemID: "healing_potion", Chance: 0.15},
		},
	},
	"wolf": {
		ID: "wolf", Name: "Wolf",
		HP: 14, AttackMin: 3, AttackMax: 6, XP: 12, Gold: 6,
		Loot: []LootEntry{
			{ItemID: "wolf_pelt", Chance: 0.30},
			{ItemID: "meat", Chance: 0.40},
		},
	},
	"ghoul": {
		ID: "ghoul", Name: "Ghoul",
		HP: 18, AttackMin: 3, AttackMax: 7, XP: 15, Gold: 9,
		Loot: []LootEntry{
			{ItemID: "bone_shield", Chance: 0.10},
			{ItemID: "ancient_coin", Chance: 0.20},
		},
	},
	"bear": {
		ID: "bear", Name: "Bear",
		HP: 20, AttackMin: 4, AttackMax: 8, XP: 20, Gold: 10,
		Loot: []LootEntry{{ItemID: "bear_claw", Chance: 0.25}},
	},
	"orc": {
		ID: "orc", Name: "Orc",
		HP: 25, AttackMin: 5, AttackMax: 10, XP: 25, Gold: 15,
		Loot: []LootEntry{
			{ItemID: "orcish_blade", Chance: 0.15},
			{ItemID: "coin_pouch", Chance: 0.25},
		},
	},
	"stone_troll": {
		ID: "stone_troll", Name: "Stone Troll",
		HP: 32, AttackMin: 6, AttackMax: 12, XP: 35, Gold: 20,
		Loot: []LootEntry{
			{ItemID: "troll_tooth", Chance: 0.30},
			{ItemID: "troll_hide", Chance: 0.10},
		},
	},
	"dragon_whelp": {
		ID: "dragon_whelp", Name: "Dragon Whelp",
		HP: 45, AttackMin: 8, AttackMax: 15, XP: 55, Gold: 35,
		Loot: []LootEntry{
			{ItemID: "dragon_scale", Chance: 0.25},
			{ItemID: "greater_healing_potion", Chance: 0.15},
		},
	},
}
