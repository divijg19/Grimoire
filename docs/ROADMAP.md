# Roadmap and versioning

## Versioning philosophy

Version numbers are milestones, not stability labels. **`v0.2.0` does not mean
stable**, and no release is currently designated "stable". A future `v1.0.0`
would also be a milestone, not a promise of API stability.

Grimoire is pre-1.0 software: the save schema is versioned, but gameplay and
commands may still change between releases.

## Release history

| Milestone | Status | Notes |
|---|---|---|
| v0.0.x (Python reference) | Shipped | Original compact `main.py` with one-shot commands, REPL, persistence, combat, items and admin helpers. Kept as a historical reference. |
| v0.1.0 (Go refactor) | Shipped | Clean architecture across `cmd/grimoire` and `internal/{engine,ports,adapters,ui}`. |
| v0.1.1 (UI/UX polish) | Shipped | Layout/clipping fixes, HUD/inventory stability, compact help. |
| v0.1.2 (TUI completion) | Shipped | Full-screen alt-screen TUI with a CLI fallback. |
| v0.1.3 (Testing foundation) | Shipped | Unit/regression suites for mechanics, adapters and TUI render helpers. |
| v0.1.4 (CI automation) | Shipped | Tag-triggered tests and multi-platform builds. |
| v0.1.5 (Installer artifacts) | Shipped | Release assets installable through the curl installer. |
| v0.2.0 | Shipped | Consolidates the former v0.1.6, v0.1.7 and pre-v1.0 work. |
| **v0.2.1** | **In preparation** | Versioned binary names, user-local installation, MIT licensing, and correctness fixes. |

## v0.2.0 scope

This release is deliberately large; the old roadmap's remaining items are folded
into it.

### Toolchain and dependencies

- Go 1.27 language line; CI tracks the latest 1.27 patch.
- charm.land Bubble Tea v2, Bubbles v2 and Lip Gloss v2.
- Latest GitHub Actions majors; least-privilege permissions; concurrency.
- golangci-lint v2.16, govulncheck, shellcheck, Python syntax check.

### Correctness and hardening

- Process-lifetime save lock; fsync and cross-platform atomic replace.
- Versioned save schema; newer saves refused; corrupt saves backed up.
- State normalization for partial/invalid saves.
- CLI integer parsing that cannot silently swallow errors.
- Actual HP/SP restored in events; no wasted rests or consumables.
- Bounded render helpers; removed dead stubs and shadowed builtins.
- Regression, contract, fuzz and randomized-playthrough tests.

### Content and mechanics

- Locations with level gates and enemy pools.
- Shop with rotating stock, selling, and an inn.
- Rotating bounties with scaling targets and rewards.
- Weapon/armor equipment with combat bonuses.
- Enemy scaling with player level.
- Defeat recovery: village respawn, HP/SP floor, gold penalty.
- New enemies and items, with catalog-integrity tests.
- Persistent interactive encounters with telegraphed intents.
- Status effects, skills, mastery, skill points and three-branch skill trees.
- Sandboxed Lua content packs for data authoring and mods.
- Procedural expedition maps with fog of war and node content.
- Menu pickers for travel, use, equip, unequip, buy and sell.
- SP capacity, reliable bar rendering and grouped/topic help.

### Interface and experience

- Arcane Console instead of a password-gated admin mode.
- Four themes, focus navigation, structured log filtering and follow mode.
- Inventory overlay with search, categories, details and item actions.
- Combat screen, skill picker and skill tree overlay.
- Shared command behavior between TUI, CLI and one-shot mode.
- HUD: location, bounty, equipment. Pack & Gear panel.
- `.env.example` with no secret; the tracked `.env` admin key is gone.

### Documentation and release

- README index plus focused docs.
- Installer with checksum verification and version normalization.
- Changelog, benchmarks, profiling recipes and a Makefile.
- Release uploads include the Go binaries and their checksum manifest.

## Evaluated and deferred

### Zig

- **Where it could fit:** a fast path behind `ports.Store` (JSON codec or file
  I/O), or a standalone experiment.
- **Why not now:** save files are tiny, and cgo/FFI, cross-compilation, CI
  toolchains and memory ownership cost far more than they return.
- **Revisit if:** storage becomes a measured bottleneck or a Zig experiment is
  explicitly desired.

### Lua

- **Shipped:** sandboxed content packs for items, enemies, locations, quests,
  skills and statuses.
- **Still deferred:** Lua effect hooks and quest scripting, which would move
  rules execution into a second language.
- **Revisit if:** scripted quests or user-authored effects become a goal.

### Other deferred ideas

- Settings screen (the `arcana` incantation and `--dev` cover the console).
- Konami-style key sequence as an additional easter egg.
- Status effects, bosses, and deeper quest chains.
- GPG signing of release artifacts (needs key management).
- A Windows PowerShell installer.
- A license decision.

## Non-goals

Multiplayer, networking, a web UI, and a database are outside the tightly
scoped single-player design.
