🔮 ouija docs · [Index](../index.md)

---

# Getting started

> From zero to your agents running side by side in a few minutes. Audience: user

Steps 1 to 5 get you working. The rest is optional.

## 1. Install ouija

Run the line for your system in a terminal.

**Linux and macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows**, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

Check it with `ouija version`. Not found, or you want to build from source?
See [Install](../how-to/install.md).

## 2. Install an agent

ouija does not include any agent: it runs the ones you install. Each one is a
command-line tool (CLI) of its own. Install at least one and log in to it once:

| Agent | Command | Install |
|---|---|---|
| Claude Code | `claude` | [code.claude.com](https://code.claude.com/docs/en/setup) |
| Codex | `codex` | [OpenAI](https://learn.chatgpt.com/docs/codex/cli) |
| OpenCode | `opencode` | [opencode.ai](https://opencode.ai/docs) |
| Antigravity | `agy` | [antigravity.google](https://antigravity.google/cli) |
| aider | `aider` | [aider.chat](https://aider.chat/docs/install.html) |

Check it with its command, such as `claude --version`. Any other agent that
runs in a terminal works too.

## 3. Start your agent in ouija

1. Run `ouija`.
2. Click **+ New project**, or press `Enter`. A terminal opens.
3. In that terminal, go to your project:

   ```sh
   cd /path/to/your/project
   ```

4. Type the command of your agent and press `Enter`:

   ```sh
   claude
   ```

   The agent opens in the terminal and shows up in the sidebar under **AGENTS**.

`command not found`? The agent is not installed yet: see step 2.

## 4. Review what it changed

1. Press `Ctrl+Q`, then `g`. The **changes** card opens.
2. `↑` and `↓` go through the files. `Space` marks one, `c` writes the message,
   `Enter` commits.
3. `Esc` closes the card.

## 5. Add a second agent and come back

1. Press `Ctrl+Q`, then `s`. A second terminal opens beside the first: type the
   command of another agent, such as `codex`.
2. Quit with `Ctrl+Q`, `q`, `y`.
3. Run `ouija` again. Your project comes back, and each agent resumes its
   conversation.

That is all you need. Everything else is in
[Use the workspace](../how-to/workspace.md).

## 6. (Optional) ouija's own agent

ouija also ships an agent of its own, which calls a model itself. Set up a
provider once, with an API key, or Ollama with none:

```sh
ouija setup     # pick a provider, key and model
ouija doctor    # check that it works
```

Then, in your project:

```sh
ouija chat                                  # talk to it
ouija task "propose a refactor plan"        # or run a totem
ouija mcp install                           # or call it from your editor
```

Details: [Chat](../how-to/chat.md), [Run a totem](../how-to/run-totems.md),
[MCP integration](../how-to/integrate-mcp.md).

## Where to go next

| If you want to… | Read |
|---|---|
| Know the workspace well | [Use the workspace](../how-to/workspace.md) |
| Fix something that does not work | [Fix common problems](../how-to/troubleshooting.md) |
| Know every command and flag | [CLI reference](../reference/cli.md) |
| Write your own agent (totem) | [Add a totem](../how-to/add-totem.md) |

---

🔮 ouija docs — [Index](../index.md) · [Use the workspace](../how-to/workspace.md)
