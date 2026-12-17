// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	tea "charm.land/bubbletea/v2"
	sysclip "github.com/atotto/clipboard"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/clipboard"
	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/termsettle"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/update"
)

// Run opens the workspace, where each new project is a terminal for the user to
// work in, and blocks until the user quits. The projects of the last run come
// back, with the agents that ran in them; nothing else runs before the user
// asks. Only one workspace is open at a time. Asked to restart into a new
// version, it does not return: the process becomes the new ouija.
func Run() error {
	u := update.New() // before an update can move the binary
	again, err := run(u)
	if err != nil || !again {
		return err
	}
	// run has saved the workspace, ended the agents and let go of the lock.
	if err := restartSelf(u.Executable()); err != nil {
		return fmt.Errorf("could not restart, run ouija again: %w", err)
	}
	return nil
}

// run is one workspace, from start to quit; again says to start ouija anew.
func run(u *update.Updater) (again bool, err error) {
	dir, err := os.Getwd()
	if err != nil {
		return false, err
	}
	if cfg, _ := ouijaconfig.Load(); cfg != nil {
		addAgents(cfg.Agents)
	}
	w := newWorkspace(userShell(), dir, startTerminal)
	w.moves.every = motionEvery
	if _, err := exec.LookPath("git"); err == nil {
		w.gitOn = true
	}
	w.rounded = roundEnds()
	w.background = ownBackground()
	w.copies = roundTerminal() // the terminals that draw those also copy
	w.clipboard = clipboard.WriteAll
	w.readClipboard = sysclip.ReadAll
	w.copiedFor = 3 * time.Second
	w.statePath = statePath()
	release, err := lockState(w.statePath)
	if err != nil {
		return false, err
	}
	defer release() // after close, which saves and ends the agents
	w.icons = iconsFor()
	w.drawable = onlyDrawn(machineGlyphs())
	w.restore()
	w.restartable = canRestart
	// The icons are offered, once, where ouija can set them up for the terminal
	// it runs in and has not been told what to draw: the plain symbols stay
	// everywhere else, which every terminal shows.
	home, _ := os.UserHomeDir()
	if kind := IconKind(); kind != iconfont.None &&
		os.Getenv("OUIJA_ICONS") == "" && !nerdTerminal() && !HaveFont(kind, home) {
		w.iconKind = kind
		w.installIcons = func() (string, error) {
			return iconfont.Setup(context.Background(), kind, runtime.GOOS, home, os.Getenv("SHELL"), nil)
		}
		w.offerIcons()
	}
	var stop func()
	w.check, stop = u.Watch()
	defer stop() // after close: an installation under way is waited for
	defer w.close()
	var opts []tea.ProgramOption
	if p, ok := theme.XtermColors(os.Environ()); ok {
		opts = append(opts, tea.WithColorProfile(p))
	}
	_, err = tea.NewProgram(w, opts...).Run()
	if w.shape == handPointer { // the terminal keeps the hand otherwise
		fmt.Fprint(os.Stdout, ansi.SetPointerShape(defaultPointer))
	}
	// Mouse moves reported while ouija closed are not the shell's to read, nor
	// the restarted ouija's.
	termsettle.Settle(os.Stdin, os.Stdout, termsettle.Wait)
	return w.restarting, err
}

// userShell is the command a new terminal runs.
func userShell() []string {
	if runtime.GOOS == "windows" {
		return []string{cmp.Or(os.Getenv("COMSPEC"), "cmd.exe")}
	}
	return []string{cmp.Or(os.Getenv("SHELL"), "sh")}
}

// startTerminal starts argv in dir; what cannot start becomes a pane saying why.
func startTerminal(argv []string, dir string, w, h int, changed chan<- struct{}) paneView {
	p, err := StartPane(argv, dir, w, h, changed)
	if err != nil {
		return failedPane{startError(argv[0], err)}
	}
	return p
}

// failedPane stands for a command that did not start: it only shows why.
type failedPane struct{ message string }

func (failedPane) Resize(int, int)         {}
func (failedPane) SendKey(tea.KeyPressMsg) {}
func (failedPane) Paste(string)            {}
func (p failedPane) Render() string        { return p.message }
func (failedPane) Exited() bool            { return true }
func (failedPane) Close()                  {}
