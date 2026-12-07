🔮 ouija docs · [Index](../index.md)

---

# Engine

> How the shared engine works: loop, streaming, budget, tools, providers.
> Audience: explanation

## Key design principle

The **engine knows nothing** about tasks, documents or specific frameworks. It
knows only providers, tools, messages and budgets. Each totem (an agent
workflow such as `task` or `doc`) builds its own flow on top, so the engine is
written once and every totem reuses it.

## Components

```
Engine (coordinator)
  ├── Agent (interface) → ReAct (loop strategy)
  ├── ToolRegistry (interface) → Tools (concrete)
  ├── ToolRunner (gating pipeline)
  │     ├── DoomDetector
  │     ├── PermissionConfig + ApprovalManager
  │     ├── BashAllowlist
  │     ├── Sandbox (SafeJoin, symlink detection)
  │     └── Bash sandbox (Landlock + seccomp / Seatbelt, git restore)
  ├── Tracker (budget)
  └── Tracer (in-memory span tree → Perfetto JSON export)
```

Everything lives flat in `package engine`; the sub-packages are `providers/`
(the model adapters) and `enginetest/` (test helpers). There are no cyclic
imports, and the package is about 9k lines without its tests.

## Agent interface + ReAct loop

```go
type Agent interface {
    Run(ctx context.Context, env RunEnv, req RunRequest, msgs []Message) (*RunResult, []Message, error)
}
```

An `Agent` holds no per-run state. Everything a run needs arrives in a
`RunEnv`, which the Engine snapshots when the run starts: provider, model,
config, tool definitions, the gated `RunTool`, the shared `Budget`, tracer,
logger and token callback. One Agent can therefore serve concurrent runs (such
as a totem's parallel passes), and the Engine's setters (`SetModel`,
`SetProvider`, `SetLogger`, …) are safe to call while runs are in progress: a
change applies from the next run on. To use your own loop strategy, pass it in
`engine.EngineConfig{Agent: …}`.

`ReAct`, the default, is the built-in implementation of the standard ReAct
loop: the model plans, acts and observes, then repeats. The model proposes tool
calls; the harness validates and gates them (permissions, allowlist, doom
detection), executes them, and feeds structured observations back. Each
iteration calls `compact()`, which trims old tool-result content and keeps a
sliding window of at most 60 messages, so the context stops growing.

## Modes

- **`Run(ctx, RunRequest)`**: single-shot execution, used by totems. It sets a
  fresh system prompt, runs the agent until it calls `submit_result`, and
  returns the output.
- **`Chat(ctx, RunRequest)`**: conversational mode, used by the TUI. It keeps
  history across turns within the sliding window and expects no final result.
  After a turn that used tools, the history keeps your message and the final
  reply, and drops the tool calls and their results.

Both call `runAgent`, the single point every turn passes through. It gives the
run a fresh doom-loop detector scoped to that run, then hands off to the loop
strategy (`Agent.Run`).

When `RunRequest.Schema` is set, ouija offers the model a `submit_result` tool
whose input schema is the run's schema. If the model stops calling tools
without submitting, the loop tries three fallbacks in order. It takes JSON
already present in the reply text; failing that, it makes one native
structured-output call (for providers whose `Capabilities().StructuredOutput`
is true); failing that, it nudges the model back to `submit_result`, up to
`maxNudges` times.

## The gate: one place where a tool call is allowed or refused

`ToolRunner.Run` is the **only** path a tool call can take. It applies, in
order:

1. **Doom-loop detection**: the same tool with identical input three times in
   a row is refused.
2. **Path characters**: a `path` with a control, invisible or bidi character
   is refused, since the prompt could not show it as it is.
3. **Static bash gates**: a command with a NUL byte, or with a character the
   approval prompt would hide, is refused, then the denylist (with semantic analysis for flag-order variants such as
   `rm -fr /`, wrappers such as `sudo rm -fr /`, and raw device writes) and
   references to protected paths (`cat .env`, `~/.ssh/…`). These run *before*
   any prompt, because no "yes" can override a hard rule.
4. **Unsandboxed run**: a bash call with `"unsandboxed": true` still meets the
   permission level, then always prompts, whatever the level or the allowlist
   says. It is refused when `allowUnsandboxed` is `false` or no one can
   approve.
5. **Permission level**: `Deny` refuses, `Ask` prompts (unless the bash command
   is on the allowlist), `Allow` runs unattended.
6. **Bash allowlist**: pre-approves known commands so they skip the prompt and,
   under `Allow`, acts as the guard rail for unattended runs.
7. **Execution**: a built-in tool or a scoped `CustomTool`.

`Engine` and `ToolRunner` share the permission and approval wiring through one
`gateState` **pointer**, so a setter can never leave the runner with a stale
config.

Session approvals (the **Session** option in the prompt) are keyed by
**target**, not by tool name: `write_file\x00/abs/path`,
`bash\x00<exact command>`. A file's key is the physical path, with symlinks
followed, so a link that later leads elsewhere asks again. Approving one path
or command therefore never silently approves another for the rest of the run. A plain "yes" runs the call
once; only **Session** adds a bash command to the allowlist and writes it back
to the config file.

[Security](security.md) explains the policy behind the gate, and
[Architecture → Tool gating](architecture.md#tool-gating-permissions) walks
through the code path step by step.

## ToolResult — structured tool feedback

Every tool returns a `ToolResult`, not a raw string:

```go
type ToolResult struct {
    Data  string     // text content for the model
    Error *ToolError // nil = success
}
```

Each error carries a `Code` (e.g. `NOT_ALLOWED`, `DOOM_LOOP`,
`PERMISSION_DENIED`). The loop does not branch on it: the code reaches the
model in the tool result, as `ERROR [CODE]: message`, and the model decides
what to do next.

## Streaming

Every provider call streams tokens as they arrive, through an
`iter.Seq2[StreamEvent, error]`. The TUI renders text as it arrives, while the
engine collects the full response to run tools. The `CollectStream` helper
reassembles stream events for callers that do not stream. A configurable
`streamTimeout` (default 120s) stops a call when the provider goes silent.

## Tool sandbox

Every file tool stays inside the project root, both lexically and physically.
`SafeJoin` blocks `../`, and `resolveSymlinkEscape` rejects symlinks that point
outside. It walks the path one component at a time, so it detects a symlink
even when the target file does not exist yet. The open itself goes through an
`os.Root` on the project (except the `doc` PDF, which Chrome writes by path),
and ouija checks the opened file again, which closes
the TOCTOU (time-of-check to time-of-use) window: a link swapped in after the
check cannot lead out of the project or onto a protected file. Opens never
block (a FIFO is refused), a file with several hard links is judged by the
rules in [Security](security.md#layer-2-protected-paths-always-denied), and
the file tools never write or delete under `.git`. `delete_file` removes
through the same `os.Root` and refuses a directory that holds a protected
file.

The `bash` tool is confined by the OS as well, on by default: Landlock on
Linux, Seatbelt on macOS. A command can then write only inside the project and
private temp and cache dirs, whatever path it builds at run time; see
[Security → OS sandbox](security.md#os-sandbox).

## Built-in tools

| Tool | Parameters |
|---|---|
| `read_file` | `path` (required), `offset` (first line, 1-based), `limit` (lines). Keeps 20 KB of one line |
| `grep` | `pattern` (required, a regex), `path` (a subdir). Searches the first MB of a line |
| `glob` | `pattern` (required, `**` matches any number of dirs, at most 8 of them) |
| `list_dir` | `path` (a dir) |
| `write_file` | `path`, `content` (both required) |
| `edit_file` | `path`, `oldString` (exact text), `newString` (all required); a file up to 16 MB |
| `delete_file` | `path` (required; a file or a directory, never the project root) |
| `bash` | `command` (required), `timeout` (seconds; default 30, max 120), `unsandboxed` (run outside the sandbox, after the user approves) |
| `submit_result` | the run's schema; offered only when `RunRequest.Schema` is set |

## Sliding window (context management)

Conversation history never grows without bound: `compact()` runs at the start
of every loop iteration.

| Constant | Value | Effect |
|---|---|---|
| `compactMaxMsgs` | 60 | Drops the oldest messages beyond this limit |
| `compactKeepRecent` | 6 | Keeps the last 6 tool results verbatim |
| `compactTrimAt` | 800 chars | Truncates older tool-result content |

The window never opens on a tool result whose tool call was dropped, because
providers reject an orphan tool result. When the window opens on an assistant
turn, the first user message (the task) stays pinned in front.

This keeps cost predictable and latency low in long chat sessions (15-30
turns).

With a known `contextWindow`, ouija also fits each request into it. Every tool
result is cut to as many bytes as the window has tokens (about a quarter of
the window, at most 40,000 bytes and at least 2,000), with a note asking the
model for a narrower range. When the history fills more than 60% of the
window, older tool results shrink to a short stub, then the oldest messages
leave; the task stays.

## Budget enforcement

Three independent ceilings stop a run gracefully:

| Field | What it bounds |
|---|---|
| `budget.maxTokens` | Total tokens across all turns |
| `budget.maxSteps` | Number of model calls, across every run of the engine |
| `budget.maxUSD` | Estimated cost (requires `costPer1MInput`/`costPer1MOutput`) |

The tracker also rejects negative token counts from buggy providers before it
sums them. Each run prints its stats to stderr:

```
[ouija] anthropic · claude-opus-5-5 · 184320 tokens · 14 steps · $1.05
```

The ` · $…` suffix appears only when cost pricing (`costPer1MInput`/`Output`)
is set; without it, the line ends at the step count.

## Token efficiency

- **Prompt caching** (Anthropic) of the stable `system` block and the tool
  definitions, which repeat in every pass.
- **Compaction and a sliding window** over the history: old tool-result content
  is cut to 800 chars, and messages beyond 60 are dropped. This keeps cost
  predictable in long sessions.
- **Budget** ceilings (tokens, steps, USD) that stop the run gracefully,
  without downgrading the model or cutting passes, so the analysis keeps its
  full strength.

### A note on cost

`ouija` calls the model API directly with your key, which means **metered,
pay-per-token** billing. The per-token price matches any other client; what
differs is the bill it lands on. If your editor's agent runs on a flat
**subscription**, running ouija with an API key is extra spend. Use the
`ollama` provider for a local run at no cost, or set `maxUSD` (with the cost
fields) as a hard ceiling.

## Structured logging (`slog`)

The engine writes structured logs to stderr with `log/slog` (Go 1.21+). Set
`OUIJA_LOG_LEVEL` to control verbosity (see
[Environment variables](../reference/environment.md)):

```
OUIJA_LOG_LEVEL=debug ouija task "fix sorting bug"
```

Levels: `debug`, `info` (default), `warn`, `error`. The TUI silences engine
logging with a handler that writes to `io.Discard`.

## Modern Go features used

| Feature | Where |
|---|---|
| `iter.Seq2[T, error]` | Provider streaming (every Chat call) |
| `range-over-int` | `for i := range len(msgs)` instead of `i < len` |
| `clear()` | Emptying a map in place: the session approvals, the OpenAI tool-call accumulator |
| `log/slog` | Structured logging everywhere |
| `errors.Join` | Config validation collects every error |
| `slices` package | `slices.Clone` and `slices.Contains` instead of hand-written loops |
| `sync.Mutex` / `sync.RWMutex` | Thread safety for allowlist, doom detector, budget |
| `context.AfterFunc` | Closes the response body when a streaming call is cancelled (no race window) |
| `time.AfterFunc` + `context.WithCancel` | Streaming idle timeout (default 120s), reset by every chunk |

## Providers

Every LLM backend implements the `Provider` interface: `Name()`,
`Capabilities()` and `Chat(ctx, req) iter.Seq2[StreamEvent, error]`.

| Provider | Notes |
|---|---|
| `anthropic` | Messages API + SSE (server-sent events) streaming + prompt caching |
| `openai` | `/chat/completions` + SSE + `stream_options: include_usage` |
| `openrouter` | OpenAI-compatible shim, multi-model gateway |
| `opencode` | OpenCode Zen gateway (`/chat/completions`); its free tier works only inside the OpenCode app (403 `FreeTierError` elsewhere) |
| `ollama` | OpenAI-compatible shim, local, free |

All providers share one HTTP client. `engine/providers/http.go` retries
429/5xx responses with backoff, sleeping on a `time.NewTimer` (no timer leak).
`engine/providers/client.go` parses SSE and closes the response body through
`context.AfterFunc` when the call is cancelled (no race window). The idle
watchdog behind `streamTimeout` (default 120s) lives in `engine/stream.go`.
The **provider registry** (`providers.Build(name,
key)`), a stateless map of constructors, creates provider instances.
`app.DiscoverConfig` reads the active provider's API key from the config files
(global first, then the project override) and passes it to the constructor.

The shared client follows a redirect only to the same scheme and host, so a
key never reaches another server, and bounds every response (32 MiB a body,
8 MiB an SSE line, 32 MiB an event, 64 MiB of text and tool input a reply;
50 pages of a model listing). See
[Security → Cost and egress controls](security.md#cost-and-egress-controls).

[Adding a provider](../how-to/add-provider.md) walks through adding one in four
steps.

## Known limitations (honest debts)

- The **sliding window** drops old messages entirely; it does not summarize
  them. That is fine for chat. Its size (`compactMaxMsgs`) is fixed in the
  code: if a very long conversation lost context you need, run `/clear` and
  paste the essential part back.
- **maxUSD** is enforced only when `costPer1MInput/Output` are set. ouija ships
  no prices: set them to your model's real ones.
- **Doom-loop detection** matches the exact input fingerprint, so two calls
  with the same meaning but different text do not trigger it.
- **MCP resources** give read-only file access through the sandbox: no
  directory writes, no git operations, no project scaffolding.

---

🔮 ouija docs — [Index](../index.md) · [Architecture](architecture.md)
