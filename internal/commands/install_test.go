// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func TestOnPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bin")
	sep := string(os.PathListSeparator)
	for name, c := range map[string]struct {
		path string
		want bool
	}{
		"in the middle": {"/usr/bin" + sep + dir + sep + "/bin", true},
		"with a slash":  {dir + "/" + sep + "/bin", true},
		"absent":        {"/usr/bin" + sep + "/bin", false},
		"empty":         {"", false},
		"empty entry":   {sep + "/bin", false},
		"a prefix only": {dir + "x", false},
	} {
		if got := onPath(c.path, dir); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestShellRC(t *testing.T) {
	home, dir := "/home/u", "/home/u/.local/bin"
	for name, c := range map[string]struct {
		shell, goos, rc, line string
		ok                    bool
	}{
		"zsh":         {"/usr/bin/zsh", "linux", "/home/u/.zshrc", `export PATH="/home/u/.local/bin:$PATH"`, true},
		"fish":        {"/usr/bin/fish", "linux", "/home/u/.config/fish/conf.d/ouija.fish", `fish_add_path "/home/u/.local/bin"`, true},
		"bash":        {"/bin/bash", "linux", "/home/u/.bashrc", `export PATH="/home/u/.local/bin:$PATH"`, true},
		"no shell":    {"", "linux", "/home/u/.bashrc", `export PATH="/home/u/.local/bin:$PATH"`, true},
		"bash on mac": {"/bin/bash", "darwin", "/home/u/.bash_profile", `export PATH="/home/u/.local/bin:$PATH"`, true},
		"zsh on mac":  {"/bin/zsh", "darwin", "/home/u/.zshrc", `export PATH="/home/u/.local/bin:$PATH"`, true},
		"on windows":  {"", "windows", "", "", false},
	} {
		rc, line, ok := shellRC(c.shell, home, c.goos, dir)
		if rc != c.rc || line != c.line || ok != c.ok {
			t.Errorf("%s: %q %q %v", name, rc, line, ok)
		}
	}
	// A folder with a character that would run as code in the rc file.
	for _, bad := range []string{`/a"b`, "/a$b", "/a`b", `/a\b`, "/a\nb", "relative/bin"} {
		if _, _, ok := shellRC("/bin/zsh", home, "linux", bad); ok {
			t.Errorf("%q was accepted", bad)
		}
	}
	if _, _, ok := shellRC("/bin/zsh", "", "linux", dir); ok {
		t.Error("no home folder")
	}
}

func TestAddLineOnce(t *testing.T) {
	rc := filepath.Join(t.TempDir(), "sub", ".zshrc")
	if wrote, err := addLine(rc, "export PATH=x"); !wrote || err != nil {
		t.Fatalf("first: %v %v", wrote, err)
	}
	if wrote, err := addLine(rc, "export PATH=x"); wrote || err != nil {
		t.Fatalf("second wrote again: %v %v", wrote, err)
	}
	data, _ := os.ReadFile(rc)
	if strings.Count(string(data), "export PATH=x") != 1 || !strings.Contains(string(data), "# ouija") {
		t.Errorf("file: %q", data)
	}
	// What was there before stays.
	other := filepath.Join(t.TempDir(), ".bashrc")
	_ = os.WriteFile(other, []byte("alias a=b\n"), 0o600)
	_, _ = addLine(other, "export PATH=y")
	if data, _ := os.ReadFile(other); !strings.HasPrefix(string(data), "alias a=b\n") {
		t.Errorf("overwrote: %q", data)
	}
}

// unixOnly skips a test that goes through a shell's rc file with real folders:
// on Windows the PATH is in the registry, and a folder has backslashes.
func unixOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the rc files are for Linux and macOS")
	}
}

type installRecord struct {
	paths, chats, setups   int
	setupErr               error
	pathAnswer, chatAnswer bool
	cancelled              bool // the wizard returned, and saved nothing
}

func (r *installRecord) plan(home string, interactive bool) installPlan {
	return installPlan{
		dir: filepath.Join(home, ".local", "bin"), interactive: interactive, noBanner: true,
		path: "/usr/bin", shell: "/bin/zsh", goos: "linux", home: home,
		setup:      func([]string) error { r.setups++; return r.setupErr },
		configured: func() bool { return !r.cancelled },
		askPath:    func(string, string) (bool, error) { r.paths++; return r.pathAnswer, nil },
		askChat:    func() (bool, error) { r.chats++; return r.chatAnswer, nil },
	}
}

func runPlan(t *testing.T, p installPlan) string {
	t.Helper()
	var buf bytes.Buffer
	if err := runInstall(colorprofile.NewWriter(&buf, nil), p); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestInstallWithoutATerminalAsksNothing(t *testing.T) {
	unixOnly(t)
	home := t.TempDir()
	r := &installRecord{pathAnswer: true, chatAnswer: true}
	out := runPlan(t, r.plan(home, false))
	if r.paths+r.chats+r.setups != 0 {
		t.Errorf("asked: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("changed the rc file with nobody to agree")
	}
	for _, want := range []string{"is not on your PATH", `export PATH="` + home + `/.local/bin:$PATH"`, "ouija setup", "your projects and agents"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestInstallAsksAndDoesWhatIsAnswered(t *testing.T) {
	unixOnly(t)
	home := t.TempDir()
	r := &installRecord{pathAnswer: true, chatAnswer: false}
	out := runPlan(t, r.plan(home, true))
	if r.paths != 1 || r.chats != 1 || r.setups != 0 {
		t.Errorf("%+v", r)
	}
	if data, _ := os.ReadFile(filepath.Join(home, ".zshrc")); !strings.Contains(string(data), ".local/bin") {
		t.Errorf("the rc file: %q", data)
	}
	if !strings.Contains(out, "new terminals will find ouija") || strings.Contains(out, "ouija chat") && !strings.Contains(out, "Want ouija's own chat too") {
		t.Errorf("output:\n%s", out)
	}

	// No to the PATH: nothing is written, and the line is shown.
	home = t.TempDir()
	r = &installRecord{pathAnswer: false, chatAnswer: true}
	out = runPlan(t, r.plan(home, true))
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("wrote the rc file after a no")
	}
	if r.setups != 1 || !strings.Contains(out, "export PATH=") || !strings.Contains(out, "ouija chat") ||
		strings.Contains(out, "Want ouija's own chat too") {
		t.Errorf("%+v\n%s", r, out)
	}
}

func TestInstallFlagsSkipTheChatQuestion(t *testing.T) {
	for name, c := range map[string]struct {
		with, without     bool
		chats, setups     int
		hint, chatCommand bool
	}{
		"--no-chat":   {false, true, 0, 0, false, false},
		"--with-chat": {true, false, 0, 1, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := &installRecord{pathAnswer: true}
			p := r.plan(t.TempDir(), true)
			p.withChat, p.noChat = c.with, c.without
			out := runPlan(t, p)
			if r.chats != c.chats || r.setups != c.setups {
				t.Errorf("%+v", r)
			}
			if got := strings.Contains(out, "Want ouija's own chat too"); got != c.hint {
				t.Errorf("hint %v:\n%s", got, out)
			}
			if got := strings.Contains(out, "ouija chat"); got != c.chatCommand {
				t.Errorf("chat command %v:\n%s", got, out)
			}
		})
	}
	// --with-chat with nobody there cannot run the wizard: it says how.
	r := &installRecord{}
	p := r.plan(t.TempDir(), false)
	p.withChat = true
	if out := runPlan(t, p); r.setups != 0 || !strings.Contains(out, "ouija setup") {
		t.Errorf("%+v\n%s", r, out)
	}
}

func TestInstallSaysWhenSetupDidNotFinish(t *testing.T) {
	r := &installRecord{pathAnswer: true, chatAnswer: true, setupErr: errors.New("boom")}
	out := runPlan(t, r.plan(t.TempDir(), true))
	if !strings.Contains(out, "setup did not finish") || !strings.Contains(out, "Want ouija's own chat too") {
		t.Errorf("output:\n%s", out)
	}
}

func TestInstallFlagsThatDoNotGoTogether(t *testing.T) {
	if err := Install([]string{"--with-chat", "--no-chat"}); err == nil || !strings.Contains(err.Error(), "do not go together") {
		t.Errorf("%v", err)
	}
	if err := Install([]string{"extra"}); err == nil {
		t.Error("an argument was accepted")
	}
}

// A wizard that was cancelled returns without an error and saves nothing: the
// card does not say the chat is ready.
func TestInstallDoesNotSayTheChatIsReadyAfterACancel(t *testing.T) {
	r := &installRecord{pathAnswer: true, chatAnswer: true, cancelled: true}
	out := runPlan(t, r.plan(t.TempDir(), true))
	if r.setups != 1 || strings.Contains(out, "ouija's own chat\n") && !strings.Contains(out, "Want ouija's own chat too") {
		t.Errorf("%+v\n%s", r, out)
	}
	if !strings.Contains(out, "Want ouija's own chat too") {
		t.Errorf("no hint after a cancel:\n%s", out)
	}
}

// On Windows the PATH is the user's one in the registry, not a shell file: it
// is added to only after a yes, and no rc file is written.
func TestInstallWindowsPath(t *testing.T) {
	for name, c := range map[string]struct {
		yes       bool
		wantAdded int
	}{"yes": {true, 1}, "no": {false, 0}} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			added := 0
			r := &installRecord{pathAnswer: c.yes}
			p := r.plan(home, true)
			p.goos, p.shell = "windows", ""
			p.dir = `C:\Users\u\AppData\Local\Programs\ouija`
			p.addWinPath = func(string) error { added++; return nil }
			out := runPlan(t, p)
			if added != c.wantAdded || r.paths != 1 {
				t.Errorf("added %d, asked %d", added, r.paths)
			}
			if entries, _ := os.ReadDir(home); len(entries) != 0 {
				t.Errorf("wrote a file in the home folder: %v", entries)
			}
			if c.yes != strings.Contains(out, "added to your user PATH") {
				t.Errorf("output:\n%s", out)
			}
			if !c.yes && !strings.Contains(out, "Environment Variables") {
				t.Errorf("no way to do it by hand:\n%s", out)
			}
		})
	}
	// With nobody there: only says how.
	added := 0
	r := &installRecord{}
	p := r.plan(t.TempDir(), false)
	p.goos, p.addWinPath = "windows", func(string) error { added++; return nil }
	if out := runPlan(t, p); added != 0 || r.paths != 0 || !strings.Contains(out, "Environment Variables") {
		t.Errorf("%d %+v\n%s", added, r, out)
	}
}

func TestInstallNoPathLeavesThePathAlone(t *testing.T) {
	unixOnly(t)
	home := t.TempDir()
	r := &installRecord{pathAnswer: true}
	p := r.plan(home, true)
	p.noPath = true
	out := runPlan(t, p)
	if r.paths != 0 || strings.Contains(out, "PATH") && strings.Contains(out, "export PATH") {
		t.Errorf("%+v\n%s", r, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("wrote the rc file")
	}
}
