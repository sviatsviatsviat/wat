#!/usr/bin/env bash
# Checks that the tools scripts/check.sh and the contribution workflow need are
# installed. It only reports and installs no tool; the jscpd probe may fill
# pnpm's dlx cache, as the first run of check.sh does.
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."

failed=0

ok() {
    printf 'ok       %s\n' "$*"
}

fail() {
    printf 'MISSING  %s\n' "$*" >&2
    failed=1
}

# have reports whether a command is on PATH and prints a failure line with the
# reason it is needed when it is not.
have() {
    local name=$1 reason=$2
    if command -v "$name" >/dev/null 2>&1; then
        return 0
    fi
    fail "$name: $reason"
    return 1
}

# version_at_least succeeds when version $1 is not older than version $2.
version_at_least() {
    [[ $(printf '%s\n%s\n' "$1" "$2" | sort -V | head -n 1) == "$2" ]]
}

check_go() {
    have go 'builds and tests the module' || return 0
    local want have_version
    want=$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' go.mod)
    # GOTOOLCHAIN=local and a directory outside the module keep go from
    # downloading the toolchain go.mod asks for, so the installed one is read.
    if ! have_version=$(cd / && GOTOOLCHAIN=local go env GOVERSION); then
        fail 'go: cannot read the installed version'
        return 0
    fi
    have_version=${have_version#go}
    if version_at_least "$have_version" "$want"; then
        ok "go $have_version (go.mod needs $want)"
    else
        fail "go $have_version is older than $want required by go.mod"
    fi
}

check_golangci_lint() {
    have golangci-lint 'runs the lint step' || return 0
    local want have_version
    # The CI workflow owns the pin, so the script cannot drift from it.
    want=$(sed -n 's/.*golangci-lint@v\([0-9][0-9.]*\).*/\1/p' .github/workflows/ci.yml | head -n 1)
    have_version=$(golangci-lint version 2>&1 | sed -n 's/.*version \(v\)\{0,1\}\([0-9][0-9.]*\).*/\2/p' | head -n 1)
    if [[ -z $want ]]; then
        fail 'golangci-lint: no pinned version found in .github/workflows/ci.yml'
    elif [[ $have_version == "$want" ]]; then
        ok "golangci-lint $have_version"
    else
        fail "golangci-lint is ${have_version:-of unknown version}, pinned to $want: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$want"
    fi
}

check_command() {
    local name=$1 reason=$2
    if have "$name" "$reason"; then
        ok "$name"
    fi
}

check_go
check_golangci_lint
check_jscpd() {
    command -v pnpm >/dev/null 2>&1 || return 0
    local want output
    # check.sh owns the pin, so the script cannot drift from it.
    want=$(sed -n 's/.*jscpd@\([0-9][0-9.]*\).*/\1/p' scripts/check.sh | head -n 1)
    if [[ -z $want ]]; then
        fail 'jscpd: no pinned version found in scripts/check.sh'
    elif output=$(pnpm dlx "jscpd@$want" --version 2>&1); then
        ok "jscpd $want"
    else
        fail "jscpd $want cannot be run through pnpm dlx:"
        printf '%s\n' "$output" >&2
    fi
}

check_command node 'runs jscpd through pnpm'
check_command pnpm 'fetches and runs jscpd'
check_jscpd
check_command serena 'serves code lookups to the reviewer subagent'
check_command git 'branches and commits'
check_command gh 'opens pull requests'
check_command rg 'audits the CI pins'
check_command changelog 'edits CHANGELOG.md'
check_command adr 'writes and reads the decision records'

if [[ -f go.mod ]] && command -v go >/dev/null 2>&1; then
    # GOPROXY=off makes a module missing from the cache fail instead of being
    # downloaded.
    if GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly go list -deps ./... >/dev/null 2>&1; then
        ok 'go modules are downloaded'
    else
        fail 'go modules are not downloaded: go mod download'
    fi
fi

if ((failed)); then
    exit 1
fi
