#!/usr/bin/env bash
set -euo pipefail

echo "🧅 Building Dr Toke — onion target"
export SITE_TIER=onion
cd apps/web
pnpm build
echo "✅ Onion build complete → apps/web/out"
echo "Deploy: rsync -avz out/ user@vps:/var/www/dr-toke/"
