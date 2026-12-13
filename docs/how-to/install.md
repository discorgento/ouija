🔮 ouija docs · [Index](../index.md)

---

# Install

> Installing ouija. Audience: user

## Requirements

- Nothing, to install a release with [the quick way](#the-quick-way): the
  script and the archive carry everything.
- **Go 1.26+**, only to build from source. ouija uses `iter.Seq2`, `log/slog`,
  `slices`, `errors.Join`, `clear` and `range-over-int`.
- For the workspace, only the agents you want to run in it, installed and logged
  in.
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

## The quick way

One command, then answer up to three short questions: let any terminal find the
`ouija` command (`PATH`), install the icon font, and whether you want ouija's
built-in AI assistant (`ouija chat`). The workspace (your projects and agents,
side by side) needs nothing else; the assistant is optional and needs an AI
provider's API key, or Ollama, which is free and runs on your computer:

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh   # Linux, macOS
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex       # Windows
```

The rest of this page explains what those scripts do, and how to install by
hand or from source.

## Let your agent install it

With a coding agent already running (Claude Code, Codex, OpenCode, Gemini CLI,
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
hand on `main`), so an archive swapped on the release page, one built by any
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

## Uninstall

`ouija uninstall` removes the `ouija` and `ouija-mcp` programs, the line that put
their folder on your `PATH` (the user `PATH` entry on Windows) and the icon font.
It asks first (`--yes` skips the question). Your settings and your projects stay,
and it says where they are, so you can delete them too.

## Updates

An ouija installed from a release (by either script, or by hand from an archive)
updates itself. The workspace looks for a new release when it opens and every
four hours after. Finding one, it downloads it, checks it and puts `ouija` and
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

A look that fails (no connection, a download that does not check out) is tried
again after 15 minutes, waiting twice as long each time it fails again, up to
four hours. A release whose files are not attached yet is passed over for the one
before it.

To update now, or from a machine where only the chat or the totems are used:

```sh
ouija update           # install the latest release
ouija update --check   # only say whether there is one
ouija update --rollback   # put back the version the last update replaced
```

`ouija chat` and the totems install nothing on their own: run at a terminal, they
end by saying that a newer release is out, looking at most once a day.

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

A download is checked as the install scripts check it: against the release's
`SHA256SUMS`, and, with the GitHub CLI installed and logged in, for its
[build provenance](#build-provenance). A failed check installs nothing. Without
`gh` only the checksum is checked; see
[the risk this leaves](../explanation/security.md#accepted-risks).

Releases up to `v0.9.1` have no updater: run the install script once to get one
that does. On Windows the old program is renamed aside while it runs, and removed
by a later update.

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

## Sharper icons (optional)

ouija works without anything else: its buttons use symbols that every terminal
shows. With a [Nerd Font](https://www.nerdfonts.com/), the icons are sharper and
all of a size:

| With a Nerd Font | Without |
|---|---|
| ![The workspace with the Nerd Font icons: a bell, a pin, a moon, a magnifier, a branch, a speaker](../../assets/screens/workspace-icons-nerd.png) | ![The same workspace with the plain symbols: an envelope, a flag, a crescent, a branch sign, a note](../../assets/screens/workspace-icons-plain.png) |

ouija is safe by default: it draws the icons only where it knows they show, and
the plain symbols everywhere else. It never asks you whether you see them, and
there is nothing to set by hand, except in [some terminals of a Mac](#on-a-mac):

| Where | Icons |
|---|---|
| Ghostty, kitty, WezTerm | Always: they bring the icons |
| GNOME Terminal, Console, Ptyxis, Terminator, Tilix, Konsole, Alacritty, the terminals of Xfce, MATE and LXDE, Guake, Tilda, and any other Linux terminal that draws with VTE | With the icon font, or any other Nerd Font, on the machine |
| Terminal on macOS | With a Nerd Font in the profile: yours, or the one the command below sets. ouija asks the Mac whether that font works and has every icon |
| Windows Terminal | With a Nerd Font in the profile: yours, or the one the command below sets |
| ouija in WSL, inside Windows Terminal | With the icon font, which the command below sets in the profile |
| iTerm2 | With a Nerd Font in the profile, which [you choose](#iterm2) |
| VS Code, Warp and the other terminals of a Mac | The plain symbols, until [you turn the icons on](#vs-code-warp-and-the-others) |
| Any other terminal (foot, xterm, VS Code on Linux and Windows), tmux, SSH | The plain symbols |

One command installs the font and one removes it, the same on every system:

```sh
ouija font install
ouija font remove
```

Where the font would change nothing, the first one says so and installs nothing.
The installer offers the same thing, and so does the workspace, once, for an ouija
installed before that. Neither asks when a Nerd Font is there already, whichever it is.
On macOS and Windows the terminal draws the icons only with the font of its profile: where
that is a Nerd Font, ouija uses it with nothing to set, and where it is another, ouija keeps
the plain symbols.

| Terminal | What it installs and changes | To undo |
|---|---|---|
| Linux | Hack Nerd Font Mono (19 MB) in `~/.local/share/fonts/ouija`, and a fontconfig file so that terminals take the icons from it. Your terminal's font stays, and so does the font fontconfig calls `monospace` | Delete that folder and `~/.config/fontconfig/conf.d/10-ouija-nerd-font.conf`, or run `ouija font remove` |
| Terminal (macOS) | Hack Nerd Font (19 MB) in `~/Library/Fonts`, set as the font of the default profile, and `OUIJA_ICONS=nerd` in your shell's file | `ouija font remove`, then pick the font you had in Terminal > Settings > Profiles |
| iTerm2 | Hack Nerd Font (19 MB) in `~/Library/Fonts`. The settings of iTerm2 stay as they are: [you choose the font](#iterm2) | `ouija font remove`, then pick the font you had in iTerm2 > Settings > Profiles > Text |
| Windows Terminal | Hack Nerd Font (19 MB) for your user, set as the font of the PowerShell, Command Prompt, Git Bash and WSL profiles through a file of ouija's, and as the font of `profiles.defaults` in your `settings.json`, since some builds of Windows Terminal (the zip one) ignore that file. ouija changes one line there, marked `/* ouija */`, keeps your comments, reads the file back and puts it back as it was if the font did not take. A font you set there yourself is never replaced, and each `settings.json` is copied once to `settings.json.ouija-bak` first | `ouija font remove`, or delete `%LOCALAPPDATA%\Microsoft\Windows Terminal\Fragments\ouija` and the line marked `/* ouija */` |
| Windows Terminal, ouija inside WSL | The same font and file, installed on the Windows side from WSL (`reg.exe` and `/mnt/c`). Close all the Windows Terminal windows and open it again to see it | `ouija font remove`, run in WSL |

`ouija font remove` undoes all of it: the fonts, the fontconfig file, the Windows
Terminal file and its line in `settings.json`, and `OUIJA_ICONS`. A font you
installed yourself stays. The download is the Nerd Fonts release, pinned to one
version and checksum.

### On a Mac

First have `v0.25.1` or newer: `ouija version` says which one you have, and
`ouija update` installs the latest. The versions before it have no `ouija font`
command, and could show squares after installing the font.

Then, what to do depends on the terminal you open ouija in:

| Terminal | Do |
|---|---|
| Ghostty, kitty, WezTerm | Nothing: the icons are there |
| Terminal, the one that comes with the Mac | [Let ouija set it up](#terminal) |
| iTerm2 | [Install the font and choose it](#iterm2) |
| VS Code, Warp, any other | [Choose the font and turn the icons on](#vs-code-warp-and-the-others) |

#### Terminal

1. In Terminal, outside tmux, run:

   ```sh
   ouija font install
   ```

2. Quit Terminal with **Cmd+Q**. Closing its windows is not enough: it reads the fonts
   only when it starts.
3. Open Terminal again, and then ouija.

Still the plain symbols? The command sets the font of the **default** profile, and your
window may use another one. Choose the font in the profile you use: **Terminal ›
Settings › Profiles**, your profile, **Text › Font › Change**, and pick **Hack Nerd Font
Mono**. Then quit with Cmd+Q and open it again.

You can use another Nerd Font. Pick the one whose name ends in **Nerd Font Mono**: up to
`v0.25.1`, ouija does not recognize those that end in just **Nerd Font**.

#### iTerm2

These steps need a version newer than `v0.25.1`, which does not look at the font of
iTerm2 yet: with that one, follow the steps of [the others](#vs-code-warp-and-the-others).

1. In iTerm2, outside tmux, run:

   ```sh
   ouija font install
   ```

   It installs the font and does not change the settings of iTerm2: the next step is yours.
2. Open **iTerm2 › Settings › Profiles**, your profile, **Text**, and in **Font** choose
   **Hack Nerd Font Mono**.
3. On the same screen, look at **Use a different font for non-ASCII text**. Leave it off. If
   you need it on, choose **Hack Nerd Font Mono** there too: iTerm2 draws the icons with
   that second font.
4. Quit iTerm2 with **Cmd+Q**, open it again, and then ouija.

#### VS Code, Warp and the others

ouija cannot see which font these terminals use, so it keeps the plain symbols until you
say that the icons are there. `ouija font install` does nothing in them.

1. Install a Nerd Font, with [Homebrew](https://brew.sh):

   ```sh
   brew install --cask font-hack-nerd-font
   ```

2. Choose **Hack Nerd Font Mono** in the settings of the terminal. In VS Code, in
   `settings.json`:

   ```json
   "terminal.integrated.fontFamily": "Hack Nerd Font Mono"
   ```

3. Turn the icons on for that terminal only. In `~/.zshrc`, for VS Code:

   ```sh
   [ "$TERM_PROGRAM" = "vscode" ] && export OUIJA_ICONS=always
   ```

   In iTerm2 the name is `iTerm.app`, and in any other, what `echo $TERM_PROGRAM` prints.
4. Quit the terminal with **Cmd+Q**, open it again, and then ouija.

Write `always`, not `nerd`: `nerd` does nothing in these. If you see squares, the
terminal is not using the font: go back to step 2, or take the line out.

#### Check that it worked

In the same terminal, run `ouija doctor`. The line **icons** says `Nerd Font icons` when
they are on, and otherwise why not and what to do. With `always` it says so without looking
at the font: there, look at the icons of ouija yourself.

### After installing the font

A terminal reads its fonts only when it starts, so the one that was open while
the font was installed does not have it: it would draw a square where each icon
should be. ouija knows this and keeps the plain symbols there until the terminal
has been restarted. Close the terminal, **every window of it**, and open it again.
Terminator is the one that surprises: it keeps a single process for all its
windows, so closing a window does not restart it. Quit it (`pkill terminator`)
or open a fresh one with `terminator --no-dbus`. On a Mac, quit Terminal or
iTerm2 with Cmd+Q: closing the windows leaves it running.

### If the icons do not come

Run `ouija doctor` and read the line **icons**: it says why ouija draws what it
does and, when there is one, the command that fixes it.

In Windows Terminal, and in Terminal and iTerm2 on a Mac, ouija looks at the font of your
profile each time it starts. If you pick another one that is not a Nerd Font (Consolas,
Menlo), the plain symbols come back by themselves. `ouija font install` sets the Nerd Font
again, except in iTerm2, where you choose it. The round
ends need a Nerd Font or a Cascadia as well.

xterm and rxvt draw only the one font they were given, so ouija keeps the plain
symbols there whatever is installed.

[`OUIJA_ICONS`](../reference/environment.md) decides instead of ouija:
`OUIJA_ICONS=plain` keeps the plain symbols, and `OUIJA_ICONS=always` draws the
icons without looking, for a terminal you know has them. With `always`, a terminal
that lacks them shows squares.

JetBrains Mono is the font these pictures use.

## Verify

```sh
ouija version
# ouija 1.2.3 — a release; a build from source before the first release says 0.0.0
```

---

🔮 ouija docs — [Index](../index.md) · [Configure](configure.md)
