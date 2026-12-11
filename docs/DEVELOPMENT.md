# Development, testing and releases

## Requirements

- Go 1.27 or newer (CI uses the latest 1.27 patch)
- Python 3.12+ only for the `main.py` reference
- `shellcheck` for the installer
- `golangci-lint` v2.16+ for linting

## Build and run

```sh
go build ./cmd/grimoire
./grimoire
./grimoire --cli
./grimoire --version
```

Or use the Makefile:

```sh
make build
make run
make install
```

## Tests

```sh
go test ./...
go test -race ./...
go test -cover ./...
make cover
```

Coverage focus:

- `internal/engine` — mechanics, catalog integrity, quests, shop, equipment,
  locations, scaling, defeat recovery, randomized playthrough invariants,
  fuzz seeds for item IDs.
- `internal/adapters` — save normalization, corruption backup, newer-schema
  refusal, locking, round-trip, temp-file cleanup.
- `internal/ui/cli` — dispatch parsing, dev-console gating, rendering, help.
- `internal/ui/tui` — layout/render invariants, focus, panels, pickers,
  expedition map, combat, skill tree, command dispatch, event formatting.
- `internal/content` — Lua pack parsing, sandboxing, validation, overrides and
  reference integrity.
- `internal/ui` — argument tokenizing, bar fill and grouped help metadata.

## Benchmarks and profiling

```sh
make bench
go test -run '^$' -bench . -benchmem ./internal/engine ./internal/adapters
make profile-cpu
make profile-mem
```

The benchmark suite covers explore, encounters, enemy selection, save and load.
Profiles are written to `cpu.out` / `mem.out` (gitignored) and opened with
`go tool pprof`.

## Lint and static checks

```sh
gofmt -l .
go vet ./...
golangci-lint run
go tool govulncheck ./...
shellcheck install.sh
```

CI runs formatting, vet, golangci-lint v2.16, govulncheck, ShellCheck, and
tests on Linux, macOS, and Windows. Linux runs its tests with the
race detector and uploads coverage. The Go toolchain floats to the latest
1.27.x patch.

## CI and releases

- Changes go to `main` through pull requests. `.github/workflows/ci.yml` runs
  on those PRs and on manual dispatch, so a push to a PR branch doesn't start a
  second run. Checks run alongside cross-builds for Linux and macOS
  (amd64/arm64) and Windows (amd64).
- `.github/workflows/release.yml` runs on version-tag pushes and calls CI.
  After all checks and builds pass, it publishes the five Go binaries as
  `grimoire_<tag>_<os>_<arch>` (`.exe` on Windows), along with
  `checksums.txt`, and generated release notes. The tag is
  injected into the binary through `-ldflags`.
- Reruns leave published releases alone and only resume a draft if its
  existing assets match. Pushes to `main` do not publish releases.

To cut a release:

1. Ensure the version is documented (`CHANGELOG.md`, `docs/ROADMAP.md`).
2. Run the full local verification above.
3. After the PR is merged, fetch `main`, then tag and push its release commit:
   `git tag -a vX.Y.Z origin/main -m "Grimoire vX.Y.Z" && git push origin vX.Y.Z`.
4. The workflow publishes the Go binaries and their checksum manifest. The
   installer runs from the repository and downloads the appropriate binary.

## Save fixtures

When changing the schema, test with:

- a missing save,
- an unversioned (previous schema) save,
- a current-version save,
- a corrupt JSON file,
- a save from a newer version,
- a partial save with invalid numbers/equipment.

Neither implementation carries a legacy list-inventory shim; saves are
versioned in Go.

## Debugging

- Corrupt saves are backed up as `<save>.corrupt.<UTC timestamp>`; inspect or
  restore them manually.
- Pretty-print a save with `jq . grimoire.json` or
  `python3 -m json.tool grimoire.json`.
- The save is single-writer: a second instance exits while the lock is held.
- Color is cosmetic; `NO_COLOR=1` keeps piped and CI output clean.

## Documentation

Docs live in `docs/`; `README.md` is the index. Keep the brand `Grimoire` and
the CLI invocation `grimoire` distinct, and update the roadmap when scope moves.
