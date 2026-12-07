#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
project="$(pwd -P)"
if [[ ! -d frontend/node_modules ]]; then
    (cd frontend && npm ci)
fi
(cd frontend && npm run build)
go test -tags gtk3 ./...
mkdir -p bin ../releases
go build -tags gtk3,production -trimpath -ldflags '-s -w' -o bin/splitix .
go build -trimpath -ldflags '-s -w' -o bin/splitix-net-helper ./cmd/splitix-net-helper
bash packaging/package-linux.sh
