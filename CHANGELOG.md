# Changelog

All notable changes are recorded here. Version numbers are milestones, not
stability promises.

## v0.2.1

- Standardized release binaries as `grimoire_<tag>_<os>_<arch>`, with `.exe`
  on Windows. The installer still supports older release filenames.
- The installer defaults to `$HOME/.local/bin`, supports `XDG_BIN_HOME`, and
  rejects destinations under `/usr`.
- Added the MIT License.
- One-shot CLI commands preserve shell arguments and report command and
  save failures with a nonzero exit status.
- Fixed corrupt-save backup error handling, rejected oversized saved maps,
  and restricted map clicks to the visible grid.
- Corrected the exploration benchmark so existing encounters cannot skew it.

## v0.2.0

A consolidated pre-1.0 release covering the former v0.1.6, v0.1.7 and pre-v1.0
scope. **Not a stability release.**

### Added

- Locations with level gates, enemy pools, travel and per-location explore.
- Shop with rotating stock, buying, selling, and an inn for full recovery.
- Rotating bounties with scaling targets, rewards and HUD display.
- Weapon/armor equipment with combat bonuses and swap/unequip handling.
- Enemy scaling with player level.
- Defeat recovery: village respawn, HP/SP floor and gold penalty.
- Arcane Console (`arcana` or `--dev`) replacing the admin password.
- One-shot CLI commands, `--save`, `--version`, and injected build version.
- New enemies (giant rat, cave spider, ghoul, stone troll, dragon whelp) and
  items (bread, elixir, greater healing potion, iron sword, leather armor,
  troll tooth, troll hide, dragon scale, essence shard, tome of insight).
- Persistent interactive encounters with intents, defend, flee and a round cap.
- Status effects, active/buff/passive skills, mastery, skill points and
  three-branch skill trees with respec.
- Inventory overlay, skill tree overlay, combat screen and skill picker.
- Focus navigation, structured log filters/follow mode and four themes.
- Sandboxed Lua content packs (`--content` / `GRIMOIRE_CONTENT`) for data and
  mods, with validation and explicit overrides.
- Procedural expedition maps with fog of war, chests, quests, shrines and bosses.
- Menu pickers for travel, use, equip, unequip, buy and sell, plus numbered CLI selection.
- SP capacity (`max_sp`) with level growth and clamping.
- Grouped help with topic filtering, and quote-aware argument parsing.
- Fancy/mono/ASCII glyph sets (`--glyphs` / `GRIMOIRE_GLYPHS`).
- Interactive expedition map overlay with filters, search, zoom and mouse input.
- CLI `map` command and uppercase documentation filenames.
- Benchmarks, profiling recipes, Makefile, golangci-lint config, editorconfig.
- Save contract, fuzz, randomized-playthrough and CLI/TUI command tests.
- README index and focused documentation under `docs/`.
- Installer checksum verification, version normalization and curl/wget support.

### Changed

- Dependencies moved to charm.land Bubble Tea v2, Bubbles v2 and Lip Gloss v2.
- Go language line is 1.27; CI tracks the latest 1.27 patch.
- CI actions updated; formatting is checked instead of rewritten.
- CLI rendering is width-safe and testable through injected I/O.
- Help output covers the new commands and dev console.
- The Python reference documents its historical scope and reads
  `GRIMOIRE_SAVE_FILE`.

### Fixed

- Windows saves can replace an existing file atomically.
- Save writes are fsynced and temp files are cleaned up.
- Two instances can no longer race the same save.
- Newer save schemas are refused instead of overwritten.
- Invalid/partial saves are normalized.
- `hunt`/`rest` no longer ignore non-integer arguments.
- Rest at full HP and no-effect consumables no longer waste resources.
- Events report actual restored HP/SP.
- Removed the custom `max` shadowing the builtin.
- Removed empty stub files.

### Removed

- `GRIMOIRE_ADMIN_KEY`, `GRIMOIRE_ADMIN_NONINTERACTIVE`, and the tracked `.env`.
- Legacy list-inventory handling (versioned saves instead).
- Unreachable hunt revive rule (replaced by defeat recovery).

### Security

- The checked-in admin key is gone; `.env.example` contains no secret.
- Release artifacts are checksum-verified by the installer.
- CI has least-privilege permissions and runs govulncheck.
