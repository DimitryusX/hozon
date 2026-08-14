# Hozon CLI

Command-line client for [Hozon](../README.md): create, list, and restore independent directory snapshots on a `hozon-server`.

This is **not Git**. Each `hozon push` uploads a full archive as a new named snapshot.

## Requirements

- Go 1.25+ to build from source, **or** a binary from `make release`
- A running [hozon-web](../hozon-web) server

## Install

### Linux / macOS

```bash
cd hozon-cli
make install          # builds and installs to ~/.local/bin/hozon
hozon --help
```

```bash
make uninstall        # removes ~/.local/bin/hozon
```

Ensure `~/.local/bin` is on your `PATH`.

### Cross-compile (Linux, macOS, Windows)

```bash
make release          # → dist/hozon-<os>-<arch>[.exe]
```

| Target | Artifact | Typical install location |
|--------|----------|--------------------------|
| Linux amd64/arm64 | `hozon-linux-*` | `~/.local/bin/hozon` |
| macOS Apple Silicon | `hozon-darwin-arm64` | `/usr/local/bin/hozon` or `~/bin/hozon` |
| macOS Intel | `hozon-darwin-amd64` | same |
| Windows | `hozon-windows-*.exe` | e.g. `%USERPROFILE%\bin\hozon.exe` (add folder to PATH) |

On the target machine you can also build natively:

```bash
go build -o hozon ./cmd/hozon          # Unix
go build -o hozon.exe ./cmd/hozon      # Windows
```

## Configuration

Set the server URL once (saved locally):

```bash
hozon server https://hozon.cloud   # or http://localhost:8080 for local Docker
hozon register
hozon login
```

After that the CLI stores:

```json
{
  "server_url": "https://hozon.cloud",
  "token": "hoz_..."
}
```

| OS | Config path |
|----|-------------|
| Linux | `~/.config/hozon/config.json` |
| macOS | `~/Library/Application Support/hozon/config.json` |
| Windows | `%AppData%\hozon\config.json` |

Login is **once per machine**. Later commands reuse the token until `hozon logout` or you delete the config file.

### Account rules

- **Name:** Latin letters and digits only, 3-32 characters, case-insensitive
- **Password:** at least 8 characters

## Commands

```bash
hozon version                          # print CLI version (sanity check)
hozon --version

hozon server https://hozon.cloud       # save default server URL (or http://localhost:8080)
hozon server                           # show saved URL

hozon register                         # create account + save token
hozon login                            # existing account + save token
hozon logout                           # revoke token locally (and on server when possible)

hozon push                             # snapshot current directory
hozon push --name before-refactor

hozon list
hozon info <snapshot-name>
hozon pull <snapshot-name>
hozon pull <snapshot-name> --into ./restored
hozon delete <snapshot-name>
hozon delete <snapshot-name> --yes
```

Default snapshot name: `<folder>_<YYYY-MM-DD_HH-mm-ss>`.

## `.hozonignore`

Optional file in the directory root when you `push`. Syntax is gitignore-like:

```gitignore
.git/
node_modules/
dist/
*.log
.env
```

The `.hozonignore` file itself is included in the snapshot.

## Development

```bash
make build
make test
gofmt -w .
go vet ./...
```

## See also

- [Root README](../README.md) — quick start and overview
- [Server](../hozon-web/README.md)
