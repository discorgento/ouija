🔮 ouija docs

---

# ouija docs

Documentation for [ouija](https://github.com/discorgento/ouija), the agent
summoning board for your terminal: run Claude Code, Codex, OpenCode or any other agent
side by side in projects, tabs and splits, and see which one needs you.

ouija also ships an agent of its own (a *harness*): a chat, and agents written
in Go (*totems*) that work with several LLM providers. You can run it in the
workspace like any other agent.

New to ouija? Read the [README](../README.md) for an overview, or go straight
to [Getting started](tutorial/getting-started.md).

The docs are grouped by **what you are trying to do**, following the Diátaxis
scheme: learn, accomplish a task, look something up, or understand a design.
Every page follows
[`_style-guide.md`](_style-guide.md).

## Tutorial — "teach me"

| Doc | What it covers |
|---|---|
| [Getting started](tutorial/getting-started.md) | Install → open a project → run your agents; then ouija's own agent |

## How-to — "how do I do X"

| Doc | What it covers |
|---|---|
| [Use the workspace](how-to/workspace.md) | Projects, tabs, splits, pins, closed tabs, Limbo, the agent list, what comes back |
| [Look at and edit files](how-to/files.md) | Finding, copying, searching and editing files in the workspace |
| [Fix common problems](how-to/troubleshooting.md) | Keys that do nothing, wrong agent states, icons, agents that do not come back, copying |
| [Install](how-to/install.md) | One command or your agent, updates, release archives and their provenance, building from source |
| [Icons](how-to/icons.md) | Sharper icons with a Nerd Font, on every terminal |

For ouija's own agent:

| Doc | What it covers |
|---|---|
| [Configure](how-to/configure.md) | `ouija setup`, `ouija init`, config layers, API keys |
| [Run a totem](how-to/run-totems.md) | `task`, `review`, `doc`, `sticker`, `learn`, per-run stats |
| [Use the chat TUI](how-to/chat.md) | Approvals, permissions, queueing, sessions |
| [MCP integration](how-to/integrate-mcp.md) | Using ouija from OpenCode, Claude Code, Cursor |
| [Add a totem](how-to/add-totem.md) | Create a new totem — in the ouija repo or your own |
| [Add a provider](how-to/add-provider.md) | Implementing a new LLM backend provider |
| [Contribute](how-to/contribute.md) | Workflow, code conventions, commits, tests |

## Reference — "what is this"

| Doc | What it covers |
|---|---|
| [CLI](reference/cli.md) | All commands, flags, slash commands, shortcuts, exit codes |
| [Config schema](reference/config-schema.md) | JSON structure for global and project config |
| [Environment variables](reference/environment.md) | Every variable ouija reads |
| [Trace schema](reference/trace-schema.md) | Perfetto JSON trace format for `--trace-file` |

## Explanation — "why / how does it work"

| Doc | What it covers |
|---|---|
| [Totems](explanation/totems.md) | Why a totem is compiled Go, what the engine gives you, when it's the wrong tool |
| [Architecture](explanation/architecture.md) | Layers, data flow, engine pipeline, gating |
| [The file editor](explanation/file-editor.md) | How the files card reads, edits and saves |
| [Engine](explanation/engine.md) | ReAct loop, streaming, budget, providers, context limits |
| [Security](explanation/security.md) | The five layers, denylist, sandbox, accepted risks |

---

**Also at the repo root:** [README](../README.md) ·
[CONTRIBUTING](../CONTRIBUTING.md) · [SECURITY](../SECURITY.md) ·
[CHANGELOG](../CHANGELOG.md)

🔮 ouija docs
