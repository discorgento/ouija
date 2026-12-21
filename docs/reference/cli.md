🔮 ouija docs · [Index](../index.md)

---

# CLI reference

> Full reference for the `ouija` command (including `ouija mcp`) and the
> standalone `ouija-mcp` binary. Audience: reference

## ouija

### `ouija`

On a terminal, opens the workspace. When piped or scripted, it prints the help,
like `ouija help`. The chat is `ouija chat`.

The projects of the last run come back with their tabs, folders and the names
you gave them. The agents that ran in them are started again where ouija knows
their folder, resuming their conversations where they can
([which command, and where](../how-to/workspace.md#come-back-later)); the other
terminals open only when you go in. All this is saved in
`$XDG_STATE_HOME/ouija/workspace.json` (default
`~/.local/state/ouija/workspace.json`, mode 0600). Only one workspace is open at
a time, held by `workspace.json.lock` beside it: a second `ouija` says so and
exits with code 1.

**`+ New project`** opens a project with a terminal
running your shell, in the directory ouija started in: `cd` into the project's
folder and run what you want there (`claude`, `opencode`, `codex`,
`ouija chat`…). The terminals run **without** ouija's sandbox, and end when ouija
does.

- **Tabs and splits.** A project takes more tabs (**`+`** on the tab bar), and a
  tab shows up to four terminals side by side (**`split`**). A new one starts in
  the folder of the terminal it was opened from.
- **Projects.** The sidebar names each after the folder of its first terminal
  (`~` for the home folder), with the git branch checked out there.
- **Order.** Projects and tabs can be dragged into another order, also from a
  terminal. Reordering tabs does not change the project's name, folder or branch.
- **Names.** `r` renames a tab and `R` a project. A right click on a project
  renames it, and one on a tab opens the tab's menu, with **Rename**; neither
  switches to what it acts on. A given name (at most 40 characters)
  stays whatever the folder or the command becomes; a split tab still shows
  ` +N`. Saving the field empty brings the automatic name back. In the box,
  `Enter` saves, `Esc` cancels and every other key is typed.
- **Agents.** The sidebar lists, by project, the terminals running `claude`,
  `opencode`, `codex`, `ouija`, `gemini`, `aider`, `copilot`, `cursor-agent`,
  `crush`, `amp`, `agy` (Antigravity), `goose`, `qwen` or `kimi`, or any command you add to
  [`agents`](config-schema.md) in the config; a click goes to one, or to the
  project. Each shows its tab and the tab's name, or else its own (`#2 auth-fix`, `#1 claude`), and its
  place in the tab when it shares one (`#3[2] api`). The last
  line you sent an agent, read from your keys and from its message box on the
  screen, shows under it, and is not saved; `/` commands, numbers
  and answers like `y` or `yes` do not replace it. With the sidebar hidden,
  its button counts the agents that wait.
- **Agent states.** Each is shown as `idle` (`●`), `working` (spinner), `done`
  (`✓`), `error` (`✗`) or `waiting` (`!`), read the same way for every agent:
  from what it says with [`ouija status`](#ouija-status-workingwaitingdoneidle)
  in its hooks, if it does; else from its terminal's title and progress, its
  bell and notifications, and its screen, where after you send something a
  screen that keeps changing means working, and common phrases tell approvals,
  questions and errors. Read from the screen, it can be wrong. Done, error and waiting
  ring the terminal's bell and play a soft tone of ouija's own, a different one
  for each (three notes rising, two falling, a double knock). The terminal you are
  typing into is heard too, but gets no balloon and no inbox entry.
- **Closing.** Projects, tabs and terminals each have a `×`. Closing one that
  still runs, or quitting while any does, asks first: `y` confirms, `Esc`
  cancels, and `←` / `→` then `Enter` choose a button (Cancel is the selected
  one). Removing a project does not touch your files.

Folders, commands, and so agents, are followed on Linux, macOS and Windows,
untried with real agents on the last two. A terminal's folder is that of the
agent it runs, or else of its shell. On Windows, which has no foreground command,
an agent left in the background is listed too. On other systems no folder is
followed and no agent is listed.

| Where | Key | Mouse | Action |
|---|---|---|---|
| Board | `↑` / `↓`, `k` / `j` | wheel | Move over the button and the projects; over a list of the sidebar that does not fit, the wheel scrolls it instead, also while typing |
| Board | `←` / `→`, `h` / `l` | click a tab | Change the project's tab |
| Board | `Tab` / `Shift+Tab` | click a terminal | Change the focused terminal of a split tab |
| Board | `Enter` | click | On the button: new project. On a project: type into its terminal |
| Board | `t` | click `+` | New tab |
| Board | `s` | click `split` | Another terminal in the tab |
| Board | `x` | click a terminal's `×` | Close the focused terminal; a tab goes with its last one, and a project with its last tab |
| Board | | click a tab's `×` | Close the tab |
| Board | `n` | click `+ New project` | New project |
| Board | | click an agent on the welcome screen | New project that starts that agent |
| Both | `T` (board) or `Alt+Shift+T` | | Bring back the tab closed last, with its agents in their conversations |
| Board | `C` | | Choose which of the closed tabs to bring back |
| Board | `o` | drag a tab onto `☾ limbo` | Rest the active tab, or the one dragged, in Limbo: its terminals end, and it waits to be invoked back. Only a tab whose terminals all run agents ouija can resume, and not a pinned one ([how](../how-to/workspace.md#rest-tabs-in-limbo)) |
| Both | `O` (board) or `Alt+Shift+O` | click `☾ limbo` on the tab bar | Open or close the Limbo list: `Enter` or a click invokes a tab back, with its agents in their conversations; `x`, its `×` or a right click forgets it, after asking. Kept between runs |
| Limbo list | `←` / `→` | click `‹` / `›` | How long a tab stays out of sight before ouija asks to rest it: `off`, `1h`, `2h` (default), `4h` or `8h`. Kept between runs |
| Both | `/` (board) or `Alt+Shift+F` | | Go to a project or tab by name: type to filter, ↑ ↓ to move, enter to go |
| Both | `f` or `Ctrl+F` (board) or `Alt+Shift+S` | | Find text in the output of the terminal: type to filter its lines, ↑ ↓ to move, enter to scroll to the line. The last 10000 lines are kept |
| Both | `e` (board) or `Alt+Shift+E` | click `files` | Open or close the file card: type to find by name, `→` `←` to move among folders, `Enter` to type the file, marked line or folder into the tab's agent without submitting it, `Ctrl+C` to copy, `Ctrl+F` to search it, click in it or `Ctrl+E` to edit and `Ctrl+S` to save ([all editor keys](../how-to/files.md#edit)), `Ctrl+O` to open it in another app, `Esc` to close ([how](../how-to/workspace.md#look-at-files)) |
| Both | `g` (board) or `Alt+Shift+G` | click `changes` | Open the card that reviews and commits what changed, with the history and the branches, in a git repository ([how](../how-to/workspace.md#review-and-commit-changes)) |
| Both | `D` (board) or `Alt+Shift+D` | click `docker` | Open the card of the containers, with their logs and the CPU and memory they take, where the `docker` command is installed ([its keys](../how-to/workspace.md#look-at-your-containers)) |
| Both | `B` (board) or `Alt+Shift+L` | click `liber` | Open or close the notes of the tab in sight: type to write, drag over the text to copy it, right-click to send it to the agent, the wheel or its bar to scroll it, `Esc` or its `×` to close; right-click text copied from a terminal to send it here. Kept with the tab, in Limbo and between runs; sent to an agent only when you ask ([how](../how-to/workspace.md#keep-notes-in-liber)) |
| Both | `w` (board) or `Alt+Shift+W` | click `plugins` | Open the box that turns the plugins on or off: `↑` `↓` to choose, `Space` to turn one on or off, `a` for all, `Esc` to close. A plugin that is off has no button and no keys, and runs nothing. Kept between runs ([how](../how-to/workspace.md#turn-plugins-on-or-off)) |
| Board | `m` | | Mute or unmute the bell and the sound when an agent is done, fails or waits; also the `♪ on` / `♪ off` button in the AGENTS heading. Kept between runs |
| Board | `[` / `]` | | Lower or raise the volume of the tones, from 0 (silent) to 4; also the `-` / `+` buttons and the staircase in the AGENTS heading, beside `on` / `off`, where a click on a step sets the level. The terminal's bell has no volume and stays with `m`. Plays a sample (not at 0), and unmutes. Kept between runs |
| Board | `r` | | Rename the active tab |
| Board | `R` | | Rename the selected project |
| Board | `N` | right click its header | Rename the focused terminal of a split tab |
| Board | `Space` | right click a tab | Open the menu of the active tab (a right click opens that of any tab, without switching to it): **Rename** `r`, **Pin** or **Unpin** `p`, **Rest in Limbo** `o`, **Remind me…** `m` (**Cancel reminder** while one waits), **Close** `x` |
| Both | | right click a project | Rename that project, without selecting it |
| Board | `p` / `P` | click the `⚑` of a tab / a project | Pin the active tab / the selected project: it moves to the front, and closing it asks to unpin it first. Kept between runs |
| Board | `d` / `Delete` | click a project's `×` | Remove the project from ouija |
| Board | `a` | | Go to the agent that needs you: waiting, then error, then done |
| Both | `i` (board) or `Alt+Shift+I` | click the `✉` | Open or close the list of what the agents told you ([its keys](../how-to/workspace.md#see-what-each-one-is-doing)) |
| Board | `b` | click `«` / `»` | Fold the sidebar into a narrow rail, or show it whole ([how](../how-to/workspace.md#fold-the-sidebar)) |
| Board | | drag the line over AGENTS; double click it | Share the sidebar between projects and agents, or leave it to ouija again. Kept between runs |
| Board | `F` | click `feedback` | Report a problem or send feedback ([how](../how-to/workspace.md#report-a-problem-or-send-feedback)) |
| Board | `z` | | Show the focused terminal of a split tab alone, or all again |
| Board | `<` / `>`, `-` / `+` | drag a divider | Resize a split: the divider between columns, between rows |
| Board | `=` | double click a divider | Split the tab evenly again |
| Board | `Shift+↑` / `↓`, `K` / `J` | drag a project, on the rail too; dragging an agent moves its tab among those of the project | Move the selected project up or down |
| Board | `Shift+←` / `→`, `H` / `L` | drag a tab | Move the active tab left or right |
| Board | `u` | click the update card | Restart into a new version, once [installed](../how-to/install.md#updates) (not on Windows), or see why it was not |
| Both | | drag over a terminal | Copy its text |
| Board | `?` | | Show the keys |
| Board | `q`, `Ctrl+Q` or `Ctrl+C` | | Quit. `Ctrl+Q` and `Ctrl+C` always ask first; `q` asks while a terminal runs |
| Both | `Alt+Shift+←` / `→` | click a tab | Previous or next tab |
| Both | `Alt+Shift+↑` / `↓` | click a project | Previous or next project |
| Both | `Alt+Shift+A` | click an agent | Same as `a` |
| Both | `Alt+Shift+Z` | | Same as `z` |
| Terminal | `Ctrl+Q` | click the sidebar | Back to the board; every other key, but those above, goes to the terminal |

Clicks and the wheel over a terminal reach the programs that ask for the mouse.
For the others the wheel scrolls back through the output (typing returns to the
present), or sends arrow keys while they use the whole screen. A terminal with a
history shows a bar at the right of its text, amber while scrolled back: click it
to go to that place, or drag it, whatever the program asked for. `Shift+PgUp` and
`Shift+PgDn` scroll the focused terminal back and forward by a page, and
`Shift+wheel` scrolls the one under the mouse, whatever the program asked for: a
terminal that has the mouse, or all the screen, still has its history that way.

Dragging over a terminal selects its text, and releasing copies it, through the
system's clipboard and the terminal (OSC 52). Hold the mouse at the top or bottom edge
and the terminal scrolls, to select its earlier output too. An agent still gets the clicks; other programs that ask for the mouse
keep the drag too. `Shift`+drag selects with your own terminal instead (in most
terminals).

Keys held with `Shift`, `Alt` or `Ctrl` reach the program as xterm sends them;
`Shift+Enter` arrives as `Alt+Enter`, which agents and shells take as a new line.
Your terminal has to report them: some keep a few for themselves.

The screen keeps your terminal's background, unless
[`OUIJA_BACKGROUND`](environment.md) asks for another. On a light one, the text
takes the terminal's own color and the accents go darker; a terminal that does not
tell its background is taken for a dark one. A terminal of sixteen colors gets dark
fills in black, and a real xterm gets every color, though it calls itself `TERM=xterm`.

Buttons and tabs get round ends on Ghostty, kitty, WezTerm and VS Code, which draw
them with any font; on
Windows Terminal when the font of the profile has them (a Nerd Font or a Cascadia); on iTerm2 when the profile has `Draw Powerline Glyphs` on; and on
other local Linux terminals when a whole Nerd Font or Powerline font is installed
that the terminal had loaded when it started. `OUIJA_ROUND=1` or `OUIJA_ROUND=0` turns them on or off.

The icons of the buttons are the Nerd Font ones where the terminal can draw
them, and Unicode symbols any terminal shows elsewhere:
[Sharper icons](../how-to/install.md#sharper-icons-optional) tells how to get
them, and [`OUIJA_ICONS`](environment.md) chooses.

### `ouija help`

Prints the totem list and usage summary.

### `ouija version`

```
ouija 1.2.3   # 0.0.0 for a build from source before the first release
```

`ouija -v` / `ouija --version` are aliases.

### `ouija install [--dir DIR] [--with-chat|--no-chat] [--with-font|--no-font|--remove-font] [--no-path]`

The end of an install, run by the install scripts after they have downloaded,
checked and put the binaries in place (steps 4 to 6 of 6). It asks whether to
add `DIR` to your `PATH` (a line in the shell's rc file, or the user `PATH` in
the registry on Windows), whether to install the
[icon font](../how-to/install.md#sharper-icons-optional), and whether to set up ouija's
own chat, which runs `ouija setup`. Without a terminal it asks nothing and says
what to do next. [`ouija font install`](#ouija-font-install--remove) installs the font later.

| Flag | Default | Description |
|---|---|---|
| `--dir` | where this `ouija` is | The folder the binaries were put in |
| `--with-chat` | `false` | Also set up the chat, without asking |
| `--no-chat` | `false` | Only the workspace: do not ask about the chat. Not with `--with-chat` |
| `--with-font` | `false` | Install the icon font, without asking |
| `--no-font` | `false` | Do not ask about the icon font. Not with `--with-font` |
| `--remove-font` | `false` | Undo the icon font: its files, the fontconfig file, the Windows Terminal file and its line in `settings.json`, and `OUIJA_ICONS`. Goes alone |
| `--no-path` | `false` | Do not touch the `PATH` |

### `ouija font install | remove`

Installs the [icon font](../how-to/install.md#sharper-icons-optional), or undoes
it, on Linux, macOS and Windows. `install` sets the terminal up as well, and where
ouija cannot be sure that the icons would show it installs nothing and says so:
the plain symbols stay. `remove` takes away only what ouija installed.

```sh
ouija font install
ouija font remove
```

### `ouija update [--check] [--rollback]`

Installs the latest stable release over the running ouija, `ouija-mcp` included,
after checking it ([how](../how-to/install.md#updates)). An ouija that is open
keeps its version until it is started again. A terminal shows the download as a
bar; when the icon font could be set up here and is not, the command ends with a
line saying so.

| Flag | Default | Description |
|---|---|---|
| `--check` | `false` | Only say whether there is a newer version; install nothing |
| `--rollback` | `false` | Put back the version the last update replaced, and keep the one left from being installed on its own ([details](../how-to/install.md#go-back-to-an-earlier-version)). Not with `--check` |

A build from source is not replaced: the command says how to update it and exits
with code 1. With `--check` it prints the latest release and exits with 0. The
`update` mode of the config does not apply to this command.

### `ouija uninstall [--yes]`

Takes ouija off the machine the way the install put it there: the `ouija` and
`ouija-mcp` programs (and what an update or a rollback leaves beside them), the
`PATH` line the install wrote, or the entry in the user `PATH` on Windows, and the
[icon font](../how-to/install.md#sharper-icons-optional) with its settings. Your
settings and projects stay, and the command says where. It asks first; without a
terminal it needs `--yes`.

| Flag | Default | Description |
|---|---|---|
| `--yes` | `false` | Do not ask before removing |

### `ouija setup`

Interactive wizard for the global config, in three steps:

1. The provider, each with a one-line description.
2. That provider's API key, with the page to get one. Ollama needs no key, so
   the wizard skips this step. With a key already saved, a blank field keeps it.
3. The default model, listed from the provider's API with the key just typed.
   Suggested models come first, marked ★; type `/` to search a long list.

Writes the global config (`0600`): `~/.config/ouija/config.json` on Linux,
`~/Library/Application Support/ouija/config.json` on macOS,
`%AppData%\ouija\config.json` on Windows.

### `ouija init`

Interactive wizard for the project config. Reads the global defaults and lets
you override the provider, model and API key. Needs an existing global config,
so run `ouija setup` first.

Writes `.ouija/config.json` in the current directory and trusts it (see
`ouija trust`).

### `ouija trust [--revoke] [--yes] [<path>]`

Trusts the project config that discovery finds from the current directory (or
from `<path>`). It first prints, in full, the security-sensitive keys the file
sets (the
[trust-only keys](config-schema.md#project-config-ouijaconfigjson)), then
asks `Trust this config? [y/N]`. Invisible and control characters in what
it prints (a hidden instruction in a `systemPrompt`, for example) show as
`\u{XXXX}`, with a warning. Until you trust the file, ouija ignores or
limits those keys with a warning, and any change to the file needs
`ouija trust` again.

| Flag | Effect |
|---|---|
| `--yes`, `-y` | Trust without asking, for scripts. Without a terminal, `ouija trust` refuses unless it is given |
| `--revoke` | Forget the trust recorded for the file |

Files written by `ouija init` and by the chat are trusted automatically. See
[Project trust](../explanation/security.md#project-trust).

### `ouija agents [list | add <name>… | remove <name>…]`

The commands the [workspace](../how-to/workspace.md#come-back-later) lists as
agents besides the ones it knows (`claude`, `codex`, `agy`…). `add` and
`remove` change `agents` in the global config; `list`, the default, prints them.
A name is the command's plain name: letters, digits, `.`, `_` and `-`, at most
32. They start again by that name, with no conversation to resume, from the next
start of the workspace. No project's config can set them.

### `ouija status <working|waiting|done|idle>`

For an agent's hooks: tells the [workspace](../how-to/workspace.md#let-the-agent-say-what-it-does)
what the agent in this terminal does. While an agent says it, its screen is not
read. Anything after the word is ignored (Codex adds JSON to its `notify`
command), and out of a terminal of the workspace it does nothing, so a hook set
for every run never fails the agent.

### `ouija config`

Alias for `ouija setup`.

### `ouija generate totem`

Interactive scaffold for a new totem (an agent workflow you run with
`ouija <totem>`). Prompts for a name and description, writes
`totems/<name>/<name>.go`, then runs `go generate ./totems/` and
`go install ./cmd/ouija`.

With `--external [dir]`, it scaffolds a standalone Go module instead, for
agents that live in your own repository rather than in ouija's: `go.mod`, the
totem, a one-line `cmd/<name>/main.go` host on `bootstrap.Main`, `README.md`
and `.gitignore`. It then runs `go mod tidy` and builds the binary.

```sh
ouija generate totem --external [dir]
```

### `ouija learn [<fact>]`

With a fact, saves it to `docs/knowledge.md`; with no argument, prints the
current knowledge. ouija injects the facts into the chat's system prompt and
into the `task` totem's scout (the agent that first surveys the code). A fact
that starts with `-` goes after `--`, so it is not read as a flag:
`ouija learn -- "-v means verbose"`.

### `ouija doctor`

Checks the local setup and prints one line per check:

| Line | What it checks |
|---|---|
| `version`, `binary` | This binary's version and location |
| `updates` | What ouija does about new releases (`auto`, `notify`, `off`), whether this build updates itself, and a warning for a mode it cannot read |
| `on PATH` | The `ouija` on `PATH`; a warning when it is missing or is a different binary, since harnesses run that one |
| `global config`, `defaults` | The global config file, and whether it sets a default provider |
| `project config` | The project config discovery found, if any |
| `provider`, `config` | The resolved provider, whether its API key is set, and whether the merged config is valid |
| `provider API` | A live check that the key works and the model exists at the provider |
| `bash sandbox` | On, off, or not enforceable here (a warning for the default sandbox, which then runs bash unconfined; a problem when the config asked for it), and how to turn it on where the machine supports it |
| `bash jobs` | Linux, sandbox on: whether each command gets a PID namespace of its own, so nothing it starts outlives it; a warning where user namespaces are forbidden |
| `totems` | The registered totems |
| one line per harness | Whether `ouija mcp` is registered with OpenCode, Claude Code and Cursor |
| `agent <name>` | Each command added with [`ouija agents`](#ouija-agents-list--add-name--remove-name), and whether it is on `PATH` (an alias of your shell is not) |
| `look` | How the workspace looks in this terminal: round ends or not, and whose background, with the variables that change each |
| `icons` | Why the workspace draws the icons it does, and where it shows the plain symbols, the command that fixes it (`ouija font install`), that the font is installed but the terminal does not draw it yet, or that the font of the terminal's profile is no longer a Nerd Font |
| `ouija status` | Run in a terminal of the workspace: whether what an agent's hooks say reaches it. It writes a file of its own, so no agent's state changes |

```sh
ouija doctor
```

The output is a checklist with ✓ (ok), · (info), ! (warning) and ✗
(problem). The exit code is 0 when there are no problems, and 1 when it finds
at least one (e.g. a missing API key for a provider that needs one, an invalid
config, no totems registered).

### `ouija chat [--continue] [--config <file>] [--trace-file <file>]`

Interactive terminal UI (TUI, built with Bubble Tea): a chat that knows the
project, with file tools, write and exec tools (subject to approval), token
streaming and conversation history.

| Flag | Default | Description |
|---|---|---|
| `--config` | `""` | Explicit config path |
| `--trace-file` | `""` | Write a Perfetto/Chrome Trace JSON file |
| `--continue`, `-c` | `false` | Resume this project's latest conversation (`/sessions` picks an older one) |

ouija saves each conversation after every reply, with mode 0600, under the
user cache directory (`ouija/sessions/`, one directory per project, keeping the
latest 30). A conversation holds what the tools read, so ouija never writes it
into the project.

When the TUI exits, ouija prints to stderr a summary card first (only when the
session had messages): time, messages, tokens, model, cost (when pricing is
set) and the files changed. Then it always prints the session's span tree (the
timed steps of the session). `--trace-file` also writes the Perfetto JSON
file.

#### Slash commands (inside the TUI)

| Command | Description |
|---|---|
| `/clear` | Clear chat history |
| `/retry` | Ask the last message again; the new reply replaces the last one (files already changed stay changed) |
| `/changes` | List the files ouija changed in this session, with their `+N −M` |
| `/<totem> [what]` | Run a totem inside the chat: `/task <what>`, `/doc <what>`, `/sticker`, or any totem you register. The chat draws its runs live, then shows the result (`task` also saves the plan to `docs/task-plan.md`) |
| `/learn [fact]` | Teach ouija a fact about the project (saved to `docs/knowledge.md` at the project root, read by every later chat and `/task`); alone, list what it knows |
| `/sessions` | Resume an earlier conversation of this project |
| `/theme [name]` | Pick the color theme (`ouija`, `catppuccin`, `dracula`, `mono`) from a list with each one's colors. It applies at once: the chat restarts and restores the conversation (on Windows, it applies at the next start) |
| `/undo` | Undo ouija's latest file change: a `write_file`, `edit_file` or `delete_file` on a file, or an edit made in the editor. It cannot undo `bash` commands or a deleted directory. Repeat to go further back |
| `/save [file]` | Export the conversation to Markdown |
| `/model [name]` | Show or switch the model (with an interactive picker) |
| `/provider [name] [model]` | Show or switch the provider and model; Enter on `/provider` or `/provider <name>` opens a picker, so you always choose the model |
| `/permit [tool] [allow\|ask\|deny]` | Show or set a tool's permission level |
| `/debug` | Toggle debug logging |
| `/help` | Show all commands and keyboard shortcuts |

#### Keyboard shortcuts

| Shortcut | Action |
|---|---|
| `Esc` | Cancel the generation / clear the queue of pending messages |
| `Ctrl+Y` | Copy the last assistant response to the clipboard |
| `Ctrl+T` | Show or hide each turn's tool calls one per line, with the span tree |
| `Alt+Y` | Copy the last code block to the clipboard |
| `Ctrl+F` | Search the conversation: matches highlighted, `Enter`/`↓` next, `↑` previous, `Esc` close |
| `Ctrl+R` | Search the messages you sent; `Enter` puts one back in the input box |
| `@` | Attach a project file to the message: a picker of the project's files, filtered as you type |
| `Ctrl+S` | Select mode: release the mouse so you can select text (press again to scroll with the wheel) |
| `Up` (empty input) | Load your last message for editing |
| `Alt+Up` / `Alt+Down` | Cycle through input history |
| `Shift+Enter` / `Alt+Enter` | Insert a newline |
| `Tab` | Accept the highlighted slash-command/autocomplete entry |
| `PgUp` / `PgDn` / `Home` / `End` | Scroll the transcript |
| `←` / `→` then `Enter` | In the approval prompt: pick Yes / No / Session / Cancel, plus Edit for `edit_file`; `delete_file` offers Delete / No / Cancel |
| `Ctrl+C` / `Ctrl+D` | Exit |

#### Tool categories

| Risk | Tools |
|---|---|
| Read-only | `read_file`, `grep`, `glob`, `list_dir`, `submit_result` |
| Write | `write_file`, `edit_file`, `delete_file`, `bash` |

Default permission: **allow** for the read-only tools (`read_file`, `grep`,
`glob`, `list_dir`) and **ask** for the write/exec tools (`write_file`,
`edit_file`, `delete_file`, `bash`). Configure it per tool with `/permit` or in
the project config.

### `ouija <totem> [task] [--set <key>=<value>]… [--config <file>] [--trace-file <file>] [--json]`

Runs a registered totem. The totem's input schema decides whether the task
is required: `sticker` and `review` run without one, while `task` and `doc`
reject a missing task before running. `--set key=value` (repeatable) passes a
named input that the totem declares, typed by its input schema. A `string`
input keeps the text as typed (`--set ticket=1234`); other inputs are read as
JSON (`3`, `true`, `["a","b"]`) when they parse, and as a string otherwise.

The built-in totems:

| Command | What it does |
|---|---|
| `ouija task "<what>"` | Analyses the code for a task (a scout, then passes per dimension, then a reconcile) and writes a plan to `docs/task-plan.md` |
| `ouija review` | Reviews the branch's changes: finds problems, has a skeptic verify each one, and reports what holds. Read-only |
| `ouija doc "<what>"` | Writes a client document verified against the code, as `.html`, `.pdf` (through headless Chrome) and `.md` under `docs/` |
| `ouija sticker` | Makes a laptop sticker from real project metrics, under `docs/sticker/` |

`ouija help` lists them all, totems you register included.

| Flag | Default | Description |
|---|---|---|
| `--config` | `""` | Explicit config path |
| `--trace-file` | `""` | Write a Perfetto/Chrome Trace JSON file |
| `--json` | `false` | Print the raw JSON result |

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success (also for `<command> --help`, which only prints the usage) |
| `1` | Config error or run failure |
| `2` | Usage error: unknown command or totem (with a suggestion for a typo), invalid flag, unexpected argument |

### Stderr output

- Config path: `[ouija] config: /path/to/.ouija/config.json`
- Error: `[ouija] error: <message>`
- Hint, after an error that has one: `[ouija] hint: <hint>`
- Spend of a failed run: `[ouija] <N> tokens, <M> steps`
- Stats of a successful run: `\n[ouija] <provider> · <model> · <tokens> tokens · <steps> steps` — the ` · $<cost>` suffix appears only when cost pricing is set

## ouija mcp

Serves MCP (Model Context Protocol) over stdio as JSON-RPC 2.0, or registers
the server with the agent harnesses (OpenCode, Claude Code, Cursor) it finds
on this machine.

```sh
ouija mcp            # serve MCP over stdio (what a harness launches)
ouija mcp serve      # the same as bare `ouija mcp`
ouija mcp install    # register ouija with OpenCode / Claude Code / Cursor
ouija mcp status     # show where ouija is connected
```

The standalone `ouija-mcp` binary runs the same server, for host configs that
launch it by name. `ouija-mcp --version` prints the version and exits without
starting the server.

| Feature | Detail |
|---|---|
| Protocol | JSON-RPC 2.0 over stdin/stdout |
| Tool prefix | `ouija_<totem>` (e.g. `ouija_task`, `ouija_review`, `ouija_doc`, `ouija_sticker`) |
| Transport | stdio |
| Budget | The engine budget applies to each call |
| Limits | A message over 4 MiB gets a parse error; at most 8 tool calls and resource reads run at once (more get `-32000`); an id still in use by a running request gets `-32600` |
| Resources | Regular files up to 10 MiB; binary files come as a base64 `blob`. Off when the server starts in `/`, the home folder or a folder above it |
| Broad root | Started in `/`, the home folder or a folder above it, the server refuses every tool call with a `CONFIG:` error naming the root: start it in a project folder. The home folder comes from both `$HOME` and the account database; when neither names one, any root fewer than three levels deep counts as broad |

`ouija mcp install` touches only the harnesses it detects (OpenCode, Claude
Code, Cursor), writes a `.bak` before it edits any config file, and never
overwrites an existing entry. You can safely re-run both `install` and
`status`.

### Tools exposed

Each registered totem becomes an MCP tool named `ouija_<name>`. Its arguments
are the totem's input schema: a single `task` string by default. A read-only
totem (`review`) carries `readOnlyHint`, so a host may run it without asking.
Config discovery follows the same rules as the CLI.

### Resources exposed

The server exposes a `ouija://project/{path}` resource that reads any file
within the project root, giving editor agents direct access to project files:

| URI pattern | Example | Returns |
|---|---|---|
| `ouija://project/{path}` | `ouija://project/src/main.go` | File contents |
| `ouija://project/` | `ouija://project/` | Project root listing |

The resource is sandboxed: `engine.SafeResolve` resolves its paths, blocking
both lexical escapes (`../../etc/passwd`) and symlinks that point out of the
project root, and it refuses protected paths (`.env`, `.ssh/*`, `/etc/*`) the
same way the built-in tools do.

### MCP server configuration

```json
{
  "mcp": {
    "ouija": {
      "type": "local",
      "command": ["ouija", "mcp"],
      "enabled": true
    }
  }
}
```

---

🔮 ouija docs — [Index](../index.md) · [Config schema](config-schema.md)
