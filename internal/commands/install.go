// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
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
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/version"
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
	if err := fs.Parse(args); err != nil {
		return app.ErrUsage // flag already printed why
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v (usage: ouija install [--dir DIR] [--with-chat|--no-chat] [--no-path])", fs.Args())
	}
	if *withChat && *noChat {
		return errors.New("--with-chat and --no-chat do not go together")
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
		dir: *dir, withChat: *withChat, noChat: *noChat, noPath: *noPath, interactive: installInteractive(),
		path: os.Getenv("PATH"), shell: os.Getenv("SHELL"), goos: runtime.GOOS,
	})
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Fprintln(out, docDim.Render("  cancelled — ouija is installed: run `ouija` to start"))
		return nil
	}
	return err
}

// installPlan is what a run of Install knows, and is told.
type installPlan struct {
	dir               string
	withChat, noChat  bool
	noPath            bool
	interactive       bool
	path, shell, goos string
	home              string // "" is the user's home folder
	noBanner          bool   // tests only: the logo is drawn on the real output
	setup             func([]string) error
	configured        func() bool // whether a provider is set up now
	askPath           func(dir, rc string) (bool, error)
	addWinPath        func(dir string) error // the Windows user PATH
	askChat           func() (bool, error)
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
	if p.home == "" {
		p.home, _ = os.UserHomeDir()
	}
	if p.interactive && !p.noBanner {
		if theme.NoMotion {
			art.Print("your agents, side by side")
		} else {
			art.Seance("your agents, side by side")
		}
	}
	fmt.Fprintln(out)
	tick(out, "ouija "+bold.Render(version.Version)+" is in "+displayPath(p.dir))
	if p.interactive {
		fmt.Fprintln(out)
		fmt.Fprintln(out, installIntro())
	}

	// The folder on the PATH, so that a new terminal finds ouija.
	if !p.noPath && !onPath(p.path, p.dir) {
		if err := p.pathStep(out); err != nil {
			return err
		}
	}

	// What to use. Only the workspace is the default; the chat needs a
	// provider and an API key.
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
		fmt.Fprintln(out, "  "+pink.Render("Chat")+docDim.Render("  ouija setup asks for a provider, an API key and a model"))
		if err := p.setup(nil); err != nil {
			fmt.Fprintln(out, "  "+docDim.Render("setup did not finish: run `ouija setup` to try again"))
		} else {
			// A cancelled wizard returns no error, and saves nothing.
			ran = p.configured()
		}
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, nextSteps(ran, !ran && !p.noChat))
	return nil
}

// installSteps are the five steps of the whole install: the script does the
// first three, and the questions here are the last two.
var installSteps = []string{"Download", "Verify", "Install", "PATH", "What to use"}

// installStep is the stepper above a question, n being 4 or 5: the steps done
// are green and checked, the current one pink, the one to come dim.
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

// installIntro is the card after the install: what is asked next, so that
// nobody wonders where the script ended and the questions began.
func installIntro() string {
	step := func(n, w, d string) string {
		return pink.Render(n) + "  " + bold.Render(fmt.Sprintf("%-12s", w)) + docDim.Render(d)
	}
	body := strings.Join([]string{
		bold.Render("Steps 1 to 3 are done. Two left:"),
		"",
		step("4", "PATH", "so that new terminals find ouija"),
		step("5", "What to use", "the workspace alone, or with the chat"),
		"",
		docDim.Render("Ctrl+C skips the rest: ouija stays installed."),
	}, "\n")
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Lavender).Padding(1, 2).Width(formWidth).Render(body)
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
	tick(out, "added to "+target+": new terminals will find ouija")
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
		lines = append(lines, row("ouija chat", "ouija's own chat"))
	}
	if hint {
		lines = append(lines, "", docDim.Render("Want ouija's own chat too? `ouija setup` asks for a provider"),
			docDim.Render("and an API key (or Ollama: local and free), then `ouija chat`."))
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
			Title("Add " + displayPath(dir) + " to your PATH?").
			Description(pathWhy(rc)).
			Affirmative("Yes").Negative("No").Value(&yes),
	).Title(installStep(4))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return yes, err
}

// pathWhy is the line under the PATH question: rc is the shell file that gets
// the line, or "" for the Windows user PATH.
func pathWhy(rc string) string {
	if rc == "" {
		return "It goes into your user PATH (no administrator needed), so that new terminals find ouija."
	}
	return "One line goes into " + displayPath(rc) + ", so that new terminals find ouija."
}

// askChat asks what to use. The workspace alone is first, and the default.
func askChat() (bool, error) {
	chat := false
	err := huh.NewForm(huh.NewGroup(
		huh.NewSelect[bool]().
			Title("What do you want to use?").
			Description("You can add the chat later with `ouija setup`.").
			Options(
				huh.NewOption(" The workspace: your projects and agents, side by side ", false),
				huh.NewOption(" The workspace and ouija's own chat (asks for a provider and an API key) ", true),
			).Value(&chat),
	).Title(installStep(5))).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return chat, err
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
