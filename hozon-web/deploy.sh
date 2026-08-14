#!/usr/bin/env bash
# Production Docker helpers (Nginx Proxy Manager network).
# Usage: ./deploy.sh up | down | logs | ps
set -euo pipefail
cd "$(dirname "$0")"

COMPOSE=(docker compose -f docker-compose.yml -f docker-compose.npm.yml)

usage() {
  echo "Usage: $0 up | down | logs | ps" >&2
  exit 1
}

require_env() {
  if [[ ! -f .env ]]; then
    echo "Missing .env — copy .env.example and set at least HOZON_PROXY_NETWORK" >&2
    exit 1
  fi
  # shellcheck disable=SC1091
  set -a
  source .env
  set +a
  if [[ -z "${HOZON_PROXY_NETWORK:-}" ]]; then
    echo "Set HOZON_PROXY_NETWORK in .env to your Nginx Proxy Manager Docker network" >&2
    exit 1
  fi
}

cmd="${1:-}"
case "$cmd" in
  up)
    require_env
    "${COMPOSE[@]}" up --build -d
    "${COMPOSE[@]}" ps
    ;;
  down)
    "${COMPOSE[@]}" down
    ;;
  logs)
    shift
    "${COMPOSE[@]}" logs -f --tail=100 "$@"
    ;;
  ps)
    "${COMPOSE[@]}" ps
    ;;
  *)
    usage
    ;;
esac
