// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// frontFake is a fake terminal that tells the process in its foreground.
type frontFake struct {
	terminalFake
	pid  int
	line string // where the cursor is
}

func (p *frontFake) Line() string { return p.line }

func (p *frontFake) Foreground() int { return p.pid }

// savedWorkspace is a workspace saved to path whose new terminals take the pids
// 100, 101 and so on.
func savedWorkspace(path, claude string) (*workspace, *[]*frontFake) {
	opened := &[]*frontFake{}
	w := newWorkspace([]string{"sh"}, startDir, func(argv []string, dir string, _, _ int, _ chan<- struct{}) paneView {
		p := &frontFake{pid: 100 + len(*opened)}
		p.startDir, p.dir = dir, dir
		*opened = append(*opened, p)
		return p
	})
	w.plugins = nil // none of this is about them, nor should it ask Docker
	w.statePath, w.claude = path, claude
	w.home = filepath.Dir(path) // not the real one, with its records
	return w, opened
}

// The next run starts every agent again, in every project, each in its own
// conversation where it tells which.
func TestAgentsComeBack(t *testing.T) {
	folder, claude := t.TempDir(), t.TempDir()
	path := filepath.Join(t.TempDir(), "workspace.json")
	write(t, filepath.Join(claude, "sessions", "100.json"), `{"sessionId":"aaaa-1111","cwd":"/x"}`)
	write(t, filepath.Join(claude, "projects", "-x", "aaaa-1111.jsonl"), "{}")
	write(t, filepath.Join(claude, "sessions", "101.json"), `{"sessionId":"bbbb-2222","cwd":"/x"}`)

	w, opened := savedWorkspace(path, claude)
	w.dir = folder
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ, keyS, keyCtrlQ)
	for i, command := range []string{"claude", "claude", "opencode", "codex", "vim"} {
		(*opened)[i].command = command
	}
	w.View()
	w.close()

	w, opened = savedWorkspace(path, claude)
	w.restore()
	if len(*opened) != 0 {
		t.Fatal("started before the screen has a size")
	}
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	var typed []string
	for _, p := range *opened {
		typed = append(typed, strings.Join(p.pastes, " ")+" "+strings.Join(p.keys, " "))
	}
	want := []string{"claude --resume aaaa-1111 enter", "claude enter", "opencode --continue enter",
		"codex resume --last enter"}
	if !slices.Equal(typed, want) {
		t.Fatalf("typed %q", typed)
	}
	if !asleep(w.projects[1].tabs[0].terms[1]) {
		t.Error("the terminal without an agent was opened")
	}
	if w.cursor != 2 || w.typing {
		t.Errorf("cursor %d, typing %v", w.cursor, w.typing)
	}
	// A new size starts nothing twice, and quitting before they show keeps them.
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 31})
	w.close()
	w, opened = savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 4 {
		t.Fatalf("%d came back", len(*opened))
	}
	// One that was quit is not started again.
	(*opened)[0].command = "claude"
	w.View()
	(*opened)[0].command = ""
	w.View()
	w.close()
	w, opened = savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 3 {
		t.Errorf("%d came back after one was quit", len(*opened))
	}
}

// Quitting with agents running keeps them for the next run.
func TestQuittingKeepsTheAgents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, opened := savedWorkspace(path, t.TempDir())
	w.dir = t.TempDir()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter, keyCtrlQ)
	(*opened)[0].command = "codex"
	w.View()
	if !press(w, keyQ, keyY) {
		t.Fatal("did not quit")
	}
	w.close() // as Run does on the way out

	w, opened = savedWorkspace(path, t.TempDir())
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 1 || !slices.Equal((*opened)[0].pastes, []string{"codex resume --last"}) {
		t.Fatalf("%d came back", len(*opened))
	}
}

// An agent whose folder is gone is not started somewhere else.
func TestNoAgentComesBackToAnotherFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	gone := filepath.Join(t.TempDir(), "gone")
	write(t, path, `{"version":1,"projects":[{"tabs":[{"folders":["`+filepath.ToSlash(gone)+
		`"],"agents":[{"name":"codex"}]}]}]}`)
	w, opened := savedWorkspace(path, t.TempDir())
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 0 {
		t.Fatalf("started in %q", (*opened)[0].startDir)
	}
	// It waits for the folder to be back.
	w.close()
	w, opened = savedWorkspace(path, t.TempDir())
	w.restore()
	if err := os.MkdirAll(gone, 0o700); err != nil {
		t.Fatal(err)
	}
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 1 || !slices.Equal((*opened)[0].pastes, []string{"codex resume --last"}) {
		t.Fatalf("%d came back with the folder", len(*opened))
	}
	// Going in without it opens a shell elsewhere, with nothing typed into it.
	w.close()
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	w, opened = savedWorkspace(path, t.TempDir())
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyDown, keyEnter)
	if len(*opened) != 1 || (*opened)[0].startDir != startDir || len((*opened)[0].pastes) != 0 {
		t.Fatalf("%d opened", len(*opened))
	}
}

// An agent whose folder cannot be read, and that does not tell it, is not
// started again: it could be anywhere.
func TestNoAgentComesBackWithoutItsFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, opened := savedWorkspace(path, t.TempDir())
	w.dir = t.TempDir()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter, keyCtrlQ)
	(*opened)[0].dir, (*opened)[0].command = "", "codex"
	w.View()
	w.close()

	w, opened = savedWorkspace(path, t.TempDir())
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 0 {
		t.Fatalf("started in %q", (*opened)[0].startDir)
	}
}

// A second account, started by an alias, comes back by that name and in its own
// conversation. With no name to open it by, it is left alone.
func TestClaudeComesBackByTheNameItWasStartedWith(t *testing.T) {
	root, claude := t.TempDir(), t.TempDir()
	path := filepath.Join(root, "workspace.json")
	second := filepath.Join(root, ".claude2")
	for _, r := range []struct{ dir, pid, id string }{
		{claude, "100", "aaaa-1111"}, {second, "101", "bbbb-2222"}, {second, "102", "cccc-3333"},
	} {
		write(t, filepath.Join(r.dir, "sessions", r.pid+".json"), `{"sessionId":"`+r.id+`","cwd":"/x"}`)
		write(t, filepath.Join(r.dir, "projects", "-x", r.id+".jsonl"), "{}")
	}
	w, opened := savedWorkspace(path, claude)
	w.dir = root
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	run := func(i int, line string) {
		(*opened)[i].line = line
		press(w, keyEnter)
		(*opened)[i].command = "claude"
		w.View()
		press(w, keyCtrlQ)
	}
	press(w, keyEnter)
	run(0, "~/x $ claude")
	press(w, keyS)
	run(1, "➜  claude-notes git:(main) claude2 --dangerously-skip-permissions --model claude-opus")
	press(w, keyS)
	run(2, "~/x $ cc")
	w.close()

	w, opened = savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	var typed []string
	for _, p := range *opened {
		typed = append(typed, p.pastes...)
	}
	const second2 = "claude2 --dangerously-skip-permissions --model claude-opus --resume bbbb-2222"
	want := []string{"claude --resume aaaa-1111", second2}
	if !slices.Equal(typed, want) {
		t.Fatalf("typed %q", typed)
	}
	// The name stays through another run.
	for _, p := range *opened {
		p.command = "claude"
	}
	w.View()
	w.close()
	w, opened = savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if len(*opened) != 2 || !slices.Equal((*opened)[1].pastes, []string{second2}) {
		t.Errorf("%d came back", len(*opened))
	}
}

func TestLauncherIn(t *testing.T) {
	for _, c := range []struct{ line, agent, want string }{
		{"$ claude", "claude", "claude"},
		{"~/shop ❯ claude2", "claude", "claude2"},
		{"user - ~ % claude-personal -c", "claude", "claude-personal"},
		{"on claude-fix ❯ claude", "claude", "claude"},
		{"$ claude2 --model claude-opus", "claude", "claude2"},
		{"$ codex2 -m codex-mini", "codex", "codex2"},
		{"$ opencode_work", "opencode", "opencode_work"},
		{"$ meuclaude", "claude", "meuclaude"},
		{"~/shop ❯ meu-claude -c", "claude", "meu-claude"},
		{"$ work_codex", "codex", "work_codex"},
		{"$ cc --claude", "claude", ""},
		{"$ claude2", "codex", ""},
		{"➜  claude-notes git:(main) vim x", "claude", "claude-notes"}, // typed back, it is not found
		{"~/claude $ cc", "claude", ""},
		{"$ claude;reboot", "claude", ""},
		{"", "claude", ""},
	} {
		if got := launcherIn(c.line, c.agent); got != c.want {
			t.Errorf("launcherIn(%q, %q) = %q, want %q", c.line, c.agent, got, c.want)
		}
	}
}

// Flags are kept only where they are given to the agent, never from text.
func TestLaunchArgs(t *testing.T) {
	for line, want := range map[string][]string{
		"$ claude2 --dangerously-skip-permissions":            {skipFlag},
		"$ claude2 --model x --dangerously-skip-permissions":  {"--model", "x", skipFlag},
		"on claude2 ❯ claude2 --dangerously-skip-permissions": {skipFlag},
		"$ claude2":                                nil,
		"$ claude2 --model opus":                   {"--model", "opus"},
		"$ claude2 --model=opus --verbose":         {"--model=opus", "--verbose"},
		"$ claude2 --add-dir /tmp/a.b-c --verbose": {"--add-dir", "/tmp/a.b-c", "--verbose"},
		// a prompt or a quoted value may follow: the flag is left out
		"$ claude2 --model opus fix the bug":     nil,
		"$ claude2 --model \"opus 4\"":           nil,
		"$ claude2 --verbose \"fix it\"":         nil,
		"$ claude2 -x --verbose \"fix it\"":      {"-x"},
		"$ claude2 " + skipFlag + " \"fix it\"":  {skipFlag},
		"$ claude2 " + skipFlag + " fix the bug": {skipFlag},
		"$ claude2 fix the bug --verbose":        nil,
		// the conversation is the reopening's to choose
		"$ claude2 --resume ab-1 --verbose": {"--verbose"},
		"$ claude2 --continue --model x":    {"--model", "x"},
		"$ claude2 -c":                      nil,
		"$ claude2 --resume=ab-1":           nil,
		"$ claude2 -p \"hello\"":            nil,
		// nothing a shell reads is kept
		"$ claude2 \"explain --dangerously-skip-permissions\"": nil,
		"$ claude2 # --dangerously-skip-permissions":           nil,
		"$ claude2; echo --dangerously-skip-permissions":       nil,
		"$ claude2 && x --dangerously-skip-permissions":        nil,
		"$ claude2 -- --dangerously-skip-permissions":          nil,
		"$ claude2 --x=$(id)":                                  nil,
		"$ claude2 --x=`id`":                                   nil,
		"$ claude2 --x=a;b":                                    nil,
		"$ claude2 --x --y>f":                                  nil,
		"$ claude2 --model ~/x":                                nil,
		"$ echo --dangerously-skip-permissions; claude2":       nil,
		"$ claude2 --yolo \"fix it\"":                          {"--yolo"},
		"$ claude2 --yolo fix the bug":                         {"--yolo"},
		"$ claude2 --auto-approve --model opus":                {"--auto-approve", "--model", "opus"},
		"$ claude2 --yolo-ish=x \"fix it\"":                    {"--yolo-ish=x"},
		// another agent's flags are kept the same way
		"$ codex --dangerously-bypass-approvals-and-sandbox": {"--dangerously-bypass-approvals-and-sandbox"},
	} {
		name := "claude2"
		if strings.Contains(line, "codex") {
			name = "codex"
		}
		if got := launchArgs(line, name); !slices.Equal(got, want) {
			t.Errorf("launchArgs(%q) = %q, want %q", line, got, want)
		}
	}
	if got := launchArgs("$ cc --dangerously-skip-permissions", ""); got != nil {
		t.Errorf("with no name: %q", got)
	}
	long := "claude2" + strings.Repeat(" --a", 40)
	if got := launchArgs(long, "claude2"); len(got) != maxArgs {
		t.Errorf("too many flags: %d kept", len(got))
	}
}

// What a saved file says is typed only if every word is a safe flag or value.
func TestCleanArgs(t *testing.T) {
	for _, c := range []struct {
		args []string
		ok   bool
	}{
		{nil, true},
		{[]string{"--model", "opus", "--verbose"}, true},
		{[]string{"--model=opus"}, true},
		{[]string{"opus"}, false},          // a value with no flag
		{[]string{"--a", "b", "c"}, false}, // two values
		{[]string{"--a=b", "c"}, false},    // a value after one that has it
		{[]string{"--a; rm -rf /"}, false},
		{[]string{"--a", "$(id)"}, false},
		{[]string{"--a", "x y"}, false},
		{[]string{"--a\n"}, false},
		{[]string{"--resume"}, false},
		{[]string{"-c"}, false},
		{make([]string, maxArgs+1), false},
	} {
		got := cleanArgs(c.args)
		if (got != nil) != (c.ok && len(c.args) > 0) && !(c.ok && len(c.args) == 0 && got == nil) {
			t.Errorf("cleanArgs(%q) = %q, ok should be %v", c.args, got, c.ok)
		}
	}
}

// Another name of any agent is what it comes back by.
func TestAgentsComeBackByTheNameTheyWereStartedWith(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, opened := savedWorkspace(path, t.TempDir())
	w.dir = t.TempDir()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter)
	(*opened)[0].line = "$ codex2"
	press(w, keyEnter)
	(*opened)[0].command = "codex"
	w.View()
	press(w, keyCtrlQ, keyS)
	(*opened)[1].line = "$ OPENAI_API_KEY=secret opencode-work"
	press(w, keyEnter)
	(*opened)[1].command = "opencode"
	w.View()
	w.close()
	if data, err := os.ReadFile(path); err != nil || strings.Contains(string(data), "secret") {
		t.Fatalf("the saved file: %v\n%s", err, data)
	}

	w, opened = savedWorkspace(path, t.TempDir())
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	var typed []string
	for _, p := range *opened {
		typed = append(typed, p.pastes...)
	}
	want := []string{"codex2 resume --last", "opencode-work --continue"}
	if !slices.Equal(typed, want) {
		t.Fatalf("typed %q", typed)
	}
}

// The saved file only chooses among the known commands.
func TestOnlyKnownCommandsAreTyped(t *testing.T) {
	for _, c := range []struct {
		agent savedAgent
		want  string
	}{
		{savedAgent{Name: "rm -rf /"}, ""},
		{savedAgent{}, ""},
		{savedAgent{Name: "claude"}, "claude --continue"},
		{savedAgent{Name: "claude", Session: "x; rm -rf /"}, "claude --continue"},
		{savedAgent{Name: "claude", Session: "--dangerously-skip-permissions"}, "claude --continue"},
		{savedAgent{Name: "opencode", Session: "x; rm -rf /"}, "opencode --continue"},
		{savedAgent{Name: "claude", Alias: "claude2"}, "claude2 --continue"},
		{savedAgent{Name: "claude", Alias: "claude2", Fresh: true}, "claude2"},
		{savedAgent{Name: "claude", Alias: "meu-claude"}, "meu-claude --continue"},
		{savedAgent{Name: "claude", Alias: "claude2", Session: "ab-1", SkipPermissions: true},
			"claude2 --dangerously-skip-permissions --resume ab-1"},
		{savedAgent{Name: "claude", Fresh: true, SkipPermissions: true}, "claude --dangerously-skip-permissions"},
		{savedAgent{Name: "claude", SkipPermissions: true}, "claude --dangerously-skip-permissions --continue"},
		{savedAgent{Name: "claude", SkipPermissions: true, Args: []string{skipFlag}},
			"claude --dangerously-skip-permissions --continue"},
		{savedAgent{Name: "codex", SkipPermissions: true}, "codex resume --last"},
		{savedAgent{Name: "claude", Args: []string{"--model", "opus"}}, "claude --model opus --continue"},
		{savedAgent{Name: "codex", Args: []string{"--yolo"}}, "codex --yolo resume --last"},
		{savedAgent{Name: "amp", Args: []string{"--x=1"}}, "amp --x=1"},
		{savedAgent{Name: "claude", Alias: "claude2", Args: []string{"--verbose"}, Session: "ab-1"},
			"claude2 --verbose --resume ab-1"},
		{savedAgent{Name: "claude", Args: []string{"--a; rm -rf /"}}, "claude --continue"},
		{savedAgent{Name: "claude", Args: []string{"--model", "$(id)"}}, "claude --continue"},
		{savedAgent{Name: "claude", Args: []string{"--resume", "x"}}, "claude --continue"},
		{savedAgent{Name: "rm", Args: []string{"--x"}}, ""},
		{savedAgent{Name: "claude", Alias: "-claude"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "./claude"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "claude; rm -rf /"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "rm"}, "claude --continue"},
		{savedAgent{Name: "codex", Alias: "claude2"}, "codex resume --last"},
		{savedAgent{Name: "codex", Alias: "codex2"}, "codex2 resume --last"},
		{savedAgent{Name: "rm", Alias: "rm2"}, ""},
		{savedAgent{Name: "gemini"}, "gemini --resume latest"},
		{savedAgent{Name: "amp"}, "amp"},
		{savedAgent{Name: "agy"}, "agy --continue"},
		{savedAgent{Name: "goose"}, "goose session --resume"},
		{savedAgent{Name: "qwen"}, "qwen --continue"},
		{savedAgent{Name: "kimi"}, "kimi --continue"},
		{savedAgent{Name: "kimi", Alias: "kimi2"}, "kimi2 --continue"},
	} {
		if got := c.agent.command(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.agent, got, c.want)
		}
	}
	for _, name := range agentNames {
		if reopenCommands[name] == "" {
			t.Errorf("no way to start %s again", name)
		}
	}
}

func TestClaudeSessionIgnoresBadRecords(t *testing.T) {
	dir := t.TempDir()
	for pid, record := range []string{`nonsense`, `{"sessionId":"a b"}`, `{}`} {
		write(t, filepath.Join(dir, "sessions", string(rune('1'+pid))+".json"), record)
		if a, _, _, ok := claudeSession(dir, pid+1); ok {
			t.Errorf("%s: %+v", record, a)
		}
	}
	if _, _, _, ok := claudeSession(dir, 99); ok {
		t.Error("a record that is not there")
	}
	_ = os.Remove(dir)
}

// Two agents that would resume the same latest conversation of a folder do not
// both start: the second stays asleep. Those of Claude Code, which has the id of
// each, and those of another account or of another kind, all do.
func TestOnlyOneAgentResumesTheSameConversation(t *testing.T) {
	folder, claude := t.TempDir(), t.TempDir()
	path := filepath.Join(t.TempDir(), "workspace.json")
	for pid, id := range map[string]string{"100": "aaaa-1111", "101": "bbbb-2222"} {
		write(t, filepath.Join(claude, "sessions", pid+".json"), `{"sessionId":"`+id+`","cwd":"/x"}`)
		write(t, filepath.Join(claude, "projects", "-x", id+".jsonl"), "{}")
	}
	w, opened := savedWorkspace(path, claude)
	w.dir = folder
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	for i, command := range []string{"claude", "claude", "codex", "codex"} {
		(*opened)[i].command = command
	}
	w.View()
	w.close()

	w, opened = savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	var typed []string
	for _, p := range *opened {
		typed = append(typed, strings.Join(p.pastes, " "))
	}
	want := []string{"claude --resume aaaa-1111", "claude --resume bbbb-2222", "codex resume --last"}
	if !slices.Equal(typed, want) {
		t.Fatalf("typed %q", typed)
	}
	if !strings.Contains(w.note, "1 agent(s) left asleep") {
		t.Errorf("note %q", w.note)
	}
	var asleepOnes int
	for _, term := range w.terms() {
		if asleep(term) {
			asleepOnes++
			if term.reopen == nil {
				t.Error("the one left asleep forgot its agent")
			}
		}
	}
	if asleepOnes != 1 {
		t.Errorf("%d asleep", asleepOnes)
	}
}

// The line ouija types to bring an agent back holds the flags that resume it:
// reading them back as the user's would grow them at every run.
func TestFlagsDoNotGrowAtEveryRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	folder := t.TempDir()
	saved := savedState{Version: stateVersion, Projects: []savedProject{{Tabs: []savedTab{{
		Folders: []string{folder, folder},
		Agents: []savedAgent{{Name: "codex", Args: []string{"--yolo"}},
			{Name: "claude", Fresh: true, Args: []string{"--model", "opus"}}},
	}}}}}
	data, _ := json.Marshal(saved)
	write(t, path, string(data))
	for run := 0; run < 3; run++ {
		w, opened := savedWorkspace(path, t.TempDir())
		w.restore()
		w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		want := []string{"codex --yolo resume --last", "claude --model opus"}
		for i, p := range *opened {
			if got := strings.Join(p.pastes, " "); got != want[i] {
				t.Fatalf("run %d typed %q, want %q", run, got, want[i])
			}
		}
		(*opened)[0].command, (*opened)[1].command = "codex", "claude"
		w.View()
		w.close()
	}
}

// The folder a Claude Code record names is taken for the terminal's only where it
// is a folder; a file named like a records folder is not looked into.
func TestRecordFolderMustExist(t *testing.T) {
	for _, c := range []struct {
		name   string
		cwd    func(real string) string
		wantIt bool
	}{
		{"a folder", func(real string) string { return real }, true},
		{"gone", func(real string) string { return filepath.Join(real, "gone") }, false},
		{"a file", func(real string) string { return filepath.Join(real, "file") }, false},
		{"relative", func(string) string { return "x/y" }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, claude, real := t.TempDir(), t.TempDir(), t.TempDir()
			write(t, filepath.Join(real, "file"), "x")
			write(t, filepath.Join(root, ".claude-file"), "not a folder")
			write(t, filepath.Join(claude, "sessions", "100.json"),
				`{"sessionId":"aaaa-1111","cwd":`+strconv.Quote(c.cwd(real))+`}`)
			w, opened := savedWorkspace(filepath.Join(root, "workspace.json"), claude)
			w.dir = real
			w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			press(w, keyEnter)
			(*opened)[0].command, (*opened)[0].dir = "claude", ""
			w.View()
			w.noteSessions(true)
			w.locate()
			term := w.terms()[0]
			if took := term.dir == c.cwd(real); took != c.wantIt {
				t.Errorf("took the record's folder %v, want %v (dir %q)", took, c.wantIt, term.dir)
			}
		})
	}
}
