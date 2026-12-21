🔮 ouija docs · [Index](../index.md)

---

# Install

> Installing ouija. Audience: user

Run [one command](#the-quick-way), or [ask your agent](#let-your-agent-install-it)
to do it. The rest of the page is for when you need it.

## The quick way

One command. No root or administrator rights, no Go, no account.

**Linux and macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

It asks up to three short questions: your `PATH`, the icon font, and whether you
also want ouija's own chat. Pressing `Enter` through them is fine. Then open a
**new** terminal and run:

```sh
cd path/to/your-project
ouija
```

ouija does not include any agent. To run one in it, install its CLI too, such
as Claude Code (`claude`), Codex (`codex`) or OpenCode (`opencode`): the list,
with each install page, is in
[Getting started](../tutorial/getting-started.md#3-install-an-agent).

## Let your agent install it

With a coding agent already running (Claude Code, Codex, OpenCode, Antigravity,
aider…), paste this to it:

```text
Install ouija on this machine, following the section "Let your agent install it"
of https://raw.githubusercontent.com/discorgento/ouija/main/docs/how-to/install.md
```

The rest of this section is written for the agent.

**1. Run the installer without questions.** It needs no root access, downloads
the latest release, checks it against its `SHA256SUMS` and puts `ouija` and
`ouija-mcp` in one folder of the user.

```sh
# Linux, macOS: installs to ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh -s -- --no-prompt
```

```powershell
# Windows (PowerShell): installs to %LOCALAPPDATA%\Programs\ouija
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1))) -NoPrompt -AddToPath
```

**2. Put it on the `PATH`.** On Windows `-AddToPath` did it. On Linux and macOS
the installer changes nothing without being asked: if the folder is not on the
`PATH`, it prints the line to add and the file it goes in. Ask the user before
adding it.

**3. Check it**, by its full path, since this shell may not have the new `PATH`:

```sh
~/.local/bin/ouija version
```

**4. Tell the user** to open a new terminal, go to a project folder and run
`ouija`.

Rules for the agent:

- Do not run `ouija` with no arguments: it is a full-screen program for the user,
  and it would hold your shell.
- Do not run `ouija setup` or ask for an API key. The workspace needs none; the
  optional chat does, and the user enters it themselves.
- Do not use `sudo`, and do not install Go: a release needs neither.
- The icon font is optional. Install it only if the user asks, with
  `ouija font install`, and tell them to restart their terminal.

## Verify

```sh
ouija version
# ouija 1.2.3 — a release; a build from source before the first release says 0.0.0
```

## Updates

An installed release updates itself. When the sidebar says **Update ready**,
press `u` on the board or click the card. To do it by hand:

```sh
ouija update              # install the latest release
ouija update --check      # only say whether there is one
ouija update --rollback   # put back the version the last update replaced
```

[How updates work](#how-updates-work) says when it looks, what it checks and how
to turn it off.

### Go back to an earlier version

An update keeps the binaries it replaces beside the new ones, as
`.previous-ouija` and `.previous-ouija-mcp`. `ouija update --rollback` puts them
back. The version you leave is then neither installed nor announced on its own;
the next release after it is. `ouija update` installs the latest anyway. If the
new `ouija` does not run at all, put the kept one back by hand:

```sh
cd ~/.local/bin && cp .previous-ouija ouija && cp .previous-ouija-mcp ouija-mcp
```

Only one earlier version is kept. For an older one, ask the install script for it
(`--version 1.2.0`, `-Version` on Windows). A version chosen that way stays:
ouija only tells about new releases until `ouija update`, or an install of the
latest, lets go of it.

## Uninstall

`ouija uninstall` removes the `ouija` and `ouija-mcp` programs, the line that put
their folder on your `PATH` (the user `PATH` entry on Windows) and the icon font.
It asks first (`--yes` skips the question). Your settings and your projects stay,
and it says where they are, so you can delete them too.

## Sharper icons (optional)

ouija works without them. With a [Nerd Font](https://www.nerdfonts.com/) the
icons are sharper, and one command installs it:

```sh
ouija font install
```

Then close every window of the terminal and open it again.
[Icons](icons.md) says which terminals show them, what the command changes, how
to undo it, and what to do on a Mac.

## Requirements

- Nothing, to install a release with [the quick way](#the-quick-way): the
  script and the archive carry everything.
- **Go 1.27+**, only to build from source. ouija uses `iter.Seq2`, `log/slog`,
  `slices`, `errors.Join`, `clear` and `range-over-int`.
- For the workspace, only the agents you want to run in it, installed and logged
  in ([which ones, and where to get them](../tutorial/getting-started.md#3-install-an-agent)).
- For the optional chat and totems, at least one configured provider (the
  service that runs the model): an API key entered with `ouija setup`, or a local
  Ollama, which needs no key. The installer offers this step; skipping it costs
  the workspace nothing.
- `make` (optional). Every target has a plain `go` equivalent.
- **Windows:** the `bash` tool needs a POSIX shell on `PATH`, such as the
  `sh.exe` that [Git for Windows](https://gitforwindows.org) installs. Without
  one, ouija refuses every bash call and says why; the other tools still work.
  "Edit in $EDITOR" opens Notepad unless `EDITOR` is set.

`go.mod` declares the runtime dependencies, and Go fetches them automatically,
so you install nothing by hand. They are the Charm stack for the TUI,
`alecthomas/chroma` for syntax highlighting, `atotto/clipboard` for copying,
`mvdan.cc/sh/v3` for parsing bash, `landlock-lsm/go-landlock` for the Linux
bash sandbox, `golang.org/x/sync` and `x/sys`, `charmbracelet/x/xpty` and `x/vt`
for the workspace's terminals, `ebitengine/oto` for its sounds and `jezek/xgb`
for copying through X11; everything else is the standard
library. [Conventions](contribute.md#dependencies) gives the full
list and the reason for each.

## Pre-built archives (no Go needed)

CI builds every [GitHub Release](https://github.com/discorgento/ouija/releases).
Each release carries a `SHA256SUMS` file and one archive per platform, named
after the version:

- `ouija_<version>_<os>_<arch>.tar.gz` for Linux and macOS (amd64, arm64)
- `ouija_<version>_windows_amd64.zip` for Windows

(`v0.1.0` used `ouija-<os>-<arch>.tar.gz`.)

Each archive holds `ouija` and `ouija-mcp` (`.exe` on Windows), plus the
`LICENSE`, `THIRD_PARTY_NOTICES.md` and `THIRD_PARTY_LICENSES.txt` files. The
last one reproduces the full license text of every Go module linked into the
binaries, as their licenses ask when the binaries are redistributed.

ouija is a terminal program, with no installer window or app icon. Once
`ouija` is on your `PATH`, it is installed, and you run it from a terminal.

### Linux and macOS

Run one command; it needs no root access:

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

The script picks the archive for your OS and CPU from the latest stable
release (pre-releases only with `--prerelease`), checks it against `SHA256SUMS`
and puts `ouija` and `ouija-mcp` in `~/.local/bin`, as steps 1 to 3 of 6
(download, with a progress bar, verify, install).

In a terminal it then hands over to `ouija install`, which carries on in the same
look (steps 4 to 6), drawn like `ouija setup`:

4. **PATH.** Whether to add that folder to your `PATH`, when it is not there yet
   (in `~/.zshrc`, `~/.bashrc` (`~/.bash_profile` on macOS) or
   `~/.config/fish/conf.d/ouija.fish`), so that `ouija` works in any new
   terminal.
5. **Icons.** Whether to install the [icon font](#sharper-icons-optional), where
   ouija is sure that your terminal will show them (Windows Terminal, Terminal on macOS, and GNOME
   Terminal, Konsole, Alacritty, Terminator and the others listed there on Linux).
   It defaults to yes, and is skipped when your terminal already draws the
   icons or the font is already installed. Other terminals keep the plain
   symbols, which every terminal shows.
6. **Chat.** Whether to set up ouija's built-in AI assistant, which runs
   `ouija setup`. It defaults to not now. Only the assistant and the totems need
   a provider; `ouija-mcp` is installed either way, and the assistant can be
   added later with `ouija setup`.

In CI, or with `--no-prompt`, it asks nothing and prints what to do instead. To
pass options (`--version 0.2.0`, `--prerelease`, `--dir <dir>`, `--no-prompt`,
`--with-chat`, `--no-chat`, `--with-font`, `--no-font`,
`--require-provenance`), put them after `sh -s --`. `--dir` must be an absolute
path (`$HOME/...`, not `~`) without `"`, `$`, a backtick or `\`.

### Build provenance

The checksum proves the archive matches `SHA256SUMS`, but both come from the
same release. Every archive also carries a **build provenance attestation**,
signed (through Sigstore) by this repository's release workflow on GitHub
Actions: it proves the archive was built from this repository's source by
`.github/workflows/release.yml` running on `main` (releases are cut only by
pushes to `main`, or, when one was left as a draft, by running that workflow by
hand on `main`, for a release commit of `main`), so an archive swapped on the release page, one built by any
other workflow, or one built by the release workflow run from another branch
fails it. When the
[GitHub CLI](https://cli.github.com) is installed and logged in, both
installers verify it and refuse to install on a failure. Without `gh` they
install on the checksum alone, print a warning that the provenance was
**not** verified, and repeat it in the final `installed in …` line;
`--require-provenance` (`-RequireProvenance` on Windows) makes them refuse
instead. To check an archive by hand:

```sh
gh attestation verify ouija_0.5.1_linux_amd64.tar.gz --repo discorgento/ouija \
  --signer-workflow discorgento/ouija/.github/workflows/release.yml \
  --source-ref refs/heads/main
```

GitHub signs attestations only for public repositories. A release cut while
the repository was private carries none: its workflow run shows a warning,
and an installer that can check provenance refuses it.

To install by hand, check and extract the archive:

```sh
sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c --ignore-missing
tar -xzf ouija_0.2.0_linux_amd64.tar.gz       # ouija + ouija-mcp + license files inside
```

Put both binaries on your `PATH` (see the last step below).

### Windows

Run this in PowerShell; it needs no administrator rights:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

The script downloads the latest stable release's zip, checks it against
`SHA256SUMS` (and the build provenance, as above) and puts `ouija.exe` and
`ouija-mcp.exe` in `%LOCALAPPDATA%\Programs\ouija`. In a console it then hands
over to `ouija install`, which asks whether to add that folder to your user's
`PATH` (in the registry, no administrator needed) and whether to set up ouija's
built-in AI assistant, which runs `ouija setup`. It also offers the icons, which
every terminal gets in plain symbols: see [sharper icons](#sharper-icons-optional).
Then open a **new** terminal (Windows Terminal or PowerShell) and run `ouija`
in a project folder.
If you save the script as a file, it accepts `-Version 0.2.0`, `-Prerelease`
(let the latest be a pre-release), `-InstallDir <dir>` (an absolute path, such
as `C:\tools\ouija`), `-AddToPath` (add the folder without asking), `-NoPath`
(never touch the `PATH`), `-WithChat` and `-NoChat` (answer the assistant
question), `-WithFont` and `-NoFont` (the icon font's),
`-NoPrompt` (ask nothing: the `PATH` changes only with `-AddToPath`) and
`-RequireProvenance`.

To install by hand, download the zip and extract it (Explorer opens it). Then
add the folder that holds `ouija.exe` to your `PATH` under *Settings → System
→ About → Advanced system settings → Environment Variables*. The `bash` tool
also needs [Git for Windows](https://gitforwindows.org), as the requirements
above explain.

## Install the CLI

```sh
go install ./cmd/ouija
```

Run it from a checkout of the repository. Inside a checkout, `make install`
installs both binaries for you: this one and the
[MCP server](#install-the-mcp-server-optional).

Without a checkout, Go fetches and builds the latest release by itself:

```sh
go install github.com/discorgento/ouija/cmd/ouija@latest
```

Go puts the binary in `$(go env GOBIN)`, or in `$(go env GOPATH)/bin` when
`GOBIN` is unset. This prints the exact directory:

```sh
d="$(go env GOBIN)"; [ -n "$d" ] || d="$(go env GOPATH)/bin"; echo "$d"
```

The command is the same on Linux and macOS. If the directory is not on your
`PATH`, add it in your shell's config file. The file depends on the shell, not
on the OS: `~/.zshrc` for zsh, `~/.bashrc` for bash,
`~/.config/fish/config.fish` for fish.

## Install the MCP server (optional)

```sh
go install ./cmd/ouija-mcp
```

## Update details

### How updates work

An ouija installed from a release (by either script, or by hand from an archive)
updates itself. The workspace looks for a new release when it opens and every
15 minutes after. Finding one, it downloads it, checks it and puts `ouija` and
`ouija-mcp` over the installed ones, and a card at the foot of the sidebar says
**Update ready**, with the version you run and the new one (a short terminal gets
one line under the logo instead). Installing touches nothing that runs. On the
board, `u` or a click on the card restarts ouija into the new version. While
terminals run it asks first, listing what is new and warning when an agent is
busy; otherwise it applies the next time you start ouija. Either way
[your projects and agents come back](workspace.md#come-back-later), but not the
work under way. On Windows there is no restart from inside: quit and open ouija
again.

When a new version is found but cannot be installed (a download that does not
check out, a folder you cannot write in), the card says **Update failed**: `u` or
a click shows why, and offers to try again.

A look that fails (no connection, for one) is tried again after 90 seconds,
waiting twice as long each time it fails again, up to 15 minutes. An
installation that fails (a download that does not check out, for one) downloads
the release again, so it is tried after 15 minutes, up to four hours apart. A
release whose files are not attached yet is passed over for the one before it.

`ouija update` is also how to update a machine where only the chat or the totems
are used. `ouija chat` and the totems install nothing on their own: run at a terminal, they
end by saying that a newer release is out, looking at most once a day.

To change what happens on its own, set `"update"` in the
[global config](../reference/config-schema.md#global-config-configouijaconfigjson),
or `OUIJA_UPDATE` for one run:

| Value | When there is a new release |
|---|---|
| `auto` (default) | Installs it |
| `notify` | The card says **New version** and to run `ouija update` |
| `off` | Nothing: ouija does not look |

It also only says so, without installing, when the folder of the binaries is not
writable. It does not look at all when `CI` is set, or in a build from source
(`make install`, `go install`), which you update as you built it:
`git pull && make install`. Only stable releases are installed.

A download is checked against the release's `SHA256SUMS` and for its
[build provenance](#build-provenance), which ouija verifies itself: no GitHub
CLI and no account are needed. It asks GitHub for the attestation of the file it
downloaded and Sigstore (`tuf-repo-cdn.sigstore.dev`) for the current keys,
kept in the cache folder; when Sigstore cannot be reached, it uses the keys it
was built with. An archive that does not pass, or cannot be checked, is not
installed, and the card says **Update failed** with the reason. Should an
installed ouija be unable to check at all, run the install script again.

Releases up to `v0.9.1` have no updater: run the install script once to get one
that does. On Windows the old program is renamed aside while it runs, and removed
by a later update.

---

🔮 ouija docs — [Index](../index.md) · [Configure](configure.md)
