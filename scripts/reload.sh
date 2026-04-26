#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

source .env 2>/dev/null || true

go build -o go_developer_portfolio ./cmd/server/
pkill -f "./go_developer_portfolio" 2>/dev/null || true
sleep 0.3
nohup ./go_developer_portfolio > logs/server.log 2>&1 &
echo "reloaded on port ${PORT:-9201}"
