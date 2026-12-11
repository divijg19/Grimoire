// Package content tests the Lua content loader.
package content

import (
	"strings"
	"testing"

	"github.com/divijg19/Grimoire/internal/engine"
)

func TestBasePackParses(t *testing.T) {
	data, err := packs.ReadFile("packs/base.lua")
	if err != nil {
		t.Fatalf("read base pack: %v", err)
	}
	p, err := parsePack(string(data), "packs/base.lua")
	if err != nil {
		t.Fatalf("parse base pack: %v", err)
	}
	if p.Skills["shadowstep"].Name != "Shadowstep" {
		t.Fatalf("base skill missing")
	}
	if p.Locations["moonlit_grove"].Name != "Moonlit Grove" {
		t.Fatalf("base location missing")
	}
	if p.Statuses["chill"].Name != "Chill" {
		t.Fatalf("base status missing")
	}
}

func TestLoadDefault_AppliesBasePack(t *testing.T) {
	if err := LoadDefault(); err != nil {
		t.Fatalf("load default: %v", err)
	}
	if _, ok := engine.Skills["shadowstep"]; !ok {
		t.Fatalf("shadowstep was not registered")
	}
	if _, ok := engine.Locations["moonlit_grove"]; !ok {
		t.Fatalf("moonlit grove was not registered")
	}
}

func TestLoadString_AddsAllTypes(t *testing.T) {
	src := `
return {
  statuses = { test_status_a = { name = "Test Status", kind = "debuff", max_stacks = 1 } },
  skills = {
    test_skill_a = {
      name = "Test Skill", kind = "active", branch = "Test", tier = 1,
      max_rank = 2, mastery_max = 2,
      effects = { { kind = "status", target = "enemy", status = "test_status_a", turns = 1, chance = 1 } },
    },
  },
  items = { test_item_a = { name = "Test Item", price = 1 } },
  enemies = {
    test_enemy_a = {
      name = "Test Enemy", hp = 1, attack_min = 1, attack_max = 1,
      loot = { { item = "test_item_a", chance = 1 } },
    },
  },
  locations = { test_location_a = { name = "Test Location", min_level = 1, enemies = { "test_enemy_a" } } },
  quests = { { id = "test_quest_a", name = "Test Quest", kind = "items", target_base = 1 } },
}`

	if err := LoadString(src, "test-pack"); err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, ok := engine.Statuses["test_status_a"]; !ok {
		t.Fatalf("status not registered")
	}
	if _, ok := engine.Skills["test_skill_a"]; !ok {
		t.Fatalf("skill not registered")
	}
	if _, ok := engine.Items["test_item_a"]; !ok {
		t.Fatalf("item not registered")
	}
	if _, ok := engine.Enemies["test_enemy_a"]; !ok {
		t.Fatalf("enemy not registered")
	}
	if _, ok := engine.Locations["test_location_a"]; !ok {
		t.Fatalf("location not registered")
	}
	if !contains(engine.LocationOrder, "test_location_a") {
		t.Fatalf("location order not updated")
	}
	if !contains(engine.SkillBranchOrder, "Test") {
		t.Fatalf("skill branch order not updated")
	}
	foundQuest := false
	for _, q := range engine.Quests {
		if q.ID == "test_quest_a" {
			foundQuest = true
		}
	}
	if !foundQuest {
		t.Fatalf("quest not registered")
	}
}

func TestLoadString_RejectsUnknownReferences(t *testing.T) {
	src := `
return {
  skills = {
    bad_ref_skill = {
      name = "Bad Ref", kind = "active", branch = "Blade", max_rank = 1,
      effects = { { kind = "status", status = "missing_status", turns = 1 } },
    },
  },
}`
	err := LoadString(src, "bad-ref")
	if err == nil || !strings.Contains(err.Error(), "unknown status") {
		t.Fatalf("expected an unknown-status error, got %v", err)
	}
}

func TestLoadString_RejectsInvalidEnemyStats(t *testing.T) {
	src := `return { enemies = { bad_enemy_a = { name = "Bad", hp = 1, attack_min = 5, attack_max = 2 } } }`
	if err := LoadString(src, "bad-enemy"); err == nil {
		t.Fatalf("expected invalid enemy stats to fail")
	}
}

func TestLoadString_RejectsNonCanonicalIDs(t *testing.T) {
	src := `return { items = { ["Bad ID"] = { name = "Bad" } } }`
	if err := LoadString(src, "bad-id"); err == nil {
		t.Fatalf("expected a non-canonical ID error")
	}
}

func TestLoadString_DuplicateRequiresOverride(t *testing.T) {
	first := `return { items = { dup_item_x = { name = "First" } } }`
	if err := LoadString(first, "dup-1"); err != nil {
		t.Fatalf("first load: %v", err)
	}

	second := `return { items = { dup_item_x = { name = "Second" } } }`
	if err := LoadString(second, "dup-2"); err == nil {
		t.Fatalf("expected a duplicate error")
	}

	override := `return { allow_override = true, items = { dup_item_x = { name = "Second" } } }`
	if err := LoadString(override, "dup-3"); err != nil {
		t.Fatalf("override: %v", err)
	}
	if engine.Items["dup_item_x"].Name != "Second" {
		t.Fatalf("override did not replace the item")
	}
}

func TestLoadString_SandboxBlocksOS(t *testing.T) {
	src := `return { items = { sandbox_item_a = { name = tostring(os.getenv("HOME")) } } }`
	if err := LoadString(src, "sandbox"); err == nil {
		t.Fatalf("expected os access to fail")
	}
}

func TestLoadString_BlocksMathRandom(t *testing.T) {
	src := `return { items = { sandbox_item_b = { name = tostring(math.random()) } } }`
	if err := LoadString(src, "sandbox-rng"); err == nil {
		t.Fatalf("expected math.random to be unavailable")
	}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
