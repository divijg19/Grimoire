# CLI and TUI reference

## Invocation

The binary is lowercase: `grimoire`.

```sh
grimoire                 # full-screen TUI (default)
grimoire --cli           # line-based REPL
grimoire status          # one-shot command
grimoire --version       # print version
```

Positional arguments run a single command and exit; they do not enter the TUI
or REPL. Any command below works one-shot.

## Flags

| Flag | Meaning |
|---|---|
| `--cli` | Run the line-based REPL instead of the TUI |
| `--dev` | Start with the Arcane Console unlocked |
| `--save <path>` | Save file path (default `grimoire.json`) |
| `--theme <name>` | TUI theme: `grimoire`, `tokyonight`, `mono`, `parchment` |
| `--content <path>` | Extra Lua content pack |
| `--glyphs <set>` | Glyph set: `auto`, `fancy`, `mono`, `ascii` |
| `--version` | Print `grimoire <version>` and exit |

## Environment

| Variable | Meaning |
|---|---|
| `NO_COLOR` | Non-empty disables ANSI color in the CLI |
| `GRIMOIRE_SAVE_FILE` | Default save path when `--save` is absent |
| `GRIMOIRE_THEME` | Default TUI theme when `--theme` is absent |
| `GRIMOIRE_CONTENT` | Default extra Lua content pack |
| `GRIMOIRE_GLYPHS` | Default glyph set |

## Commands

| Command | Description |
|---|---|
| `help`, `?` | Show help |
| `status` | Show the full HUD |
| `explore` | Explore once |
| `hunt [extra_sp]` | Hunt; stake extra SP for tougher prey |
| `rest [sp]` | Convert SP into HP (default 1) |
| `use <item_id>` | Use a consumable |
| `attack` | Attack in the current encounter |
| `defend` | Halve the next hit and restore SP |
| `flee` | Try to escape the encounter |
| `pack` | Open the pack and inventory (TUI: `i`) |
| `skills` | Open the skill tree (TUI: `k`) |
| `unlock <skill_id>` | Spend a point on a skill |
| `mastery <skill_id>` | Improve an active move's mastery |
| `respec` | Refund the tree for gold |
| `travel [location]` | List locations or travel |
| `map` | Show the expedition map |
| `shop` | Show shop stock |
| `buy <item_id>` | Buy one item |
| `sell <item_id>` | Sell one item for half price |
| `inn` | Pay for a full rest |
| `equip <item_id>` | Equip a weapon or armor |
| `unequip <weapon\|armor>` | Return gear to the bag |
| `quest` | Show the active bounty |
| `arcana` | Open the Arcane Console |
| `lock` | Close the Arcane Console |
| `save` | Save now |
| `exit`, `quit` | Save and exit |

Invalid numeric arguments are reported and do not consume resources.

## Arcane Console

Available after `arcana` or with `--dev`:

| Command | Description |
|---|---|
| `set <path> <value>` | Set a state field, e.g. `player.hp 50` |
| `grant <item> [qty]` | Add items |
| `spawn <enemy>` | Fight an enemy immediately |
| `heal` | Restore full HP |
| `xp <n>` | Grant XP |
| `gold <n>` | Grant gold |

See [DEVELOPER-CONSOLE.md](DEVELOPER-CONSOLE.md).

## TUI keys

| Key | Action |
|---|---|
| `Enter` | Run the typed command |
| `↑` / `↓` | Command history |
| `PgUp` / `PgDn` | Half-page log scroll |
| `Home` / `End` | Jump to top / bottom |
| Mouse wheel, `Ctrl+J` / `Ctrl+K` | Scroll the log |
| `Ctrl+C` | Save and quit |
| `Tab` / `Shift+Tab` | Cycle focus: input → log → pack rail |
| `Esc` | Close panel / return focus to input |
| `Ctrl+F` | Cycle the log filter |
| `/` | Filter the focused list |
| `1`–`9` | Quick-select a list entry |
| `Enter` | Activate the selected entry |
| `i` | Open the inventory overlay |
| `k` | Open the skill tree |

### Inventory overlay

| Key | Action |
|---|---|
| `↑` / `↓` | Select |
| `PgUp` / `PgDn`, `Home` / `End` | Jump |
| `←` / `→` | Category |
| `/` | Search |
| `o` | Cycle sort |
| `u` | Use |
| `e` | Equip |
| `s` | Sell |
| `d` | Drop |
| `Enter` | Primary action |
| `Esc` | Close |

Mouse: wheel scrolls, click selects, double-click acts.

### Skill tree overlay

| Key | Action |
|---|---|
| `↑` / `↓` | Navigate nodes |
| `←` / `→` | Switch branch |
| `Enter` | Unlock / rank up |
| `m` | Upgrade mastery |
| `r` twice | Respec for gold |
| `Esc` | Close |

### Combat mode

| Key | Action |
|---|---|
| `←` / `→` | Choose action |
| `Enter` | Activate |
| `1`–`5` | Quick action |
| `a` / `d` / `f` | Attack / Defend / Flee |
| `i` | Quick bag |
| Mouse | Click an action, wheel cycles |

While an encounter is active, the line-based CLI only accepts combat commands
(`attack`, `defend`, `flee`, `use`, `status`, `pack`, `save`, `exit`). The prompt
becomes `⚔ >`.

The TUI is responsive: three columns at 120+ (HUD/map, log, pack), two columns
at 80–119, and a single column below 80. It warns below 60 columns instead of
drawing an unreadable layout.

## REPL

`--cli` reads commands from stdin until EOF, `exit`, or `quit`. Every mutating
command auto-saves; EOF saves and exits.

One-shot commands use the shell's argument quoting and return a nonzero exit
status on command or save errors.

## Menus

Omitting the argument opens a picker where one exists:

- `travel` → locations or adjacent expedition rooms
- `use` → consumables
- `equip` → weapons/armor in the pack
- `unequip` → equipped slots
- `buy` / `sell` → shop stock / sellable pack items

`shop` opens the buy picker directly; inside it, `s` switches to selling and `b` switches back.

## Help topics

`help` prints grouped sections. `help combat`, `help map`, `help items`,
`help skills`, `help arcane` and `help keys` filter by section or command name.

## Examples

```sh
grimoire hunt 2
grimoire travel ember_caverns
grimoire shop
grimoire equip iron_sword
grimoire --dev set player.gold 500
grimoire --content ./my_pack.lua skills
grimoire --theme tokyonight
grimoire --cli
```

## Python reference

`main.py` keeps the original one-shot/REPL interface. It does not implement the
new Go content systems. See [PYTHON-REFERENCE.md](PYTHON-REFERENCE.md).
