# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Tests, for Windows Terminal, that ouija never shows a box where an icon should be,
# and that `ouija font install` makes the icons show. ouija cannot see what
# Windows Terminal draws, so it keeps the plain symbols until the installer has
# set the font and turned OUIJA_ICONS=nerd on in the user environment.
#
# Two parts. The first always runs: the state the installer leaves (the font and
# its registry entry, the profile fragment, OUIJA_ICONS for the user), what
# `ouija doctor` says before and after, and that ouija font remove undoes it all. The
# second draws: Windows Terminal in the corner of the screen, with shots of an ouija
# with projects, tabs and a split, each compared with another taken in the same
# terminal (see test-icons.sh for the names). It needs a desktop that can be
# photographed and a Windows Terminal that starts, so a probe tries both first and
# the part runs only if they work: the job says so in its log, never in silence.
# Run by screen.yml on windows-latest, and by hand:
#   pwsh scripts/ci/test-icons.ps1 -Ouija .\ouija.exe
# (it installs a font and a profile fragment for your user: use a spare machine).
param([Parameter(Mandatory)][string]$Ouija)
$ErrorActionPreference = 'Stop'
$Ouija = (Resolve-Path $Ouija).Path
$work = Join-Path ([IO.Path]::GetTempPath()) ("ouija-icons-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
$out = if ($env:SHOTS) { $env:SHOTS } else { Join-Path $work 'shots' }
New-Item -ItemType Directory -Force -Path $out | Out-Null
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms

function Fail($msg) {
  Write-Host "::error::$msg"
  Write-Host "pictures kept in $out"
  exit 1
}

# What the windows show: two projects, with a pinned tab and one split in two, so that
# most icons are on screen; and the font offered already, so that no box covers them.
# ouija keeps its state in .local\state\ouija of the home folder on every system.
$state = Join-Path $env:USERPROFILE '.local\state\ouija'
New-Item -ItemType Directory -Force -Path $state | Out-Null
$shop = Join-Path $work 'shop'; $src = Join-Path $shop 'src'; $site = Join-Path $work 'site'
New-Item -ItemType Directory -Force -Path $src, $site | Out-Null
$board = @{ version = 1; iconsAsked = $true; projects = @(
    @{ name = 'shop'; pinned = $true; tabs = @(
        @{ name = 'cart'; pinned = $true; folders = @($shop, $src); note = 'check the totals' },
        @{ name = 'search'; folders = @($shop) }) },
    @{ name = 'site'; tabs = @(@{ name = 'home'; folders = @($site) }) }) } | ConvertTo-Json -Depth 8
function Set-Board { $board | Set-Content -Path (Join-Path $state 'workspace.json') -Encoding ascii }
Set-Board
$env:OUIJA_NO_ANIMATION = '1'


# The state of the machine, read without any picture.
function Doctor-Icons {
  $line = (& $Ouija doctor 2>&1 | Out-String) -split "`n" | Where-Object { $_ -match ' icons ' } | Select-Object -First 1
  return "$line".Trim()
}
# Want-Icons: ouija looks at when the Windows Terminal that is running started, so one is
# started for it where none is. Where it does not start here, the icons cannot be expected.
function Want-Icons($text) {
  $mine = $visual -and -not (Get-Process -Name WindowsTerminal -ErrorAction SilentlyContinue)
  if ($mine) { $was = $env:OUIJA_ICONS; Open-Win 'plain'; Start-Sleep -Seconds 6; if ($was) { $env:OUIJA_ICONS = $was } else { Remove-Item Env:OUIJA_ICONS -ErrorAction SilentlyContinue } }
  $got = Doctor-Icons
  if ($mine) { Shut }
  if (-not $visual -and $text -like 'Nerd*') { Write-Host "::warning::no Windows Terminal runs here, so '$text' cannot be tested (doctor: $got)"; return }
  Write-Host "  doctor: $got"
  if ($got -notlike "*$text*") { Fail "ouija doctor says '$got', want '$text'" }
}
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public static class Win {
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
}
"@
# Grab: a picture of the screen from x, y.
function Grab($name, $x, $y, $w = 560, $h = 300) {
  $bmp = New-Object System.Drawing.Bitmap $w, $h
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen($x, $y, 0, 0, $bmp.Size)
  $bmp.Save((Join-Path $out "$name.png"))
  $g.Dispose(); $bmp.Dispose()
}
# Probe-Shot: the corner of the screen, to see that the desktop can be photographed.
function Probe-Shot($name) { Start-Sleep -Seconds 2; Grab $name 0 0 }
# Shot: the window of Windows Terminal, wherever it opened, below its tab bar and off its
# borders and scroll bar: all the board. Its size follows the font.
function Shot($name) {
  Start-Sleep -Seconds 10
  $h = Get-Process -Name WindowsTerminal -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
  if (-not $h) { Fail 'Windows Terminal has no window to take a picture of' }
  $r = New-Object Win+RECT
  [void][Win]::GetWindowRect($h.MainWindowHandle, [ref]$r)
  Write-Host "  window at $($r.Left),$($r.Top) to $($r.Right),$($r.Bottom)"
  Grab $name ($r.Left + 10) ($r.Top + 50) ($r.Right - $r.Left - 40) ($r.Bottom - $r.Top - 62)
}

# The probe: can the desktop be photographed (a picture that is not one colour), and
# does Windows Terminal start?
$visual = $false
$wt = $null
try {
  Probe-Shot 'probe'
  $img = [System.Drawing.Bitmap]::FromFile((Join-Path $out 'probe.png'))
  $first = $img.GetPixel(0, 0); $moves = $false
  for ($i = 0; $i -lt $img.Width -and -not $moves; $i += 7) { for ($j = 0; $j -lt $img.Height; $j += 7) { if ($img.GetPixel($i, $j).ToArgb() -ne $first.ToArgb()) { $moves = $true; break } } }
  $img.Dispose()
  Write-Host '-> Windows Terminal'
  gh release download -R microsoft/terminal --pattern 'Microsoft.WindowsTerminal_*_x64.zip' --dir $work
  $zip = Get-ChildItem $work -Filter 'Microsoft.WindowsTerminal_*_x64.zip' | Select-Object -First 1
  Expand-Archive $zip.FullName -DestinationPath $work -Force
  $wt = Get-ChildItem $work -Recurse -Filter WindowsTerminal.exe | Select-Object -First 1
  # Not portable (no .portable file): a portable Windows Terminal does not read the profile
  # fragments, which are how the installer sets the font, so it would test nothing real.
  $visual = $moves -and [bool]$wt
} catch { Write-Host "probe: $_" }
if ($visual) {
  Write-Host 'the desktop can be photographed and Windows Terminal starts here: the pictures part runs'
} else {
  Write-Host '::warning::the desktop cannot be photographed here, or Windows Terminal does not start: only the state of the install is tested, not what Windows Terminal draws'
}

$script:proc = $null
function Open-Win($iconsValue) {
  Set-Board
  if ($null -eq $iconsValue) { Remove-Item Env:OUIJA_ICONS -ErrorAction SilentlyContinue } else { $env:OUIJA_ICONS = $iconsValue }
  $script:proc = Start-Process -FilePath $wt.FullName -PassThru -ArgumentList @('--pos', '0,0', '--size', '90,28', '--', $Ouija)
}
# A window in which ouija does not look at the font of Windows Terminal: no WT_SESSION, so
# it draws the icons it is told to, which is what a box looks like where the font has none.
# The windows of the other shots keep it and show what ouija does by itself.
function Open-Forced($iconsValue) {
  Set-Board
  $cmd = Join-Path $work 'forced.cmd'
  "@echo off`r`nset WT_SESSION=`r`nset OUIJA_ICONS=$iconsValue`r`n`"$Ouija`"`r`n" | Set-Content -Path $cmd -Encoding ascii
  $script:proc = Start-Process -FilePath $wt.FullName -PassThru -ArgumentList @('--pos', '0,0', '--size', '90,28', '--', $cmd)
}
function Shut {
  Get-Process -Name WindowsTerminal, OpenConsole, ouija -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 2
}

# Apart: how many pixels differ by more than a little between two pictures, in what both
# have: another font makes a window of another size (see Same).
function Apart($a, $b) {
  $x = [System.Drawing.Bitmap]::FromFile((Join-Path $out "$a.png"))
  $y = [System.Drawing.Bitmap]::FromFile((Join-Path $out "$b.png"))
  $w = [math]::Min($x.Width, $y.Width); $h = [math]::Min($x.Height, $y.Height)
  $script:sameSize = $x.Width -eq $y.Width -and $x.Height -eq $y.Height
  $n = 0
  for ($i = 0; $i -lt $w; $i++) {
    for ($j = 0; $j -lt $h; $j++) {
      $p = $x.GetPixel($i, $j); $q = $y.GetPixel($i, $j)
      if ([math]::Abs($p.R - $q.R) + [math]::Abs($p.G - $q.G) + [math]::Abs($p.B - $q.B) -gt 90) { $n++ }
    }
  }
  $x.Dispose(); $y.Dispose()
  return $n
}
# A comparison that fails is written down and the test goes on, so that one run
# shows every picture that is wrong; the test still ends with an error (see the end).
$script:wrong = 0
function Wrong($msg) {
  Write-Host "::error::$msg"
  $script:wrong++
}
function Same($a, $b, $why) {
  $n = Apart $a $b
  Write-Host "  $a vs ${b}: $n pixels apart (want few)"
  if (-not $script:sameSize) { Wrong "$why ($a and $b are of another size)" }
  if ($n -gt 50) { Wrong "$why ($a differs from $b by $n pixels)" }
}
function Differ($a, $b, $why) {
  $n = Apart $a $b
  Write-Host "  $a vs ${b}: $n pixels apart (want many)"
  if ($n -le 50) { Wrong "$why ($a and $b look the same: $n pixels apart)" }
}

$env:WT_SESSION = [guid]::NewGuid().ToString()   # what makes ouija take this for Windows Terminal
Remove-Item Env:OUIJA_ICONS -ErrorAction SilentlyContinue
[Environment]::SetEnvironmentVariable('OUIJA_ICONS', $null, 'User')

Write-Host '-> before the font'
Want-Icons 'plain symbols'
if ($visual) {
  # The first start of a Windows Terminal makes its settings and its window comes out
  # elsewhere: one start and stop first, so that every shot is of the same place.
  Open-Win 'plain'; Start-Sleep -Seconds 10; Shut
  Open-Forced 'always'; Shot 'boxes'; Shut
  Open-Win 'plain'; Shot 'plain';  Shut
  Open-Win $null;   Shot 'before'; Shut
}

Write-Host '-> ouija font install, with Windows Terminal open'
if ($visual) { Open-Win 'plain'; Start-Sleep -Seconds 6; Remove-Item Env:OUIJA_ICONS -ErrorAction SilentlyContinue }
& $Ouija font install
if ($LASTEXITCODE -ne 0) { Fail "ouija font install ended with $LASTEXITCODE" }
$fonts = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows\Fonts'
if (-not (Test-Path (Join-Path $fonts 'HackNerdFontMono-Regular.ttf'))) { Fail "the font is not in $fonts" }
$reg = Get-ItemProperty 'HKCU:\Software\Microsoft\Windows NT\CurrentVersion\Fonts'
if (-not ($reg.PSObject.Properties.Name | Where-Object { $_ -like '*Hack*' })) { Fail 'the font is not registered for the user' }
$frag = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows Terminal\Fragments\ouija\ouija.json'
if (-not (Test-Path $frag)) { Fail "no profile fragment at $frag" }
$json = Get-Content $frag -Raw | ConvertFrom-Json
if (-not ($json.profiles | Where-Object { $_.font.face -like '*Hack*' })) { Fail 'the fragment does not set the Hack font on any profile' }
# Not every Windows Terminal reads the fragment (the one of a zip does not), so the
# installer sets the font in settings.json too.
$settings = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows Terminal\settings.json'
if (-not (Test-Path $settings) -or -not ((Get-Content $settings -Raw) -match 'Hack Nerd Font Mono[^/]*/\* ouija \*/')) { Fail "the installer did not set the font in $settings" }
$set = [Environment]::GetEnvironmentVariable('OUIJA_ICONS', 'User')
if ($set -ne 'nerd') { Fail "the installer did not turn OUIJA_ICONS=nerd on for the user (it is '$set')" }
$env:OUIJA_ICONS = $set   # what a terminal opened from now on gets: the user environment, which the line above read from the registry
if ($visual) {
  # The one that was open during the install may not have the font: a new window is of the
  # same process, so it keeps the plain symbols until every window is closed.
  if (-not (Get-Process -Name WindowsTerminal -ErrorAction SilentlyContinue)) { Fail 'the Windows Terminal that was open is gone: the test proves nothing' }
  Want-Icons 'plain symbols'
  Shut
}
Want-Icons 'Nerd Font icons'
if ($visual) {
  Open-Win 'nerd'; Shot 'icons'; Shut
  Open-Win $set;   Shot 'after'; Shut
  # What tells a Windows Terminal that ignores the profile fragment from a font that
  # is not drawn: a control window with the font set in the settings of the user. It
  # only reports; the assertions below decide.
  Write-Host '  diagnosis: what Windows Terminal could read'
  Get-ChildItem (Join-Path $env:LOCALAPPDATA 'Microsoft\Windows Terminal\Fragments') -Recurse -ErrorAction SilentlyContinue | ForEach-Object { Write-Host "    fragment: $($_.FullName)" }
  Write-Host "    fragment content: $((Get-Content $frag -Raw) -replace '\s+', ' ')"
  Write-Host "    Windows Terminal: $($wt.FullName) $($wt.VersionInfo.ProductVersion)"
  $dir = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows Terminal'
  New-Item -ItemType Directory -Force -Path $dir | Out-Null
  $mine = Join-Path $dir 'settings.json'
  $theirs = if (Test-Path $mine) { Get-Content $mine -Raw } else { $null }
  '{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } } } }' | Set-Content -Path $mine -Encoding ascii
  Open-Win 'nerd'; Shot 'control'; Shut
  if ($null -ne $theirs) { Set-Content -Path $mine -Value $theirs -Encoding ascii -NoNewline } else { Remove-Item $mine -ErrorAction SilentlyContinue }
  Write-Host ("    control (font in the user settings) vs boxes: {0} pixels apart" -f (Apart 'control' 'boxes'))
  Write-Host ("    control (font in the user settings) vs icons: {0} pixels apart" -f (Apart 'control' 'icons'))
  Same 'icons' 'control' 'the icons are not drawn as when the font is set by hand: the installer did not make Windows Terminal use the font'
  Same 'after' 'control' 'a window opened after the install does not draw the icons as when the font is set by hand'
  Differ 'boxes' 'plain' 'forcing the icons with the font of Windows Terminal as it was shows no boxes, so the test proves nothing'
  Differ 'icons' 'boxes' 'Windows Terminal draws the icons the same as boxes: the font was not set, or the test proves nothing'
  Differ 'icons' 'plain' 'icons and plain symbols look the same'
  Same 'before' 'plain' 'icons were drawn before the font was there: boxes for the user'
  Same 'after' 'icons' 'a window opened after the install does not draw the icons'
}

# A console that Windows hands over to Windows Terminal (PowerShell from the Start menu)
# has none of its variables. The handing over needs an installed Windows Terminal, which
# this machine lacks; a window of it with the variables taken away is the same to ouija,
# which has to know it by the window. In a console that is not of Windows Terminal, the
# same must not be said.
Write-Host '-> Windows Terminal without its variables, as from the Start menu'
function Doctor-Without($open) {
  $said = Join-Path $work 'without.txt'; $done = Join-Path $work 'without.done'
  Remove-Item $said, $done -ErrorAction SilentlyContinue
  $cmd = Join-Path $work 'without.cmd'
  "@echo off`r`nset WT_SESSION=`r`nset WT_PROFILE_ID=`r`nset OUIJA_ICONS=`r`n`"$Ouija`" doctor >`"$said`" 2>&1`r`necho done>`"$done`"`r`n" | Set-Content -Path $cmd -Encoding ascii
  & $open $cmd
  for ($i = 0; $i -lt 60 -and -not (Test-Path $done); $i++) { Start-Sleep -Seconds 1 }
  if (-not (Test-Path $done)) { Fail 'ouija doctor did not end in a window without WT_SESSION' }
  $line = (Get-Content $said -Encoding utf8) | Where-Object { $_ -match ' icons ' } | Select-Object -First 1
  return "$line".Trim()
}
if ($visual) {
  $got = Doctor-Without { param($c) Start-Process -FilePath $wt.FullName -ArgumentList @('--', $c) }
  Shut
  Write-Host "  in Windows Terminal: $got"
  if ($got -notlike '*Nerd Font icons*') { Fail "ouija does not know Windows Terminal without WT_SESSION: doctor says '$got'" }
  $got = Doctor-Without { param($c) Start-Process -FilePath "$env:SystemRoot\System32\conhost.exe" -ArgumentList @('cmd.exe', '/c', $c) }
  Write-Host "  in a console: $got"
  if ($got -notlike '*plain symbols*') { Fail "ouija takes a console for Windows Terminal: doctor says '$got'" }
}

# The user picks another font in Windows Terminal, and every icon is then a box: ouija
# reads the font of the profile and goes back to the plain symbols. The font of the
# installer in settings.json is changed to Consolas, as the settings screen would.
Write-Host '-> the user picks Consolas in Windows Terminal, OUIJA_ICONS=nerd still on'
$installed = Get-Content $settings -Raw
$changed = $installed -replace 'Hack Nerd Font Mono', 'Consolas'
if ($changed -eq $installed) { Fail 'the font of the installer is not in settings.json: the test proves nothing' }
Set-Content -Path $settings -Value $changed -Encoding ascii -NoNewline
Want-Icons 'plain symbols'
if ($visual) {
  # Both windows draw Consolas: ouija with OUIJA_ICONS=nerd on must look like the plain symbols.
  Open-Win 'plain'; Shot 'consolas-plain'; Shut
  Open-Win $set;    Shot 'consolas';       Shut
  Same 'consolas' 'consolas-plain' 'ouija drew icons with Consolas as the font of Windows Terminal: boxes for the user'
}
Set-Content -Path $settings -Value $installed -Encoding ascii -NoNewline
Want-Icons 'Nerd Font icons'

# OUIJA_ICONS=nerd stays on for the user: a font removed by hand since must not leave a
# box where each icon is, so ouija goes back to the plain symbols.
Write-Host '-> the font is removed by hand, OUIJA_ICONS=nerd still on'
Remove-Item (Join-Path $fonts 'HackNerdFontMono-Regular.ttf') -ErrorAction SilentlyContinue
Want-Icons 'plain symbols'

Write-Host '-> ouija font remove'
& $Ouija font remove
if (Test-Path (Join-Path $fonts 'HackNerdFontMono-Regular.ttf')) { Fail 'ouija font remove left the font' }
if (Test-Path $frag) { Fail 'ouija font remove left the profile fragment' }
if ((Test-Path $settings) -and ((Get-Content $settings -Raw) -match 'ouija \*/')) { Fail 'ouija font remove left the font in settings.json' }
if ([Environment]::GetEnvironmentVariable('OUIJA_ICONS', 'User')) { Fail 'ouija font remove left OUIJA_ICONS for the user' }
Remove-Item Env:OUIJA_ICONS -ErrorAction SilentlyContinue
Want-Icons 'plain symbols'
if ($script:wrong -gt 0) {
  Write-Host "pictures kept in $out"
  Write-Host "::error::$($script:wrong) picture comparison(s) failed, see above"
  exit 1
}
Write-Host 'icons (Windows Terminal): ok'
