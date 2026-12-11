# `Grimoire`

Grimoire is a tightly scoped, endlessly replayable terminal RPG built around a
local-first persistence engine. Play the full-screen TUI or the line-based CLI,
fight tactical encounters, explore procedurally generated expedition maps,
grow a skill tree, and keep your world in a human-editable JSON save.

- Brand: `Grimoire`
- CLI invocation: `grimoire`
- Release line: `v0.2.0` — a version milestone, **not** a stability promise

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/divijg19/Grimoire/main/install.sh | sh
```
*<sub>View [install.sh](install.sh) to inspect</sub>*

The installer verifies the release checksum and supports `--version`, `--dir`,
`--bin`, and `--no-verify`. See [docs/INSTALL.md](docs/INSTALL.md).

## Quickstart

```sh
go build ./cmd/grimoire
./grimoire           # full-screen TUI
./grimoire --cli     # line-based REPL
./grimoire status    # one-shot command
```

Save file: `grimoire.json` (override with `--save` or `GRIMOIRE_SAVE_FILE`).
Colors follow `NO_COLOR`.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Gameplay and content](docs/GAMEPLAY.md)
- [Lua content packs](docs/CONTENT-LUA.md)
- [CLI and TUI reference](docs/CLI.md)
- [Persistence and save safety](docs/PERSISTENCE.md)
- [Developer console](docs/DEVELOPER-CONSOLE.md)
- [Python reference](docs/PYTHON-REFERENCE.md)
- [Development, testing and releases](docs/DEVELOPMENT.md)
- [Installer](docs/INSTALL.md)
- [Roadmap and versioning](docs/ROADMAP.md)
- [Changelog](CHANGELOG.md)

## Repository layout

- `cmd/grimoire`: Go entrypoint
- `internal/`: engine, ports, adapters, CLI and TUI
- `main.py`: historical Python reference (not feature-complete with Go)
- `install.sh`: release installer

The project started as the compact Python implementation in `main.py` and was
refactored into Go to exercise a clean-architecture, typed, local-first design.

## License

No license is included by default. If you intend to reuse or distribute this
project, add a `LICENSE` file with your preferred terms.
