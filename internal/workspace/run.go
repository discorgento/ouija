package workspace

import (
	"cmp"
	"os"
	"runtime"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
)

// Run opens the workspace, where each new project is a terminal for the user to
// work in, and blocks until the user quits. The projects of the last run come
// back, with the agents that ran in them; nothing else runs before the user
// asks. Only one workspace is open at a time.
func Run() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	w := newWorkspace(userShell(), dir, startTerminal)
	w.rounded = roundTerminal()
	w.statePath = statePath()
	release, err := lockState(w.statePath)
	if err != nil {
		return err
	}
	defer release() // after close, which saves and ends the agents
	w.restore()
	var stop func()
	w.check, stop = update.New().Watch()
	defer stop() // after close: an installation under way is waited for
	defer w.close()
	_, err = tea.NewProgram(w).Run()
	return err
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
