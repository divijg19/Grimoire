# Persistence and save safety

## Save file

Default: `grimoire.json` in the working directory. Override with `--save` or
`GRIMOIRE_SAVE_FILE`.

The format is plain, human-editable JSON:

```json
{
  "version": 4,
  "player": {
    "name": "Traveller",
    "class": "Adventurer",
    "gold": 50,
    "hp": 100,
    "max_hp": 100,
    "sp": 10,
    "level": 1,
    "xp": 0,
    "inventory": {"torch": 1, "rusty_dagger": 1}
  },
  "meta": {
    "location": "starting_village",
    "quests_completed": 0,
    "command_count": 0
  }
}
```

Optional fields include equipment (`weapon`, `armor`), progression
(`skill_points`, `skills`), bounty progress (`quest_progress`) and an active
fight (`encounter`) and the current expedition map (`expedition`).

## Go implementation

### Schema versioning

- `engine.SaveVersion` is 4.
- Older and unversioned saves are adopted into the current schema, then
  normalized. New fields are optional, so old progress survives.
- A save with a **newer** version is refused: the app exits without touching
  the file, so a newer game cannot be clobbered by an older one.
- Corrupt JSON is renamed to `<save>.corrupt.<UTC timestamp>` (with a numeric
  suffix if needed) and a fresh default state is used with a warning.

### Normalization

After loading, `State.Normalize`:

- fills name/class/location defaults,
- floors level at 1 and max HP at 100,
- clamps HP into `[0, max_hp]`,
- clears negative SP/gold/XP/counters,
- canonicalizes and merges inventory IDs, dropping non-positive counts,
- clears unknown or wrong-slot equipment,
- clamps skill ranks/mastery and drops unknown skills,
- drops invalid persisted encounters.

### Atomic and durable writes

`JSONStore.Save`:

1. Marshals indented JSON.
2. Creates a temp file in the **same directory**.
3. Writes, `Sync`s, closes, and sets mode `0644`.
4. Atomically replaces the save (rename on Unix, `MoveFileEx` with replace on
   Windows).
5. Fsyncs the directory where supported.
6. Removes the temp file on any failure.

### Single-writer lock

`JSONStore.Lock` takes an exclusive lock on `<save>.lock` for the process
lifetime. A second instance fails with a clear message instead of racing
writes. The OS releases the lock when the process exits.

The game is deliberately a single-writer application; it is not a concurrent
server.

### Errors

- Missing file: default state, no error.
- Unreadable file or directory: fatal, app exits.
- Corrupt JSON: backup + default state + warning.
- Newer schema: fatal, file untouched.

## Python reference

`main.py` implements the original behavior:

- writes `grimoire.json.tmp` then `os.replace`,
- falls back to a non-atomic write with a warning,
- parses with `json.load`,
- sanitizes numeric fields,
- renames corrupt JSON to `grimoire.json.corrupt.<unix timestamp>`.

Neither implementation carries a legacy list-inventory shim; Go versions saves
instead. The Python reference remains for portability examples.
