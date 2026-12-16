🔮 ouija docs · [Index](../index.md)

---

# Getting started

> From zero to your agents running side by side in a few minutes. Audience: user

Follow this guide from top to bottom. Each step tells you what to run and what
you should see. Steps 1 to 5 are the workspace. Step 6 onwards sets up ouija's
own agent, which you can then run in the workspace like any other.

## 1. Install

The quickest way is the install script, which checks what it downloads and
asks up to three things at the end: whether to put ouija on your `PATH`, whether to
install the [icon font](../how-to/install.md#sharper-icons-optional), and whether you
want only the workspace (the default) or ouija's own chat too.

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh   # Linux, macOS
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex       # Windows
```

Or build it from a checkout, with Go 1.27+:

```sh
git clone https://github.com/discorgento/ouija.git
cd ouija
make install        # builds ouija + ouija-mcp into $GOBIN
```

Verify:

```sh
ouija version
# ouija 1.2.3   # 0.0.0 for a build from source before the first release
```

Not on your `PATH` yet? [Install](../how-to/install.md) explains where the
binary landed and how to fix it for your shell.

ouija does not come with the agents: it runs the ones you already have. Each
agent is a command-line tool (CLI) of its own, installed apart from ouija.
Install at least one and log in to it once in a normal terminal:

| Agent | Command | Install |
|---|---|---|
| Claude Code | `claude` | [code.claude.com](https://code.claude.com/docs/en/setup) |
| Codex | `codex` | [OpenAI](https://learn.chatgpt.com/docs/codex/cli) |
| OpenCode | `opencode` | [opencode.ai](https://opencode.ai/docs) |
| Gemini CLI | `gemini` | [GitHub](https://github.com/google-gemini/gemini-cli) |
| aider | `aider` | [aider.chat](https://aider.chat/docs/install.html) |

Check that it works: its command, such as `claude --version`, answers in your
terminal. Any other agent that runs in a terminal works too.

## 2. Open the workspace

```sh
ouija
```

You see the ouija logo, an empty sidebar and a **+ New project** button. Nothing
runs yet.

## 3. Open a project and run an agent

1. Click **+ New project**, or press `Enter`. A terminal opens with your shell.
2. Go to your project:

   ```sh
   cd /path/to/your/project
   ```

   The sidebar now names the project after that folder.
3. Start your agent: in that same terminal, type its command and press `Enter`,
   as you would in any terminal.

   ```sh
   claude      # or codex, opencode, gemini, aider…
   ```

   The agent opens inside the terminal and appears in the sidebar under
   **AGENTS**.

ouija has no button that starts an agent. Each agent is its own command-line
tool (CLI): you run it by its command, in a terminal of the workspace, the same
way you run it anywhere else. If the shell answers `command not found`, that
agent is not installed yet, or not on your `PATH`: see the table in step 1.

## 4. Review what it changed

Once the agent has changed something, look at it without leaving ouija:

1. Click **changes** on the last line, or press `Ctrl+Q` and then `g`. The button is there
   when the project is a git repository, and counts the files changed.
2. Move with `↑` and `↓` to see the diff of each file. `Space` marks one, `c`
   takes you to the message, and `Enter` commits.
3. Press `Esc` to close the card. Your agent went on working under it.

The rest of that line works the same way: **files** finds a file and sends it to the agent,
**docker** shows your containers, and **liber** keeps notes for the tab.
**plugins** turns off the ones you do not use.

## 5. Add a second one and come back

1. Press `Ctrl+Q` to reach the board, then `s`. A second terminal opens beside the
   first, in the same folder. Type the command of another agent in it, such as
   `codex`.
2. Press `Ctrl+Q`, then `q`, then `y` to quit.
3. Run `ouija` again. You are back on your project, and the agents start again
   in the conversations they were in.

Three habits worth having from the start: press `p` on the board to **pin** a tab
you never want to close by accident, `T` to bring back a tab you did close, and
`o` to rest in **Limbo** a tab you need only later: its agent ends and frees its memory, and
`O` brings it back in its conversation.

Everything else about the workspace is in
[Use the workspace](../how-to/workspace.md). You can stop here.

## 6. (Optional) Configure a provider

ouija's chat and totems call a model themselves, so they need a provider. If
you chose the chat in the installer, this step already ran.

```sh
ouija setup
```

The wizard asks three things: the provider, its API key (checked right away;
Ollama needs none), and your default model, listed live from the provider. It
writes everything to the global config with `0600` permissions:
`~/.config/ouija/config.json` on Linux, `~/Library/Application Support/ouija/`
on macOS, and `%AppData%\ouija\` on Windows.

No API key? Pick **ollama**. It runs locally and for free, as long as ouija can
reach an Ollama server.

Check the result:

```sh
ouija doctor
```

`doctor` prints a checklist of the config files, the provider and model it
will use, whether the key is present and works, whether the bash sandbox is
on, the registered totems (the agents ouija ships), and whether your editor's
harness knows about ouija. Each line is
marked ✓ for ok, · for information, ! for a warning, or ✗ for a problem.

## 7. (Optional) Run your first task

Go to **your own project**, because ouija analyzes the directory it runs in:

```sh
cd /path/to/your/project
ouija init                     # per-project config: provider, model, overrides
ouija task "describe this codebase and propose a refactor plan"
```

`task` runs **scout → N passes × dimensions → reconcile**. A scout first
surveys the codebase. Several independent passes then analyze it, each along
one dimension such as correctness or security. Finally, a reconcile step merges
their findings into one plan, which `task` prints with a checklist. Notice two
things:

- The plan is saved to `docs/task-plan.md` in the project.
- The last stderr line is your usage: `[ouija] anthropic · claude-opus-5-5 ·
  184320 tokens · 14 steps · $1.05`.

For raw data instead of formatted output, add `--json`. To see where the time
and tokens went, add `--trace-file run.json` and open the file in
[ui.perfetto.dev](https://ui.perfetto.dev).

## 8. (Optional) Open the chat

```sh
ouija chat
```

The chat is a full-screen terminal UI with the same tools and engine, but you
talk to it. Three behaviors are worth knowing on day one:

- **Read-only tools run immediately**; tools that write files or run commands
  ask for approval. Answer **Yes** to allow it once, **Session** to trust that
  exact file or command for the rest of the run, or **Edit** to change the
  proposed edit first.
- **You can type while the model works.** Your messages wait in a queue and go
  out when it finishes.
- **Commands run in a sandbox** on Linux and macOS: they write only inside the
  project and reach no network. When the sandbox blocks one, the model may ask
  to run it outside, and you approve that exact command in its own prompt.

Type `/help` inside the chat for every command and shortcut. The full workflow
is in [Use the chat TUI](../how-to/chat.md).

## 9. (Optional) Plug ouija into your editor

```sh
ouija mcp install   # detect OpenCode / Claude Code / Cursor and register ouija
ouija mcp status    # show where ouija is connected
```

MCP, the Model Context Protocol, lets these editors call outside tools.
Restart your editor afterwards, and the totems appear as tools named
`ouija_task`, `ouija_doc`, … Details in
[MCP integration](../how-to/integrate-mcp.md).

## Where to go next

| If you want to… | Read |
|---|---|
| Know the workspace well | [Use the workspace](../how-to/workspace.md) |
| Fix something that does not work | [Fix common problems](../how-to/troubleshooting.md) |
| Know every command and flag | [CLI reference](../reference/cli.md) |
| Tune budgets, permissions, allowlists | [Configure](../how-to/configure.md) |
| Understand the pipeline you just ran | [Architecture](../explanation/architecture.md) |
| Know exactly what ouija refuses to do and why | [Security](../explanation/security.md) |
| **Write your own agent (totem)** | [Add a totem](../how-to/add-totem.md) |
| Understand why totems are code, not prompt files | [Totems](../explanation/totems.md) |

---

🔮 ouija docs — [Index](../index.md) · [Use the workspace](../how-to/workspace.md)
