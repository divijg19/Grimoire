# Installer

## Quick install

```sh
curl -fsSL https://raw.githubusercontent.com/divijg19/Grimoire/main/install.sh | sh
```

The script runs from the repository. It resolves the latest published release,
downloads the matching Go binary and `checksums.txt` from that tag, and installs
the verified binary as `grimoire`. Use `--version` to choose a release directly.

Supported: Linux and macOS, amd64 and arm64. Windows users should build with
`go build ./cmd/grimoire` or use the released `.exe` artifact manually.

## Options

```text
install.sh [options]

--version <v>   Release version, e.g. v0.2.0 or 0.2.0 (default: latest)
--dir <path>    Install directory (default: /usr/local/bin)
--bin <name>    Installed binary name (default: grimoire)
--no-verify     Skip checksum verification (not recommended)
-h, --help      Show help
```

Examples:

```sh
./install.sh --version 0.2.0
./install.sh --dir "$HOME/.local/bin"
```

## Environment

| Variable | Meaning |
|---|---|
| `GRIMOIRE_REPO` | GitHub repo, default `divijg19/Grimoire` |
| `GRIMOIRE_VERSION` | Same as `--version` |
| `GRIMOIRE_BIN` | Same as `--bin` |
| `INSTALL_DIR` | Same as `--dir` |
| `GRIMOIRE_SKIP_VERIFY` | `1` skips checksum verification |
| `GRIMOIRE_BASE_URL` | URL of a release directory containing the binaries and `checksums.txt` (mirrors/testing) |

If the default `/usr/local/bin` is not writable, the script falls back to
`~/.local/bin`. An unusable directory specified via `--dir` or `INSTALL_DIR`
is an error. `--bin` takes a filename within the install directory.

## Verification

The installer downloads `checksums.txt` from the same release and compares the
SHA-256 of the artifact. It uses `sha256sum`, `shasum -a 256`, or
`openssl dgst -sha256`. A mismatch aborts before anything is installed.

## Manual install

```sh
go build ./cmd/grimoire
install -m 0755 grimoire ~/.local/bin/grimoire
```

## Troubleshooting

- **Unsupported OS/arch** — build from source for your platform.
- **Checksum verification failed** — make sure `checksums.txt` is present
  and contains exactly one valid SHA-256 entry for your binary.
- **Command not found after install** — add the install directory to `PATH`.
- **Locked save** — close other `grimoire` instances.
