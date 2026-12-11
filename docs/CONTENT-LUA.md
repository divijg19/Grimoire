# Lua content packs

Lua is the content layer, not the engine. It defines game data; Go owns the
combat state machine, invariants, persistence and every UI. This keeps content
expressive and moddable without moving correctness-critical logic into a second
language.

## Runtime

- `github.com/yuin/gopher-lua` is pure Go, so the release matrix keeps
  cross-compiling without cgo.
- Packs are embedded (`internal/content/packs/base.lua`) or loaded from disk
  with `--content <path>` / `GRIMOIRE_CONTENT`.
- The embedded base pack loads first; user packs load after it.
- Lua never runs in the render path. It runs once at startup while content is
  parsed and validated.
- A save may contain IDs from a pack, so load the same pack when resuming it;
  otherwise those entries display as raw IDs and cannot be used.

## Sandbox

Only `base`, `table`, `string` and `math` are opened. Removed:

- `io`, `os`, `debug`, `package`, `require`
- `dofile`, `loadfile`, `load`, `loadstring`
- `collectgarbage`, `print`
- `math.random`, `math.randomseed`

A pack is a chunk returning one table. It runs with a 5-second context timeout
and must be deterministic.

## Format

```lua
return {
  statuses = {
    chill = { name = "Chill", kind = "debuff", max_stacks = 2, attack_mod = -0.10 },
  },

  skills = {
    chilling_touch = {
      name = "Chilling Touch",
      description = "Active: light damage that can chill the target.",
      kind = "active",              -- active | buff | passive
      branch = "Arcana",
      tier = 1,
      point_cost = 1,
      cost = 1,                     -- stamina SP
      cooldown = 2,
      max_rank = 3,
      mastery_max = 3,
      requires = { "firebolt" },
      effects = {
        { kind = "damage", power = 0.6 },
        { kind = "status", target = "enemy", status = "chill", turns = 2, chance = 1.0 },
      },
    },
  },

  items = {
    moonpetal = { name = "Moonpetal", hp_min = 8, hp_max = 8, price = 10 },
  },

  enemies = {
    wisp = {
      name = "Wisp", hp = 9, attack_min = 2, attack_max = 3,
      xp = 6, gold = 3, weight = 12,
      loot = { { item = "moonpetal", chance = 0.40 } },
    },
  },

  locations = {
    moonlit_grove = {
      name = "Moonlit Grove",
      description = "Silver leaves and drifting lights.",
      min_level = 2,
      enemies = { "wisp", "wolf" },
    },
  },

  quests = {
    {
      id = "moonlight", name = "Moonlight", description = "Gather moonpetals.",
      kind = "items", target_base = 3, target_per_tier = 1,
      reward_gold = 12, reward_gold_per = 4, reward_xp = 12, reward_xp_per = 5,
    },
  },
}
```

## Sections and fields

| Section | Fields |
|---|---|
| `statuses` | `name`, `kind`, `max_stacks`, `tick_damage`, `tick_heal`, `attack_mod`, `damage_taken_mod` |
| `skills` | `name`, `description`, `kind`, `branch`, `tier`, `point_cost`, `cost`, `cooldown`, `max_rank`, `mastery_max`, `requires`, `effects` |
| skill effects | `kind` (`damage`, `heal`, `status`, `passive_attack`, `passive_defense`, `defend_sp`), `power`, `target`, `status`, `turns`, `chance` |
| `items` | `name`, `hp_min`, `hp_max`, `sp_min`, `sp_max`, `slot`, `attack`, `defense`, `skill_points`, `price` |
| `enemies` | `name`, `hp`, `attack_min`, `attack_max`, `xp`, `gold`, `weight`, `loot` (`item`, `chance`) |
| `locations` | `name`, `description`, `min_level`, `shop`, `inn`, `enemies` |
| `quests` | `id`, `name`, `description`, `kind`, `target_base`, `target_per_tier`, `reward_gold`, `reward_gold_per`, `reward_xp`, `reward_xp_per` |

## Canonical IDs and references

- Every entry key (and quest `id`) must already be canonical
  `lower_snake_case`. `"Bad ID"` is rejected rather than silently renamed.
- References must resolve either in the shipped Go catalog or in the same pack:
  loot items, location enemies, skill prerequisites and status effects.
- Duplicate IDs are rejected. A pack can opt in to replacement:

```lua
return { allow_override = true, items = { torch = { name = "Super Torch", price = 9 } } }
```

Packs are validated completely before anything is applied, so a bad pack cannot
half-mutate the game.

## What stays in Go

- Encounter state, turn order, damage bookkeeping, status ticking
- Save schema, locking and migration
- TUI/CLI, input, mouse, layout and themes
- Installer and release tooling

## Zig

Zig was evaluated for a fast `Store` path. Current measurements (Explore ≈ 2.4 µs,
save ≈ 56 µs, load ≈ 21 µs for a KB-scale JSON file) show no bottleneck, and cgo
or a second binary would complicate the cross-compiled release matrix. It is
documented as deferred rather than shipped.
