# Architecture

## Shape

Grimoire is a Go application with a small clean-architecture core:

```text
cmd/grimoire        process entrypoint, flags, save lock, app selection
internal/engine     pure game rules and state (no I/O, no UI)
internal/ports      interfaces the engine/UI depend on (RNG, Store, Locker)
internal/adapters   concrete I/O: math/rand RNG, JSON store, file lock
internal/ui/cli     line-based CLI and REPL
internal/ui/tui     Bubble Tea v2 full-screen interface
```

Dependencies point inward: `engine` knows nothing about the UI or the disk;
`ports` describes what the outside must provide; `adapters` implement those
ports; `ui` renders engine events and dispatches commands.

## State

`engine.State` is the only mutable structure that rules receive:

```go
type State struct {
    Version int
    Player  Player
    Meta    Meta
}
```

- `Player` holds stats, inventory and equipped gear.
- `Meta` holds location, command count, bounty progress, completed expeditions and quests completed.
- `Encounter` and `Expedition` hold the active fight and generated map.
- `Version` is the save schema version (`engine.SaveVersion`).
- `State.Normalize` repairs invariants (defaults, bounds, canonical IDs,
  invalid equipment) after any input source: save file, dev console, tests.

Rules are functions over `*State` plus dependencies such as `engine.RNG`:

```go
func Explore(state *State, rng RNG) (Events, error)
func Travel(state *State, id string) (Events, error)
func BuyItem(state *State, itemID string) (Events, error)
```

## Events

Engine rules do not print. They return `engine.Events`, a slice of small event
structs implementing `EventType()`. The CLI and TUI format those events
independently, so one rule can serve both frontends.

## Content

The built-in content lives in typed Go registries:

- `engine.Items` and `engine.Enemies` in `catalog.go`
- `engine.Locations` in `locations.go`
- `engine.Quests` in `quests.go`
- `engine.Skills` and `engine.Statuses` in `skills.go` and `status.go`

On top of that, `internal/content` loads sandboxed Lua content packs
(`gopher-lua`, pure Go). Lua owns data authoring and mods; Go keeps the combat
state machine, invariants, persistence and UI. Packs are validated for
canonical IDs, references, ranges and duplicates before anything is applied.
See [CONTENT-LUA.md](CONTENT-LUA.md).

Catalog-integrity tests assert that every loot ID exists, effect ranges are
valid, and location enemy pools resolve.

## Expeditions

`engine.Expedition` is a persisted grid graph generated deterministically from the injected RNG. Generation is tested for determinism, connectivity, reciprocity and bounds. `Explore` walks the map, `TravelNode` enforces adjacency, and node resolution reuses the same encounter, loot and quest systems. The original wilderness roll remains the resolution for bare rooms.

## Combat

`engine.Encounter` is a persisted state machine: enemy snapshot, round,
telegraphed intent, cooldowns, defending flag and status lists. Actions
(attack, skill, item, defend, flee) resolve the player turn, the enemy turn and
the end-of-round ticks. A 200-round cap guarantees termination. The TUI renders
the same encounter the CLI drives, so both frontends share one rules engine.

## Persistence

`ports.Store` abstracts saving. `adapters.JSONStore` implements it with:

- an exclusive `flock`-based process lock on `<save>.lock`
- same-directory temp file, `Sync`, atomic replace, directory fsync
- platform-specific replace (`os.Rename` on Unix, `MoveFileEx` on Windows)
- schema version checks and corrupt-save backups

See [PERSISTENCE.md](PERSISTENCE.md).

## Frontends

- **CLI**: `internal/ui/cli` owns an `App` with injected `io.Reader`/`io.Writer`,
  a command dispatcher, renderers, and the Arcane Console.
- **TUI**: `internal/ui/tui` is a Bubble Tea v2 model. Layout is computed from
  the terminal size, the event log is a structured viewport, input is a
  textinput, and focus moves between input, log and pack rail. Overlays cover
  the inventory and skill tree; combat takes over the screen. Help and command
  handling mirror the CLI.

## Naming

- The brand is `Grimoire`.
- The binary and CLI invocation are lowercase: `grimoire`.
- The Go module path remains `github.com/divijg19/Grimoire` because GitHub's
  canonical `go-import` metadata uses that exact case; lowercasing it would risk
  breaking remote `go install`.

## Deliberate choices

- **No admin password.** The save is editable JSON in a single-player game, so
  a password is not a security boundary. The Arcane Console is unlocked by an
  in-game incantation (`arcana`) or `--dev`.
- **Single writer.** The process lock prevents two instances from racing; the
  game is not a concurrent server.
- **No legacy save shims.** Saves are versioned. Unversioned saves are adopted
  into the current schema and normalized; a newer schema is refused rather than
  overwritten.
- **No Zig or Lua in the runtime.** Both were evaluated; see
  [ROADMAP.md](ROADMAP.md).
