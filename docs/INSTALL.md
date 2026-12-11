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

--version <v>   Release version, e.g. v0.2.1 or 0.2.1 (default: latest)
--dir <path>    Install directory (default: $XDG_BIN_HOME or ~/.local/bin)
--bin <name>    Installed binary name (default: grimoire)
--no-verify     Skip checksum verification (not recommended)
-h, --help      Show help
```

Examples:

```sh
./install.sh --version 0.2.1
./install.sh --dir "$HOME/.local/bin"
```

## Environment

| Variable | Meaning |
|---|---|
| `GRIMOIRE_REPO` | GitHub repo, default `divijg19/Grimoire` |
| `GRIMOIRE_VERSION` | Same as `--version` |
| `GRIMOIRE_BIN` | Same as `--bin` |
| `INSTALL_DIR` | Same as `--dir` |
| `XDG_BIN_HOME` | Optional absolute user binary directory; defaults to `$HOME/.local/bin` |
| `GRIMOIRE_SKIP_VERIFY` | `1` skips checksum verification |
| `GRIMOIRE_BASE_URL` | URL of a release directory containing the binaries and `checksums.txt`; pass `--version` for versioned mirror filenames |

The installer uses `--dir`, then `INSTALL_DIR`, then an absolute `XDG_BIN_HOME`,
then `$HOME/.local/bin`. It rejects destinations under `/usr` and reports an
unusable destination instead of silently switching directories. `--bin` takes
a filename within the install directory.

## Verification

The installer downloads `checksums.txt` from the same release and compares the
SHA-256 of the artifact. It uses `sha256sum`, `shasum -a 256`, or
`openssl dgst -sha256`. A mismatch aborts before anything is installed.

From `v0.2.1`, release assets use names such as
`grimoire_v0.2.1_linux_amd64` and `grimoire_v0.2.1_windows_amd64.exe`. The
installer also recognizes the older filenames in published checksum manifests.

## Manual install

```sh
go build ./cmd/grimoire
bin_dir="${XDG_BIN_HOME:-"$HOME/.local/bin"}"
mkdir -p "$bin_dir"
install -m 0755 grimoire "$bin_dir/grimoire"
```

## Troubleshooting

- **Unsupported OS/arch** — build from source for your platform.
- **Checksum verification failed** — make sure `checksums.txt` is present
  and contains exactly one valid SHA-256 entry for your binary.
- **Command not found after install** — add the install directory to `PATH`.
- **Locked save** — close other `grimoire` instances.
