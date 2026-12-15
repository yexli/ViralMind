#requires -Version 7.0
[CmdletBinding()]
param()
$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$env:Path = "C:\temp\viralmind-tools\gobin;C:\temp\viralmind-tools\go\bin;C:\Program Files (x86)\NSIS;" + $env:Path
Push-Location $repo
try {
  & go test ./...
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  Push-Location (Join-Path $repo "frontend")
  try {
    & npm run typecheck
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & npm test
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & npm run build
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  } finally { Pop-Location }
  Write-Host "ViralMind verification PASSED"
} finally { Pop-Location }
