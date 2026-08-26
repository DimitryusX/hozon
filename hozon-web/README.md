# Hozon Web (server)

HTTP API and stub landing page for [Hozon](../README.md). Receives snapshot archives from the [CLI](../hozon-cli), stores metadata in SQLite, and keeps `.tar.gz` files on disk.

This is **not Git**. Snapshots are independent archives.

## Requirements

- Docker Compose **or** Go 1.25+
- Writable data directory for SQLite and archives

## Run with Docker (recommended)

```bash
cd hozon-web
cp .env.example .env    # optional; defaults work for local use
docker compose up --build -d
```

| Endpoint | URL |
|----------|-----|
| Stub page (project link) | http://localhost:8080/ |
| Health | http://localhost:8080/healthz |
| API prefix | http://localhost:8080/api/v1 |

```bash
docker compose ps
docker compose logs -f --tail=50
docker compose down
```

## Run from source

```bash
cd hozon-web
make run
# or: go build -o bin/hozon-server ./cmd/hozon-server && ./bin/hozon-server
```

## Configuration

Settings are read from environment variables. With Docker Compose, put them in `.env` (see `.env.example`). `.env` is gitignored.

| Variable | Default | Description |
|----------|---------|-------------|
| `HOZON_SERVER_ADDR` | `:8080` | Listen address |
| `HOZON_DATABASE_PATH` | `./data/hozon.db` | SQLite database path |
| `HOZON_DATA_DIR` | `./data` | Root for snapshot archives |
| `HOZON_MAX_UPLOAD_SIZE` | `10737418240` (10 GiB) | Max upload size in bytes |
| `HOZON_TOKEN_TTL` | `0` | Token TTL in seconds (`0` = until revoked) |
| `HOZON_HOST_PORT` | `8080` | Host port for local Compose only (not used with NPM overlay) |
| `HOZON_PROXY_NETWORK` | — | External Docker network for Nginx Proxy Manager (with `docker-compose.npm.yml`) |
| `HOZON_PROJECT_URL` | `https://github.com/DimitryusX/hozon` | Link on the stub page at `/` |

Inside the container, database and archives stay under `/data` (Docker volume `hozon-data`).

### Nginx Proxy Manager

The container is always named **`hozon-server`** (so NPM does not see `hozon-web-hozon-server`).

With `./deploy.sh` / `docker-compose.npm.yml`, **no host port is published**. The app is reachable only on the shared Docker network as `hozon-server:8080`, so other domains on the same server cannot open Hozon via `:8080`. Traffic must go through NPM (typically 80/443) for the Proxy Host domain you configure.

1. Find the NPM Docker network: `docker network ls`
2. In `.env` set `HOZON_PROXY_NETWORK` to that name (example: `nginx-proxy-manager_default`)
3. Start / stop / logs:

```bash
./deploy.sh up
./deploy.sh logs
./deploy.sh down
```

4. In NPM create a Proxy Host → Forward Hostname/IP `hozon-server`, port `8080`, scheme `http`, enable SSL as usual. Do **not** forward to the host IP/`localhost:8080`.
5. In **Custom Nginx Configuration** set a body size at least as large as `HOZON_MAX_UPLOAD_SIZE` (example for 512 MiB):

```nginx
client_max_body_size 512m;
proxy_read_timeout 3600s;
proxy_send_timeout 3600s;
proxy_request_buffering off;
```

CLI clients then use your public URL, e.g. `hozon server https://hozon.cloud`.

## Stub page

`GET /` shows the **hozon** brand and a single link to the project (`HOZON_PROJECT_URL`). There is no web registration or login — use the CLI (`hozon register` / `hozon login`).

## API overview (`/api/v1`)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `POST` | `/auth/register` | — | Body: `{ "name", "password" }` → token |
| `POST` | `/auth/login` | — | Body: `{ "name", "password" }` → token |
| `POST` | `/auth/logout` | Bearer | Revoke current token |
| `GET` | `/account` | Bearer | Current user |
| `POST` | `/snapshots` | Bearer | Multipart upload |
| `GET` | `/snapshots` | Bearer | List snapshots |
| `GET` | `/snapshots/{name}` | Bearer | Snapshot metadata |
| `GET` | `/snapshots/{name}/download` | Bearer | Download archive |
| `DELETE` | `/snapshots/{name}` | Bearer | Delete snapshot |

Errors use a uniform JSON shape:

```json
{
  "error": {
    "code": "snapshot_not_found",
    "message": "Snapshot was not found."
  }
}
```

## Development

```bash
make test
make build
gofmt -w .
go vet ./...
```

## See also

- [Root README](../README.md) — quick start and overview
- [CLI](../hozon-cli/README.md)
- [Contributing](../CONTRIBUTING.md)
