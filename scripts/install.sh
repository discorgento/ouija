#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Installs ouija on Linux or macOS from a GitHub release: downloads the
# archive for this machine, checks it against the release's SHA256SUMS and
# puts ouija and ouija-mcp in ~/.local/bin.
#
#   curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
#
# Options, after `sh -s --` when piped:
#   --version 0.2.0   a given release instead of the latest
#   --prerelease      let the latest be a pre-release too (default: stable only)
#   --dir DIR         where the binaries go (default ~/.local/bin)
#   --with-chat       also set up ouija's own chat (runs `ouija setup`)
#   --no-chat         only the workspace: do not ask about the chat
#   --with-font       also install the icon font, without asking
#   --no-font         do not ask about the icon font
#   --no-prompt       ask nothing: no PATH change, no setup
#   --require-provenance  refuse to install unless the archive's build
#                     provenance is verified (needs gh, logged in)
#
# Nothing needs root: the folder is your user's. In a terminal it offers to
# add the folder to your PATH and asks whether you want only the workspace
# (the default) or ouija's own chat too, which needs a provider and an API
# key (`ouija setup`); anywhere else (CI, a pipe without a terminal) it only
# prints what to do.
set -eu

repo="discorgento/ouija"
version="latest"
dir="${HOME}/.local/bin"
prompt=yes
require_provenance=no
prerelease=no
chat=ask # ask, yes (--with-chat) or no (--no-chat)
font=ask # ask, yes (--with-font) or no (--no-font)

while [ $# -gt 0 ]; do
    case "$1" in
        --version) version="${2:?--version needs a value}"; shift 2 ;;
        --version=*) version="${1#*=}"; shift ;;
        --dir) dir="${2:?--dir needs a value}"; shift 2 ;;
        --dir=*) dir="${1#*=}"; shift ;;
        --with-chat) chat=yes; shift ;;
        --no-chat) chat=no; shift ;;
        --with-font) font=yes; shift ;;
        --no-font) font=no; shift ;;
        --no-prompt) prompt=no; shift ;;
        --prerelease) prerelease=yes; shift ;;
        --require-provenance) require_provenance=yes; shift ;;
        -h|--help) sed -n '2,24p' "$0" 2>/dev/null | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) echo "install.sh: unknown option $1 (try --help)" >&2; exit 2 ;;
    esac
done

say() { printf '%s\n' "$*"; }
# The steps of the whole install, drawn the same way as in `ouija install`:
# the ones done checked, the current one marked, the ones to come dim.
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
    c_cur=$(printf '\033[1;38;5;177m'); c_ok=$(printf '\033[38;5;118m'); c_dim=$(printf '\033[38;5;60m'); c_off=$(printf '\033[0m')
else
    c_cur=''; c_ok=''; c_dim=''; c_off=''
fi
# POSIX sh has no local variables: the names here start with _step so that a
# step cannot overwrite what the rest of the script keeps (it did "name").
step() {
    printf '\n'
    _step_n=1
    for _step_label in Download Verify Install PATH Icons Chat; do
        [ "$_step_n" -gt 1 ] && printf '%s  ›  %s' "$c_dim" "$c_off"
        if [ "$_step_n" -lt "$1" ]; then printf '%s✓ %s%s' "$c_ok" "$_step_label" "$c_off"
        elif [ "$_step_n" -eq "$1" ]; then printf '%s%s %s%s' "$c_cur" "$_step_n" "$_step_label" "$c_off"
        else printf '%s%s %s%s' "$c_dim" "$_step_n" "$_step_label" "$c_off"; fi
        _step_n=$((_step_n + 1))
    done
    printf '\n'
}
# bar draws a download on one line that is drawn again in place: a bar of 30
# cells, the percentage and the megabytes. Without a total, only the megabytes.
bar() {
    _done=${1:-0}; _all=${2:-0}
    if [ "${_all:-0}" -gt 0 ] 2>/dev/null; then
        _fill=$((_done * 30 / _all)); [ "$_fill" -gt 30 ] && _fill=30
        _full=''; _empty=''; _i=0
        while [ "$_i" -lt 30 ]; do
            if [ "$_i" -lt "$_fill" ]; then _full="${_full}█"; else _empty="${_empty}░"; fi
            _i=$((_i + 1))
        done
        _size=$(awk -v d="$_done" -v t="$_all" 'BEGIN { printf "%.1f / %.1f MB", d / 1e6, t / 1e6 }')
        printf '\r  %s%s%s%s%s  %s%3d%%  %s%s\033[K' "$c_cur" "$_full" "$c_dim" "$_empty" "$c_off" "$c_cur" $((_done * 100 / _all)) "$_size" "$c_off" >&2
    else
        printf '\r  %s%s MB%s\033[K' "$c_dim" "$(awk -v d="$_done" 'BEGIN { printf "%.1f", d / 1e6 }')" "$c_off" >&2
    fi
}
# What a step did, with the green mark, and what it only says, quiet and set in
# like the lines under the steps of `ouija install`. A command to type is pink.
ok() { printf '  %s✓%s %s\n' "$c_ok" "$c_off" "$*"; }
note() { printf '  %s%s%s\n' "$c_dim" "$*" "$c_off"; }
run_line() { printf '  %s%-13s%s %s%s%s\n' "$c_cur" "$1" "$c_off" "$c_dim" "$2" "$c_off"; }
die() { printf 'install.sh: %s\n' "$*" >&2; exit 1; }

# The folder goes into a shell rc file inside double quotes, where $, `, \
# and " would run or break as code in every new shell.
case "$dir" in
    *[\"\$\`\\]*) die "--dir must not contain \", \$, \` or \\: ${dir}" ;;
    /*) ;;
    # A relative folder on PATH is looked up from whatever directory a shell
    # is in: a repository could put its own "ouija" first.
    *) die "--dir must be an absolute path (${dir} is not; for your home use \$HOME/...)" ;;
esac

case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) die "this script covers Linux and macOS; on Windows use scripts/install.ps1." ;;
esac
case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) die "ouija ships amd64 and arm64 builds; this machine is $(uname -m)." ;;
esac

if command -v curl >/dev/null 2>&1; then
    get() { curl -fsSL ${GITHUB_TOKEN:+-H "Authorization: Bearer $GITHUB_TOKEN"} "$1"; }
    fetch() { curl -fsSL -o "$2" "$1"; }
    # The archive is large: a bar says it is not stuck. It is drawn here, from
    # the size of the file against the size the server says, in the colors of ouija.
    fetch_big() {
        if [ ! -t 2 ]; then curl -fsSL -o "$2" "$1"; return; fi
        _total=$(curl -fsSIL "$1" 2>/dev/null | tr -d '\r' | awk 'tolower($1) == "content-length:" { n = $2 } END { print n + 0 }')
        curl -fsSL -o "$2" "$1" &
        _pid=$!
        while kill -0 "$_pid" 2>/dev/null; do
            if [ -f "$2" ]; then _have=$(wc -c < "$2"); else _have=0; fi
            bar "$_have" "$_total"
            sleep 0.2
        done
        if wait "$_pid"; then
            _pid=''
            bar "$_total" "$_total"; printf '\n' >&2
        else
            _pid=''
            printf '\r\033[K' >&2; return 1
        fi
    }
elif command -v wget >/dev/null 2>&1; then
    get() { wget -qO- ${GITHUB_TOKEN:+--header="Authorization: Bearer $GITHUB_TOKEN"} "$1"; }
    fetch() { wget -qO "$2" "$1"; }
    fetch_big() { if [ -t 2 ]; then wget -q --show-progress -O "$2" "$1"; else wget -qO "$2" "$1"; fi; }
else
    die "needs curl or wget."
fi
if command -v sha256sum >/dev/null 2>&1; then
    sha() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then
    sha() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
    die "needs sha256sum or shasum to check the download."
fi

# urls prints the download URLs in a release listing, one per line.
urls() { grep -o '"browser_download_url": *"[^"]*"' | sed 's/.*"\(https[^"]*\)"$/\1/'; }

# pick prints the archive URL of one release's URLs (on stdin) and its
# SHA256SUMS URL, or nothing. v0.1.0 named its archives ouija-<os>-<arch>.tar.gz.
pick() {
    list=$(cat)
    a=$(printf '%s\n' "$list" | grep "/ouija_[^/]*_${os}_${arch}\.tar\.gz$" | head -n 1 || true)
    [ -n "$a" ] || a=$(printf '%s\n' "$list" | grep "/ouija-${os}-${arch}\.tar\.gz$" | head -n 1 || true)
    s=$(printf '%s\n' "$list" | grep '/SHA256SUMS$' | head -n 1 || true)
    if [ -n "$a" ] && [ -n "$s" ]; then printf '%s %s\n' "$a" "$s"; fi
}

# stable prints the tags of a release listing (on stdin) that are not
# pre-releases, newest first; with --prerelease, every tag. Drafts never: a
# release is a draft while CI attaches its files, and a token that can see
# drafts would otherwise find one. The API puts a release's "tag_name" before
# its "draft" and its "prerelease"; quotes inside the notes are escaped, so the
# notes cannot fake any of them.
stable() {
    grep -oE '"(tag_name|draft|prerelease)": *("[^"]*"|true|false)' |
        awk -v all="$prerelease" '
            /"tag_name"/ { t = $0; sub(/^"tag_name": *"/, "", t); sub(/"$/, "", t); d = 0; next }
            /"draft"/ { if (/true$/) d = 1; next }
            t != "" && !d && (all == "yes" || /false$/) { print t }
            { t = "" }'
}

api="https://api.github.com/repos/${repo}/releases"
if [ "$version" = "latest" ]; then
    # For a few minutes after a release is cut, CI is still building its
    # archives: take the newest release that has them. Pre-releases are
    # skipped unless --prerelease asks for them.
    listing=$(get "${api}?per_page=10") || die "could not reach the GitHub API: check your connection, or wait a minute if you hit its rate limit, and run the command again."
    all=$(printf '%s\n' "$listing" | urls || true)
    found=""
    for tag in $(printf '%s\n' "$listing" | stable); do
        found=$(printf '%s\n' "$all" | grep -F "/download/${tag}/" | pick)
        [ -n "$found" ] && break
        say "${tag} has no ${os}/${arch} archive yet (still being built?); trying the release before it"
    done
    [ -n "$found" ] || die "no release with a ${os}/${arch} archive and SHA256SUMS found (pre-releases are skipped: --prerelease includes them)."
else
    tag="v${version#v}"
    rel=$(get "${api}/tags/${tag}" 2>/dev/null) || die "there is no release ${tag} (see https://github.com/${repo}/releases)."
    found=$(printf '%s\n' "$rel" | urls | pick)
    [ -n "$found" ] || die "release ${tag} has no ${os}/${arch} archive or no SHA256SUMS (if it was cut minutes ago, CI may still be building it)."
fi
archive_url=${found% *}
sums_url=${found#* }
name=${archive_url##*/}
printf '\n  %s🔮 ouija%s%s  ·  the agent summoning board%s\n' "$c_cur" "$c_off" "$c_dim" "$c_off"
step 1
case "$os" in darwin) os_name=macOS ;; *) os_name=Linux ;; esac
note "Downloading ouija $(printf '%s' "$archive_url" | sed 's#.*/download/\([^/]*\)/.*#\1#') for ${os_name} (${arch})"

tmp=$(mktemp -d 2>/dev/null || mktemp -d -t ouija-install)
cleanup() {
    if [ -n "${_pid:-}" ]; then kill "$_pid" 2>/dev/null || true; fi
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM
fetch_big "$archive_url" "$tmp/$name" || die "could not download ${name}: check your connection and run the command again."
fetch "$sums_url" "$tmp/SHA256SUMS" || die "could not download SHA256SUMS: check your connection and run the command again."

step 2
want=$(awk -v n="$name" '{ f = $2; sub(/^\*/, "", f); if (f == n) { print tolower($1); exit } }' "$tmp/SHA256SUMS")
[ -n "$want" ] || die "${name} is not listed in SHA256SUMS: the release may still be getting its files, try again in a few minutes."
got=$(sha "$tmp/$name" | tr 'A-F' 'a-f')
[ "$got" = "$want" ] || die "checksum mismatch for ${name}: got ${got}, want ${want} - not installed. Run the command again; if it repeats, do not use this download and report it at https://github.com/${repo}/issues."
ok "checksum ok"

# The checksum only proves the archive matches SHA256SUMS, and both come from
# the same release. The build provenance ties the archive to this repository's
# release workflow (Sigstore-signed by GitHub Actions): a swapped archive has
# none, and one built by any other workflow of the repository is refused too,
# as is one the release workflow built from another branch (a modified copy
# of it pushed there): releases run on pushes to main only.
# Checking it needs the GitHub CLI, logged in or with a token.
workflow="${repo}/.github/workflows/release.yml"
source_ref="refs/heads/main"
provenance=no
if command -v gh >/dev/null 2>&1 && { [ -n "${GH_TOKEN:-}${GITHUB_TOKEN:-}" ] || gh auth status >/dev/null 2>&1; }; then
    if out=$(gh attestation verify "$tmp/$name" --repo "$repo" --signer-workflow "$workflow" --source-ref "$source_ref" 2>&1); then
        provenance=yes
        ok "provenance ok (built by ${workflow})"
    else
        printf '%s\n' "$out" | tail -n 3 >&2
        die "provenance check failed for ${name}: it was not built by ${workflow} on main - not installed."
    fi
elif [ "$require_provenance" = yes ]; then
    die "--require-provenance: the GitHub CLI (gh), logged in, is needed to verify the build provenance - not installed."
else
    note "provenance not verified (checksum only). To verify it, log in with the GitHub CLI: gh auth login"
fi

step 3
mkdir -p "$tmp/x"
tar -xzf "$tmp/$name" -C "$tmp/x" || die "could not extract ${name}."
bin=$(find "$tmp/x" -type f -name ouija | head -n 1)
[ -n "$bin" ] || die "no ouija binary in ${name}."
mkdir -p "$dir"
for b in ouija ouija-mcp; do
    if [ -f "$(dirname "$bin")/$b" ]; then
        # Through a temp name, so a running ouija is replaced, not overwritten.
        cp "$(dirname "$bin")/$b" "$dir/.$b.new"
        chmod 755 "$dir/.$b.new"
        mv -f "$dir/.$b.new" "$dir/$b"
    fi
done
# A version asked for by number stays: ouija then only tells about new releases
# (internal/update). Installing the latest lets it update itself again. Either
# way, a rollback made before no longer says anything.
rm -f "$dir/.ouija-skip"
if [ "$version" = "latest" ]; then
    rm -f "$dir/.ouija-pin"
else
    printf '%s\n' "$tag" > "$dir/.ouija-pin"
    note "kept at ${tag}: ouija will only tell about new releases (\`ouija update\` installs the latest)"
fi
if [ "$provenance" = yes ]; then
    ok "installed in ${dir}"
else
    ok "installed in ${dir} (checksum only: provenance NOT verified)"
fi

"$dir/ouija" version

# Questions go to the terminal, not stdin: under `curl … | sh`, stdin is the
# script itself. No terminal (CI, cron), or --no-prompt: nothing is asked.
interactive=no
if [ "$prompt" = yes ] && [ -z "${CI:-}" ] && (exec </dev/tty) 2>/dev/null; then
    interactive=yes
fi
ask() {
    printf '%s [Y/n] ' "$1" >/dev/tty
    read -r answer </dev/tty || answer=n
    case "$answer" in ""|y|Y|yes|s|S|sim) return 0 ;; *) return 1 ;; esac
}
# The one question about what to set up: 1 is the workspace alone, and the
# default; only an explicit 2 adds the chat.
wants_chat() {
    {
        printf '\nWhat do you want to use?\n'
        printf '  1) the workspace: your projects and agents, side by side (default)\n'
        printf '  2) the workspace and ouija'"'"'s own chat (asks for a provider and an API key)\n'
        printf 'Choose [1/2]: '
    } >/dev/tty
    read -r answer </dev/tty || answer=1
    [ "$answer" = 2 ]
}

# On a terminal, ouija draws the rest itself (the PATH and the chat), like its
# setup. It comes after the checks above: a binary that is not checked yet
# cannot be the one to check itself. A release without `install` (one asked for
# with --version) or a screen that did not finish falls back to the text below.
if [ "$interactive" = yes ] && "$dir/ouija" install --help >/dev/null 2>&1; then
    set -- --dir "$dir"
    [ "$chat" = yes ] && set -- "$@" --with-chat
    [ "$chat" = no ] && set -- "$@" --no-chat
    [ "$font" = yes ] && set -- "$@" --with-font
    [ "$font" = no ] && set -- "$@" --no-font
    if "$dir/ouija" install "$@" </dev/tty >/dev/tty 2>&1; then
        exit 0
    fi
    say "the install screen did not finish: asking here instead"
fi

step 4
on_path=yes
case ":${PATH}:" in *":${dir}:"*) ;; *) on_path=no ;; esac
if [ "$on_path" = no ]; then
    case "${SHELL:-}" in
        */zsh) rc="$HOME/.zshrc"; line="export PATH=\"${dir}:\$PATH\"" ;;
        */fish) rc="$HOME/.config/fish/conf.d/ouija.fish"; line="fish_add_path \"${dir}\"" ;;
        *) rc="$HOME/.bashrc"; [ "$(uname -s)" = Darwin ] && rc="$HOME/.bash_profile"; line="export PATH=\"${dir}:\$PATH\"" ;;
    esac
    if [ "$interactive" = yes ] && ask "${dir} is not on your PATH. Add it in ${rc}?"; then
        mkdir -p "$(dirname "$rc")"
        grep -qsF "$line" "$rc" || printf '\n# ouija\n%s\n' "$line" >> "$rc"
        ok "added to ${rc}: new terminals will find ouija"
    else
        note "${dir} is not on your PATH. Add this line to ${rc}, then open a new terminal:"
        note "  ${line}"
    fi
    PATH="${dir}:${PATH}" # this script's own calls below
fi

# The icon font is offered by `ouija install`, which this text fallback does not
# have: say so instead of drawing the step as done.
step 5
if [ "$font" = no ]; then
    note "icon font: skipped"
else
    note "icon font: not set up here. For sharper icons, run:"
    run_line "ouija install --with-font --no-path --no-chat" ""
fi

step 6
if [ "$chat" = ask ] && [ "$interactive" = yes ] && wants_chat; then
    chat=yes
fi
if [ "$chat" = yes ] && [ "$interactive" = yes ]; then
    "$dir/ouija" setup </dev/tty >/dev/tty 2>&1 || note "setup did not finish: run \`ouija setup\` to try again"
    printf '\n'
    note "Next, in a project folder:"
    run_line ouija "your projects and agents, side by side"
    run_line "ouija chat" "ouija's own chat"
elif [ "$chat" = yes ]; then
    note "Next, in a project folder:"
    run_line ouija "your projects and agents, side by side"
    note "To set up ouija's own chat, in a terminal:"
    run_line "ouija setup" "provider, API key and default model (or Ollama: local and free)"
    run_line "ouija chat" "ouija's own chat"
else
    note "Next, in a project folder:"
    run_line ouija "your projects and agents, side by side"
    if [ "$chat" = ask ]; then
        note "Optional, for ouija's own chat:"
        run_line "ouija setup" "provider, API key and default model (or Ollama: local and free)"
        run_line "ouija chat" "ouija's own chat"
    fi
fi
