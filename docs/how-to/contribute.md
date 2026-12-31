🔮 ouija docs · [Index](../index.md)

---

# Contribute

> Workflow and code conventions for developing ouija. Audience: developer

## Requirements

- **Go 1.27+**. The `go` directive in `go.mod` sets the exact version.
- **`make`** (optional). Every command below has a plain `go` equivalent.

## The one rule: `make check` must pass

```sh
make check    # gofmt -l . + go vet ./... + go test ./...
```

Without `make`:

```sh
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

CI runs that gate and more on every push and pull request. Its workflow,
`.github/workflows/ci.yml`, checks gofmt, `go.mod` tidiness and stale
generated code, runs vet for linux/darwin/windows, staticcheck, actionlint,
zizmor (workflow security), `go test -race ./...` on Linux 7.3 in a VM, the
build, the tests on macOS and Windows, and govulncheck. A pull request with a failing check cannot
merge. Each extra check is a `make` target you can run locally:

```sh
make tidy-check gen-check license-check cross-vet lint actionlint vuln
```

### CI

The checks a pull request must pass are `check`, `test (macos-latest)`,
`test (windows-latest)`, `vuln`, `PR title (conventional commit)` and `screen`
(every real terminal of `screen.yml`). The workflow of the first four runs in three steps: the
static checks (`lint + vet + build` and `vuln`), with the Windows test build
beside them; then the tests on the three systems side by side
(`test (linux 7.3, race)`, `test (macos-latest)`, `test (windows-latest)`),
which start only once the static checks passed; then `check`, which passes
only when the three tests did and lists their results on the run's summary
page. The Windows
tests are compiled on Linux (`build test binaries (windows)`, with
`scripts/ci/build-windows-tests.sh`) and only run on Windows
(`scripts/ci/run-windows-tests.ps1`), each in its package's folder: compiling
on the Windows runner took most of that job. A test must therefore find its
files from its working directory, as `go test` sets it, and not from the path
it was built at, and must not depend on how the environment spells a
variable's name (Windows calls `PATH` `Path`).

The Linux tests run on a kernel of their own, booted under
[virtme-ng](https://github.com/arighi/virtme-ng) with KVM on the runner: the
bash sandbox needs Landlock ABI 9 (Linux 7.1), and the runner's kernel is
older. The steps live in one action, `.github/actions/linux-vm-tests`, which
CI and the release both use. `scripts/ci/build-test-kernel.sh` builds the
version the action names from kernel.org's tarball, checked against its
SHA-256, with the options in `scripts/ci/kernel.config`; the build takes about
eight minutes, and CI caches it until the version, the config or virtme-ng
changes (the release builds it every time, with no cache).
`scripts/ci/linux-vm-tests.sh` boots it and runs the tests there as the
runner's user, and checks that the guest ran the expected kernel and got to
the end. The VM has no network: the modules are downloaded before it boots,
and checked against `go.sum` then, and the action turns off the checksum
database (`GOSUMDB=off`) for the guest, which could not reach it. To try a newer kernel, change the `kernel` and `kernel-sha256`
defaults in the action (the sum is in kernel.org's `sha256sums.asc`), and the
version in the name of `ci.yml`'s job, `test (linux 7.3, race)`: it is a check
`main` requires, so the ruleset must name the new one too.

No test is skipped, on any system: a skipped test proves nothing. On each
system the job reads the results (`internal/tools/testreport` on Linux and
macOS, `scripts/ci/run-windows-tests.ps1` on Windows) and fails on a failed
test, a skipped one, or a package that did not build; the run's summary page
lists, per package, how many tests ran, passed and were skipped, and each
skipped test with the reason its code gives. The Windows job also asks each
binary which tests it holds and fails when a listed one did not run.

So a test does not call `t.Skip`:

- A test of code, or of behaviour, that exists only on some systems lives in
  a file built only there: named for them (`_unix_test.go`, `_linux_test.go`,
  `_windows_test.go`) or with a `//go:build` line (`linux || darwin`).
- A test that needs something the machine may lack (a tool, symlinks, user
  namespaces) calls `testenv.Unavailable(t, ...)`
  (`internal/testenv`): it skips on a developer's machine and fails in CI,
  where it must be there. `testenv.Symlinks(t)` does this for symlinks.
- A test that needs a program to run (a stand-in for ouija, a child that
  reports its terminal size) runs the test binary itself, switched by an
  environment variable its `TestMain` reads, not a skipped helper test.

| Workflow | Runs | What it does |
|---|---|---|
| `ci.yml` | every push and pull request | the checks above |
| `site.yml` | every pull request; the work only when it touches `site/`, `docs/`, `assets/` or the site's workflows | the lint, types, translations, build, browser tests and assembly of the landing page and the docs; `site` passes when they did, or nothing of theirs changed |
| `screen.yml` | pull requests and pushes to `main` | ouija's icons in real terminals on Linux, macOS and Windows; `screen` passes only when all did |
| `installers.yml` | changes to the install scripts or their tests, after each release, weekly | on Linux (x86-64 and ARM), macOS (Apple silicon and Intel) and Windows, against the latest release: the installer end to end, the archive answering and opening, and the release before it updating to it (`scripts/ci/test-*`) |
| `pr-title.yml` | pull requests, when opened, edited or labelled | the PR title is a Conventional Commit, and a breaking change carries its label (see [Commit messages](#commit-messages)) |
| `docs-links.yml` | pull requests that touch Markdown, weekly | the external links in the docs: only those a pull request adds or changes, all of them weekly |
| `vuln-weekly.yml` | weekly | govulncheck between pushes |
| `pages.yml` | pushes to `main` that touch `site/`, `docs/` or `assets/` | builds and publishes the landing page and the docs |
| `rerun.yml` | after `ci`, `screen`, `installers` or `release` fails | runs the failed jobs again when GitHub never gave them a usable machine (none at all, a job cancelled before it had one, or a Mac whose Terminal never answered before the screen test began), up to five times over about two hours; a test that failed is left red |
| `release.yml` | pushes to `main`, and by hand to resume a release left as a draft | see [Releases](#releases) |

Actions are pinned to a commit SHA with the tag in a comment. Dependabot
updates them, the Go modules and the site's npm packages weekly, each new
version a week after it is out.

One check of `ci.yml` protects those who already have ouija, as an updater that
stops working cannot be fixed by an update. `make test-published` (Linux, with
the GitHub CLI) downloads the latest release and has it update to your code,
packed by `make dist`, and then your code update to a later version: by
`ouija update` and with the workspace open. A proxy on your machine answers as
GitHub, so nothing is published. The published ouija installs only what the
release workflow attested, so it gets as far as that check and must refuse your
build; your code does the whole install. The release runs it again on the
commit that ships. If it fails, keep the new release readable by
the old updater: the names of the files, the folder inside the archive,
`SHA256SUMS` and what `ouija version` prints.

ouija ships Sigstore's trusted keys (`internal/update/trusted_root.json`) for
machines that cannot fetch the current ones. `make trusted-root` refreshes them;
do so when Sigstore rotates its keys.

While iterating, run a single package or a single test:

```sh
go test ./engine -run TestBashDenylist -v
make test-race          # before touching concurrency (chat, engine)
```

## Build and run

```sh
make build                    # → ./ouija and ./ouija-mcp (gitignored)
make run ARGS='task "..."'    # build + run a totem
make dev                      # build + open the workspace with a state of its own,
                              # beside an ouija you already have open (DEV_STATE=… to move it)
make chat                     # build + open the TUI
make help                     # every target
```

## Where to make changes

| Area | Read first |
|---|---|
| The workspace (`internal/workspace`) | [Architecture](../explanation/architecture.md#workspace) |
| Updates (`internal/update`) | [Architecture](../explanation/architecture.md#updates) |
| Anything that gates tool execution | [Architecture](../explanation/architecture.md) — permission rules, protected paths, bash denylist |
| The security model | [Security](../explanation/security.md) |
| A new totem | [Adding a totem](add-totem.md) |
| A new provider | [Adding a provider](add-provider.md) |
| Engine internals | [Engine](../explanation/engine.md) |

Tests live next to the code they test: `foo_test.go` sits beside `foo.go`.
Where the logic branches, make them table-driven.

## Go style

- Follow `go fmt` and `go vet`. `make check` enforces both, so run it before
  committing.
- Keep `go vet ./...` free of warnings.
- Leave no unused imports or variables (the Go compiler enforces this).
- Use `gofumpt` if you have it; standard `gofmt` is fine too.
- Start every new `.go`, `.js`, `.sh` and `.ps1` file with the two-line license
  header (`#` instead of `//` in shell and PowerShell), followed by a blank
  line. In Go, put it above `//go:build` and `package`. Skip generated files.
  `make license-check` (and CI) fails when a file has no header.

  ```go
  // Copyright (c) 2026 discorgento (https://discorgento.com/)
  // SPDX-License-Identifier: MIT
  ```

## Error handling

- **Wrap errors** with `fmt.Errorf("context: %w", err)` to preserve the chain.
- **Use `errors.Join`** (Go 1.20+) to collect several errors, as in
  validation or fan-out.
- **Don't panic**, except in `init()` for a misconfiguration nothing can
  recover from (e.g. registering the same provider twice).
- Write error messages in lowercase, with no trailing punctuation.
- Validate early and return at once, so a bad input fails at startup, not in
  the middle of a loop.

```go
// Good
if err := validate(cfg); err != nil {
    return nil, fmt.Errorf("config: %w", err)
}

// Good — multi-error
var errs []error
if x == "" { errs = append(errs, errors.New("x is required")) }
if y <= 0  { errs = append(errs, errors.New("y must be > 0")) }
return errors.Join(errs...)

// Bad
return fmt.Errorf("Config is invalid: %s", err)
```

## Logging

- Use **`log/slog`** (Go 1.21+) and log structured key-value pairs, not
  formatted strings.
- Use **Info** for notable events (agent start, completion, config path).
- Use **Warn** for issues ouija recovers from (response truncated, fallback
  activated).
- Use **Debug** for verbose details (tool calls, token counts). `OUIJA_LOG_LEVEL`
  decides whether they print.
- Never log API keys or other sensitive data; ouija reads the keys from
  `0600` files.
- In totems, use the engine's logger (`eng.Logger()`), not a global logger.

```go
// Good
eng.Logger().Info("agent start", "label", label)
eng.Logger().Warn("response truncated", "label", label, "stop_reason", "length")
eng.Logger().Debug("tool call", "name", call.Name, "input", call.Input)

// Bad
fmt.Fprintf(os.Stderr, "[ouija] starting agent %s\n", label)
```

## Naming

| Concept | Name | Convention |
|---|---|---|
| Workflow | **totem** | Package `totems/<name>/`, type `Totem` |
| Core loop | **engine** | Package `engine`, type `Engine` |
| LLM adapter | **provider** | Package `providers`, type `<Name>` (`Anthropic`, `OpenAI`, …) |
| Sandboxed action | **tool** | Package `engine`, registered in `tools.go` |
| Session log | **trace** | Perfetto/Chrome Trace JSON written by `Tracer` |
| Budget | **budget** | Package `engine`, type `tracker` (unexported) |
| Gate | **gate** | `gateState` shared between `Engine` and `ToolRunner` (permissions, approvals, tool callback) |

- File names: **snake_case.go** (Go standard).
- Directories: **kebab-case** or single word.
- Exported names are PascalCase (Go standard).

## Testing

- Use **table-driven tests** where they fit.
- Report errors through `*testing.T`, and use `t.Fatalf` when the test cannot
  go on.
- **Mock providers** with `mockProvider` (see `loop_test.go`).
- Create temporary directories for file operations with `t.TempDir()`.
- Put test files next to the source file (`foo_test.go`).
- Mark tests with `t.Parallel()` when they are safe to run in parallel.
- Do not call `t.Skip`: see [CI](#ci) for where a test that cannot run
  everywhere goes.

```go
func TestEngineLoopToolThenSubmit(t *testing.T) {
    mp := &mockProvider{responses: []ChatResponse{
        {ToolCalls: []ToolCall{{ID: "1", Name: "read_file", Input: map[string]any{"path": "f.txt"}}}},
        {ToolCalls: []ToolCall{{ID: "2", Name: SubmitTool, Input: map[string]any{"ok": true}}}},
    }}
    eng := newTestEngine(mp, t.TempDir())
    res, err := eng.Run(context.Background(), RunRequest{Schema: map[string]any{"type": "object"}, UseTools: true})
    if err != nil { t.Fatalf("run: %v", err) }
    if res.Text != `{"ok":true}` { t.Fatalf("got %q", res.Text) }
}
```

## Module organization

| Directory | Import path | Exported? |
|---|---|---|
| `engine/`, `registry/`, `schema/`, `bootstrap/` | `github.com/discorgento/ouija/...` | Public: what an external totem imports |
| `totems/*` | `github.com/discorgento/ouija/totems/...` | Public registration of the built-in totems |
| `cmd/*` | `github.com/discorgento/ouija/cmd/...` | Entry points |
| `internal/*` | `github.com/discorgento/ouija/internal/...` | Internal only |

The engine and the packages a totem needs are public, so a totem can live in
another module ([Add a totem](add-totem.md)). Everything else, from the chat to
the CLI commands, lives in `internal/` and cannot be imported from outside.

## Dependencies

- Runtime: Bubble Tea (`charm.land/bubbletea/v2`, `bubbles/v2` with its
  `charmbracelet/harmonica`, `lipgloss/v2`, `glamour/v2`) and `huh/v2` for the interactive chat TUI and commands,
  `alecthomas/chroma/v2` for syntax highlighting in the chat,
  `atotto/clipboard` for copying a reply, a code block or a terminal's text,
  `charmbracelet/x/ansi` for terminal styling, `charmbracelet/x/term` for
  terminal detection and `charmbracelet/colorprofile` for the terminal's color
  support. The engine uses `golang.org/x/sync` (errgroup), `mvdan.cc/sh/v3`
  (shell parsing for the bash tool) and `landlock-lsm/go-landlock` (the Linux
  bash sandbox). The workspace runs its terminals with `charmbracelet/x/xpty`
  (pseudo-terminals) and `charm.land/cvt` (the terminal emulator), and draws
  with `charmbracelet/ultraviolet`, the cell library under them. It plays its
  tones with `ebitengine/oto`. The files card uses
  `internal/mermaid` to draw sequences and flowcharts in plain text. The
  [files guide](files.md) lists the supported syntax and limits.
  `jezek/xgb` copies through X11 where no clipboard
  tool is installed, and `golang.org/x/sys` reaches the system calls.
- Everything else comes from the Go standard library.
- Vendor nothing; `go.mod` manages every dependency.
- When you add or drop a dependency, update the license lists in
  [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md). Pick a dependency
  with a permissive license (MIT, BSD, Apache-2.0), not GPL or AGPL.
  `make dist` regenerates the full texts shipped in the archives
  (`scripts/third-party-licenses.py`) and fails if a module has no license file.

## Security-sensitive code

Permission gating (`engine/toolrunner.go`, `engine/permission.go`), the
filesystem sandbox and the link checks (`engine/sandbox.go`,
`engine/protect_links.go`, `engine/protect_*.go`), the file tools
(`engine/tools_files.go`, `engine/tools_write.go`), the bash OS sandbox
(`engine/bash_sandbox*.go`, its seccomp filter included) and the git restore
after it (`engine/git_restore.go`, `engine/git_guard.go`), the bash denylist
(`engine/tools_bash.go`), project trust (`internal/app/trust.go`), config
handling, the provider client's redirect and size limits
(`engine/providers/client.go`), the MCP server (`internal/mcp/`) and the
terminal filter (`internal/termsafe`) all **fail closed**: when in
doubt, they deny. A change that makes any of them more permissive must come
with tests that prove the previous behaviour was wrong. Without such tests,
treat it as a security change and open an issue before writing code.

## Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):
`type(scope): description`, in lowercase and the imperative mood:

```
fix(engine): reject recursive rm on protected paths
feat(chat): add /export slash command
docs(reference): document exit codes
```

Types used here: `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`,
`ci`, `chore`. The scope is the package or area (`engine`, `chat`, `mcp`,
`task`, `docs`, `release`). Leave out ticket numbers; this is an open-source
project.

Conventional Commits are more than style: they drive the release. `feat`,
`fix` and breaking changes go into the changelog and bump the version;
`chore`, `ci` and `test` do not.

Pull requests are squash-merged: the PR title becomes the one commit on
`main`, the one the release reads. So the title follows the same rules, and
the `pr-title` check fails until it does. Keep a PR to one kind of change: a
PR that mixes a feature with a CI change can only reach the changelog as one
of them.

A change that breaks compatibility (`type!:` or a `BREAKING CHANGE:` footer)
also needs the `breaking-change` label, or the same check fails: once ouija is
1.0, such a change makes the next version a new major one, and a Go module needs
a new import path from 2.0.

A PR also needs one approval from a code owner, listed in
`.github/CODEOWNERS`, and a commit pushed after the approval dismisses it. The
rule lives in the repository's `main` ruleset (**Settings › Rules**): require
one approval, require review from Code Owners, and dismiss stale approvals. The
release PR needs that approval too.

## Releases

There is **no version to edit anywhere**: the git tag is the version.
A release happens in five steps:

1. Push to `main` with Conventional Commits.
2. [`release-please`](https://github.com/googleapis/release-please) opens a
   *release PR* with the bump, the new `CHANGELOG.md` section and the fallback
   in `internal/version/version.go`.
   Because a bot pushed that PR, GitHub holds its CI runs for approval, and
   `main` merges only after CI's checks pass. The release workflow approves
   the runs; if one still waits, its page has an **Approve and run** button.
   A push to `main` that changes no version (a test or CI fix) leaves that PR with
   the checks it ran before, so the workflow merges `main` into the PR branch as
   ouija-spirit, which makes the checks run again. Nobody has to press **Update branch**.
3. Merging that PR creates the tag `vX.Y.Z` and the GitHub Release, as a
   draft that no installer or updater sees.
4. The same workflow runs the gate again on the tag (gofmt, vet and
   govulncheck, then the tests on Linux, macOS and Windows), in jobs of their own
   with a read-only token and no cache, and only once all pass cross-compiles
   with `make dist`.
   The Linux tests run as in CI, with the same action
   (`.github/actions/linux-vm-tests`), on a kernel of their own in a VM; with
   no cache, the release builds that kernel, about ten minutes.
   Before building, the published ouija must still update to this code. It then
   smoke-tests the archives (their checksums and contents) and, on Linux (x86-64
   and ARM), macOS (Apple silicon and Intel) and Windows, runs both programs and
   opens ouija (`internal/shipped`); only then does `publish` attest their
   provenance, attach them to the draft, check that the attestations verify and
   publish it as a **pre-release**, which no installer or updater takes. The
   install scripts install that pre-release on each system, and the published
   ouija installs it there, by `ouija update` and on its own while open
   (`internal/shipped/upgrade`, through a proxy that lists it as out). Only if
   all of that passes is it marked the latest release, after the environment
   `promote`: it asks for no reviewer by default, and with one set the release waits
   as a pre-release until they press **Review deployments → Approve and deploy**.
   The run's graph reads as
   CI's: the quick checks, then the tests on the three systems, with CI's own
   job names, then `publish` and `installers`; the first job's summary says
   what each does. If any job fails, no user gets the release and the run says
   so.
   For a flaky test, re-run the failed jobs. For a cause fixed in the workflow
   since, re-running would run the workflow as it was at the tag: run it by
   hand instead, **Actions → release → Run workflow** with the tag, which runs
   the gate again on it and publishes it. Run by hand, the workflow refuses a
   tag whose commit is not on `main` or is not that version's release commit.
5. Once users get it, the installers install it on every system, as a user
   would, and the release before it updates to it and rolls back
   (`installers.yml`, called by the release workflow). A failure here is after
   the fact: users go back with `ouija update --rollback`, and the fix is a new
   release.

A release left as a pre-release (a failed install, or a failed promotion) is
immutable and cannot be rebuilt: re-run the failed jobs if the cause was
passing, or publish a new version.

Installed ouijas [update themselves](install.md#updates) from the latest stable
release, so a published one reaches users within minutes. `internal/update` depends
on the names of the archives and of `SHA256SUMS`, and on the path of the release
workflow: changing any of them strands the versions already installed.

The workflow lives in `.github/workflows/release.yml`, and its config in
`release-please-config.json` and `.release-please-manifest.json`.

The release PR and its comments are signed by **ouija-spirit**, a GitHub App of the
organization. An owner sets it up once; until then they are signed by `github-actions`,
and the release works the same:

1. In the organization, **Settings › Developer settings › GitHub Apps › New GitHub App**:
   the name `ouija-spirit`, the address of the site, **Webhook** off, and the repository
   permissions **Contents**, **Issues** and **Pull requests** on *Read and write*.
2. Upload `assets/ouija-spirit.png` as its logo, with `#1a1030` as the background.
3. **Install App**, only on this repository.
4. In the repository, **Settings › Secrets and variables › Actions**: the client id of the
   app as the variable `OUIJA_BOT_CLIENT_ID`.
5. **Settings › Environments**: an environment named `release`, with **Deployment
   branches** limited to `main`, and in it a private key generated on the app's page as
   the secret `OUIJA_BOT_PRIVATE_KEY`. The key can write to the repository: keep it
   nowhere else. As a repository secret, a workflow on any branch could read it.

The manifest started at `0.0.0`, which release-please treats as *no release
yet*; a first release would have taken its default, `1.0.0`. A one-off
`"release-as"` set `v0.1.0` instead, and was removed after that release
shipped, because every later release PR would otherwise ask for the same
version again.

Before 1.0, `bump-minor-pre-major` had a breaking change bump the minor version.
From 1.0.0 on, it makes a new major one; see the `breaking-change` label under
[Commit messages](#commit-messages).

To ask for a given version once, put a `Release-As: 1.2.3` line at the end of
the body of a commit that lands on `main`: the next release PR proposes that
version, and there is nothing to remove afterwards.

## Documentation

The docs are plain Markdown under `docs/`, versioned and reviewed like code.
They are organized by what the reader wants: tutorial, how-to, reference or
explanation (see the [Index](../index.md)). `docs/_style-guide.md` holds the
formatting rules and the skeleton for a new page.

The checks in `internal/doccheck` make `go test ./...` fail when a move
breaks a relative link or anchor, and when the code gains a config key, a CLI
command or an `OUIJA_*` variable that the reference pages do not mention:
document it in `docs/reference/` in the same change. They read the site too: a link
from `site/src` to a section of the docs, a flag or a variable it names, and the
keys of the plugins must exist, and the numbers at the top of the features page
(agent states, splits per tab and plugins) must match the code, and every page of the site must have its Markdown copy:
the same address with `.md` at the end, made from the page's own sources by a
route beside it (`site/src/app/features.md/route.ts` for `/features`). The same package checks absolute
`http(s)://` links, including the README badges, over the network in a
separate CI job: `go test -tags external ./internal/doccheck -run
TestExternalLinksReachable`. On a pull request the job sets `DOCCHECK_BASE` to
the base commit and probes only the links the pages did not have there, so a
slow third-party site cannot block a change that never touched its link. Run
by hand with `DOCCHECK_BASE=origin/main` to check just your own links; without
it every link is probed, as the weekly run does.

## License

By contributing you agree that your work is released under the
[MIT License](../../LICENSE) — © 2026 discorgento. New source files carry the
header described in [Go style](#go-style).

---

🔮 ouija docs — [Index](../index.md) · [Architecture](../explanation/architecture.md)
