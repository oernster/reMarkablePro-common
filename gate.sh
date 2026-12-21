#!/usr/bin/env bash
# The gate every reMarkablePro repository runs, from its own test.sh, on Linux
# and macOS: the same steps as gate.ps1 (formatting, vet on this machine and
# on the tablet's target, staticcheck, the whole suite and the coverage
# floor). Exit code 0 means every step passed; a repository's build.sh runs
# its test.sh first and stops on a failure.
#
#   gate.sh <root> <name> <format folders> -- <floored packages>
#
#   root      the repository to check
#   name      names the temporary coverage file
#   format    the folders gofmt checks, relative to root
#   floored   the packages held at the floor, relative to root
set -euo pipefail

root=$1
name=$2
shift 2
format=()
while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do format+=("$1"); shift; done
[ "$#" -gt 0 ] && shift
floored=("$@")
cd "$root"

# Layers held at 100%: the ones a machine can exercise with no network, no
# device and no clock (each repository's TESTING.md explains the others).
floor=100.0

step() { echo "== $1"; }
fail() { echo "FAIL: $1"; exit 1; }

step 'gofmt'
unformatted=$(gofmt -l "${format[@]}")
[ -z "$unformatted" ] || fail "not gofmt-clean: $unformatted"

step 'go vet (this machine)'
go vet ./... || fail 'go vet'

step 'go vet (linux/arm64, the tablet)'
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./... || fail 'go vet linux/arm64'

step 'staticcheck'
go run honnef.co/go/tools/cmd/staticcheck@latest ./... || fail 'staticcheck'

step 'tests'
go test -count=1 ./... || fail 'tests'

step "coverage floor ($floor%) on ${floored[*]}"
profile=$(mktemp "${TMPDIR:-/tmp}/$name.cov.XXXXXX")
trap 'rm -f "$profile"' EXIT
go test -count=1 -coverprofile="$profile" "${floored[@]}" > /dev/null || fail 'coverage run'
report=$(go tool cover -func="$profile")
total=$(printf '%s\n' "$report" | awk '/^total:/ { sub(/%$/, "", $NF); print $NF }')
if awk -v t="$total" -v f="$floor" 'BEGIN { exit !(t < f) }'; then
    printf '%s\n' "$report" | grep -v '^total:' | grep -v '[[:space:]]100\.0%$' | sed 's/^/  /'
    fail "coverage $total% is below $floor%"
fi
echo "coverage $total%"
echo 'PASS'
