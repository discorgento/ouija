🔮 ouija docs · [Index](../index.md)

---

# Icons

> Sharper icons with a Nerd Font, on every terminal. Audience: user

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

## On a Mac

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

### Terminal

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

### iTerm2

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

### VS Code, Warp and the others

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

### Check that it worked

In the same terminal, run `ouija doctor`. The line **icons** says `Nerd Font icons` when
they are on, and otherwise why not and what to do. With `always` it says so without looking
at the font: there, look at the icons of ouija yourself.

## After installing the font

A terminal reads its fonts only when it starts, so the one that was open while
the font was installed does not have it: it would draw a square where each icon
should be. ouija knows this and keeps the plain symbols there until the terminal
has been restarted. Close the terminal, **every window of it**, and open it again.
Terminator is the one that surprises: it keeps a single process for all its
windows, so closing a window does not restart it. Quit it (`pkill terminator`)
or open a fresh one with `terminator --no-dbus`. On a Mac, quit Terminal or
iTerm2 with Cmd+Q: closing the windows leaves it running.

## If the icons do not come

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

---

🔮 ouija docs — [Index](../index.md) · [Install](install.md)
