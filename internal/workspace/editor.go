// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The apps a file can be opened with are asked of the system, not listed here:
// on Linux those installed that say they open it, the user's default first, and
// on macOS and Windows the system's own default and its own box to choose.

// opener is a way to open a file.
type opener struct {
	id, name string
	// argv is what opens the file at a line; nil leaves it to the system.
	argv     func(path string, line int) []string
	terminal bool // it runs in a terminal, and so in a tab of ouija
	// ask has the system show its own box to choose, and argv starts it.
	ask bool
}

// The ids of what is not an app of a list.
const (
	systemID = "system"
	envID    = "env"
	chooseID = "choose"
	appID    = "app:" // before the path of an app of macOS
)

// atLine is how the programs that can start at a line are told it. One not here
// opens the file all the same, at its top.
func atLine(program, path string, line int) []string {
	if line <= 0 {
		return []string{path}
	}
	n := strconv.Itoa(line)
	name := strings.ToLower(filepath.Base(program))
	switch strings.TrimSuffix(strings.TrimSuffix(name, ".exe"), ".cmd") {
	case "code", "code-oss", "code-insiders", "codium", "cursor", "windsurf", "antigravity":
		return []string{"-g", path + ":" + n}
	case "zed", "zeditor", "subl", "hx", "helix":
		return []string{path + ":" + n}
	case "vim", "nvim", "vi", "nano", "micro", "emacs", "gedit":
		return []string{"+" + n, path}
	case "kate":
		return []string{"-l", n, path}
	case "idea", "phpstorm", "goland", "webstorm", "pycharm":
		return []string{"--line", n, path}
	}
	return []string{path}
}

// openers lists what the file at path can be opened with here.
func (w *workspace) openers(path string) (list []opener) {
	switch w.goos {
	case "linux":
		preferred := w.editor // offered whatever it says it opens
		if path != "" {       // asking takes a while: not to name a choice already made
			preferred = w.defaultApp(path)
		}
		list = desktopApps(w.appFolders(), preferred, w.lookPath)
	case "darwin":
		if app := strings.TrimPrefix(w.editor, appID); app != w.editor {
			list = append(list, macApp(app))
		}
		list = append(list,
			opener{id: chooseID, name: "Choose an app…", ask: true},
			opener{id: "textedit", name: "Default text editor", argv: func(path string, _ int) []string {
				return []string{"open", "-t", path}
			}})
	case "windows":
		list = append(list, opener{id: chooseID, name: "Choose with Windows…",
			argv: func(path string, _ int) []string {
				return []string{"rundll32", "shell32.dll,OpenAs_RunDLL", path}
			}})
	}
	// The one the user set for the terminal.
	for _, variable := range []string{"VISUAL", "EDITOR"} {
		fields := strings.Fields(os.Getenv(variable))
		if len(fields) == 0 {
			continue
		}
		program, err := w.lookPath(fields[0])
		if err != nil {
			continue
		}
		list = append(list, opener{id: envID, name: "$" + variable + " (" + ui.OneLine(filepath.Base(fields[0])) + ")",
			terminal: true, argv: func(path string, line int) []string {
				return append(append([]string{program}, fields[1:]...), atLine(program, path, line)...)
			}})
		break
	}
	if w.goos != "linux" || len(list) == 0 {
		list = append(list, opener{id: systemID, name: "System default"})
	}
	return list
}

// macApp opens with an app of macOS: by its own command where it has one, as
// the editors made like VS Code do, which can start at a line.
func macApp(app string) opener {
	return opener{id: appID + app, name: ui.OneLine(strings.TrimSuffix(filepath.Base(app), ".app")),
		argv: func(path string, line int) []string {
			commands, _ := filepath.Glob(filepath.Join(app, "Contents", "Resources", "app", "bin", "*"))
			for _, command := range commands {
				if !strings.HasSuffix(command, "-tunnel") {
					return append([]string{command}, atLine(command, path, line)...)
				}
			}
			return []string{"open", "-a", app, path}
		}}
}

// appFolders are where Linux keeps the descriptions of the apps installed, the
// user's own first.
func (w *workspace) appFolders() (folders []string) {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(w.home, ".local", "share")
	}
	all := cmp.Or(os.Getenv("XDG_DATA_DIRS"), "/usr/local/share:/usr/share")
	for _, dir := range append([]string{data}, filepath.SplitList(all)...) {
		folders = append(folders, filepath.Join(dir, "applications"))
	}
	return folders
}

// defaultApp is the id of the app the user has for the file, or else for plain
// text: many files of code have none of their own.
func defaultApp(path string) string {
	ask := func(args ...string) string {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		out, _ := exec.CommandContext(ctx, "xdg-mime", args...).Output()
		return strings.TrimSpace(string(out))
	}
	if kind := ask("query", "filetype", path); kind != "" {
		if app := ask("query", "default", kind); app != "" {
			return app
		}
	}
	return ask("query", "default", "text/plain")
}

// desktopApps reads the apps that open text from their descriptions: the
// default first, then the editors, then the others.
func desktopApps(folders []string, preferred string, lookPath func(string) (string, error)) (list []opener) {
	seen := map[string]bool{}
	rank := map[string]int{}
	for _, folder := range folders {
		files, _ := filepath.Glob(filepath.Join(folder, "*.desktop"))
		for _, file := range files {
			id := filepath.Base(file)
			if seen[id] { // the first folder that has it wins
				continue
			}
			seen[id] = true
			entry := desktopEntry(readDesktop(file))
			editor := hasAny(entry["Categories"], "TextEditor", "IDE")
			if entry["NoDisplay"] == "true" || entry["Hidden"] == "true" ||
				!editor && !hasAny(entry["MimeType"], "text/plain") && id != preferred {
				continue
			}
			words := execWords(entry["Exec"])
			if len(words) == 0 {
				continue
			}
			if _, err := lookPath(cmp.Or(entry["TryExec"], words[0])); err != nil {
				continue
			}
			name := ui.OneLine(cmp.Or(entry["Name"], strings.TrimSuffix(id, ".desktop")))
			switch {
			case id == preferred:
				rank[id], name = 0, name+" (default)"
			case editor:
				rank[id] = 1
			default:
				rank[id] = 2
			}
			list = append(list, opener{id: id, name: name, terminal: entry["Terminal"] == "true",
				argv: func(path string, line int) []string { return fill(words, path, line) }})
		}
	}
	slices.SortStableFunc(list, func(a, b opener) int {
		return cmp.Or(rank[a.id]-rank[b.id], cmp.Compare(strings.ToLower(a.name), strings.ToLower(b.name)))
	})
	return list
}

// maxDesktop is the largest description of an app that is read.
const maxDesktop = 256 << 10

// readDesktop is the text of a description of an app, or "".
func readDesktop(path string) string {
	// Anything but a file, a pipe for one, could block the screen.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > maxDesktop {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// desktopEntry is the keys of the main group of a description of an app.
func desktopEntry(text string) map[string]string {
	entry, main := map[string]string{}, false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			main = line == "[Desktop Entry]"
		} else if key, value, ok := strings.Cut(line, "="); ok && main {
			entry[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return entry
}

// hasAny reports whether the list, split by semicolons, has one of wanted.
func hasAny(list string, wanted ...string) bool {
	return slices.ContainsFunc(strings.Split(list, ";"), func(s string) bool { return slices.Contains(wanted, s) })
}

// execWords splits the command of a description, its quotes taken off.
func execWords(command string) (words []string) {
	var word strings.Builder
	quoted, escaped, any := false, false, false
	for _, r := range command {
		switch {
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			quoted, any = !quoted, true
		case r == ' ' && !quoted:
			if any {
				words = append(words, word.String())
				word.Reset()
				any = false
			}
			continue
		default:
			word.WriteRune(r)
		}
		any = true
	}
	if any {
		words = append(words, word.String())
	}
	return words
}

// fill puts the file where the command of a description asks for it, or at its
// end, and drops the other things it asks for.
func fill(words []string, path string, line int) (argv []string) {
	file := atLine(words[0], path, line)
	placed := false
	for _, word := range words {
		switch {
		case word == "%f" || word == "%F" || word == "%u" || word == "%U":
			argv, placed = append(argv, file...), true
		case len(word) == 2 && word[0] == '%' && word[1] != '%':
		default:
			argv = append(argv, strings.ReplaceAll(word, "%%", "%"))
		}
	}
	if !placed {
		argv = append(argv, file...)
	}
	return argv
}

// askEditor lets the user choose what to open a file with, each time: which app
// is wanted is not to be guessed. The last one comes first, so that Enter takes
// it again. An editor of the terminal starts in root.
func (w *workspace) askEditor(file string, line int, root string) tea.Cmd {
	list := w.openers(file)
	if i := slices.IndexFunc(list, func(o opener) bool { return o.id == w.editor }); i > 0 {
		list = slices.Concat(list[i:i+1], list[:i], list[i+1:])
	}
	var all []choice
	var then tea.Cmd
	for _, o := range list {
		all = append(all, choice{name: o.name, plain: true, hay: strings.ToLower(o.name), do: func() {
			// The boxes of macOS and Windows are the system's own to remember.
			if !o.ask && o.id != chooseID {
				w.editor = o.id
			}
			then = w.openWith(o, file, line, root)
		}})
	}
	cmd := w.choose("Open files with", "Open", "No app found.", all)
	act := w.dialog.act
	w.dialog.act = func() tea.Cmd { return tea.Batch(act(), then) }
	return cmd
}

// appChosenMsg is the app picked in the box of macOS; app is "" for none.
type appChosenMsg struct {
	app, path string
	line      int
	root      string
	from      plugins.Card // the one that asked
}

func chooseMacApp(path string, line int, root string, from plugins.Card) tea.Cmd {
	return func() tea.Msg {
		out, err := exec.Command("osascript", "-e", "POSIX path of (choose application as alias)").Output()
		app := strings.TrimSuffix(strings.TrimSpace(string(out)), "/")
		if err != nil || !strings.HasSuffix(app, ".app") {
			app = ""
		}
		return appChosenMsg{app, path, line, root, from}
	}
}

func (w *workspace) appChosen(msg appChosenMsg) tea.Cmd {
	if msg.app == "" {
		return nil
	}
	w.editor = appID + msg.app
	if w.openCard == nil || w.openCard != msg.from {
		return nil
	}
	return w.openWith(macApp(msg.app), msg.path, msg.line, msg.root)
}

// openWith opens the file: in a new tab for a program of the terminal, and on
// its own for the others.
func (w *workspace) openWith(o opener, path string, line int, root string) tea.Cmd {
	switch {
	case o.ask:
		return chooseMacApp(path, line, root, w.openCard)
	case o.id == systemID:
		w.say(w.openWithSystem(path))
		return nil
	}
	argv := o.argv(path, line)
	// A script of cmd.exe reads these in a name as commands of its own.
	if runtime.GOOS == "windows" && strings.ContainsAny(path, "&|<>^%!\"") &&
		slices.Contains([]string{".cmd", ".bat"}, strings.ToLower(filepath.Ext(argv[0]))) {
		w.say("This name cannot be given to it safely.")
		return nil
	}
	name := strings.TrimSuffix(o.name, " (default)")
	if !o.terminal {
		if err := w.launch(argv); err != nil {
			w.say(name + " did not start.")
			return nil
		}
		w.say("Opened in " + name + ".")
		return nil
	}
	if c, ok := w.openCard.(plugins.Embedder); ok {
		c.Embed(argv, root, path)
		return nil
	}
	w.runInTab(argv, root, filepath.Base(path))
	return nil
}

// runInTab starts argv in a new tab of the selected project, and has the keys go
// there.
func (w *workspace) runInTab(argv []string, dir, title string) {
	width, height := inside(w.splitBoxes(1, Split{})[0]).Size()
	w.addPaneTab(w.start(argv, dir, width, height, w.changed), dir, title)
}

// addPaneTab puts a running program in a new tab of the selected project.
func (w *workspace) addPaneTab(pane paneView, dir, title string) {
	p := w.selected()
	if p == nil {
		w.newProject()
		p = w.selected()
	}
	width, height := inside(w.splitBoxes(1, Split{})[0]).Size()
	pane.Resize(width, height)
	t := summon(&terminal{dir: dir, pane: pane})
	p.tabs = append(p.tabs, &tab{terms: []*terminal{t}, title: cleanTitle(title)})
	p.active, w.typing = len(p.tabs)-1, true
}

// runDetached starts a program that has a window of its own. One that fails
// right away is told; the others speak for themselves.
func runDetached(argv []string, wait time.Duration) error {
	if len(argv) == 0 || argv[0] == "" {
		return errors.New("no program")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(wait):
		return nil
	}
}
