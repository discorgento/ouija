// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"context"
	"fmt"
	"image/color"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/engine/providers"
	"github.com/discorgento/ouija/internal/app"
	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/mcp"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/update"
	"github.com/discorgento/ouija/internal/version"
	"github.com/discorgento/ouija/internal/workspace"
	"github.com/discorgento/ouija/registry"
)

// Doctor prints a diagnostic report of the local setup: where the binary and
// configs live, which provider/model resolve, whether an API key is available,
// and which agent harnesses are wired up.
//
// It returns an error (non-zero exit) only when something is definitively
// broken — a missing provider, an invalid config, no totems. Warnings (a missing
// key, a harness that is not connected) are reported but do not fail, so a
// working-but-imperfect setup still exits 0.
func Doctor(w io.Writer) error {
	// Colors only where the output can show them (stripped when piped).
	w = colorprofile.NewWriter(w, os.Environ())
	r := &report{w: w}
	// The report says what the log would (an untrusted project config is a line
	// of its own), and a log line in the middle of it breaks the layout.
	quiet, was := slog.New(slog.DiscardHandler), slog.Default()
	slog.SetDefault(quiet)
	defer slog.SetDefault(was)

	r.width, r.wraps = reportWidth(w)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+theme.GradientText("🔮 ouija doctor", 0)+docDim.Render("  ·  is everything in place?"))
	fmt.Fprintln(w, "  "+docDim.Render(strings.Repeat("━", r.ruleWidth()-3)))

	r.section("install")
	r.binary()
	r.section("config")
	r.configFiles()
	r.section("provider")
	r.provider()
	r.section("safety")
	r.sandbox()
	r.section("totems")
	r.totems()
	r.section("harnesses")
	r.harnesses()
	r.section("workspace")
	r.workspace()

	return r.finish()
}

var (
	docOK      = lipgloss.NewStyle().Bold(true).Foreground(theme.Green)
	docWarn    = lipgloss.NewStyle().Bold(true).Foreground(theme.Amber)
	docFail    = lipgloss.NewStyle().Bold(true).Foreground(theme.Red)
	docDim     = lipgloss.NewStyle().Foreground(theme.Muted)
	docLabel   = lipgloss.NewStyle().Foreground(theme.Lavender)
	docSection = lipgloss.NewStyle().Bold(true).Foreground(theme.Pink)
	docRule    = lipgloss.NewStyle().Foreground(theme.Muted).Faint(true)
	docText    = lipgloss.NewStyle().Foreground(theme.Text)
)

// section starts a group of checks under a heading.
func (r *report) section(title string) {
	rule := max(r.ruleWidth()-6-lipgloss.Width(title), 2)
	fmt.Fprintf(r.w, "\n  %s %s\n", docSection.Render("◆ "+title), docRule.Render(strings.Repeat("─", rule)))
}

// reportWidth is the width the report is laid out in: the terminal's, kept
// between 60 and 100 so that lines neither crowd nor stretch.
// It also says whether there is a terminal at all: piped, the lines are left
// whole, for grep.
func reportWidth(w io.Writer) (width int, terminal bool) {
	width = 80
	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		if n, _, err := term.GetSize(f.Fd()); err == nil && n > 0 {
			width, terminal = n, true
			break
		}
	}
	return min(max(width, 60), 100), terminal
}

// wrap breaks text into lines of at most width columns, at spaces. A word
// longer than that (a path) stays whole.
func wrap(text string, width int) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(text) {
		switch {
		case cur == "":
			cur = word
		case lipgloss.Width(cur)+1+lipgloss.Width(word) <= width:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// labelWidth keeps the report in one aligned column.
const labelWidth = 16

type report struct {
	w        io.Writer
	width    int
	wraps    bool // lines that do not fit are broken, which takes a terminal
	passed   int
	problems []string
	warnings []string
}

// line prints "  <mark> <label>  <text>".
func (r *report) line(mark, label, text string) {
	style := map[string]lipgloss.Style{"✓": docOK, "!": docWarn, "✗": docFail}[mark]
	if mark == "·" {
		style = docDim
	}
	textStyle := docText
	switch mark {
	case "!":
		textStyle = docWarn.UnsetBold()
	case "✗":
		textStyle = docFail.UnsetBold()
	}
	if mark == "✓" {
		r.passed++
	}
	// text holds config values and errors from a repository or a server; what
	// does not fit goes under it, in the same column.
	lines := wrap(termsafe.Clean(text), r.columns())
	fmt.Fprintf(r.w, "  %s %s %s\n", style.Render(mark), docLabel.Render(fmt.Sprintf("%-*s", labelWidth, label)), textStyle.Render(lines[0]))
	for _, more := range lines[1:] {
		fmt.Fprintf(r.w, "    %-*s %s\n", labelWidth, "", textStyle.Render(more))
	}
}

// columns is the width left for a text after the mark and the label.
func (r *report) columns() int {
	if !r.wraps {
		return 1 << 20
	}
	return max(r.width-labelWidth-6, 20)
}

// detail prints a continuation line aligned under the label column.
func (r *report) detail(text string) {
	for _, l := range wrap(termsafe.Clean(text), r.columns()) {
		fmt.Fprintf(r.w, "    %-*s %s\n", labelWidth, "", docDim.Render(l))
	}
}

// fix prints a command to run, on a line of its own so it is easy to find and
// to copy.
func (r *report) fix(cmd string) {
	fmt.Fprintf(r.w, "    %-*s %s %s\n", labelWidth, "", docDim.Render("→"), docSection.Render(termsafe.Clean(cmd)))
}

func (r *report) ok(label, text string)   { r.line("✓", label, text) }
func (r *report) info(label, text string) { r.line("·", label, text) }

// warn reports a problem that does not make the setup unusable.
func (r *report) warn(label, text string) {
	r.line("!", label, text)
	r.warnings = append(r.warnings, label+": "+text)
}

// fail reports a problem that does.
func (r *report) fail(label, text string) {
	r.line("✗", label, text)
	r.problems = append(r.problems, label+": "+text)
}

func (r *report) binary() {
	r.ok("version", "ouija "+version.Version)

	exe, _ := os.Executable()
	if exe != "" {
		r.ok("binary", exe)
	}
	u := update.New()
	r.updates(u.Managed(), u.Restraint)

	if p, err := exec.LookPath("ouija"); err == nil {
		// Harnesses run the one on PATH: a different, older binary there
		// (a stale `go install`, an archive) serves them while this one
		// reports all good.
		if exe != "" && !sameFile(exe, p) {
			r.warn("on PATH", p+" is a different binary from this one — harnesses run that one; reinstall or fix PATH")
		} else {
			r.ok("on PATH", p)
		}
	} else {
		r.warn("on PATH", "`ouija` is not on PATH — harnesses spawn it by name")
	}
}

// updates says what ouija does about new releases; unmanaged is why this one
// does not update itself, if it does not, and restraint what else holds it back.
func (r *report) updates(unmanaged error, restraint func() string) {
	mode, err := update.CurrentMode()
	switch {
	case err != nil:
		r.warn("updates", err.Error()+" — nothing is installed on its own until fixed")
	case unmanaged != nil:
		r.info("updates", "not by itself: not an installed release build")
	default:
		r.info("updates", string(mode))
		if why := restraint(); why != "" {
			r.detail(why)
		}
	}
}

// sameFile reports whether two paths are the same file, symlinks resolved.
func sameFile(a, b string) bool {
	fa, errA := os.Stat(a)
	fb, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(fa, fb)
}

func (r *report) configFiles() {
	global, err := ouijaconfig.Load()
	switch {
	case err != nil:
		r.fail("global config", ouijaconfig.Path()+" — "+err.Error())
	case global == nil:
		r.warn("global config", "not found — run `ouija setup` to add API keys")
	default:
		r.ok("global config", ouijaconfig.Path())
		if prov := global.DefaultProvider(); prov == "" {
			r.warn("defaults", "no default provider set — run `ouija setup`")
		} else {
			r.detail("defaults: " + prov + " / " + global.DefaultModel())
		}
		if keys := keyNames(global); len(keys) == 0 {
			r.detail("keys: none")
		} else {
			r.detail("keys: " + strings.Join(keys, ", "))
		}
	}
}

func (r *report) provider() {
	cfg, cfgPath, err := app.DiscoverConfig("")
	if err != nil {
		r.fail("project config", err.Error())
		return
	}

	if cfgPath == "" {
		r.info("project config", "none — using global defaults")
	} else {
		r.ok("project config", cfgPath)
		r.detail(fmt.Sprintf("provider: %s · model: %s", cfg.Provider, cfg.Model))
		if keys, _ := app.SensitiveKeys(cfgPath); len(keys) > 0 && !app.IsTrusted(cfgPath) {
			r.detail("untrusted: " + strings.Join(keys, ", ") + " ignored — run `ouija trust` to apply them")
		}
	}

	if cfg.Provider == "" {
		r.fail("provider", "none resolved — run `ouija setup` (global) or `ouija init` (project)")
		return
	}

	switch {
	case !providers.Known(cfg.Provider):
		r.fail("provider", fmt.Sprintf("%q is not a known provider", cfg.Provider))
	case providers.Keyless(cfg.Provider):
		r.ok("provider", cfg.Provider+" (no key required)")
	case cfg.APIKey != "":
		r.ok("provider", cfg.Provider+" (key set)")
	default:
		// No provider reads keys from the environment, so a missing key means
		// every totem run will fail immediately. Report it as a real problem.
		r.fail("provider", fmt.Sprintf("%s has no API key — run `ouija setup`", cfg.Provider))
	}

	if err := app.ValidateConfig(cfg); err != nil {
		r.fail("config", err.Error())
		return
	}
	r.ok("config", "valid")
	r.providerAPI(cfg)
}

// probeModels lists the provider's models — the cheapest real call that
// proves the key and endpoint work. A variable so tests stay off the network.
var probeModels = func(ctx context.Context, l engine.ModelLister) ([]engine.ModelInfo, error) {
	return l.ListModels(ctx)
}

// providerAPI checks the configured key against the provider's API: setup
// and the pickers fall back to built-in suggestions without a word when the
// key is wrong, so this is where a bad or revoked key shows.
func (r *report) providerAPI(cfg *engine.Config) {
	p, err := app.BuildProvider(cfg.Provider, cfg.APIKey)
	if err != nil {
		return
	}
	lister, ok := p.(engine.ModelLister)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	list, err := probeModels(ctx, lister)
	switch {
	case engine.Is(err, engine.ErrCodeAuth):
		r.fail("provider API", err.Error()+" — check the key with `ouija setup`")
	case err != nil:
		r.warn("provider API", "could not list models: "+err.Error())
	case !slices.ContainsFunc(list, func(m engine.ModelInfo) bool { return m.ID == cfg.Model }):
		r.warn("provider API", fmt.Sprintf("reachable, but model %q is not among its %d models", cfg.Model, len(list)))
	default:
		r.ok("provider API", fmt.Sprintf("reachable · %s available", cfg.Model))
	}
}

// sandbox says whether bash runs confined by the OS, and how to turn that on
// where this machine can enforce it. It is not a failure when off: bash still
// asks before every command.
func (r *report) sandbox() {
	cfg, _, err := app.DiscoverConfig("")
	sb := engine.DefaultSandbox() // what the engine runs with when no config sets one
	if err == nil && cfg.Tools != nil && cfg.Tools.Bash != nil && cfg.Tools.Bash.Sandbox != nil {
		sb = cfg.Tools.Bash.Sandbox
	}
	avail := engine.SandboxAvailable()
	switch {
	case sb.Enabled && avail == nil:
		net := "TCP closed"
		if n := sb.Network; n != nil && (n.All || len(n.Connect) > 0 || len(n.Bind) > 0) {
			net = "TCP open on the ports the config lists"
			if n.All {
				net = "network not restricted"
			}
		}
		how := "on"
		if sb.Optional {
			how = "on (the default)"
		}
		r.ok("bash sandbox", how+" — the OS confines every command ("+net+")")
		switch {
		case runtime.GOOS != "linux":
		case engine.SandboxEndsDetachedJobs():
			r.ok("bash jobs", "each command runs in a PID namespace of its own: nothing it starts outlives it")
		default:
			r.warn("bash jobs", "user namespaces are forbidden here, so a process a command detaches (setsid) can outlive it and write in the project later")
		}
	case sb.Enabled && sb.Optional:
		r.warn("bash sandbox", "on by default, but this machine cannot enforce it, so bash runs unconfined (it asks before every command): "+avail.Error())
	case sb.Enabled:
		r.fail("bash sandbox", "on in the config, but this machine cannot enforce it, so bash refuses to run: "+avail.Error())
	case avail == nil:
		r.warn("bash sandbox", "off in the config — this machine supports it: remove \"enabled\": false to confine bash")
	default:
		r.info("bash sandbox", "off, and not available here ("+avail.Error()+"); bash asks before every command")
	}
}

func (r *report) totems() {
	names := make([]string, 0, len(registry.List()))
	for _, t := range registry.List() {
		names = append(names, t.Name())
	}
	if len(names) == 0 {
		r.fail("totems", "none registered — the binary was built without totems")
		return
	}
	r.ok("totems", fmt.Sprintf("%d registered: %s", len(names), strings.Join(names, ", ")))
}

func (r *report) harnesses() {
	states := mcp.Check()
	if len(states) == 0 {
		r.detail("could not determine (no home directory)")
		return
	}
	for _, st := range states {
		switch {
		case !st.Installed:
			r.info(st.Name, "not installed")
		case st.Err != nil:
			r.warn(st.Name, st.Err.Error())
		case st.Connected:
			r.ok(st.Name, "connected")
		default:
			r.warn(st.Name, "not connected — run `ouija mcp install`")
		}
	}
}

// icons says why the workspace draws the icons it does and, where it shows the
// plain symbols, the command that fixes it: the icon font is a state of the
// machine, which the installer sets up and this tells.
func (r *report) icons(nerd bool) {
	home, _ := os.UserHomeDir()
	kind := workspace.IconKind()
	const install = "ouija font install"
	switch {
	case nerd:
		r.ok("icons", "Nerd Font icons")
	case os.Getenv("OUIJA_ICONS") == "plain":
		r.info("icons", "plain symbols, as OUIJA_ICONS=plain says")
		r.detail("for the Nerd Font ones, unset it")
	case kind == iconfont.None:
		r.info("icons", "plain symbols, which every terminal shows")
		r.detail("ouija cannot be sure that this one draws the icons")
	case kind == iconfont.ITerm && workspace.HaveFont(kind, home):
		r.info("icons", "plain symbols: a Nerd Font is installed, but not in use here")
		r.detail("choose it in " + iconfont.ITermFont + ",")
		r.detail("and there also for non-ASCII text, if that has a font of its own,")
		r.detail("then quit iTerm2 (Cmd+Q) and open it again")
	case workspace.FontWaits():
		r.info("icons", "plain symbols until "+kind.Terminal()+" starts again: it was open before the icon font came")
		r.detail("quit it, not only this window, and open it again: the icons")
		r.detail("come by themselves")
	case os.Getenv("OUIJA_ICONS") == "nerd":
		// nerd is false although it is asked for: the font ouija installed is gone, or
		// the font of this terminal's profile is no longer a Nerd Font.
		r.info("icons", "plain symbols: OUIJA_ICONS=nerd is on, but the icon font is gone or this terminal no longer uses it")
		r.detail("to have the icons again, run:")
		r.fix(install)
	case kind != iconfont.Symbols && workspace.HaveFont(kind, home):
		r.info("icons", "plain symbols: a Nerd Font is installed, but "+kind.Terminal()+" uses another font")
		r.detail("nothing to do, every terminal shows them. For the icons, run:")
		r.fix(install)
	case workspace.HaveFont(kind, home):
		r.info("icons", "the icon font is installed, and "+kind.Terminal()+" started before it")
		r.detail("the icons come by themselves when it starts again, with all")
		r.detail("its windows closed: it reads the fonts only then")
	default:
		r.info("icons", "plain symbols: the icon font is not installed")
		r.detail("for sharper ones, run:")
		r.fix(install)
	}
}

// workspace checks what the workspace takes from the user and from the agents'
// hooks: the agents added with `ouija agents`, and `ouija status`.
func (r *report) workspace() {
	if cfg, _ := ouijaconfig.Load(); cfg != nil {
		for _, name := range cfg.Agents {
			if _, err := exec.LookPath(name); err != nil {
				r.info("agent "+name, "not in PATH: fine for an alias of your shell, else check the name")
			} else {
				r.ok("agent "+name, "added")
			}
		}
	}
	nerd, round, background := workspace.Look()
	yes := map[bool]string{true: "on", false: "off"}
	r.icons(nerd)
	r.info("look", fmt.Sprintf("round ends %s · %s background", yes[round], background))
	why, fix := workspace.RoundWhy()
	r.detail("ends: " + why)
	if fix != "" {
		r.detail(fix)
	}
	r.detail("OUIJA_ROUND and OUIJA_BACKGROUND change it")
	switch in, err := workspace.SignalReady(); {
	case !in:
		r.info("ouija status", "run `ouija doctor` in a terminal of the workspace to check it")
	case err != nil:
		r.warn("ouija status", "cannot write the state: "+err.Error())
	default:
		r.ok("ouija status", "this terminal hears what its agent's hooks say")
	}
}

func (r *report) finish() error {
	pill := func(bg color.Color, text string) string {
		return lipgloss.NewStyle().Bold(true).Foreground(theme.Surface).Background(bg).Render(" " + text + " ")
	}

	fmt.Fprintln(r.w, "  "+docRule.Render(strings.Repeat("─", max(r.ruleWidth()-3, 2))))
	counts := docOK.Render(fmt.Sprintf("✓ %d ok", r.passed))
	if n := len(r.warnings); n > 0 {
		counts += docDim.Render("  ·  ") + docWarn.Render(fmt.Sprintf("! %d to look at", n))
	}
	if n := len(r.problems); n > 0 {
		counts += docDim.Render("  ·  ") + docFail.Render(fmt.Sprintf("✗ %d broken", n))
	}
	fmt.Fprintln(r.w, "  "+counts)
	fmt.Fprintln(r.w)
	switch {
	case len(r.problems) > 0:
		fmt.Fprintf(r.w, "  %s  %s\n", pill(theme.Red, fmt.Sprintf("%d problem(s) found", len(r.problems))), docDim.Render("fix the ✗ lines above"))
		return fmt.Errorf("%d problem(s) found", len(r.problems))
	case len(r.warnings) > 0:
		fmt.Fprintf(r.w, "  %s  %s\n", pill(theme.Amber, fmt.Sprintf("no problems · %d warning(s)", len(r.warnings))), docDim.Render("ouija works; the ! lines say what could be better"))
		return nil
	default:
		fmt.Fprintf(r.w, "  %s  %s\n", pill(theme.Green, "all good"), docDim.Render("run `ouija chat` in a project"))
		return nil
	}
}

// keyNames returns the providers with a non-empty key, sorted.
func keyNames(c *ouijaconfig.Config) []string {
	names := make([]string, 0, len(c.APIKeys))
	for name, key := range c.APIKeys {
		if key != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// ruleWidth is the width of the lines that divide the report.
func (r *report) ruleWidth() int {
	if r.width == 0 {
		return 80
	}
	return r.width
}
