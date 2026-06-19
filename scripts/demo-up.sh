#!/usr/bin/env bash
# One-shot local demo launcher for Dr Toke.
# Prereq: Docker daemon running  ->  sudo systemctl start docker
#
# Brings up Postgres + MinIO, runs the Go API (auto-migrates + seeds brands/
# states/roa/aggregators), builds the frontend as a static export with the API
# URL baked in, and serves it. We serve the PRODUCTION build (not `next dev`)
# because the static export is what carries the full Tailwind CSS + working
# product images.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$(pwd)"
API_URL="http://localhost:8080"

echo "[1/5] Starting Postgres + MinIO (docker compose)…"
docker compose up -d postgres minio
for _ in $(seq 1 60); do
  docker compose exec -T postgres pg_isready -U drtoke >/dev/null 2>&1 && break
  sleep 1
done
echo "      databases ready"

echo "[2/5] Starting API on :8080 (migrations + seed run automatically)…"
cd "$ROOT/apps/api"
set -a; source ./.env; set +a
if ! curl -sf "$API_URL/healthz" >/dev/null 2>&1; then
  nohup go run ./cmd/server > /tmp/drtoke-api.log 2>&1 &
  for _ in $(seq 1 90); do curl -sf "$API_URL/healthz" >/dev/null 2>&1 && break; sleep 1; done
fi
echo "      api up"

echo "[3/5] (optional) Triggering real scrapes to enrich the catalogue…"
for src in boheco indie-extracts the-trost india-hemp-organics; do
  curl -s -XPOST "$API_URL/admin/scrape/trigger" \
    -H "Authorization: Bearer ${ADMIN_KEY:-demo-admin-key}" \
    -H 'Content-Type: application/json' -d "{\"source\":\"$src\",\"type\":\"full\"}" >/dev/null \
    && echo "      queued $src" || true
done

echo "[4/5] Building static frontend (full Tailwind CSS, API URL baked in)…"
cd "$ROOT/apps/web"
NEXT_PUBLIC_API_URL="$API_URL" SITE_TIER=clearnet pnpm build >/tmp/drtoke-web-build.log 2>&1
echo "      built -> apps/web/out"

echo "[5/5] Serving the site on :3001…"
# free the port if something's already there
PIDS=$(lsof -ti tcp:3001 2>/dev/null || true); [ -n "$PIDS" ] && kill $PIDS 2>/dev/null || true
cd "$ROOT/apps/web/out"
nohup python3 -m http.server 3001 --bind 0.0.0.0 > /tmp/drtoke-static.log 2>&1 &

cat <<EOF

================================================================
  Dr Toke is live.

  Website      ->  http://localhost:3001
  API sample   ->  http://localhost:8080/api/brands
  Dashboard    ->  http://localhost:8080/dashboard   (key: ${ADMIN_KEY:-demo-admin-key})

  Logs: /tmp/drtoke-api.log  /tmp/drtoke-static.log  /tmp/drtoke-web-build.log
================================================================
EOF
