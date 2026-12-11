package engine

// Status describes a combat effect.
type Status struct {
	ID        string
	Name      string
	Kind      string // dot, buff, debuff
	MaxStacks int

	TickDamage int // per stack per round
	TickHeal   int // per stack per round

	AttackMod      float64 // additive multiplier per stack
	DamageTakenMod float64 // additive multiplier per stack
}

// Statuses is the combat status catalog.
var Statuses = map[string]Status{
	"poison":  {ID: "poison", Name: "Poison", Kind: "dot", MaxStacks: 3, TickDamage: 2},
	"burn":    {ID: "burn", Name: "Burn", Kind: "dot", MaxStacks: 3, TickDamage: 3},
	"bleed":   {ID: "bleed", Name: "Bleed", Kind: "dot", MaxStacks: 4, TickDamage: 1},
	"weaken":  {ID: "weaken", Name: "Weakened", Kind: "debuff", MaxStacks: 2, AttackMod: -0.20},
	"fortify": {ID: "fortify", Name: "Fortified", Kind: "buff", MaxStacks: 2, DamageTakenMod: -0.15},
	"regen":   {ID: "regen", Name: "Regeneration", Kind: "buff", MaxStacks: 2, TickHeal: 2},
}

// StatusInstance is an active status on a combatant.
type StatusInstance struct {
	ID     string `json:"id"`
	Stacks int    `json:"stacks,omitempty"`
	Turns  int    `json:"turns"`
}

// StatusTick is the resolution of one status for a round.
type StatusTick struct {
	ID     string
	Damage int
	Heal   int
}

// AddStatus stacks or refreshes a status.
func AddStatus(list []StatusInstance, id string, stacks, turns int) []StatusInstance {
	def, ok := Statuses[id]
	if !ok {
		return list
	}
	if stacks < 1 {
		stacks = 1
	}
	if turns < 1 {
		turns = 1
	}

	for i := range list {
		if list[i].ID != id {
			continue
		}
		list[i].Stacks = min(list[i].Stacks+stacks, max(1, def.MaxStacks))
		if turns > list[i].Turns {
			list[i].Turns = turns
		}
		return list
	}

	return append(list, StatusInstance{ID: id, Stacks: min(stacks, max(1, def.MaxStacks)), Turns: turns})
}

// StatusStacks returns the stacks of a status.
func StatusStacks(list []StatusInstance, id string) int {
	for _, s := range list {
		if s.ID == id {
			return s.Stacks
		}
	}
	return 0
}

// AttackMultiplier combines attack modifiers from statuses.
func AttackMultiplier(list []StatusInstance) float64 {
	mult := 1.0
	for _, s := range list {
		if def, ok := Statuses[s.ID]; ok {
			mult += def.AttackMod * float64(s.Stacks)
		}
	}
	return max(0.25, mult)
}

// DamageTakenMultiplier combines incoming-damage modifiers.
func DamageTakenMultiplier(list []StatusInstance) float64 {
	mult := 1.0
	for _, s := range list {
		if def, ok := Statuses[s.ID]; ok {
			mult += def.DamageTakenMod * float64(s.Stacks)
		}
	}
	return max(0.25, mult)
}

// TickStatuses applies per-round effects and expires finished statuses.
func TickStatuses(list []StatusInstance) ([]StatusInstance, []StatusTick) {
	remaining := make([]StatusInstance, 0, len(list))
	ticks := make([]StatusTick, 0, len(list))

	for _, s := range list {
		def, ok := Statuses[s.ID]
		if !ok {
			continue
		}
		tick := StatusTick{ID: s.ID}
		if def.TickDamage > 0 {
			tick.Damage = def.TickDamage * s.Stacks
		}
		if def.TickHeal > 0 {
			tick.Heal = def.TickHeal * s.Stacks
		}
		if tick.Damage > 0 || tick.Heal > 0 {
			ticks = append(ticks, tick)
		}

		s.Turns--
		if s.Turns > 0 {
			remaining = append(remaining, s)
		}
	}
	return remaining, ticks
}
