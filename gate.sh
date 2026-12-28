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
#   name      names the folder of temporary files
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

# Everything but the formatting takes no notice of the rest, so it all runs at once.
# Each step's words are kept and shown in its turn.
kept=$(mktemp -d "${TMPDIR:-/tmp}/$name-gate.XXXXXX")
trap 'rm -rf "$kept"' EXIT
profile="$kept/cover.out"
go vet ./... > "$kept/vet" 2>&1 & vet=$!
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./... > "$kept/arm" 2>&1 & arm=$!
go run honnef.co/go/tools/cmd/staticcheck@latest ./... > "$kept/static" 2>&1 & static=$!
go test -count=1 ./... > "$kept/tests" 2>&1 & tests=$!
go test -count=1 -coverprofile="$profile" "${floored[@]}" > "$kept/cover" 2>&1 & cover=$!

failed=''
ended() { # title, words kept, process
    local code=0
    wait "$3" || code=$?
    step "$1"
    if [ "$2" != cover ] || [ "$code" -ne 0 ]; then cat "$kept/$2"; fi
    [ "$code" -eq 0 ] || failed="$failed$1; "
}
ended 'go vet (this machine)' vet "$vet"
ended 'go vet (linux/arm64, the tablet)' arm "$arm"
ended 'staticcheck' static "$static"
ended 'tests' tests "$tests"
ended "coverage floor ($floor%) on ${floored[*]}" cover "$cover"
[ -z "$failed" ] || fail "${failed%; }"
report=$(go tool cover -func="$profile")
total=$(printf '%s\n' "$report" | awk '/^total:/ { sub(/%$/, "", $NF); print $NF }')
# A few statements untested in a large app still round to 100.0, so the record is asked for each that
# never ran: its lines end in how many statements a part has and how often it ran.
short=$(grep -E '[[:space:]][1-9][0-9]*[[:space:]]0$' "$profile" || true)
if [ -n "$short" ] || awk -v t="$total" -v f="$floor" 'BEGIN { exit !(t < f) }'; then
    printf '%s\n' "$short" | sed 's/^/  /'
    fail "coverage is below $floor% ($total% in all)"
fi
echo "coverage $total%"
echo 'PASS'
