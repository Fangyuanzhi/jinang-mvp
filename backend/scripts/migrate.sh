#!/usr/bin/env bash
# Auto-migrate models. Run once before first start.
set -euo pipefail
cd "$(dirname "$0")/.."
go run ./cmd/migrate
