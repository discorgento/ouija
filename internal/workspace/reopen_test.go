package workspace

import (
	"os"
	"path/filepath"
	"slices"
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
	const second2 = "claude2 --dangerously-skip-permissions --resume bbbb-2222"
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

// The flag is kept only where it is given to the agent, never from text.
func TestSkipsPermissions(t *testing.T) {
	for line, want := range map[string]bool{
		"$ claude2 --dangerously-skip-permissions":            true,
		"$ claude2 --model x --dangerously-skip-permissions":  true,
		"on claude2 ❯ claude2 --dangerously-skip-permissions": true,
		"$ claude2": false,
		"$ claude2 \"explain --dangerously-skip-permissions\"":  false,
		"$ claude2 # --dangerously-skip-permissions":            false,
		"$ claude2; echo --dangerously-skip-permissions":        false,
		"$ claude2 && x --dangerously-skip-permissions":         false,
		"$ claude2 -- --dangerously-skip-permissions":           false,
		"$ echo --dangerously-skip-permissions; claude2":        false,
		"$ claude2 --allow-dangerously-skip-permissions":        false,
		"$ claude2 --dangerously-skip-permissions-not-this-one": false,
	} {
		if got := skipsPermissions(line, "claude2"); got != want {
			t.Errorf("skipsPermissions(%q) = %v", line, got)
		}
	}
	if skipsPermissions("$ cc --dangerously-skip-permissions", "") {
		t.Error("with no name")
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
		{savedAgent{Name: "codex", SkipPermissions: true}, "codex resume --last"},
		{savedAgent{Name: "claude", Alias: "-claude"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "./claude"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "claude; rm -rf /"}, "claude --continue"},
		{savedAgent{Name: "claude", Alias: "rm"}, "claude --continue"},
		{savedAgent{Name: "codex", Alias: "claude2"}, "codex resume --last"},
		{savedAgent{Name: "codex", Alias: "codex2"}, "codex2 resume --last"},
		{savedAgent{Name: "rm", Alias: "rm2"}, ""},
		{savedAgent{Name: "gemini"}, "gemini --resume latest"},
		{savedAgent{Name: "amp"}, "amp"},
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
		if a, _, ok := claudeSession(dir, pid+1); ok {
			t.Errorf("%s: %+v", record, a)
		}
	}
	if _, _, ok := claudeSession(dir, 99); ok {
		t.Error("a record that is not there")
	}
	_ = os.Remove(dir)
}
