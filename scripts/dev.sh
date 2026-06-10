#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
FRONTEND_DIR="$ROOT_DIR/frontend"

BACKEND_PID=""
FRONTEND_PID=""

cleanup() {
  if [[ -n "$FRONTEND_PID" ]] && kill -0 "$FRONTEND_PID" 2>/dev/null; then
    kill "$FRONTEND_PID" 2>/dev/null || true
  fi
  if [[ -n "$BACKEND_PID" ]] && kill -0 "$BACKEND_PID" 2>/dev/null; then
    kill "$BACKEND_PID" 2>/dev/null || true
  fi
}

trap cleanup EXIT INT TERM

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Erro: comando '$1' nao encontrado." >&2
    exit 1
  fi
}

require_free_port() {
  local port="$1"
  local label="$2"

  if command -v ss >/dev/null 2>&1 && ss -ltn "sport = :$port" | grep -q ":$port"; then
    echo "Erro: porta $port ja esta em uso ($label)." >&2
    echo "Pare o processo que esta usando essa porta e rode 'npm run dev' novamente." >&2
    exit 1
  fi
}

ensure_env_file() {
  local example_file="$1"
  local target_file="$2"

  if [[ ! -f "$target_file" ]]; then
    cp "$example_file" "$target_file"
  fi
}

require_command docker
require_command go
require_command npm

require_free_port 8080 "backend"
require_free_port 5173 "frontend"

ensure_env_file "$BACKEND_DIR/.env.example" "$BACKEND_DIR/.env"
ensure_env_file "$FRONTEND_DIR/.env.example" "$FRONTEND_DIR/.env"

echo "Subindo PostgreSQL..."
docker compose -f "$ROOT_DIR/docker-compose.yml" up -d

if [[ ! -d "$FRONTEND_DIR/node_modules" ]]; then
  echo "Instalando dependencias do frontend..."
  npm --prefix "$FRONTEND_DIR" install
fi

echo "Iniciando backend em http://localhost:8080 ..."
(
  cd "$BACKEND_DIR"
  GOCACHE="${GOCACHE:-/tmp/go-cache}" go run ./cmd/api
) &
BACKEND_PID=$!

echo "Iniciando frontend em http://127.0.0.1:5173/ ..."
npm --prefix "$FRONTEND_DIR" run dev -- --host 127.0.0.1 &
FRONTEND_PID=$!

echo
echo "Aplicacao pronta:"
echo "  Frontend: http://127.0.0.1:5173/"
echo "  Backend:  http://localhost:8080"
echo
echo "Pressione Ctrl+C para parar backend e frontend."

wait -n "$BACKEND_PID" "$FRONTEND_PID"
