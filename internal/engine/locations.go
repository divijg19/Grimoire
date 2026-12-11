package engine

import "fmt"

// Location is a travelable place with its own danger and services.
type Location struct {
	ID          string
	Name        string
	Description string
	MinLevel    int
	Shop        bool
	Inn         bool
	Enemies     []string // ordered weakest to strongest
}

// Locations is the world registry.
var Locations = map[string]Location{
	"starting_village": {
		ID: "starting_village", Name: "Starting Village",
		Description: "A quiet hamlet with a merchant and a warm inn.",
		MinLevel:    1, Shop: true, Inn: true,
	},
	"whispering_woods": {
		ID: "whispering_woods", Name: "Whispering Woods",
		Description: "Dappled trails where something always watches.",
		MinLevel:    1,
		Enemies:     []string{"giant_rat", "goblin", "wolf", "bandit"},
	},
	"ruined_keep": {
		ID: "ruined_keep", Name: "Ruined Keep",
		Description: "Broken walls, old bones, and older hungers.",
		MinLevel:    3,
		Enemies:     []string{"cave_spider", "skeleton", "bandit", "ghoul"},
	},
	"ember_caverns": {
		ID: "ember_caverns", Name: "Ember Caverns",
		Description: "Hot tunnels thick with beasts and buried ore.",
		MinLevel:    5,
		Enemies:     []string{"cave_spider", "bear", "orc", "stone_troll"},
	},
	"ashen_peaks": {
		ID: "ashen_peaks", Name: "Ashen Peaks",
		Description: "A windswept ridge where only the strong return.",
		MinLevel:    8,
		Enemies:     []string{"orc", "stone_troll", "dragon_whelp"},
	},
}

// LocationOrder is the canonical travel listing order.
var LocationOrder = []string{
	"starting_village",
	"whispering_woods",
	"ruined_keep",
	"ember_caverns",
	"ashen_peaks",
}

// GetLocation returns the location by ID, falling back to the starting village.
func GetLocation(id string) Location {
	if loc, ok := Locations[NormalizeID(id)]; ok {
		return loc
	}
	return Locations[DefaultLocation]
}

// LocationList returns all locations in canonical order.
func LocationList() []Location {
	out := make([]Location, 0, len(LocationOrder))
	for _, id := range LocationOrder {
		out = append(out, Locations[id])
	}
	return out
}

// Travel moves the player to a location if they meet its level requirement.
func Travel(state *State, id string) (Events, error) {
	id = NormalizeID(id)
	loc, ok := Locations[id]
	if !ok {
		return nil, fmt.Errorf("unknown location %q", id)
	}
	if state.Player.Level < loc.MinLevel {
		return nil, fmt.Errorf("%s requires level %d", loc.Name, loc.MinLevel)
	}

	events := Events{Traveled{LocationID: loc.ID, Name: loc.Name}}
	if state.Meta.Location == loc.ID {
		return events, nil
	}

	state.Meta.Location = loc.ID
	state.Meta.CommandCount++
	return events, nil
}

// baseEnemyWeights controls relative encounter odds inside a location pool.
var baseEnemyWeights = map[string]int{
	"giant_rat":    30,
	"goblin":       25,
	"skeleton":     20,
	"cave_spider":  18,
	"bandit":       15,
	"wolf":         12,
	"ghoul":        12,
	"bear":         8,
	"orc":          5,
	"stone_troll":  3,
	"dragon_whelp": 1,
}

// ChooseEnemy selects an enemy from the current location's pool.
// extraSP shifts weight from the weakest to the strongest member.
func ChooseEnemy(state *State, extraSP int, rng RNG) (string, bool) {
	loc := GetLocation(state.Meta.Location)
	if len(loc.Enemies) == 0 {
		return "", false
	}

	weights := make([]int, len(loc.Enemies))
	for i, id := range loc.Enemies {
		weights[i] = baseEnemyWeights[id]
		if enemy, ok := Enemies[id]; ok && enemy.Weight > 0 {
			weights[i] = enemy.Weight
		}
		if weights[i] <= 0 {
			weights[i] = 1
		}
	}

	if extraSP > 0 {
		weights[0] = max(0, weights[0]-extraSP*8)
		weights[len(weights)-1] += extraSP * 8
	}

	total := 0
	for _, w := range weights {
		total += w
	}
	if total <= 0 {
		return loc.Enemies[rng.Intn(len(loc.Enemies))], true
	}

	roll := rng.Intn(total)
	cum := 0
	for i, w := range weights {
		cum += w
		if roll < cum {
			return loc.Enemies[i], true
		}
	}
	return loc.Enemies[0], true
}
