# Gameplay and content

Grimoire is endless: there is no win screen, only the next bounty, the next
floor of danger, and the next item worth carrying.

## Core loop

1. Start in the Starting Village with a torch, a rusty dagger, 50 gold and 10 SP.
2. Buy supplies, travel to a hunting ground, explore or hunt, and collect loot.
3. Complete rotating bounties for gold and XP.
4. Equip better gear, push into harder locations, and repeat.

## Player state

| Field | Meaning |
|---|---|
| `name`, `class` | Cosmetic identity |
| `gold` | Currency for the shop and inn |
| `hp`, `max_hp` | Health and its cap |
| `sp`, `max_sp` | Stamina and its capacity |
| `level`, `xp` | Progression |
| `inventory` | `item_id -> count` |
| `weapon`, `armor` | Equipped item IDs (not duplicated in the bag) |

`meta` holds `location`, `command_count`, `quests_completed` and
`quest_progress`.

Inventory IDs are canonicalized to lower snake case (`"Healing Potion"` and
`"rusty-dagger"` become `healing_potion` and `rusty_dagger`). Zero or negative
counts are dropped on load.

## XP and leveling

The curve is linear: `xp_to_next(level) = level * 100` (minimum level 1).

On level-up:

- XP threshold is deducted and `level` increments.
- `max_hp` increases by 10.
- `max_sp` increases by 2 and SP is topped up.
- HP heals by 10, clamped to the new maximum.
- The player gains 1 skill point.

Multiple level-ups resolve in one loop.

## Combat

Encounters are interactive and persisted with the save. Starting one from
`explore`, `hunt` or `spawn` switches the UI into combat until it ends.

Each round:

1. The player picks an action: attack, skill, item, defend or flee.
2. The action resolves.
3. If the enemy survives, it acts on its telegraphed intent.
4. Status effects tick, cooldowns decrease and the next intent is rolled.

- Player damage: `(1 + level + weapon attack + passives)` to
  `(2 + level + weapon attack + passives)`.
- Enemy damage: intent roll minus armor and passives, modified by statuses,
  halved by Defend, minimum 1.
- Defend also restores SP (1 plus Mana Well ranks).
- Flee has a level-relative chance; failure costs the turn.
- A hard cap of 200 rounds guarantees termination.
- Winning grants XP, gold and rolled loot.
- Losing clears the encounter and triggers the defeat penalty.

Enemies scale with player level: `+2 HP`, `+1 attack` (max), `+2 XP` and
`+1 gold` per level above 1; attack minimum grows more slowly.

### Status effects

| Status | Effect |
|---|---|
| Poison | 2 damage per stack per round |
| Burn | 3 damage per stack per round |
| Bleed | 1 damage per stack per round |
| Weaken | −20% attack per stack |
| Fortify | −15% incoming damage per stack |
| Regeneration | +2 HP per stack per round |
| Battle Focus | +25% attack |

DOTs tick at the end of the round; durations expire after their last tick.
Some enemies apply signature effects: spider poison, wolf bleed, ghoul weaken,
dragon whelp burn.

## Skills, mastery and the tree

- Level-ups and insight items grant **skill points** (shown as `Skill`; stamina
  is always `SP`).
- Three branches: **Blade**, **Ward**, **Arcana**.
- Nodes are passive, buff or active. Each has ranks, prerequisites and a point
  cost.
- Active moves cost stamina SP and may have cooldowns.
- Mastery is bought per unlocked active move and adds +10% power per rank.
- Respec refunds all points for gold (`50 × level`).
- Passives add flat attack, defense or defend-SP.

Open the tree with `skills` in the CLI or `k` in the TUI. In combat, the
**Skills** action opens the active-move picker.

The embedded Lua pack adds `shadowstep` and `chilling_touch`; see
[CONTENT-LUA.md](CONTENT-LUA.md).

### Defeat and recovery

At 0 HP:

- Respawn in the Starting Village.
- HP becomes 25% of max (at least 1).
- SP is raised to at least 5.
- 20% of carried gold is lost.

The inn offers a full recovery for gold, so a run can always continue.

## Explore

One roll (1–100) in the current location:

| Roll | Outcome |
|---|---|
| 1–2 | Treasure: 100–500 gold plus one of healing potion / rusty dagger / torch |
| 3–10 | Item find: healing potion or torch |
| 11–30 | Gold find: 5–50 gold |
| 31–50 | Enemy encounter, if the location has an enemy pool |
| 51–100 | Nothing |

Encounters use the location pool with weights; extra SP is not used here.

## Hunt

`hunt [extra_sp]` requires a location with enemies.

- Cost: `1 + extra_sp` SP; `extra_sp` is clamped to 0–5.
- Rewards are multiplied by `1 + 0.25 * extra_sp` (XP and gold; loot is unchanged).
- The enemy pool favors stronger members as `extra_sp` rises.
- Hunting in a safe location returns an error.

## Rest

`rest [sp]` converts SP to HP at 25 HP per SP. It rejects non-positive amounts,
insufficient SP, and resting at full HP (so SP is never silently wasted).

## Use

`use <item_id>` applies the item's HP/SP roll, clamps HP, consumes one item, and
emits the *actual* restored amounts. Items with no effect right now are not
consumed. Equipment must be equipped instead.

## Locations

| ID | Level | Services | Enemies |
|---|---|---|---|
| `starting_village` | 1 | shop, inn | none |
| `whispering_woods` | 1 | — | giant rat, goblin, wolf, bandit |
| `ruined_keep` | 3 | — | cave spider, skeleton, bandit, ghoul |
| `ember_caverns` | 5 | — | cave spider, bear, orc, stone troll |
| `ashen_peaks` | 8 | — | orc, stone troll, dragon whelp |

`travel` lists locations; `travel <id>` moves there if the level gate is met.

The embedded Lua pack also adds `moonlit_grove` (level 2, wisp and wolf), so the
table is extensible without a Go rebuild.

## Expeditions

`explore` now walks a procedurally generated expedition map instead of rolling in place forever. A map is generated on first use and persisted in the save.

- Grid rooms connected by corridors, with fog of war.
- Node kinds: village, wild, bare, chest, quest, shrine and boss.
- **Bare** rooms keep the original randomized explore roll.
- Chests hold items, equipment and gold; shrines heal or grant a skill point; quest rooms advance the bounty; the boss completes the expedition.
- `travel` moves to an adjacent room (or opens the room picker).
- Defeat returns you to the expedition start with the existing gold penalty; victory clears the room.
- Danger and map size scale with level and completed expeditions.

## Shop and inn

- The shop exists in the Starting Village.
- Stock: bread, healing potion, elixir and torch, plus three rotating entries.
- Stock rotates every 20 world commands (`restock in N`).
- `buy <item>` spends gold; `sell <item>` returns half the item price.
- `inn` costs 10 gold, fully heals HP and adds 10 SP.

## Bounties

Bounties rotate on completion and scale their target and reward:

| Bounty | Kind | Target | Reward |
|---|---|---|---|
| Vermintide | defeat enemies | 5 + 2 per completion | 15 + 5 gold, 20 + 10 XP |
| Full Coffer | earn gold | 50 + 25 per completion | 10 + 5 gold, 15 + 8 XP |
| Trophy Hunter | collect items | 4 + 1 per completion | 20 + 6 gold, 10 + 6 XP |

`quest` shows the active bounty. Wrong-kind actions do not advance it.

## Items

| ID | Name | Effect | Slot | Price |
|---|---|---|---|---|
| `healing_potion` | Healing Potion | HP 10–25, SP 1–3 | — | 25 |
| `greater_healing_potion` | Greater Healing Potion | HP 30–50, SP 2–4 | — | 60 |
| `bread` | Bread | HP 5 | — | 6 |
| `elixir` | Elixir | SP 4–6 | — | 20 |
| `essence_shard` | Essence Shard | +1 skill point | — | 60 |
| `tome_of_insight` | Tome of Insight | +2 skill points | — | 200 |
| `meat` | Meat | HP 40, SP 2 | — | 12 |
| `torch` | Torch | — | — | 5 |
| `rusty_dagger` | Rusty Dagger | +1 attack | weapon | 15 |
| `bone_shield` | Bone Shield | +1 defense | armor | 20 |
| `iron_sword` | Iron Sword | +3 attack | weapon | 50 |
| `leather_armor` | Leather Armor | +2 defense | armor | 40 |
| `orcish_blade` | Orcish Blade | +5 attack | weapon | 80 |
| `troll_hide` | Troll Hide | +4 defense | armor | 90 |
| `ancient_coin` | Ancient Coin | loot | — | 10 |
| `coin_pouch` | Coin Pouch | loot | — | 15 |
| `wolf_pelt` | Wolf Pelt | loot | — | 8 |
| `bear_claw` | Bear Claw | loot | — | 10 |
| `troll_tooth` | Troll Tooth | loot | — | 18 |
| `dragon_scale` | Dragon Scale | loot | — | 50 |

## Enemies

| ID | HP | Attack | XP | Gold | Loot |
|---|---|---|---|---|---|
| `giant_rat` | 6 | 1–2 | 3 | 2 | bread 25% |
| `goblin` | 8 | 1–3 | 5 | 3 | rusty dagger 20%, healing potion 10% |
| `skeleton` | 10 | 2–4 | 8 | 5 | bone shield 10%, ancient coin 25% |
| `cave_spider` | 11 | 2–4 | 7 | 4 | elixir 15% |
| `bandit` | 12 | 2–5 | 10 | 8 | coin pouch 30%, healing potion 15% |
| `wolf` | 14 | 3–6 | 12 | 6 | wolf pelt 30%, meat 40% |
| `ghoul` | 18 | 3–7 | 15 | 9 | bone shield 10%, ancient coin 20% |
| `bear` | 20 | 4–8 | 20 | 10 | bear claw 25% |
| `orc` | 25 | 5–10 | 25 | 15 | orcish blade 15%, coin pouch 25% |
| `stone_troll` | 32 | 6–12 | 35 | 20 | troll tooth 30%, troll hide 10% |
| `dragon_whelp` | 45 | 8–15 | 55 | 35 | dragon scale 25%, greater healing potion 15% |

## Tuning constants

| Constant | Value |
|---|---|
| `DefaultMaxHP` | 100 |
| `HuntBaseSP` | 1 |
| `HuntExtraSPMax` | 5 |
| `RestHPPerSP` | 25 |
| `RestockInterval` | 20 commands |
| `InnCost` | 10 gold |
| `InnSPRestore` | 10 |
| `DefeatGoldLoss` | 20% |
| `DefeatHPPercent` | 25% |
| `DefeatSPFloor` | 5 |
| `DefaultMaxSP` | 10 |
| `MaxSPPerLevel` | 2 |
| `MaxCombatRounds` | 200 |
| `InnSPRestore` | 10 |
