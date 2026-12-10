# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Installs ouija on Windows from a GitHub release: downloads the archive,
# checks it against the release's SHA256SUMS, puts ouija.exe and
# ouija-mcp.exe in a folder of your user and offers to add it to your PATH.
# In a console it then asks whether you also want ouija's own chat (which
# needs a provider and an API key); the workspace alone is the default.
#
#   irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
#
# Or, saved, with options:
#   .\install.ps1 -Version 0.2.0 -InstallDir C:\tools\ouija -NoPath -NoPrompt
#   .\install.ps1 -WithChat    # also set up the chat, without asking
#   .\install.ps1 -NoChat      # only the workspace, without asking
#
# Nothing needs administrator rights: the folder and the PATH are your
# user's. ouija is a terminal program - after this, open a new terminal and
# run `ouija`.
param(
    [string]$Version = "latest",
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "Programs\ouija"),
    [switch]$NoPath, # never change the PATH
    [switch]$AddToPath, # add the folder to your PATH without asking
    [switch]$WithChat, # also set up ouija's own chat, without asking
    [switch]$NoChat, # only the workspace: do not ask about the chat
    [switch]$WithFont, # also install the icon font, without asking
    [switch]$NoFont, # do not ask about the icon font
    [switch]$NoPrompt, # ask nothing (no PATH change unless -AddToPath, no setup); CI never asks
    [switch]$Prerelease, # let "latest" be a pre-release too (default: stable only)
    [switch]$RequireProvenance # refuse to install unless the build provenance is verified (needs gh)
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue" # the progress bar slows downloads a lot
$repo = "discorgento/ouija"
if ($WithChat -and $NoChat) { throw "-WithChat and -NoChat do not go together." }
if ($WithFont -and $NoFont) { throw "-WithFont and -NoFont do not go together." }

# The steps of the whole install, drawn the same way as in `ouija install`:
# the ones done checked, the current one marked, the ones to come dim.
$color = $Host.UI.SupportsVirtualTerminal -and -not $env:NO_COLOR
function Step($n) {
    $e = [char]27
    $names = "Download", "Verify", "Install", "PATH", "Icons", "Chat"
    $parts = for ($i = 1; $i -le 6; $i++) {
        $name = $names[$i - 1]
        if (-not $color) { if ($i -lt $n) { "v $name" } else { "$i $name" } }
        elseif ($i -lt $n) { "$e[38;5;118m$([char]0x2713) $name$e[0m" }
        elseif ($i -eq $n) { "$e[1;38;5;177m$i $name$e[0m" }
        else { "$e[38;5;60m$i $name$e[0m" }
    }
    Write-Host ""
    Write-Host ($parts -join "  >  ")
}

# Download shows curl.exe's bar for the large archive (Windows 10 and later
# ship it); Invoke-WebRequest's own is far too slow to leave on.
function Get-File($url, $to, [switch]$Big) {
    $curl = Get-Command curl.exe -ErrorAction SilentlyContinue
    if ($Big -and $curl -and -not [Console]::IsErrorRedirected) {
        & $curl.Source -fL --progress-bar -o $to $url
        if ($LASTEXITCODE -eq 0) { return }
    }
    Invoke-WebRequest -Uri $url -OutFile $to -UseBasicParsing
}

# A relative folder on PATH is looked up from whatever directory a shell is
# in: a repository could put its own ouija.exe first.
if (-not [System.IO.Path]::IsPathRooted($InstallDir) -or $InstallDir -match '^[\\/][^\\/]') {
    throw "-InstallDir must be an absolute path such as C:\tools\ouija ($InstallDir is not)."
}
$InstallDir = [System.IO.Path]::GetFullPath($InstallDir)

if ($env:PROCESSOR_ARCHITECTURE -ne "AMD64") {
    throw "ouija ships Windows builds for x64 (amd64) only; this machine is $env:PROCESSOR_ARCHITECTURE."
}

# The release and its assets. "latest" is the newest release that carries
# them: for a few minutes after a release is cut, CI is still building its
# archives, and the newest release has none yet.
function Find-Assets($rel) {
    # ouija_<version>_windows_amd64.zip; v0.1.0 shipped ouija-windows-amd64.tar.gz.
    $a = $rel.assets | Where-Object { $_.name -match '^ouija_.+_windows_amd64\.zip$' } | Select-Object -First 1
    if (-not $a) {
        $a = $rel.assets | Where-Object { $_.name -eq "ouija-windows-amd64.tar.gz" } | Select-Object -First 1
    }
    $s = $rel.assets | Where-Object { $_.name -eq "SHA256SUMS" } | Select-Object -First 1
    if ($a -and $s) { return @($a, $s) }
    return $null
}

$headers = @{ "User-Agent" = "ouija-install" }
# A token, when there is one, lifts the API's limit for anonymous calls
# (shared CI machines hit it).
if ($env:GITHUB_TOKEN) { $headers["Authorization"] = "Bearer $env:GITHUB_TOKEN" }

$release = $null
$found = $null
if ($Version -eq "latest") {
    $releases = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases?per_page=10" -Headers $headers
    foreach ($r in $releases) {
        if ($r.draft -or ($r.prerelease -and -not $Prerelease)) { continue }
        $found = Find-Assets $r
        if ($found) { $release = $r; break }
        Write-Host "$($r.tag_name) has no Windows archive yet (still being built?); trying the release before it"
    }
    if (-not $release) { throw "no release with a Windows archive and SHA256SUMS found (pre-releases are skipped: -Prerelease includes them)." }
} else {
    $tag = "v" + $Version.TrimStart('v')
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/tags/$tag" -Headers $headers
    $found = Find-Assets $release
    if (-not $found) { throw "release $tag has no Windows archive or no SHA256SUMS (if it was cut minutes ago, CI may still be building it)." }
}
$asset, $sums = $found
Step 1
Write-Host "Downloading ouija $($release.tag_name) for Windows ($($asset.name))"

# Download and verify.
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("ouija-install-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
    $archive = Join-Path $tmp $asset.name
    Get-File $asset.browser_download_url $archive -Big
    $sumsFile = Join-Path $tmp "SHA256SUMS"
    Invoke-WebRequest -Uri $sums.browser_download_url -OutFile $sumsFile -UseBasicParsing

    Step 2
    $line = Get-Content $sumsFile | Where-Object { $_ -match ("\s\*?" + [regex]::Escape($asset.name) + '$') } | Select-Object -First 1
    if (-not $line) { throw "$($asset.name) is not listed in SHA256SUMS." }
    $want = ($line -split '\s+')[0].ToLowerInvariant()
    $got = (Get-FileHash -Algorithm SHA256 -Path $archive).Hash.ToLowerInvariant()
    if ($got -ne $want) { throw "checksum mismatch for $($asset.name): got $got, want $want - not installed." }
    Write-Host "checksum ok"

    # The checksum only proves the zip matches SHA256SUMS, and both come from
    # the same release. The build provenance ties the zip to this repository's
    # release workflow (Sigstore-signed by GitHub Actions): a swapped zip has
    # none, and one built by any other workflow of the repository is refused
    # too, as is one the release workflow built from another branch (a
    # modified copy of it pushed there): releases run on pushes to main only.
    # Checking it needs the GitHub CLI, logged in or with a token.
    $workflow = "$repo/.github/workflows/release.yml"
    $sourceRef = "refs/heads/main"
    $provenance = $false
    $canVerify = $false
    if (Get-Command gh -ErrorAction SilentlyContinue) {
        if ($env:GH_TOKEN -or $env:GITHUB_TOKEN) {
            $canVerify = $true
        } else {
            & gh auth status *> $null
            $canVerify = ($LASTEXITCODE -eq 0)
        }
    }
    if ($canVerify) {
        # Windows PowerShell turns a native command's stderr into terminating
        # errors under "Stop": the exit code decides here, not the stream.
        $ErrorActionPreference = "Continue"
        $ghOut = & gh attestation verify $archive --repo $repo --signer-workflow $workflow --source-ref $sourceRef 2>&1
        $ErrorActionPreference = "Stop"
        if ($LASTEXITCODE -ne 0) {
            $ghOut | Select-Object -Last 3 | ForEach-Object { Write-Warning "$_" }
            throw "provenance check failed for $($asset.name): it was not built by $workflow on main - not installed."
        }
        $provenance = $true
        Write-Host "provenance ok (built by $workflow)"
    } elseif ($RequireProvenance) {
        throw "-RequireProvenance: the GitHub CLI (gh), logged in, is needed to verify the build provenance - not installed."
    } else {
        Write-Host "provenance not verified (checksum only). To verify it, log in with the GitHub CLI: gh auth login"
    }

    Step 3
    # Extract (tar ships with Windows 10+ for the old .tar.gz).
    $out = Join-Path $tmp "x"
    New-Item -ItemType Directory -Path $out | Out-Null
    if ($asset.name.EndsWith(".zip")) {
        Expand-Archive -Path $archive -DestinationPath $out
    } else {
        tar -xzf $archive -C $out
        if ($LASTEXITCODE -ne 0) { throw "could not extract $($asset.name)." }
    }
    $exe = Get-ChildItem -Path $out -Recurse -Filter "ouija.exe" | Select-Object -First 1
    if (-not $exe) { throw "no ouija.exe in $($asset.name)." }

    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Copy-Item -Force -Path (Join-Path $exe.DirectoryName "*.exe") -Destination $InstallDir
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
# A version asked for by number stays: ouija then only tells about new releases
# (internal/update). Installing the latest lets it update itself again. Either
# way, a rollback made before no longer says anything.
Remove-Item -Force (Join-Path $InstallDir ".ouija-skip") -ErrorAction SilentlyContinue
if ($Version -eq "latest") {
    Remove-Item -Force (Join-Path $InstallDir ".ouija-pin") -ErrorAction SilentlyContinue
} else {
    Set-Content -Path (Join-Path $InstallDir ".ouija-pin") -Value $tag
    Write-Host "kept at ${tag}: ouija will only tell about new releases (``ouija update`` installs the latest)"
}
if ($provenance) {
    Write-Host "installed in $InstallDir"
} else {
    Write-Host "installed in $InstallDir (checksum only: provenance NOT verified)"
}

# In a console, questions are asked; never in CI or with -NoPrompt.
$interactive = -not $NoPrompt -and -not $env:CI -and [Environment]::UserInteractive -and -not [Console]::IsInputRedirected

# In a console, ouija draws the rest itself (the PATH and the chat), like its
# setup. It comes after the checks above: a binary that is not checked yet
# cannot be the one to check itself. A release without `install` (one asked for
# with -Version) or a screen that did not finish falls back to the text below.
$ouija = Join-Path $InstallDir "ouija.exe"
if ($interactive -and -not $AddToPath) {
    $handed = $false
    $ErrorActionPreference = "Continue"
    & $ouija install --help *> $null
    if ($LASTEXITCODE -eq 0) {
        $installArgs = @("install", "--dir", $InstallDir)
        if ($NoPath) { $installArgs += "--no-path" }
        if ($WithChat) { $installArgs += "--with-chat" }
        if ($NoChat) { $installArgs += "--no-chat" }
        if ($WithFont) { $installArgs += "--with-font" }
        if ($NoFont) { $installArgs += "--no-font" }
        & $ouija @installArgs
        $handed = ($LASTEXITCODE -eq 0)
    }
    $ErrorActionPreference = "Stop"
    if ($handed) { return }
    Write-Host "the install screen did not finish: asking here instead"
}

Step 4
# The user's PATH (no admin) changes only when you say so: in a console the
# installer asks (default no), elsewhere -AddToPath does it. This session's
# PATH gets the folder either way, for the calls below.
if (-not $NoPath) {
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $entries = @($userPath -split ';' | Where-Object { $_ -ne "" })
    if ($entries -notcontains $InstallDir) {
        $add = [bool]$AddToPath
        if (-not $add -and $interactive) {
            $answer = Read-Host "$InstallDir is not on your PATH. Add it to your user PATH? [y/N]"
            $add = $answer -match '^(y|yes|s|sim)$'
        }
        if ($add) {
            [Environment]::SetEnvironmentVariable("Path", (($entries + $InstallDir) -join ';'), "User")
            Write-Host "added $InstallDir to your PATH: new terminals will find ouija"
        } else {
            Write-Host "$InstallDir is not on your PATH. Rerun with -AddToPath, or add it under"
            Write-Host "Settings > System > About > Advanced system settings > Environment Variables, then open a new terminal."
        }
    }
    if (($env:Path -split ';') -notcontains $InstallDir) { $env:Path = "$env:Path;$InstallDir" }
}

& $ouija version
# The icon font is offered by `ouija install`, which this text fallback does not
# have: say so instead of drawing the step as done.
Step 5
if ($NoFont) { Write-Host "icon font: skipped" }
else { Write-Host "icon font: not set up here. For sharper icons run: ouija install --with-font --no-path --no-chat" }
Step 6
$chat = [bool]$WithChat
if (-not $WithChat -and -not $NoChat -and $interactive) {
    Write-Host ""
    Write-Host "What do you want to use?"
    Write-Host "  1) the workspace: your projects and agents, side by side (default)"
    Write-Host "  2) the workspace and ouija's own chat (asks for a provider and an API key)"
    $chat = (Read-Host "Choose [1/2]") -eq "2"
}
Write-Host ""
if ($chat -and $interactive) {
    & $ouija setup
    Write-Host ""
    Write-Host "Next: open a new terminal, cd into a project and run"
    Write-Host "  ouija            # your projects and agents, side by side"
    Write-Host "  ouija chat       # ouija's own chat"
} elseif ($chat) {
    Write-Host "Next: open a new terminal, cd into a project and run"
    Write-Host "  ouija            # your projects and agents, side by side"
    Write-Host "To set up ouija's own chat, in a terminal:"
    Write-Host "  ouija setup      # provider, API key and default model (or Ollama: local and free)"
    Write-Host "  ouija chat"
} else {
    Write-Host "Next: open a new terminal, cd into a project and run"
    Write-Host "  ouija            # your projects and agents, side by side"
    if (-not $NoChat) {
        Write-Host "Optional, for ouija's own chat:"
        Write-Host "  ouija setup      # provider, API key and default model (or Ollama: local and free)"
        Write-Host "  ouija chat"
    }
}
Write-Host "The bash tool needs Git for Windows (its sh.exe): https://gitforwindows.org"
