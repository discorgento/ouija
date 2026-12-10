// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"

	"github.com/discorgento/ouija/internal/app"
	"github.com/discorgento/ouija/internal/art"
	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/version"
	"github.com/discorgento/ouija/internal/workspace"
)

// installInteractive reports whether there is a terminal to ask on; tests
// replace it.
var installInteractive = func() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

// Install is what the install script hands over to once it has downloaded,
// checked and put the binary in place: the questions and the closing screen,
// drawn like the setup wizard. The script does the part that must come first,
// since a binary that is not checked yet cannot be the one to check itself.
//
// Without a terminal it asks nothing and only says what to do next.
func Install(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	dir := fs.String("dir", "", "the folder the binaries were put in (default: where this one is)")
	withChat := fs.Bool("with-chat", false, "also set up ouija's own chat")
	noChat := fs.Bool("no-chat", false, "only the workspace: do not ask about the chat")
	noPath := fs.Bool("no-path", false, "do not touch the PATH")
	withFont := fs.Bool("with-font", false, "install the icon font without asking")
	noFont := fs.Bool("no-font", false, "do not ask about the icon font")
	removeFont := fs.Bool("remove-font", false, "undo the icon font: its files, its settings and OUIJA_ICONS")
	if err := fs.Parse(args); err != nil {
		return app.ErrUsage // flag already printed why
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v (usage: ouija install [--dir DIR] [--with-chat|--no-chat] [--with-font|--no-font|--remove-font] [--no-path])", fs.Args())
	}
	if *withChat && *noChat {
		return errors.New("--with-chat and --no-chat do not go together")
	}
	if *withFont && *noFont {
		return errors.New("--with-font and --no-font do not go together")
	}
	if *removeFont {
		if *withFont || *noFont || *withChat || *noChat {
			return errors.New("--remove-font goes alone: it only undoes the icon font")
		}
		return removeIconFont(colorprofile.NewWriter(os.Stdout, os.Environ()), runtime.GOOS, os.Getenv("SHELL"))
	}
	if *dir == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("install: where is this ouija? %w", err)
		}
		*dir = filepath.Dir(exe)
	}
	out := colorprofile.NewWriter(os.Stdout, os.Environ())
	err := runInstall(out, installPlan{
		dir: *dir, withChat: *withChat, noChat: *noChat, noPath: *noPath, withFont: *withFont, noFont: *noFont, interactive: installInteractive(), term: detectTerminal(), kind: iconfont.Detect(runtime.GOOS, os.Getenv),
		path: os.Getenv("PATH"), shell: os.Getenv("SHELL"), goos: runtime.GOOS,
	})
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Fprintln(out, docDim.Render("  cancelled — ouija is installed: run `ouija` to start"))
		return nil
	}
	return err
}

// removeIconFont undoes the icon font, and says what it removed and what it
// cannot: the font a terminal was set to.
func removeIconFont(out *colorprofile.Writer, goos, shell string) error {
	home, _ := os.UserHomeDir()
	done, err := iconfont.Remove(goos, home, shell)
	for _, what := range done {
		tick(out, "removed "+what)
	}
	if len(done) == 0 && err == nil {
		fmt.Fprintln(out, "  "+docDim.Render("nothing of the icon font to remove"))
	}
	if goos == "darwin" {
		fmt.Fprintln(out, "  "+docDim.Render("Terminal keeps its font: pick another in Settings > Profiles > Text"))
	}
	if err != nil {
		return fmt.Errorf("could not remove everything: %w", err)
	}
	fmt.Fprintln(out, "  "+docDim.Render("ouija shows the plain symbols again, next time you open it"))
	return nil
}

// installPlan is what a run of Install knows, and is told.
type installPlan struct {
	dir               string
	withChat, noChat  bool
	noPath            bool
	withFont, noFont  bool
	interactive       bool
	path, shell, goos string
	home              string // "" is the user's home folder
	noBanner          bool   // tests only: the logo is drawn on the real output
	setup             func([]string) error
	configured        func() bool // whether a provider is set up now
	askPath           func(dir, rc string) (bool, error)
	addWinPath        func(dir string) error // the Windows user PATH
	askChat           func() (bool, error)
	askFont           func(iconfont.Kind) (bool, error)
	askSeen           func() (bool, error) // whether the icons show, not squares
	term              terminalKind
	hasIcons          func() bool              // whether this terminal already draws the icons
	kind              iconfont.Kind            // how the icons can be had here
	have              func(iconfont.Kind) bool // the font is installed already
	setupIcons        func(iconfont.Kind, func(done, total int64)) (string, error)
	setWinEnv         func(name, value string) error // the Windows user environment
	changes           *[]string                      // what the install changed beyond the programs, for the summary
}

var (
	green = lipgloss.NewStyle().Foreground(theme.Green)
	pink  = lipgloss.NewStyle().Foreground(theme.Pink).Bold(true)
	bold  = lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
)

func tick(out *colorprofile.Writer, text string) {
	fmt.Fprintln(out, "  "+green.Render("✓")+" "+text)
}

// runInstall is Install, with what it needs from outside given.
func runInstall(out *colorprofile.Writer, p installPlan) error {
	if p.setup == nil {
		p.setup = Setup
	}
	if p.configured == nil {
		p.configured = chatConfigured
	}
	if p.addWinPath == nil {
		p.addWinPath = addToUserPath
	}
	if p.askPath == nil {
		p.askPath = askAddToPath
	}
	if p.askChat == nil {
		p.askChat = askChat
	}
	if p.askFont == nil {
		p.askFont = askFont
	}
	if p.askSeen == nil {
		p.askSeen = askSeen
	}
	if p.hasIcons == nil {
		p.hasIcons = func() bool { nerd, _, _ := workspace.Look(); return nerd }
	}
	if p.setWinEnv == nil {
		p.setWinEnv = iconfont.SetUserEnv
	}
	if p.home == "" {
		p.home, _ = os.UserHomeDir()
	}
	if p.have == nil {
		p.have = func(k iconfont.Kind) bool { return iconfont.Have(k, p.goos, p.home) }
	}
	if p.setupIcons == nil {
		p.setupIcons = func(k iconfont.Kind, onBytes func(done, total int64)) (string, error) {
			return iconfont.Setup(context.Background(), k, p.goos, p.home, p.shell, onBytes)
		}
	}
	if p.interactive && !p.noBanner {
		if theme.NoMotion {
			art.Print("the agent summoning board")
		} else {
			art.Seance("the agent summoning board")
		}
	}
	if p.changes == nil {
		p.changes = new([]string)
	}
	fmt.Fprintln(out)

	// The folder on the PATH, so that a new terminal finds ouija.
	if !p.noPath && !onPath(p.path, p.dir) {
		if err := p.pathStep(out); err != nil {
			return err
		}
	}

	if err := p.fontStep(out); err != nil {
		return err
	}

	// The chat is optional: it needs a provider and an API key.
	chat := p.withChat
	if !p.withChat && !p.noChat && p.interactive {
		var err error
		if chat, err = p.askChat(); err != nil {
			return err
		}
	}
	ran := false
	if chat && p.interactive {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "  "+pink.Render("Assistant")+docDim.Render("  next, pick the AI provider, paste its API key and choose a model"))
		if err := p.setup(nil); err != nil {
			fmt.Fprintln(out, "  "+docDim.Render("the assistant setup did not finish: run `ouija setup` to try again"))
		} else {
			// A cancelled wizard returns no error, and saves nothing.
			ran = p.configured()
		}
	}
	fmt.Fprintln(out)
	summary(out, p.dir, *p.changes)
	fmt.Fprintln(out)
	fmt.Fprintln(out, nextSteps(ran, !ran && !p.noChat))
	return nil
}

// summary says what the install did to the machine and how to undo it, so that
// nothing it changed is a surprise.
func summary(out *colorprofile.Writer, dir string, changes []string) {
	row := func(label, text string) {
		fmt.Fprintln(out, "  "+docLabel.Render(fmt.Sprintf("%-10s", label))+" "+text)
	}
	row("installed", "ouija "+bold.Render(version.Version)+" in "+displayPath(dir))
	if len(changes) == 0 {
		row("changed", docDim.Render("nothing else on your machine"))
	} else {
		row("changed", strings.Join(changes, docDim.Render("  ·  ")))
	}
	row("to undo", pink.Render("ouija uninstall"))
}

// installSteps are the six steps of the whole install: the script does the
// first three, and the rest happens here.
var installSteps = []string{"Download", "Verify", "Install", "PATH", "Icons", "Chat"}

// installStep is the stepper above a question, n being 4 to 6: the steps done
// checked, this one marked, the ones to come dim.
func installStep(n int) string {
	sep := docDim.Render("  ›  ")
	parts := make([]string, len(installSteps))
	for i, name := range installSteps {
		switch {
		case i+1 < n:
			parts[i] = green.Render("✓ " + name)
		case i+1 == n:
			parts[i] = pink.Render(fmt.Sprintf("%d %s", i+1, name))
		default:
			parts[i] = docDim.Render(fmt.Sprintf("%d %s", i+1, name))
		}
	}
	return strings.Join(parts, sep)
}

// pathStep puts the install folder on the PATH: asking first when there is a
// terminal, and otherwise saying how. On Windows the PATH is the user's one in
// the registry, elsewhere a line in the shell's rc file.
func (p installPlan) pathStep(out *colorprofile.Writer) error {
	var (
		where, line string
		add         func() error
	)
	if p.goos == "windows" {
		add = func() error { return p.addWinPath(p.dir) }
	} else {
		rc, l, ok := shellRC(p.shell, p.home, p.goos, p.dir)
		if !ok {
			fmt.Fprintln(out, "  "+docDim.Render(displayPath(p.dir)+" is not on your PATH: add it, then open a new terminal"))
			return nil
		}
		where, line = rc, l
		add = func() error {
			if _, err := addLine(rc, line); err != nil {
				return fmt.Errorf("could not write %s: %w", displayPath(rc), err)
			}
			return nil
		}
	}
	target := "your user PATH"
	if where != "" {
		target = displayPath(where)
	}
	manual := func() {
		if line != "" {
			fmt.Fprintln(out, "    "+line)
		} else {
			fmt.Fprintln(out, "    Settings > System > About > Advanced system settings > Environment Variables")
		}
	}
	if !p.interactive {
		fmt.Fprintln(out, "  "+docDim.Render(displayPath(p.dir)+" is not on your PATH. Add it to "+target+", then open a new terminal:"))
		manual()
		return nil
	}
	yes, err := p.askPath(p.dir, where)
	if err != nil {
		return err
	}
	if !yes {
		fmt.Fprintln(out, "  "+docDim.Render("left alone. To add it yourself, put it in "+target+":"))
		manual()
		return nil
	}
	if err := add(); err != nil {
		return err
	}
	tick(out, "ouija added to your PATH ("+target+"): open a new terminal and type `ouija`")
	*p.changes = append(*p.changes, "ouija's folder on your PATH ("+target+")")
	return nil
}

// nextSteps is the closing card: chat says the chat was set up, and hint that
// it can be, later.
func nextSteps(chat, hint bool) string {
	row := func(cmd, what string) string {
		return pink.Render(fmt.Sprintf("%-13s", cmd)) + docDim.Render(what)
	}
	lines := []string{bold.Render("Next, in a project folder"), "", row("ouija", "your projects and agents, side by side")}
	if chat {
		lines = append(lines, row("ouija chat", "talk to ouija's built-in AI assistant"))
	}
	if hint {
		lines = append(lines, "", docDim.Render("Want ouija's built-in AI assistant too? Run `ouija setup` to pick an"),
			docDim.Render("AI provider and paste its API key (or use Ollama, free), then `ouija chat`."))
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Lavender).
		Padding(1, 2).Width(formWidth).Render(strings.Join(lines, "\n"))
}

// chatConfigured reports whether the global config names a provider.
func chatConfigured() bool {
	cfg, err := ouijaconfig.Load()
	return err == nil && cfg != nil && cfg.DefaultProvider() != ""
}

// askAddToPath asks whether to put dir on the PATH through the file rc.
func askAddToPath(dir, rc string) (bool, error) {
	yes := true
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Let any terminal find the `ouija` command?").
			Description(pathWhy(rc)).
			Affirmative("Yes").Negative("No").Value(&yes),
	).Title(installStep(4))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return yes, err
}

// pathWhy is the line under the PATH question: rc is the shell file that gets
// the line, or "" for the Windows user PATH.
func pathWhy(rc string) string {
	if rc == "" {
		return "This adds " + "ouija's folder to your user PATH (no administrator needed), so you can type `ouija` in any new terminal."
	}
	return "This adds one line to " + displayPath(rc) + " (ouija's folder, " + "in your PATH), so you can type `ouija` in any new terminal."
}

// askChat asks whether to set up the chat now. No is the default: the
// workspace, which is what ouija is, needs nothing else.
func askChat() (bool, error) {
	chat := false
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Add ouija's built-in AI assistant?").
			Description("Besides running your agents (Claude, Codex...), ouija has an assistant of its own that answers questions about your project, in `ouija chat`.\n\n" +
				"It needs an AI account (an API key) or Ollama, which is free and runs on your computer. Not needed for the workspace: you can add it any time with `ouija setup`.").
			Affirmative("Yes, set it up").Negative("Not now").Value(&chat),
	).Title(installStep(6))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return chat, err
}

// askFont asks whether to install the icon font.
func askFont(k iconfont.Kind) (bool, error) {
	yes := true
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Install the icon font? (recommended)").
			Description("ouija's buttons and marks are icons from a Nerd Font. Without one, ouija shows plain symbols.\n\n" +
				strings.Join(k.Describe(), "\n")).
			Affirmative("Yes").Negative("No").Value(&yes),
	).Title(installStep(5))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return yes, err
}

// fontStep offers the icon font, unless this terminal already draws the icons
// or nobody is there to ask (then it only says how).
func (p installPlan) fontStep(out *colorprofile.Writer) error {
	if p.noFont {
		return nil
	}
	hint := func() {
		fmt.Fprintln(out, "  "+docDim.Render("icon font skipped. To install it later: ouija install --with-font"))
	}
	kind := p.kind
	if !p.withFont {
		if p.hasIcons() {
			tick(out, "icons: your terminal already shows them, nothing to install")
			return nil
		}
		if kind == iconfont.None {
			// The plain symbols stay: they show in every terminal. A Nerd Font in
			// the terminal's own settings turns the icons on (OUIJA_ICONS=nerd).
			fmt.Fprintln(out, "  "+docDim.Render("icons: the plain symbols, which every terminal shows. With a Nerd Font set in your terminal: OUIJA_ICONS=nerd"))
			return nil
		}
		if p.have(kind) {
			tick(out, "icon font: already installed")
			return nil
		}
		if !p.interactive {
			hint()
			return nil
		}
		yes, err := p.askFont(kind)
		if err != nil {
			return err
		}
		if !yes {
			hint()
			return nil
		}
	}
	if kind == iconfont.None {
		kind = iconfont.Symbols // asked for by hand: the small font, and a look at it
	}
	bar := newFontBar(out, "icon font")
	note, err := p.setupIcons(kind, bar.update)
	bar.finish()
	if err != nil {
		fmt.Fprintln(out, "  "+docDim.Render("the icon font was not installed: "+err.Error()))
		fmt.Fprintln(out, "  "+docDim.Render("ouija works without it; try again with `ouija install --with-font`"))
		return nil
	}
	*p.changes = append(*p.changes, "the icon font ("+kind.Size()+")")
	tick(out, "icon font installed  "+bar.full()+"  "+docDim.Render(bar.size()))
	fmt.Fprintln(out, "  "+docDim.Render(note))
	if kind == iconfont.Symbols && p.goos != "linux" {
		return p.checkIcons(out) // ouija cannot see what such a terminal draws
	}
	return nil
}

// iconSample is a few of the icons, drawn for the user to see with their own
// eyes whether this terminal shows them: ouija cannot tell from outside.
const iconSample = "\uf0f3   \uf08d   \uf186   \uf002   \ue0a0   \uf028"

// checkIcons asks the user whether the sample shows icons or squares, and does
// what follows. Icons: they are turned on where ouija cannot see for itself.
// Squares: nothing is turned on (on Linux, which looks at the fonts, it is
// turned off), and the user is told what their terminal needs.
func (p installPlan) checkIcons(out *colorprofile.Writer) error {
	if !p.interactive {
		if p.goos != "linux" {
			fmt.Fprintln(out, "  "+docDim.Render("when your terminal shows the icons, set OUIJA_ICONS=nerd"))
		}
		return nil
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "  "+pink.Render(iconSample))
	saw, err := p.askSeen()
	if err != nil {
		return err
	}
	if saw {
		if p.goos != "linux" {
			if err := p.turnIconsOn(out); err != nil {
				fmt.Fprintln(out, "  "+docDim.Render("could not turn the icons on: set OUIJA_ICONS=nerd yourself ("+err.Error()+")"))
			}
		}
		tick(out, "icons on: new ouija windows will show them")
		return nil
	}
	if p.goos == "linux" {
		if _, err := p.setIcons("plain"); err == nil {
			fmt.Fprintln(out, "  "+docDim.Render("ouija will keep the plain symbols here (OUIJA_ICONS=plain)"))
		}
	}
	fmt.Fprintln(out, "  "+docDim.Render("Squares mean your terminal does not use the font yet. To fix that:"))
	for _, line := range p.term.tips() {
		fmt.Fprintln(out, "    "+line)
	}
	fmt.Fprintln(out, "  "+docDim.Render("Then set OUIJA_ICONS=nerd. Until then ouija keeps the plain symbols."))
	return nil
}

// setIcons writes OUIJA_ICONS=value for new terminals.
func (p installPlan) setIcons(value string) (string, error) {
	return iconfont.Set(p.shell, p.home, p.goos, value, p.setWinEnv)
}

// terminalKind is the terminal the installer runs in, from what it sets.
type terminalKind struct {
	program         string
	windowsTerminal bool
}

func detectTerminal() terminalKind {
	return terminalKind{program: os.Getenv("TERM_PROGRAM"), windowsTerminal: os.Getenv("WT_SESSION") != ""}
}

// tips are the steps that make this terminal draw the icons.
func (t terminalKind) tips() []string {
	switch {
	case t.program == "iTerm.app":
		return []string{"iTerm2: Settings > Profiles > Text > tick \"Use a different font for non-ASCII text\"", "and pick \"Symbols Nerd Font Mono\"."}
	case t.program == "Apple_Terminal":
		return []string{"Terminal: Settings > Profiles > Text > Font > Change, and pick a Nerd Font (the one just", "installed has only the icons). `brew install --cask font-jetbrains-mono-nerd-font` adds one."}
	case t.windowsTerminal:
		return []string{"Windows Terminal: Settings > Defaults > Appearance > Font face: \"Cascadia Code NF\"", "(it comes with Windows Terminal) or a Nerd Font such as JetBrainsMono Nerd Font."}
	}
	return []string{"Pick a Nerd Font (for example JetBrainsMono Nerd Font) as your terminal's font,", "or make the icon font its fallback font, in the terminal's settings."}
}

// askSeen asks whether the sample above shows icons.
func askSeen() (bool, error) {
	yes := true
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Do you see icons above, and not empty squares?").
			Description("This is how ouija can tell whether your terminal draws them.").
			Affirmative("Yes, icons").Negative("Squares").Value(&yes),
	).Title(installStep(5))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return yes, err
}

// turnIconsOn sets OUIJA_ICONS=nerd for the terminals opened from now on: the
// user's environment on Windows, a line in the shell's rc file elsewhere.
func (p installPlan) turnIconsOn(out *colorprofile.Writer) error {
	undo := docDim.Render("  squares instead of icons? set OUIJA_ICONS=plain, or pick a Nerd Font in your terminal")
	if p.goos == "windows" {
		if err := p.setWinEnv("OUIJA_ICONS", "nerd"); err != nil {
			return err
		}
		tick(out, "OUIJA_ICONS=nerd set for new terminals")
		fmt.Fprintln(out, undo)
		return nil
	}
	rc, _, ok := shellRC(p.shell, p.home, p.goos, p.dir)
	if !ok {
		return errors.New("which shell file?")
	}
	if _, err := addLine(rc, iconfont.EnvLine(p.shell, "nerd")); err != nil {
		return err
	}
	tick(out, "OUIJA_ICONS=nerd added to "+displayPath(rc)+": new terminals will draw the icons")
	fmt.Fprintln(out, undo)
	return nil
}

// onPath reports whether dir is one of the folders of path, a PATH.
func onPath(path, dir string) bool {
	return slices.ContainsFunc(filepath.SplitList(path), func(p string) bool {
		if p == "" {
			return false
		}
		if runtime.GOOS == "windows" {
			return strings.EqualFold(filepath.Clean(p), filepath.Clean(dir))
		}
		return filepath.Clean(p) == filepath.Clean(dir)
	})
}

// shellRC is the file that puts dir on the PATH of the user's shell, and the
// line to add to it. Its paths are the slash ones of Linux and macOS. ok is false where it is not known (Windows keeps the PATH
// elsewhere) or where dir has a character that would run as code in the file.
func shellRC(shell, home, goos, dir string) (rc, line string, ok bool) {
	if goos == "windows" || home == "" || !path.IsAbs(dir) || strings.ContainsAny(dir, "\"$`\\\n") {
		return "", "", false
	}
	switch {
	case strings.HasSuffix(shell, "/zsh"):
		return path.Join(home, ".zshrc"), `export PATH="` + dir + `:$PATH"`, true
	case strings.HasSuffix(shell, "/fish"):
		return path.Join(home, ".config", "fish", "conf.d", "ouija.fish"), `fish_add_path "` + dir + `"`, true
	case goos == "darwin":
		return path.Join(home, ".bash_profile"), `export PATH="` + dir + `:$PATH"`, true
	}
	return path.Join(home, ".bashrc"), `export PATH="` + dir + `:$PATH"`, true
}

// addLine appends line to the file rc under a "# ouija" comment, unless it is
// already there. It reports whether it wrote.
func addLine(rc, line string) (bool, error) {
	if data, err := os.ReadFile(rc); err == nil && strings.Contains(string(data), line) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(rc), 0o755); err != nil {
		return false, err
	}
	f, err := os.OpenFile(rc, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	_, err = fmt.Fprintf(f, "\n# ouija\n%s\n", line)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err == nil, err
}
