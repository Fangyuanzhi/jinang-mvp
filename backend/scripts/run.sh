#!/usr/bin/env bash
# Run backend locally.
set -euo pipefail
cd "$(dirname "$0")/.."
go mod tidy
go run ./cmd/server
