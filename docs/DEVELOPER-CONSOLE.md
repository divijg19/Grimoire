# Developer console

## Why there is no password

Grimoire is a local single-player game. The save is editable JSON and the source
is open, so a password around admin commands is not a security boundary; it is
only friction. The previous `GRIMOIRE_ADMIN_KEY` / `.env` approach was removed.

Instead, the console is a deliberate in-game secret:

- type `arcana` at the command prompt to open it for the session,
- or start with `--dev`,
- type `lock` to close it.

A settings screen could later host the toggle, and a Konami-style key sequence
can be layered on without changing the model. The typed incantation is simpler,
testable, and fits a text RPG.

## Commands

| Command | Effect |
|---|---|
| `set <path> <value>` | Set a state field by dotted path |
| `grant <item> [qty]` | Add items (default 1) |
| `spawn <enemy>` | Immediately fight a scaled enemy |
| `heal` | Restore HP to max |
| `xp <n>` | Grant XP (may level up) |
| `gold <n>` | Grant gold (advances gold bounties) |

`set` accepts `int`, `string` and `bool` leaves and matches either Go field
names or JSON tags, ignoring case and underscores:

```text
set player.hp 50
set player.max_hp 120
set meta.location ember_caverns
```

The state is normalized after every `set`, so bounds and canonical IDs still
apply.

## Scope

The console is session-only: it is never persisted, and starting a new run
requires `arcana` or `--dev` again. It exists for testing, demos, and playful
cheating, not for protecting anything.
