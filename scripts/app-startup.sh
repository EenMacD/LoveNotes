#!/usr/bin/env bash

set -euo pipefail

# Absolute paths
ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/docker-compose.local.yml"
ENV_LOCAL="$ROOT_DIR/env.local"

# Read values from env.local if present
read_env() {
  local key="$1"; local def="${2:-}"
  if [[ -f "$ENV_LOCAL" ]] && grep -q "^${key}=" "$ENV_LOCAL"; then
    awk -F= -v k="$key" '$1==k {print $2}' "$ENV_LOCAL" | tail -n1
  else
    printf "%s" "$def"
  fi
}

PORT="$(read_env PORT 8081)"; PORT="${PORT:-8081}"
PROJECT="$(read_env GOOGLE_CLOUD_PROJECT love-notes-local)"; PROJECT="${PROJECT:-love-notes-local}"
BUCKET="$(read_env GCS_BUCKET_NAME love-notes-storage)"; BUCKET="${BUCKET:-love-notes-storage}"

# Ensure emulators are up (detached)
docker compose -f "$COMPOSE_FILE" up -d firestore-emulator storage-emulator >/dev/null

# Best-effort bucket creation on storage emulator (idempotent)
curl -s -o /dev/null -X POST "http://localhost:4443/storage/v1/b?project=$PROJECT" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"$BUCKET\"}" || true

# Build commands without embedded quotes using %q
R=$(printf %q "$ROOT_DIR")
C=$(printf %q "$COMPOSE_FILE")
EMU_CMD="cd $R && docker compose -f $C up -d firestore-emulator storage-emulator && docker compose -f $C logs -f firestore-emulator storage-emulator"
BE_CMD="cd $R/backend && echo Starting backend on :$PORT && go run main.go"
FE_CMD="cd $R/frontend && [[ -d node_modules ]] || npm ci && npm run dev -- --host 0.0.0.0"

# Open three iTerm windows
/usr/bin/osascript \
  -e 'tell application "iTerm" to activate' \
  -e 'tell application "iTerm" to create window with default profile' \
  -e "tell application \"iTerm\" to tell current session of current window to write text \"$EMU_CMD\"" \
  >/dev/null 2>&1 || \
/usr/bin/osascript \
  -e 'tell application "iTerm2" to activate' \
  -e 'tell application "iTerm2" to create window with default profile' \
  -e "tell application \"iTerm2\" to tell current session of current window to write text \"$EMU_CMD\""

/usr/bin/osascript \
  -e 'tell application "iTerm" to activate' \
  -e 'tell application "iTerm" to create window with default profile' \
  -e "tell application \"iTerm\" to tell current session of current window to write text \"$BE_CMD\"" \
  >/dev/null 2>&1 || \
/usr/bin/osascript \
  -e 'tell application "iTerm2" to activate' \
  -e 'tell application "iTerm2" to create window with default profile' \
  -e "tell application \"iTerm2\" to tell current session of current window to write text \"$BE_CMD\""

/usr/bin/osascript \
  -e 'tell application "iTerm" to activate' \
  -e 'tell application "iTerm" to create window with default profile' \
  -e "tell application \"iTerm\" to tell current session of current window to write text \"$FE_CMD\"" \
  >/dev/null 2>&1 || \
/usr/bin/osascript \
  -e 'tell application "iTerm2" to activate' \
  -e 'tell application "iTerm2" to create window with default profile' \
  -e "tell application \"iTerm2\" to tell current session of current window to write text \"$FE_CMD\""

echo 'Opened iTerm windows: Emulators, Backend, Frontend.'
