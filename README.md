# `Grimoire`

Grimoire is a tightly scoped, endlessly replayable terminal RPG built around a
local-first persistence engine. Play the full-screen TUI or the line-based CLI,
fight tactical encounters, explore procedurally generated expedition maps,
grow a skill tree, and keep your world in a human-editable JSON save.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/divijg19/Grimoire/main/install.sh | sh
```
*<sub>View [install.sh](install.sh) to inspect</sub>*

The installer verifies the release checksum and installs into `~/.local/bin`
by default. See [docs/INSTALL.md](docs/INSTALL.md) for overrides.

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

Grimoire is licensed under the [MIT License](LICENSE).
