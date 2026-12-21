#!/usr/bin/env bash
# Builds a reMarkablePro app's AppLoad folder in <root>/build/<name> on Linux
# and macOS, as each app's build.sh asks; the same steps as build-app.ps1:
# the repository's gate first (nothing is built if it fails), then the
# linux/arm64 binary (which embeds VERSION itself), the icon its cmd/genicon
# scales from the app's logo and its manifest with the version added.
#
#   build-app.sh <root> <name>
#
#   root   the app's repository
#   name   the app's folder, its binary and its cmd/<name> package
set -euo pipefail

root=$1
name=$2
cd "$root"

"$root/test.sh" || { echo 'The gate failed; nothing was built.'; exit 1; }

version=$(tr -d '[:space:]' < VERSION)
out="$root/build/$name"
rm -rf "$out"
mkdir -p "$out"

echo "== building $name $version for linux/arm64"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$out/$name" "./cmd/$name"

echo '== drawing the icon'
go run ./cmd/genicon "$out/icon.png"

echo '== writing the manifest'
# The manifest is one flat object, one key to a line; the version goes in as
# its last key, as build-app.ps1 writes it.
awk -v v="$version" '
    { line[NR] = $0 }
    END {
        last = NR; while (last > 0 && line[last] !~ /^[[:space:]]*}[[:space:]]*$/) last--
        for (i = 1; i < last - 1; i++) print line[i]
        print line[last - 1] ","
        print "  \"version\": \"" v "\""
        print "}"
    }' appload/external.manifest.json > "$out/external.manifest.json"

ls -l "$out"
echo "Built $name $version in $out"
