#!/usr/bin/env bash
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
go mod tidy -diff
go vet ./...
go test ./...
golangci-lint run ./...

# deadcode exits successfully when it finds unreachable functions.
deadcode_findings=$(go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test ./...)
if [[ -n $deadcode_findings ]]; then
    printf '%s\n' "$deadcode_findings" >&2
    exit 1
fi

exec ./scripts/build.sh
