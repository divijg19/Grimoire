package engine

// SaveVersion is the current on-disk schema version.
// Saves without a version field are treated as the previous schema and
// normalized on load; anything newer is refused so it cannot be clobbered.
const SaveVersion = 4

// DefaultLocation is the canonical starting location ID.
const DefaultLocation = "starting_village"

// State is the root game state.
// It is the ONLY mutable structure passed through engine rules.
type State struct {
	Version    int         `json:"version"`
	Player     Player      `json:"player"`
	Meta       Meta        `json:"meta"`
	Encounter  *Encounter  `json:"encounter,omitempty"`
	Expedition *Expedition `json:"expedition,omitempty"`
}

// Player is the persisted character.
type Player struct {
	Name      string         `json:"name"`
	Class     string         `json:"class"`
	Gold      int            `json:"gold"`
	HP        int            `json:"hp"`
	MaxHP     int            `json:"max_hp"`
	SP        int            `json:"sp"`
	MaxSP     int            `json:"max_sp,omitempty"`
	Level     int            `json:"level"`
	XP        int            `json:"xp"`
	Inventory map[string]int `json:"inventory"` // item_id -> count
	Weapon    string         `json:"weapon,omitempty"`
	Armor     string         `json:"armor,omitempty"`

	SkillPoints int                      `json:"skill_points,omitempty"`
	Skills      map[string]SkillProgress `json:"skills,omitempty"`
}

// Meta is world and session metadata.
type Meta struct {
	Location        string `json:"location"`
	QuestsCompleted int    `json:"quests_completed"`
	CommandCount    int    `json:"command_count"`
	QuestProgress   int    `json:"quest_progress,omitempty"`
	Expeditions     int    `json:"expeditions,omitempty"`
}

// Defaults and tuning knobs.
const (
	DefaultMaxHP  = 100
	DefaultMaxSP  = 10
	MaxSPPerLevel = 2

	HuntBaseSP      = 1
	HuntExtraSPMax  = 5
	RestHPPerSP     = 25
	RestockInterval = 20
	InnCost         = 10
	DefeatGoldLoss  = 20 // percent of gold lost on defeat
)

// DefaultState returns a fully initialized game state.
// Engine code assumes this is the canonical zero-state.
func DefaultState() State {
	return State{
		Version: SaveVersion,
		Player: Player{
			Name:  "Traveller",
			Class: "Adventurer",
			Gold:  50,
			HP:    DefaultMaxHP,
			MaxHP: DefaultMaxHP,
			SP:    10,
			MaxSP: DefaultMaxSP,
			Level: 1,
			XP:    0,
			Inventory: map[string]int{
				"torch":        1,
				"rusty_dagger": 1,
			},
		},
		Meta: Meta{
			Location:     DefaultLocation,
			CommandCount: 0,
		},
	}
}

// Normalize repairs fields that must always be valid, regardless of how the
// state was produced (save file, dev console, tests).
func (s *State) Normalize() {
	if s.Version < SaveVersion {
		s.Version = SaveVersion
	}

	p := &s.Player
	if p.Name == "" {
		p.Name = "Traveller"
	}
	if p.Class == "" {
		p.Class = "Adventurer"
	}
	if p.Level < 1 {
		p.Level = 1
	}
	if p.MaxHP <= 0 {
		p.MaxHP = DefaultMaxHP
	}
	if p.HP < 0 {
		p.HP = 0
	}
	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
	if p.MaxSP <= 0 {
		p.MaxSP = DefaultMaxSP
	}
	if p.SP < 0 {
		p.SP = 0
	}
	if p.SP > p.MaxSP {
		p.SP = p.MaxSP
	}
	if p.Gold < 0 {
		p.Gold = 0
	}
	if p.XP < 0 {
		p.XP = 0
	}
	p.EnsureInventory()
	p.Inventory = NormalizeInventory(p.Inventory)
	p.NormalizeEquipment()
	p.NormalizeSkills()

	if _, ok := Locations[NormalizeID(s.Meta.Location)]; !ok {
		s.Meta.Location = DefaultLocation
	} else {
		s.Meta.Location = NormalizeID(s.Meta.Location)
	}
	if s.Meta.CommandCount < 0 {
		s.Meta.CommandCount = 0
	}
	if s.Meta.QuestsCompleted < 0 {
		s.Meta.QuestsCompleted = 0
	}
	if s.Meta.QuestProgress < 0 {
		s.Meta.QuestProgress = 0
	}

	s.NormalizeEncounter()
	s.NormalizeExpedition()
}

// IsAlive returns true if the player has HP remaining.
func (p *Player) IsAlive() bool {
	return p.HP > 0
}

// ClampHP ensures HP does not exceed MaxHP or fall below zero.
func (p *Player) ClampHP() {
	if p.HP < 0 {
		p.HP = 0
	}
	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
}

// EnsureInventory guarantees the inventory map exists.
func (p *Player) EnsureInventory() {
	if p.Inventory == nil {
		p.Inventory = make(map[string]int)
	}
}
