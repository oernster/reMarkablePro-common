#!/usr/bin/env bash
# The gate for this module on Linux and macOS: gate.sh beside it, which every
# reMarkablePro repository runs. Exit code 0 means every step passed.
here=$(cd "$(dirname "$0")" && pwd)
exec "$here/gate.sh" "$here" remarkablepro-common . -- ./domain/... ./application/...
