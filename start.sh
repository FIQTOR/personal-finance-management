#!/usr/bin/env bash
set -u

ROOT="$(cd "$(dirname "$0")" && pwd)"

GO_BIN="${GO_BIN:-$HOME/go-sdk/go/bin/go}"
if ! command -v "$GO_BIN" >/dev/null 2>&1; then
  GO_BIN="go"
fi

echo "Starting backend (Go) on :4000..."
(cd "$ROOT/backend-go" && "$GO_BIN" run ./cmd/server) &
BACKEND_PID=$!

echo "Starting frontend (Vite) on :5173..."
(cd "$ROOT/frontend" && npm run dev) &
FRONTEND_PID=$!

cleanup() {
  echo "Stopping services..."
  kill "$BACKEND_PID" "$FRONTEND_PID" 2>/dev/null || true
  wait "$BACKEND_PID" "$FRONTEND_PID" 2>/dev/null || true
}
trap cleanup INT TERM EXIT

wait
