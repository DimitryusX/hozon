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

Ensure `~/.local/bin` is on your `PATH`. Install also registers bash/zsh tab completion.

### Windows

`make install` needs GNU Make and Unix tools — use the PowerShell installer instead.

1. Install Go (if needed), then **open a new terminal**:

```powershell
winget install GoLang.Go
```

2. Build and install to `%USERPROFILE%\bin` (adds `PATH` if needed, sets `ExecutionPolicy CurrentUser=RemoteSigned`, and registers PowerShell tab completion):

```powershell
cd hozon-cli
powershell -ExecutionPolicy Bypass -File .\install.ps1
hozon version
```

No admin rights required. Open a **new** terminal after install, then try `hozon pull <Tab>`.

Optional custom directory:

```powershell
.\install.ps1 -BinDir "$env:LOCALAPPDATA\hozon\bin"
```

Or build only (no install):

```powershell
go build -o bin\hozon.exe .\cmd\hozon
```

### Cross-compile (Linux, macOS, Windows)

On Linux/macOS (or WSL) with Make:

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
hozon push before-refactor             # same as --name
hozon push --name before-refactor

hozon list
hozon ls                              # alias for list
hozon info <snapshot-name>
hozon pull <snapshot-name>
hozon pull <snapshot-name> --into ./restored
hozon delete <snapshot-name>
hozon remove <snapshot-name>          # alias for delete
hozon delete <snapshot-name> --yes
```

Default snapshot name: `<folder>_<NNNN>` (random 4-digit suffix; creation time is stored on the server).

## Tab completion

After install, snapshot names autocomplete for `info`, `pull`, `delete` / `remove`:

```bash
hozon pull <Tab>
hozon delete ho<Tab>
```

Names are fetched from the server and cached locally for 10 seconds (`completion-cache.json` next to `config.json`).

On Windows, `install.ps1` sets `ExecutionPolicy -Scope CurrentUser RemoteSigned` (no admin) and adds one line to your PowerShell `$PROFILE`.

Manual setup (if you skipped install hooks):

```bash
# bash
hozon completion bash > ~/.local/share/bash-completion/completions/hozon

# zsh
hozon completion zsh > ~/.zfunc/_hozon
```

```powershell
# PowerShell (once; no admin)
Set-ExecutionPolicy -Scope CurrentUser RemoteSigned
# then add to $PROFILE, or run once per session:
hozon completion powershell | Out-String | Invoke-Expression
```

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
