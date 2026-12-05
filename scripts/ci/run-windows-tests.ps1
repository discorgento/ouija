# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs the test binaries scripts/ci/build-windows-tests.sh compiled, from the
# repository root: each in its package's folder, as go test runs it, with the
# flags go test passes, as many at once as go test would run. Prints each
# package's output and fails when any binary fails or is missing.
param(
  [Parameter(Mandatory)] [string] $Bin
)
$ErrorActionPreference = 'Stop'

$root = $PWD.Path
# go test puts GOROOT/bin first on PATH for the tests it runs (some of them
# run go itself), and names the variable PATH: Windows calls it Path, and tests
# read it by that exact name. Removed and set again, it takes the new name.
$path = "$(go env GOROOT)\bin;$env:PATH"
[Environment]::SetEnvironmentVariable('Path', $null, 'Process')
[Environment]::SetEnvironmentVariable('PATH', $path, 'Process')

$tests = @(Import-Csv (Join-Path $Bin 'tests.tsv') -Delimiter "`t" -Header Exe, Dir)
if ($tests.Count -eq 0) { throw "no test binaries in $Bin" }

$results = @($tests | ForEach-Object -ThrottleLimit ([Environment]::ProcessorCount) -Parallel {
    $test = $_
    Set-Location (Join-Path $using:root $test.Dir)
    $clock = [Diagnostics.Stopwatch]::StartNew()
    # Quoted: PowerShell splits a bare -test.timeout=10m at the dot and
    # passes the binary only -test.
    $flags = @('-test.paniconexit0', '-test.timeout=10m')
    $out = & (Join-Path $using:Bin $test.Exe) @flags 2>&1 |
      ForEach-Object { "$_" } | Out-String
    [pscustomobject]@{ Dir = $test.Dir; Code = $LASTEXITCODE; Out = $out; Secs = $clock.Elapsed.TotalSeconds }
  })

$failed = @()
foreach ($r in $results | Sort-Object Dir) {
  $line = "{0} {1} ({2:N1}s)" -f $(if ($r.Code -eq 0) { "ok  " } else { "FAIL" }), $r.Dir, $r.Secs
  if ($r.Code -eq 0) {
    "::group::$line"; $r.Out; "::endgroup::"
  } else {
    $failed += $r.Dir
    "::error::$line, exit code $($r.Code)"; $r.Out
  }
}
# The run's summary page, for whoever opens it from the PR: failures first,
# then every package with its time.
if ($env:GITHUB_STEP_SUMMARY) {
  $passed = @($results | Where-Object Code -EQ 0).Count
  $md = @("### Windows tests: $passed of $($tests.Count) packages passed", '', '| | package | time |', '|---|---|---|')
  foreach ($r in $results | Sort-Object @{ Expression = { $_.Code -eq 0 } }, Dir) {
    $mark = if ($r.Code -eq 0) { 'ok' } else { '**FAIL**' }
    $md += "| $mark | ``$($r.Dir)`` | {0:N1}s |" -f $r.Secs
  }
  $md | Add-Content -Path $env:GITHUB_STEP_SUMMARY -Encoding utf8
}

if ($results.Count -ne $tests.Count) { throw "ran $($results.Count) of $($tests.Count) test binaries" }
if ($failed) { throw "failed: $($failed -join ', ')" }
