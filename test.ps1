# The gate for this module: gate.ps1 beside it, which every reMarkablePro
# repository runs. Exit code 0 means every step passed.
& (Join-Path $PSScriptRoot 'gate.ps1') -Root $PSScriptRoot -Format '.' -Floored './domain/...', './application/...' -Name 'remarkablepro-common'
exit $LASTEXITCODE
