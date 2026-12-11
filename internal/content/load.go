package content

import (
	"embed"
	"fmt"
	"os"
	"sort"

	lua "github.com/yuin/gopher-lua"

	"github.com/divijg19/Grimoire/internal/engine"
)

//go:embed packs/*.lua
var packs embed.FS

// pack is a parsed, not-yet-applied content bundle.
type pack struct {
	AllowOverride bool

	Items     map[string]engine.Item
	Enemies   map[string]engine.EnemyTemplate
	Locations map[string]engine.Location
	Quests    []engine.Quest
	Skills    map[string]engine.Skill
	Statuses  map[string]engine.Status
}

func newPack() *pack {
	return &pack{
		Items:     map[string]engine.Item{},
		Enemies:   map[string]engine.EnemyTemplate{},
		Locations: map[string]engine.Location{},
		Skills:    map[string]engine.Skill{},
		Statuses:  map[string]engine.Status{},
	}
}

// LoadDefault loads the embedded base content pack.
func LoadDefault() error {
	data, err := packs.ReadFile("packs/base.lua")
	if err != nil {
		return err
	}
	return LoadString(string(data), "packs/base.lua")
}

// LoadFile loads an extra Lua content pack from disk.
func LoadFile(path string) error {
	data, err := os.ReadFile(path) //nolint:gosec // path comes from the explicit --content flag
	if err != nil {
		return err
	}
	return LoadString(string(data), path)
}

// LoadString parses, validates and applies one Lua pack.
func LoadString(src, name string) error {
	p, err := parsePack(src, name)
	if err != nil {
		return err
	}
	return applyPack(p)
}

func parsePack(src, name string) (*pack, error) {
	p := newPack()
	err := withLua(src, name, func(root *lua.LTable) error {
		p.AllowOverride = luaBool(root, "allow_override")

		if err := parseItems(p, luaTable(root, "items")); err != nil {
			return err
		}
		if err := parseEnemies(p, luaTable(root, "enemies")); err != nil {
			return err
		}
		if err := parseLocations(p, luaTable(root, "locations")); err != nil {
			return err
		}
		if err := parseQuests(p, luaTable(root, "quests")); err != nil {
			return err
		}
		if err := parseSkills(p, luaTable(root, "skills")); err != nil {
			return err
		}
		return parseStatuses(p, luaTable(root, "statuses"))
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return p, nil
}

func parseItems(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		t, okTable := v.(*lua.LTable)
		if !ok || !okTable {
			err = fmt.Errorf("items must map string keys to tables")
			return
		}
		id := engine.NormalizeItemID(string(key))
		if id != string(key) {
			err = fmt.Errorf("item key %q must be canonical (%q)", key, id)
			return
		}
		p.Items[id] = engine.Item{
			ID:          id,
			Name:        luaString(t, "name"),
			HPMin:       luaInt(t, "hp_min"),
			HPMax:       luaInt(t, "hp_max"),
			SPMin:       luaInt(t, "sp_min"),
			SPMax:       luaInt(t, "sp_max"),
			Slot:        luaString(t, "slot"),
			Attack:      luaInt(t, "attack"),
			Defense:     luaInt(t, "defense"),
			SkillPoints: luaInt(t, "skill_points"),
			Price:       luaInt(t, "price"),
		}
	})
	return err
}

func parseEnemies(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		t, okTable := v.(*lua.LTable)
		if !ok || !okTable {
			err = fmt.Errorf("enemies must map string keys to tables")
			return
		}
		id := engine.NormalizeID(string(key))
		if id != string(key) {
			err = fmt.Errorf("enemy key %q must be canonical (%q)", key, id)
			return
		}
		enemy := engine.EnemyTemplate{
			ID:        id,
			Name:      luaString(t, "name"),
			HP:        luaInt(t, "hp"),
			AttackMin: luaInt(t, "attack_min"),
			AttackMax: luaInt(t, "attack_max"),
			XP:        luaInt(t, "xp"),
			Gold:      luaInt(t, "gold"),
			Weight:    luaInt(t, "weight"),
		}
		if loot := luaTable(t, "loot"); loot != nil {
			for i := 1; i <= loot.Len(); i++ {
				lt, ok := loot.RawGetInt(i).(*lua.LTable)
				if !ok {
					continue
				}
				enemy.Loot = append(enemy.Loot, engine.LootEntry{
					ItemID: engine.NormalizeItemID(luaString(lt, "item")),
					Chance: luaFloat(lt, "chance"),
				})
			}
		}
		p.Enemies[id] = enemy
	})
	return err
}

func parseLocations(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		t, okTable := v.(*lua.LTable)
		if !ok || !okTable {
			err = fmt.Errorf("locations must map string keys to tables")
			return
		}
		id := engine.NormalizeID(string(key))
		if id != string(key) {
			err = fmt.Errorf("location key %q must be canonical (%q)", key, id)
			return
		}
		p.Locations[id] = engine.Location{
			ID:          id,
			Name:        luaString(t, "name"),
			Description: luaString(t, "description"),
			MinLevel:    luaInt(t, "min_level"),
			Shop:        luaBool(t, "shop"),
			Inn:         luaBool(t, "inn"),
			Enemies:     luaStringList(t, "enemies"),
		}
	})
	return err
}

func parseQuests(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	for i := 1; i <= tbl.Len(); i++ {
		qt, ok := tbl.RawGetInt(i).(*lua.LTable)
		if !ok {
			return fmt.Errorf("quest %d must be a table", i)
		}
		rawID := luaString(qt, "id")
		id := engine.NormalizeID(rawID)
		if id != rawID {
			return fmt.Errorf("quest ID %q must be canonical (%q)", rawID, id)
		}
		p.Quests = append(p.Quests, engine.Quest{
			ID:            id,
			Name:          luaString(qt, "name"),
			Description:   luaString(qt, "description"),
			Kind:          luaString(qt, "kind"),
			TargetBase:    luaInt(qt, "target_base"),
			TargetPerTier: luaInt(qt, "target_per_tier"),
			RewardGold:    luaInt(qt, "reward_gold"),
			RewardGoldPer: luaInt(qt, "reward_gold_per"),
			RewardXP:      luaInt(qt, "reward_xp"),
			RewardXPPer:   luaInt(qt, "reward_xp_per"),
		})
	}
	return nil
}

func parseSkills(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		t, okTable := v.(*lua.LTable)
		if !ok || !okTable {
			err = fmt.Errorf("skills must map string keys to tables")
			return
		}
		id := engine.NormalizeID(string(key))
		if id != string(key) {
			err = fmt.Errorf("skill key %q must be canonical (%q)", key, id)
			return
		}
		skill := engine.Skill{
			ID:          id,
			Name:        luaString(t, "name"),
			Description: luaString(t, "description"),
			Kind:        luaString(t, "kind"),
			Branch:      luaString(t, "branch"),
			Tier:        luaInt(t, "tier"),
			PointCost:   luaInt(t, "point_cost"),
			Cost:        luaInt(t, "cost"),
			Cooldown:    luaInt(t, "cooldown"),
			MaxRank:     luaInt(t, "max_rank"),
			MasteryMax:  luaInt(t, "mastery_max"),
			Requires:    luaStringList(t, "requires"),
		}
		if skills := luaTable(t, "effects"); skills != nil {
			for i := 1; i <= skills.Len(); i++ {
				et, ok := skills.RawGetInt(i).(*lua.LTable)
				if !ok {
					continue
				}
				skill.Effects = append(skill.Effects, engine.SkillEffect{
					Kind:     luaString(et, "kind"),
					Power:    luaFloat(et, "power"),
					Target:   luaString(et, "target"),
					StatusID: luaString(et, "status"),
					Turns:    luaInt(et, "turns"),
					Chance:   luaFloat(et, "chance"),
				})
			}
		}
		p.Skills[id] = skill
	})
	return err
}

func parseStatuses(p *pack, tbl *lua.LTable) error {
	if tbl == nil {
		return nil
	}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		t, okTable := v.(*lua.LTable)
		if !ok || !okTable {
			err = fmt.Errorf("statuses must map string keys to tables")
			return
		}
		id := engine.NormalizeID(string(key))
		if id != string(key) {
			err = fmt.Errorf("status key %q must be canonical (%q)", key, id)
			return
		}
		p.Statuses[id] = engine.Status{
			ID:             id,
			Name:           luaString(t, "name"),
			Kind:           luaString(t, "kind"),
			MaxStacks:      luaInt(t, "max_stacks"),
			TickDamage:     luaInt(t, "tick_damage"),
			TickHeal:       luaInt(t, "tick_heal"),
			AttackMod:      luaFloat(t, "attack_mod"),
			DamageTakenMod: luaFloat(t, "damage_taken_mod"),
		}
	})
	return err
}

// ================================
// Validation and application
// ================================

func applyPack(p *pack) error {
	if err := validatePack(p); err != nil {
		return err
	}

	for id, v := range p.Items {
		engine.Items[id] = v
	}
	for id, v := range p.Enemies {
		engine.Enemies[id] = v
	}
	for id, v := range p.Statuses {
		engine.Statuses[id] = v
	}
	for id, v := range p.Skills {
		engine.Skills[id] = v
	}
	for id, v := range p.Locations {
		engine.Locations[id] = v
	}
	for _, q := range p.Quests {
		replaced := false
		for i := range engine.Quests {
			if engine.Quests[i].ID == q.ID {
				engine.Quests[i] = q
				replaced = true
				break
			}
		}
		if !replaced {
			engine.Quests = append(engine.Quests, q)
		}
	}

	appendLocationOrder(p.Locations)
	appendSkillBranches(p.Skills)
	return nil
}

func appendLocationOrder(locs map[string]engine.Location) {
	known := map[string]bool{}
	for _, id := range engine.LocationOrder {
		known[id] = true
	}
	added := make([]string, 0, len(locs))
	for id := range locs {
		if !known[id] {
			known[id] = true
			added = append(added, id)
		}
	}
	sort.Strings(added)
	engine.LocationOrder = append(engine.LocationOrder, added...)
}

func appendSkillBranches(skills map[string]engine.Skill) {
	known := map[string]bool{}
	for _, b := range engine.SkillBranchOrder {
		known[b] = true
	}
	added := make([]string, 0)
	for _, skill := range skills {
		if !known[skill.Branch] {
			known[skill.Branch] = true
			added = append(added, skill.Branch)
		}
	}
	sort.Strings(added)
	engine.SkillBranchOrder = append(engine.SkillBranchOrder, added...)
}

func validatePack(p *pack) error {
	itemExists := func(id string) bool {
		if _, ok := engine.Items[id]; ok {
			return true
		}
		_, ok := p.Items[id]
		return ok
	}
	enemyExists := func(id string) bool {
		if _, ok := engine.Enemies[id]; ok {
			return true
		}
		_, ok := p.Enemies[id]
		return ok
	}
	statusExists := func(id string) bool {
		if _, ok := engine.Statuses[id]; ok {
			return true
		}
		_, ok := p.Statuses[id]
		return ok
	}
	skillExists := func(id string) bool {
		if _, ok := engine.Skills[id]; ok {
			return true
		}
		_, ok := p.Skills[id]
		return ok
	}

	for id, item := range p.Items {
		if err := checkID("item", id); err != nil {
			return err
		}
		if item.Name == "" {
			return fmt.Errorf("item %q needs a name", id)
		}
		if item.HPMax < item.HPMin || item.SPMax < item.SPMin {
			return fmt.Errorf("item %q has an inverted effect range", id)
		}
		if item.Slot != "" && item.Slot != engine.SlotWeapon && item.Slot != engine.SlotArmor {
			return fmt.Errorf("item %q has invalid slot %q", id, item.Slot)
		}
		if err := checkDuplicate("item", id, func() bool { _, ok := engine.Items[id]; return ok }(), p.AllowOverride); err != nil {
			return err
		}
	}

	for id, enemy := range p.Enemies {
		if err := checkID("enemy", id); err != nil {
			return err
		}
		if enemy.Name == "" || enemy.HP <= 0 || enemy.AttackMin <= 0 || enemy.AttackMax < enemy.AttackMin {
			return fmt.Errorf("enemy %q has invalid stats", id)
		}
		for _, loot := range enemy.Loot {
			if !itemExists(loot.ItemID) {
				return fmt.Errorf("enemy %q drops unknown item %q", id, loot.ItemID)
			}
			if loot.Chance < 0 || loot.Chance > 1 {
				return fmt.Errorf("enemy %q has invalid loot chance", id)
			}
		}
		if err := checkDuplicate("enemy", id, func() bool { _, ok := engine.Enemies[id]; return ok }(), p.AllowOverride); err != nil {
			return err
		}
	}

	for id, loc := range p.Locations {
		if err := checkID("location", id); err != nil {
			return err
		}
		if loc.Name == "" || loc.MinLevel < 1 {
			return fmt.Errorf("location %q needs a name and min_level >= 1", id)
		}
		for _, enemyID := range loc.Enemies {
			if !enemyExists(enemyID) {
				return fmt.Errorf("location %q references unknown enemy %q", id, enemyID)
			}
		}
		if err := checkDuplicate("location", id, func() bool { _, ok := engine.Locations[id]; return ok }(), p.AllowOverride); err != nil {
			return err
		}
	}

	questIDs := map[string]bool{}
	for _, q := range p.Quests {
		if err := checkID("quest", q.ID); err != nil {
			return err
		}
		if questIDs[q.ID] {
			return fmt.Errorf("duplicate quest %q in pack", q.ID)
		}
		questIDs[q.ID] = true
		switch q.Kind {
		case engine.QuestKill, engine.QuestGold, engine.QuestItems:
		default:
			return fmt.Errorf("quest %q has invalid kind %q", q.ID, q.Kind)
		}
		if q.TargetBase <= 0 {
			return fmt.Errorf("quest %q needs a positive target", q.ID)
		}
		exists := false
		for _, existing := range engine.Quests {
			if existing.ID == q.ID {
				exists = true
			}
		}
		if err := checkDuplicate("quest", q.ID, exists, p.AllowOverride); err != nil {
			return err
		}
	}

	for id, skill := range p.Skills {
		if err := checkID("skill", id); err != nil {
			return err
		}
		if skill.Name == "" || skill.Branch == "" || skill.MaxRank < 1 {
			return fmt.Errorf("skill %q is missing name, branch or max_rank", id)
		}
		switch skill.Kind {
		case engine.SkillActive, engine.SkillBuff, engine.SkillPassive:
		default:
			return fmt.Errorf("skill %q has invalid kind %q", id, skill.Kind)
		}
		for _, req := range skill.Requires {
			if !skillExists(req) {
				return fmt.Errorf("skill %q requires unknown skill %q", id, req)
			}
		}
		for _, eff := range skill.Effects {
			switch eff.Kind {
			case engine.EffectDamage, engine.EffectHeal:
			case engine.EffectStatus:
				if !statusExists(eff.StatusID) {
					return fmt.Errorf("skill %q applies unknown status %q", id, eff.StatusID)
				}
			case engine.EffectPassiveAttack, engine.EffectPassiveDefense, engine.EffectDefendSP:
			default:
				return fmt.Errorf("skill %q has invalid effect %q", id, eff.Kind)
			}
		}
		if err := checkDuplicate("skill", id, func() bool { _, ok := engine.Skills[id]; return ok }(), p.AllowOverride); err != nil {
			return err
		}
	}

	for id, status := range p.Statuses {
		if err := checkID("status", id); err != nil {
			return err
		}
		if status.Name == "" {
			return fmt.Errorf("status %q needs a name", id)
		}
		if err := checkDuplicate("status", id, func() bool { _, ok := engine.Statuses[id]; return ok }(), p.AllowOverride); err != nil {
			return err
		}
	}

	return nil
}

func checkID(kind, id string) error {
	if id == "" || engine.NormalizeID(id) != id {
		return fmt.Errorf("%s ID %q is not canonical lower_snake_case", kind, id)
	}
	return nil
}

func checkDuplicate(kind, id string, exists, allowOverride bool) error {
	if exists && !allowOverride {
		return fmt.Errorf("%s %q already exists (set allow_override = true to replace it)", kind, id)
	}
	return nil
}
