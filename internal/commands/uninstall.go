// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"charm.land/huh/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/discorgento/ouija/internal/app"
	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/theme"
)

// Uninstall implements `ouija uninstall [--yes]`: it takes ouija off the
// machine the way the install put it there: the icon font, the PATH entry and
// the binaries. Your settings and your projects stay; it says where they are.
func Uninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	yes := fs.Bool("yes", false, "do not ask before removing")
	if err := fs.Parse(args); err != nil {
		return app.ErrUsage // flag already printed why
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v (usage: ouija uninstall [--yes])", fs.Args())
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("uninstall: where is this ouija? %w", err)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	home, _ := os.UserHomeDir()
	out := colorprofile.NewWriter(os.Stdout, os.Environ())
	if installInteractive() {
		title(out, "uninstall", "take ouija off this machine")
	}
	err = runUninstall(out, uninstallPlan{
		dir: filepath.Dir(exe), home: home, shell: os.Getenv("SHELL"), goos: runtime.GOOS,
		yes: *yes, interactive: installInteractive(), ask: askUninstall, dropWinPath: removeFromUserPath,
		config: ouijaconfig.Path(),
	})
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Fprintln(out, docDim.Render("  cancelled — nothing was removed"))
		return nil
	}
	return err
}

// uninstallPlan is what a run of Uninstall knows, and is told.
type uninstallPlan struct {
	dir, home, shell, goos string
	yes, interactive       bool
	config                 string // ouija's settings file, to say where it is
	ask                    func(dir string) (bool, error)
	dropWinPath            func(dir string) error // the Windows user PATH
}

func askUninstall(dir string) (bool, error) {
	var ok bool
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Remove ouija from this machine?").
			Description("This deletes the ouija programs in " + displayPath(dir) + ", its line on your PATH and its icon font. Your settings and projects stay.").
			Affirmative("Yes, remove").Negative("No, keep it").
			Value(&ok),
	)).WithTheme(ouijaTheme{}).WithWidth(formWidth).Run()
	return ok, err
}

// ownFile reports whether a file name in the install folder is one ouija put
// there: its programs, and what an update, a pin or a rollback leaves beside.
func ownFile(name string) bool {
	for _, program := range []string{"ouija", "ouija-mcp"} {
		for _, n := range []string{program, program + ".exe"} {
			if name == n || strings.HasPrefix(name, n+".old") || name == ".previous-"+n || strings.HasPrefix(name, ".previous-"+n+".old") {
				return true
			}
		}
	}
	return name == ".ouija-pin" || name == ".ouija-skip" || strings.HasPrefix(name, ".ouija-new-")
}

func runUninstall(out *colorprofile.Writer, p uninstallPlan) error {
	if !p.yes {
		if !p.interactive {
			return errors.New("uninstall asks first, and there is no terminal to ask on: run `ouija uninstall --yes`")
		}
		ok, err := p.ask(p.dir)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(out, docDim.Render("  nothing was removed"))
			return nil
		}
	}
	var errs []error

	// The icon font, and what turned the icons on.
	done, err := iconfont.Remove(p.goos, p.home, p.shell)
	errs = append(errs, err)
	for _, what := range done {
		tick(out, "removed "+what)
	}

	// The PATH entry.
	if p.goos == "windows" {
		if p.dropWinPath != nil {
			if err := p.dropWinPath(p.dir); err != nil {
				errs = append(errs, fmt.Errorf("take ouija off the user PATH: %w", err))
			} else {
				tick(out, "ouija taken off your user PATH")
			}
		}
	} else if rc, line, ok := shellRC(p.shell, p.home, p.goos, p.dir); ok {
		n, err := iconfont.DropLines(rc, line)
		errs = append(errs, err)
		if n > 0 {
			tick(out, "removed the PATH line from "+displayPath(rc))
		}
	}

	// The programs, ouija itself last.
	entries, err := os.ReadDir(p.dir)
	errs = append(errs, err)
	var own []string
	for _, e := range entries {
		if !e.IsDir() && ownFile(e.Name()) {
			own = append(own, e.Name())
		}
	}
	for i, n := range own { // "ouija" goes last, so a failure leaves a working one
		if n == "ouija" || n == "ouija.exe" {
			own = append(append(own[:i:i], own[i+1:]...), n)
			break
		}
	}
	for _, n := range own {
		if err := removeOwn(filepath.Join(p.dir, n), p.goos); err != nil {
			errs = append(errs, err)
		}
	}
	if len(own) > 0 {
		tick(out, fmt.Sprintf("removed ouija from %s (%d files)", displayPath(p.dir), len(own)))
	}
	_ = os.Remove(p.dir) // only when nothing else is in it

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("could not remove everything: %w", err)
	}
	if p.config != "" {
		aside(out, "your settings stay in "+displayPath(filepath.Dir(p.config))+", delete it too if you never want ouija back")
	}
	aside(out, "open a new terminal for the PATH to forget ouija")
	closing(out, theme.Green, "removed", "ouija is off this machine")
	return nil
}

// removeOwn deletes a file. Windows does not delete a running program, but
// lets it be renamed: it goes aside and is removed once it can be.
func removeOwn(file, goos string) error {
	err := os.Remove(file)
	if err == nil || goos != "windows" {
		return err
	}
	aside := file + ".old" + fmt.Sprint(os.Getpid())
	if rerr := os.Rename(file, aside); rerr != nil {
		return err
	}
	_ = os.Remove(aside)
	return nil
}
