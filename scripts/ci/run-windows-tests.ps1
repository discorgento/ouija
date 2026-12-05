# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs the test binaries scripts/ci/build-windows-tests.sh compiled, from the
# repository root: each in its package's folder, as go test runs it, with the
# flags go test passes, as many at once as go test would run.
#
# It also proves every test ran: it asks each binary which tests it holds
# (-test.list), runs it verbose (-test.v) and fails when a listed test did not
# run or was skipped, as well as when any binary fails or is missing. The run's summary page
# shows, per package, how many tests ran, passed and were skipped, and each
# skipped test with the reason its code gives.
param(
  [Parameter(Mandatory)] [string] $Bin
)
$ErrorActionPreference = 'Stop'

$root = $PWD.Path
# go test puts GOROOT/bin first on PATH for the tests it runs; some of them
# run go itself.
$env:PATH = "$(go env GOROOT)\bin;$env:PATH"

$tests = @(Import-Csv (Join-Path $Bin 'tests.tsv') -Delimiter "`t" -Header Exe, Dir)
if ($tests.Count -eq 0) { throw "no test binaries in $Bin" }

$results = @($tests | ForEach-Object -ThrottleLimit ([Environment]::ProcessorCount) -Parallel {
    $test = $_
    $exe = Join-Path $using:Bin $test.Exe
    Set-Location (Join-Path $using:root $test.Dir)

    # The tests this binary holds: Test and Fuzz functions (a fuzz target runs
    # its seed corpus as a test). Quoted: PowerShell splits a bare -test.x=y
    # at the dot and passes the binary only -test.
    $listed = @(& $exe '-test.list' '.*' 2>&1 | ForEach-Object { "$_" } |
        Where-Object { $_ -match '^(Test|Fuzz)\w*$' })

    $clock = [Diagnostics.Stopwatch]::StartNew()
    $flags = @('-test.paniconexit0', '-test.timeout=10m', '-test.v')
    $lines = @(& $exe @flags 2>&1 | ForEach-Object { "$_" })
    $code = $LASTEXITCODE
    $secs = $clock.Elapsed.TotalSeconds

    # Top-level tests only: subtests are indented, and named Parent/child.
    # With -test.v a test's log lines, its t.Skip reason among them, come
    # before its --- SKIP line, under the last === RUN/CONT/NAME header: the
    # reason is the last log line of that test.
    $ran = @{}; $lastLog = @{}; $current = $null
    $passed = 0; $failedTests = 0; $skips = @()
    foreach ($l in $lines) {
      if ($l -match '^=== (RUN|CONT|NAME|PAUSE)\s+(\S+)$') {
        $current = $Matches[2]
        if ($Matches[1] -eq 'RUN' -and $current -notmatch '/') { $ran[$current] = $true }
      }
      elseif ($current -and $l -match '^\s+\S+\.go:\d+: (.*)$') { $lastLog[$current] = $Matches[1] }
      elseif ($l -match '^--- PASS: ') { $passed++ }
      elseif ($l -match '^--- FAIL: ') { $failedTests++ }
      elseif ($l -match '^\s*--- SKIP: (\S+)') {
        $skips += [pscustomobject]@{ Name = $Matches[1]; Reason = [string]$lastLog[$Matches[1]] }
      }
    }
    $missing = @($listed | Where-Object { -not $ran.ContainsKey($_) })

    [pscustomobject]@{
      Dir = $test.Dir; Code = $code; Out = ($lines -join "`n"); Secs = $secs
      Listed = $listed.Count; Ran = $ran.Count; Passed = $passed
      FailedTests = $failedTests; Skips = $skips; Missing = $missing
    }
  })

$failed = @()
foreach ($r in $results | Sort-Object Dir) {
  $ok = $r.Code -eq 0 -and $r.Missing.Count -eq 0 -and $r.Skips.Count -eq 0
  $line = "{0} {1} ({2:N1}s): {3} of {4} tests ran, {5} passed, {6} skipped" -f `
    $(if ($ok) { "ok  " } else { "FAIL" }), $r.Dir, $r.Secs, $r.Ran, $r.Listed, $r.Passed, $r.Skips.Count
  if ($ok) {
    "::group::$line"; $r.Out; "::endgroup::"
  } else {
    $failed += $r.Dir
    "::error::$line, exit code $($r.Code)"
    if ($r.Missing.Count) { "::error::$($r.Dir): listed but never ran: $($r.Missing -join ', ')" }
    foreach ($s in $r.Skips) { "::error::$($r.Dir): $($s.Name) was skipped ($($s.Reason)): a skipped test proves nothing; build it only where it can run" }
    $r.Out
  }
}

# The run's summary page, for whoever opens it from the PR: failures first,
# then every package with its counts and time, then every skipped test.
if ($env:GITHUB_STEP_SUMMARY) {
  $okCount = @($results | Where-Object { $_.Code -eq 0 -and $_.Missing.Count -eq 0 -and $_.Skips.Count -eq 0 }).Count
  $sum = { param($p) ($results | Measure-Object -Property $p -Sum).Sum }
  $md = @(
    "### Windows tests: $okCount of $($tests.Count) packages passed",
    '',
    "$(& $sum Ran) of $(& $sum Listed) tests ran: $(& $sum Passed) passed, $(@($results.Skips).Count) skipped, $(& $sum FailedTests) failed.",
    '',
    '| | package | ran / listed | passed | skipped | time |',
    '|---|---|---|---|---|---|'
  )
  foreach ($r in $results | Sort-Object @{ Expression = { $_.Code -eq 0 -and $_.Missing.Count -eq 0 -and $_.Skips.Count -eq 0 } }, Dir) {
    $mark = if ($r.Code -eq 0 -and $r.Missing.Count -eq 0) { 'ok' } else { '**FAIL**' }
    $md += "| $mark | ``$($r.Dir)`` | $($r.Ran) / $($r.Listed) | $($r.Passed) | $($r.Skips.Count) | {0:N1}s |" -f $r.Secs
  }
  $skipped = @($results | Sort-Object Dir | ForEach-Object { $d = $_.Dir; $_.Skips | ForEach-Object { "| ``$d`` | $($_.Name) | $($_.Reason -replace '\|', '\|') |" } })
  if ($skipped.Count) {
    $md += @('', '<details open><summary>Skipped tests, which fail the run</summary>', '', '| package | test | reason |', '|---|---|---|') + $skipped + @('', '</details>')
  }
  $md | Add-Content -Path $env:GITHUB_STEP_SUMMARY -Encoding utf8
}

if ($results.Count -ne $tests.Count) { throw "ran $($results.Count) of $($tests.Count) test binaries" }
if ($failed) { throw "failed: $($failed -join ', ')" }
