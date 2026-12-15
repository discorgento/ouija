<p align="center">
  <img src="assets/banner.svg" alt="ouija: the agent summoning board" width="460">
</p>

<p align="center">
  <strong>The agent summoning board for your terminal: run Claude Code, Codex or any agent side by side, and see which one needs you.</strong>
</p>

<p align="center">
  <a href="https://github.com/discorgento/ouija/releases"><img src="https://img.shields.io/github/v/release/discorgento/ouija?include_prereleases&sort=semver" alt="Release"></a>
  <a href="https://github.com/discorgento/ouija/releases"><img src="https://img.shields.io/github/downloads/discorgento/ouija/total" alt="Downloads"></a>
  <a href="https://github.com/discorgento/ouija/actions/workflows/ci.yml"><img src="https://github.com/discorgento/ouija/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/github/go-mod/go-version/discorgento/ouija" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT license"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#keys-and-mouse">Keys and mouse</a> ·
  <a href="#also-included-ouijas-own-agent">Own agent</a> ·
  <a href="docs/index.md">Docs</a>
</p>

<p align="center">
  <img src="assets/workspace.gif" alt="The ouija workspace: a new project opens a terminal, claude starts in it, codex joins it side by side, opencode runs in a second project, and a shortcut goes back" width="800">
</p>

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh   # Linux, macOS
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex       # Windows
```

ouija is an **agent workspace** for the terminal. Each project gets its own
tabs and splits, you run whatever agent you want in them, and a sidebar shows
every agent that is running and takes you to it. No account, no API key, no
setup: your agents keep their own logins.

## Features

- **Any agent, as you already use it.** A terminal is a terminal: `claude`,
  `codex`, `opencode`, `gemini`, `aider`, a dev server or a plain shell.
- **Projects as workspaces.** Each keeps its own tabs, named after its folder or
  as you like, with the git branch beside it.
- **Up to four terminals side by side** in a tab: one agent writes while another
  reviews.
- **Look without leaving.** `files` (or `Alt+Shift+E`) opens a card to find, read,
  search, edit and save the project's files, and `Enter` types the file, line or
  folder you picked into your agent's prompt ([how](docs/how-to/files.md)).
- **Review and commit.** `changes` (or `Alt+Shift+G`) shows what your agents
  changed as a diff: mark files or hunks, commit, pull and push, switch or merge
  branches, and read the history as a graph.
- **Your containers at hand.** `docker` (or `Alt+Shift+D`) lists them by Compose
  project with their logs and the CPU and memory they take, and starts, stops,
  restarts, limits or opens a shell in one.
- **Notes for each tab.** `liber` (or `Alt+Shift+L`) keeps a page of your own
  notes per tab, which rests in Limbo and comes back with it.
- **Know who needs you.** The sidebar lists every agent by project and says
  whether it is idle, working, done, stuck on an error or waiting for you, with a
  sound when it stops, a bell ✉ with a balloon that takes you to it and an inbox, `i`,
  of all you have not opened. `a` jumps to the one that needs you.
- **Pin what you keep, rest what can wait.** A pinned project or tab stays first
  and will not close by accident (unpin it first); a closed tab comes back with `T`. A tab you need
  later rests in Limbo (`☾`): its agents end and free their memory, and invoking
  it brings them back in their conversations. When the agents of a tab stay quiet
  and out of sight for a while (two hours by default), ouija asks whether to rest it.
- **Comes back as you left it.** Projects, tabs and folders are restored, and
  your agents start again in the conversations they were in.
- **Stays up to date.** An installed release fetches the next one on its own and
  restarts into it when you press `u`; `ouija update` does it on demand.
- **Only what you use.** `files`, `changes`, `docker` and `liber` are plugins:
  `plugins` (or `Alt+Shift+W`) turns each on or off.
- **Mouse and keyboard.** Click tabs, buttons and `×`; switch tab or project with
  `Alt+Shift+arrows` without leaving the agent.
- **A real terminal.** Colors, scrollback with the wheel, paste, `Shift+Enter`,
  and your own terminal background.
- **One small binary**, written in Go. Closing anything that runs asks first.

## Quick start

Install with the command above, then:

```sh
ouija
```

1. Click an agent on the welcome screen (the ones found on your `PATH`), and it
   starts in the folder you ran `ouija` from. Or choose **+ New project** for a
   plain shell.
2. For another folder, `cd` into it first, then run your agent: `claude`,
   `codex`, `opencode`…

Open more with **+** (a tab), **split** (side by side) or another project. Press
`Ctrl+Q` to leave a terminal for the board, and `?` there for every key.

<p align="center">
  <img src="assets/screens/workspace-welcome.png" alt="The welcome screen: the ouija logo and the New project button, beside an empty sidebar" width="800">
</p>

<p align="center">
  <img src="assets/screens/workspace-changes.png" alt="The changes card: three files with one marked to commit, the history as a graph below them, and the diff of the marked file beside them" width="800">
</p>

## Updates

An ouija installed from a release keeps itself on the latest one: it looks when
the workspace opens and every 15 minutes after, installs the new version in the
background and shows an **Update ready** card at the foot of the sidebar.
Installing touches nothing that runs: the new version applies when you press `u`
(or click the card), which shows what is new and asks first, or the next time you
start ouija. On Windows, quit and open ouija again.

```sh
ouija update           # install the latest release now
ouija update --check   # only look
ouija update --rollback   # go back to the version before
```

Set `"update"` in the global config to `"notify"` or `"off"` to change that. The
first version with this has to be installed with the command at the top of this
page. Details, and what is verified: [Updates](docs/how-to/install.md#updates).

## Side by side

<p align="center">
  <img src="assets/screens/workspace-split.png" alt="Two projects in the sidebar, claude and codex side by side in the first, and the three running agents listed by project, with what each is doing" width="800">
</p>

Closing a terminal, a tab or a project that still runs asks first. Removing a
project never touches your files.

<p align="center">
  <img src="assets/screens/workspace-delete.png" alt="The question asked before removing a project: how many terminals end, and that files are not touched" width="800">
</p>

## Sharper icons (optional)

ouija's buttons use symbols every terminal shows, so nothing is needed. With a
[Nerd Font](https://www.nerdfonts.com/), which Ghostty, kitty and WezTerm already
bring, the icons are sharper and all of a size. The installer offers to set one up
where your terminal will show them (`ouija font install` does it later, and
`ouija font remove` undoes it):

<p align="center">
  <img src="assets/screens/workspace-icons-nerd.png" alt="The workspace with the Nerd Font icons: a bell, a pin, a moon, a magnifier, a branch and a speaker" width="800">
</p>

Without one, the same buttons show the plain symbols:

<p align="center">
  <img src="assets/screens/workspace-icons-plain.png" alt="The same workspace with the plain symbols: an envelope, a flag, a crescent, a branch sign and a note" width="800">
</p>

How to install one on Linux, macOS and Windows: [Sharper icons](docs/how-to/install.md#sharper-icons-optional).

## Keys and mouse

| Key | Mouse | Action |
|---|---|---|
| `Ctrl+Q` | click the sidebar | From a terminal to the board |
| `Alt+Shift+←` / `→` | click a tab | Previous or next tab |
| `Alt+Shift+↑` / `↓` | click a project | Previous or next project |
| `a` (board) or `Alt+Shift+A` | click an agent | Go to the agent that needs you |
| `n` / `t` / `s` (board) | **+ New project**, **+**, **split** | New project, tab or split |
| `T` (board) or `Alt+Shift+T` | | Bring back the tab closed last |
| `C` (board) | | Choose which closed tab to bring back |
| `o` (board) | drag a tab onto `☾ limbo` | Rest the tab in Limbo, to invoke it back later |
| `O` (board) or `Alt+Shift+O` | click `☾ limbo` | Invoke a tab from Limbo, or forget it |
| `/` (board) or `Alt+Shift+F` | | Go to a project or tab by name |
| `f` or `Ctrl+F` (board) or `Alt+Shift+S` | | Find text in the terminal's output |
| `e` (board) or `Alt+Shift+E` | click `files` | Look at the project's files, and send one to the agent |
| `B` (board) or `Alt+Shift+L` | click `liber` | Write notes for this tab, only for you. Kept with the tab |
| `g` (board) or `Alt+Shift+G` | click `changes` | Review what changed, see the history as a graph, and commit |
| `D` (board) or `Alt+Shift+D` | click `docker` | See your containers, their logs and what they take; start, stop, limit or open a shell in one |
| `w` (board) or `Alt+Shift+W` | click `plugins` | Turn the plugins of the last line on or off. Kept between runs |
| `p` / `P` (board) | `⚑` | Pin the tab / the project: it stays first, and closing it asks to unpin it first |
| `i` (board) or `Alt+Shift+I` | click the ✉ | Open what the agents told you |
| `m` (board) | | Mute or unmute the bell and the sound of the agents |
| `[` / `]` (board) | click `-` `+` or a step | Lower or raise the volume of the tones |
| `r` / `R` (board) | right click a project | Rename the tab / the project |
| `N` (board) | right click its header | Rename a terminal of a split tab |
| | right click a tab | Its menu: rename, pin, rest in Limbo, close |
| `Tab` (board) | click a terminal | Choose a terminal of a split tab |
| `x` / `d` (board) | `×` | Close a terminal / remove the project |
| `b` (board) | `«` / `»` | Fold the sidebar into a narrow rail, or show it whole |
| `F` (board) | `feedback` | Report a problem or send feedback |
| `z` (board) or `Alt+Shift+Z` | | Zoom a terminal of a split tab |
| `<` `>` `-` `+` / `=` (board) | drag / double click a divider | Resize a split / even it out |
| `Shift+↑` / `↓` (board) | drag a project | Move the project |
| `Shift+←` / `→` (board) | drag a tab | Move the tab |
| `u` (board) | the update card | Restart into a new version, once installed |
| `?` (board) | | Every key |
| `q` (board) | | Quit |
| `Shift+PgUp` / `PgDn` | wheel | Scroll back through the output |
| | drag over a terminal | Copy its text |
| | `Shift` + drag | Select with your terminal instead (most terminals) |

The full guide: [Use the workspace](docs/how-to/workspace.md).

## What it does not do yet

- **No sandbox for your agents.** They run with your own permissions, as in any
  terminal. ouija's sandbox covers only its own harness, below.
- **Closing ouija ends what runs in it.** Agents are started again on the next
  run; a task they were in the middle of, and other programs, are not.
- **Agent states are read from the screen**, so they can be wrong, unless the
  agent's hooks report them with `ouija status`.
- **It asks before it trusts git or Docker it did not expect.** A repository
  whose config runs programs, and a Docker on another machine, wait for a `t`
  and a `y` first; see
  [When ouija asks you to trust something](docs/how-to/workspace.md#when-ouija-asks-you-to-trust-something).
- **Linux is where it is tested.** The workspace on macOS and Windows is untried
  with real agents.

## Also included: ouija's own agent

ouija also ships a coding agent of its own (a *harness*), for models you pay by
the token or run for free. Set it up once, then use it in a terminal of the
workspace, like any other agent, or anywhere:

```sh
ouija setup                # provider, key and model (Ollama or openrouter/free cost nothing)
ouija chat                 # chat with the project; every edit waits for your approval
ouija task "describe X"    # one-shot: a verified plan from several independent passes
```

<p align="center">
  <img src="assets/screens/chat-conversation.png" alt="A reply of ouija's chat with its tools, a failed test's output and the diff it applied" width="800">
</p>

- **Sandboxed by default**: its commands run with no network and no reads outside
  the project (Landlock and seccomp on Linux, Seatbelt on macOS), secrets are
  refused to its tools, and a project you did not write cannot reconfigure it
  until you run `ouija trust`. On Windows, and on Linux kernels without Landlock
  ABI v9, commands run unconfined and ask one by one.
  [Security model](docs/explanation/security.md).
- **Any model**: Anthropic, OpenAI, OpenRouter, OpenCode or Ollama.
- **Agents written in Go** (*totems*): `task`, `review`, `doc`, `sticker`, or
  your own, where each step is code the model cannot skip.
  [Add a totem](docs/how-to/add-totem.md) ·
  [Why totems](docs/explanation/totems.md).
- **In your editor**: `ouija mcp install` offers the totems to Claude Code,
  Cursor and OpenCode. [MCP integration](docs/how-to/integrate-mcp.md).

## Commands

| Command | What it does |
|---|---|
| `ouija` | The workspace |
| `ouija update` | Install the latest release (`--check` only looks, `--rollback` goes back) |
| `ouija uninstall` | Remove ouija, its `PATH` line and its icon font (asks first) |
| `ouija font install` | Install the icon font (`ouija font remove` undoes it) |
| `ouija version` | Print the version |
| `ouija agents add <name>` | List another command as an agent in the workspace |
| `ouija status <state>` | For an agent's hooks: tell the workspace what it does |
| `ouija chat` | The terminal chat: tools, streaming, approvals |
| `ouija task "..."` | Verified implementation plan: scout → N passes → reconcile → checklist |
| `ouija review` | Review the branch's changes: find problems → a skeptic verifies each → what holds |
| `ouija doc "..."` | Code-verified client document: HTML + PDF + technical MD |
| `ouija sticker` | Laptop sticker SVG from real project metrics |
| `ouija setup` / `ouija init` | Global defaults / per-project config |
| `ouija trust` | Apply a project config you did not write (permissions, allowlist, apiKey, provider/model, budget, rules, …) |
| `ouija learn "fact"` | Save project knowledge, used by the chat and the `task` totem |
| `ouija mcp [install\|status]` | Serve MCP over stdio, or register ouija with your editor's harness |
| `ouija generate totem` | Scaffold a new totem |
| `ouija doctor` | Diagnose config, provider key, sandbox and harness wiring |

Every command from `ouija chat` down belongs to ouija's own agent, though
`ouija doctor` checks the workspace too.
`ouija install` also exists, but the install script runs it for you: it asks
about the `PATH` and the chat. Flags, slash commands, shortcuts and exit codes:
[CLI reference](docs/reference/cli.md).

## Install

The installer at the top needs nothing else, and
[your agent can run it for you](docs/how-to/install.md#let-your-agent-install-it). To build from a checkout instead,
with **Go 1.27+**:

```sh
make install        # ouija and ouija-mcp → $GOBIN
```

Without `make`, run `go install ./cmd/ouija` (and `./cmd/ouija-mcp`). Both
binaries land in `$(go env GOBIN)`, or in `$(go env GOPATH)/bin` when `GOBIN` is
unset, and that directory must be on your `PATH`. [Install](docs/how-to/install.md)
covers the details, including `PATH` for each shell and how the installer
verifies what it downloads.

## Documentation

Full documentation in [`docs/`](docs/index.md):

| Tutorial | How-to | Reference | Explanation |
|---|---|---|---|
| [Getting started](docs/tutorial/getting-started.md) | [Workspace](docs/how-to/workspace.md) | [CLI](docs/reference/cli.md) | [Architecture](docs/explanation/architecture.md) |
| | [Install](docs/how-to/install.md) | [Config schema](docs/reference/config-schema.md) | [Security](docs/explanation/security.md) |
| | [Fix common problems](docs/how-to/troubleshooting.md) | | |
| | [Configure](docs/how-to/configure.md) | [Environment](docs/reference/environment.md) | [Totems](docs/explanation/totems.md) |
| | [Chat TUI](docs/how-to/chat.md) | [Trace schema](docs/reference/trace-schema.md) | [Engine](docs/explanation/engine.md) |
| | [Run a totem](docs/how-to/run-totems.md) | | |
| | [MCP](docs/how-to/integrate-mcp.md) | | |
| | [Add a totem](docs/how-to/add-totem.md) | | |
| | [Add a provider](docs/how-to/add-provider.md) | | |
| | [Contribute](docs/how-to/contribute.md) | | |

## Roadmap

- **One branch per agent.** Each agent works in its own git worktree, so none
  steps on another.
- **Agents race.** Send the same task to several agents side by side, and compare
  what each one did.
- **Answer from your phone.** When an agent needs you, the alert reaches your
  phone, and you approve or reply from there.
- **Agents that keep going.** Close ouija and your agents keep working.

## Contributing

`make check` runs gofmt, vet and the tests; CI adds staticcheck, actionlint,
zizmor, the race detector, three OSes and govulncheck. Releases are automated from
Conventional Commits. [CONTRIBUTING.md](CONTRIBUTING.md) ·
[Contribute guide](docs/how-to/contribute.md) · [Changelog](CHANGELOG.md)

### Contributors

<a href="https://github.com/discorgento/ouija/graphs/contributors">
  <img alt="Contributors" src="https://contrib.rocks/image?repo=discorgento/ouija&max=400&columns=20&v=4">
</a>

## License

[MIT](LICENSE). © 2026 [discorgento](https://discorgento.com/). Third-party licenses (fonts and Go dependencies) are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
