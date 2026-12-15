#requires -Version 7.0
[CmdletBinding()]
param([switch]$NoInstaller)
$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$env:Path = "C:\temp\viralmind-tools\gobin;C:\temp\viralmind-tools\go\bin;C:\Program Files (x86)\NSIS;" + $env:Path
Push-Location $repo
try {
  Push-Location (Join-Path $repo "frontend")
  try { & npm run build; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } } finally { Pop-Location }
  $argsList = @("build", "-platform", "windows/amd64", "-s", "-clean", "-webview2", "embed")
  if (-not $NoInstaller) { $argsList += @("-nsis", "-installscope", "user") }
  & wails @argsList
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  Write-Host "ViralMind build PASSED"
} finally { Pop-Location }
