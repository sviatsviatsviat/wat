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
    # deadcode exits successfully when it finds unreachable functions. It runs
    # in the module directory given, "." for the root module.
    findings=$(cd -- "$1" && go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test ./...) || return "$?"
    if [[ -n $findings ]]; then
        printf '%s\n' "$findings" >&2
        return 1
    fi
}

# build_custom_gcl builds bin/custom-gcl, the golangci-lint that includes the
# plugins of tools/lint, unless the build of the same inputs is there.
# Building clones golangci-lint at the version in .custom-gcl.yml.
build_custom_gcl() {
    local want
    want=$({
        cat .custom-gcl.yml
        find tools/lint -type f -print0 | LC_ALL=C sort -z | xargs -0 cat
    } | cksum)
    if [[ -x bin/custom-gcl && -f bin/custom-gcl.stamp && $(<bin/custom-gcl.stamp) == "$want" ]]; then
        return 0
    fi
    golangci-lint custom
    printf '%s\n' "$want" >bin/custom-gcl.stamp
}

# lint_tools lints the tools/lint module, which the root module does not contain.
lint_tools() {
    (cd tools/lint && ../../bin/custom-gcl run ./...)
}

# check_deadexport fails on an exported name that no non-test code uses, or a
# func, const or var that only its own package uses, which deadcode and unused
# let pass.
check_deadexport() {
    go -C tools/lint run ./cmd/deadexport ../.. || return "$?"
    go -C tools/lint run ./cmd/deadexport .
}

# check_cohesion fails on a cohesive unit that is not in a file of its own. The
# two flags are the limits from which a unit needs that file.
check_cohesion() {
    local limits=(-min-helpers 2 -min-lines 40)
    go -C tools/lint run ./cmd/cohesion "${limits[@]}" ../.. || return "$?"
    go -C tools/lint run ./cmd/cohesion "${limits[@]}" .
}

# warn_commentchurn prints the comments that changed since origin/main where
# the code did not. The warnings do not fail the check; an unknown base does.
warn_commentchurn() {
    go -C tools/lint run ./cmd/commentchurn ../..
}

CDPATH='' cd -- "$(dirname -- "$0")/.."
run_quietly go mod tidy -diff
run_quietly go -C tools/lint mod tidy -diff
run_quietly go vet ./...
run_quietly go -C tools/lint vet ./...
run_quietly go test ./...
run_quietly go -C tools/lint test ./...
run_quietly build_custom_gcl
run_quietly bin/custom-gcl run ./...
run_quietly lint_tools
run_quietly check_deadcode .
run_quietly check_deadcode tools/lint
run_quietly check_deadexport
run_quietly check_cohesion
run_quietly pnpm dlx jscpd@5.4.3 --config .jscpd.json .
run_quietly ./scripts/build.sh
run_quietly ./wat check
# Not run_quietly, which would discard the warnings.
warn_commentchurn
