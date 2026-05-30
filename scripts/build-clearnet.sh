#!/usr/bin/env bash
set -euo pipefail

echo "🌿 Building Dr Toke — clearnet target"
export SITE_TIER=clearnet
cd apps/web
pnpm build
echo "✅ Clearnet build complete → apps/web/out"
