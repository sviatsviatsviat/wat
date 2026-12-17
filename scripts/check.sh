#!/usr/bin/env bash
set -euo pipefail

run_quietly() {
    local output status
    if output=$("$@" 2>&1); then
        return 0
    else
        status=$?
        printf '%s failed (exit %d)\n' "$*" "$status" >&2
        if [[ -n $output ]]; then
            printf '%s\n' "$output" >&2
        fi
        return "$status"
    fi
}

check_deadcode() {
    local findings
    # deadcode exits successfully when it finds unreachable functions.
    findings=$(go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test ./...) || return "$?"
    if [[ -n $findings ]]; then
        printf '%s\n' "$findings" >&2
        return 1
    fi
}

build_custom_gcl() {
    local want
    want=$(cksum <.custom-gcl.yml) || return "$?"
    if [[ -x bin/custom-gcl && -f bin/custom-gcl.stamp && $(<bin/custom-gcl.stamp) == "$want" ]]; then
        return 0
    fi
    golangci-lint custom || return "$?"
    printf '%s\n' "$want" >bin/custom-gcl.stamp
}

CDPATH='' cd -- "$(dirname -- "$0")/.."
opinionated_commands=github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd
opinionated_version=v0.1.0

run_quietly go mod tidy -diff
run_quietly go vet ./...
run_quietly go test ./...
run_quietly build_custom_gcl
run_quietly bin/custom-gcl run ./...
run_quietly check_deadcode
run_quietly go run "$opinionated_commands/deadexport@$opinionated_version" .
run_quietly go run "$opinionated_commands/cohesion@$opinionated_version" -min-helpers 2 -min-lines 40 .
run_quietly pnpm dlx jscpd@5.4.3 --config .jscpd.json .
run_quietly ./scripts/build.sh
run_quietly ./wat check
# Keep commentchurn warnings visible on success.
go run "$opinionated_commands/commentchurn@$opinionated_version" .
