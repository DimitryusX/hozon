# Hozon

Independent directory snapshots — not Git. No commits, branches, or diffs. Each `hozon push` uploads a full archive as a new named snapshot.

**hozon** (保存) is Japanese for *preservation*.

![hozon — independent directory snapshots for the CLI](./docs/hozon-preview.jpg)

**Repository:** https://github.com/DimitryusX/hozon  
**Author:** Dmytro (dmytro@nexol.io)

| | |
|--|--|
| **Server** | [`hozon-web/`](./hozon-web) — API, SQLite, archives, stub page |
| **CLI** | [`hozon-cli/`](./hozon-cli) — `push` / `list` / `pull` and auth |

## Quick start

**1. Server**

```bash
cd hozon-web
cp .env.example .env    # optional
docker compose up --build -d
```

UI / API: http://localhost:8080/ · Health: `/healthz`  
(The page at `/` is a stub with a project link — register only via CLI.)

**2. CLI** (Go 1.25+ in `PATH`)

```bash
cd hozon-cli
make install            # Linux/macOS → ~/.local/bin/hozon
hozon version
```

Windows (no Make): `winget install GoLang.Go`, then in `hozon-cli`:

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

Other OS: `make release` → binaries in `dist/`.

**3. Login once per machine**

```bash
hozon server https://hozon.cloud   # or http://localhost:8080 for local Docker
hozon register          # name (a-z, 0-9, 3–32) + password
```

Token is saved locally; password is not asked again until `hozon logout`.

**4. Snapshots**

```bash
hozon push before-refactor
# or: hozon push --name before-refactor
hozon list
hozon pull before-refactor
```

Optional `.hozonignore` in the project root (gitignore-like).

## How it works

- Auth: `name` + `password` -> API token `hoz_...` (stored hashed on the server)
- CLI config: `server_url` + `token` in the OS config dir (`hozon server` / `register` / `login`)
- Archives: `.tar.gz` + SHA-256; metadata in SQLite
- Web `/` is a stub (project link only); accounts are created with the CLI

### Config paths

| OS | Path |
|----|------|
| Linux | `~/.config/hozon/config.json` |
| macOS | `~/Library/Application Support/hozon/config.json` |
| Windows | `%AppData%\hozon\config.json` |

### Useful commands

```bash
hozon version
hozon server <url>
hozon register | login | logout
hozon push [NAME]
hozon push [--name NAME]
hozon list | info <name> | pull <name> | delete <name>
```

### Server env (see `hozon-web/.env.example`)

`HOZON_SERVER_ADDR`, `HOZON_DATABASE_PATH`, `HOZON_DATA_DIR`, `HOZON_MAX_UPLOAD_SIZE`, `HOZON_TOKEN_TTL`, `HOZON_HOST_PORT`, `HOZON_PROJECT_URL`, `HOZON_PROXY_NETWORK` (with `docker-compose.npm.yml`)

## MVP limits

No Git history, dedup, chunked upload, sharing, encryption at rest, OAuth/SSH, or a web dashboard for auth/snapshots.

## License

[MIT](./LICENSE)
