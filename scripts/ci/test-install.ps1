# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests scripts/install.ps1 end to end, against the latest published release,
# in PowerShell 7 and in the Windows PowerShell 5.1 that Windows ships:
# download, checksum, provenance, install, `ouija version`; then the pin
# ouija's updater reads (internal/update): a version asked for by number is
# pinned, and installing the latest lets go of it. Any release that exists
# does for the number. Run by installers.yml on Windows, and by hand the same
# way: pwsh -File scripts/ci/test-install.ps1
$ErrorActionPreference = 'Stop'

Set-Location (Join-Path $PSScriptRoot '..\..')
$installer = (Resolve-Path 'scripts\install.ps1').Path
$base = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }

foreach ($ps in 'pwsh', 'powershell') {
  $dir = Join-Path $base "ouija-install-$ps"
  $pin = Join-Path $base "ouija-pin-$ps"
  Remove-Item -Recurse -Force $dir, $pin -ErrorAction SilentlyContinue

  "→ $ps`: install the latest release"
  & $ps -NoProfile -ExecutionPolicy Bypass -File $installer -InstallDir $dir -NoPath -RequireProvenance
  if ($LASTEXITCODE -ne 0) { throw "$ps could not install the latest release" }
  & (Join-Path $dir 'ouija.exe') version
  if ($LASTEXITCODE -ne 0) { throw "the ouija $ps installed does not run" }

  "→ $ps`: a version asked for by number is pinned"
  & $ps -NoProfile -ExecutionPolicy Bypass -File $installer -Version 0.9.1 -InstallDir $pin -NoPath -RequireProvenance
  if ($LASTEXITCODE -ne 0) { throw "$ps could not install 0.9.1" }
  $got = (Get-Content (Join-Path $pin '.ouija-pin') -Raw).Trim()
  if ($got -ne 'v0.9.1') { throw "$ps pinned '$got', want v0.9.1" }

  "→ $ps`: installing the latest lets go of the pin"
  & $ps -NoProfile -ExecutionPolicy Bypass -File $installer -InstallDir $pin -NoPath -RequireProvenance
  if ($LASTEXITCODE -ne 0) { throw "$ps could not install the latest release" }
  if (Test-Path (Join-Path $pin '.ouija-pin')) { throw "$ps left the pin after installing the latest" }
}

'install.ps1: ok'
