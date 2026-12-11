# Python reference

`main.py` is the original compact implementation, kept for portability examples
and as a semantic reference. It is **historical**: the Go binary is the current
game and has systems the Python file does not (locations, shop, quests,
equipment, Arcane Console, enemy scaling, defeat recovery).

## Requirements

Python 3.12+, no external packages.

## Usage

```sh
python main.py            # enter the REPL
python main.py play       # same
python main.py status     # one-shot commands
python main.py explore
python main.py hunt 2
python main.py use healing_potion
python main.py rest 2
python main.py save
python main.py reset
python main.py admin ...
```

Inside the REPL, `help` or `?` prints usage, and `exit`/`quit` saves and leaves.

## Commands

- `status` — print the bordered HUD, bars and two-column inventory
- `explore` — one exploration roll
- `hunt [extra_sp]` — spend SP for a fight; extra SP raises rewards
- `use <item_id>` — apply an item effect
- `rest [sp]` — convert SP to HP
- `save` — write the save now
- `reset` — overwrite the save with defaults after typing `yes`
- `admin ...` — direct state editing (see below)
- `exit` / `quit` — save and leave

One-shot mode loads the save, runs the command, and saves when the handler
reports a mutation. The REPL does the same after each mutating command.

## State and inventory

`DEFAULT_STATE` contains `player` and `meta`. The inventory is a stacked map
`item_id -> count`; the default starts with a torch and a rusty dagger.

Helpers:

- `inv_get_count(state, item_id)`
- `inv_add(state, item_id, qty=1)`
- `inv_remove(state, item_id, qty=1)`

Neither implementation carries a legacy list-inventory shim; Go versions saves
instead.

## Items, combat and XP

`ITEM_CATALOG` defines items and optional HP/SP ranges. `ENEMY_TEMPLATES`
defines enemies with HP, attack range, XP, gold and loot chances.

Combat (`resolve_combat`):

- player attacks first,
- player damage is `(1 + level)` to `(2 + level)`,
- enemy damage uses its template range,
- victory grants XP, gold and rolled loot,
- 0 HP is a loss.

XP curve: `xp_to_next(level) = level * 100`. Each level grants +10 max HP and
heals 10 HP, clamped.

Enemy selection (`choose_enemy_for_location`) biases toward tougher enemies
with player level and `extra_sp`.

Explore and hunt mirror the Go rules but without locations, equipment or
scaling. Hunt also keeps the original revive-to-1 rule on a winning hunt.

Rest spends SP at 25 HP per SP and clamps to max HP.

## Admin commands

Admin commands are local developer tools and are no longer password-gated:

```sh
python main.py admin set player.hp 50
python main.py admin add player.inventory healing_potion 2
```

- `admin set <path> <value>` edits an existing field by dotted path.
- `admin add <path> <item> [qty]` adds to an inventory dict.

`GRIMOIRE_ADMIN_KEY` and `GRIMOIRE_ADMIN_NONINTERACTIVE` were removed.

## Environment

| Variable | Meaning |
|---|---|
| `NO_COLOR` | Non-empty disables ANSI color |
| `GRIMOIRE_SAVE_FILE` | Save path (default `grimoire.json`) |

## Persistence

- `SAVE_FILE` (default `grimoire.json`), temp file `grimoire.json.tmp`.
- Writes the temp file then `os.replace`, with a non-atomic fallback warning.
- Corrupt JSON is renamed to `grimoire.json.corrupt.<unix timestamp>` and
  defaults are used.
- Numeric fields are sanitized on load.

## Constants

- `REST_HP_PER_SP = 25`
- `DEFAULT_MAX_HP = 100`
- `HUNT_BASE_SP = 1`
- `HUNT_EXTRA_SP_MAX = 5`
- `RESTOCK_COMMAND_INTERVAL = 20` (placeholder)

## Differences from the Go implementation

- No locations, shop, inn, bounties, equipment, Arcane Console, scaling,
  defeat penalty, tactical encounter state, skill tree or Lua content packs;
  Python combat still auto-resolves.
- Has `reset` and the direct `admin` command.
- Uses the older single-file structure.
