// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"

	"github.com/discorgento/ouija/internal/iconfont"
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

type installRecord struct {
	paths, chats, setups   int
	setupErr               error
	pathAnswer, chatAnswer bool
	fonts, fontAsks        int
	fontAnswer, icons      bool
	fontErr                error
	seen                   bool // the icons show, not squares
	seenAsks               int
	have                   bool // the font is installed already
	kinds                  []iconfont.Kind
	winEnv                 []string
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
		askFont:    func(iconfont.Kind) (bool, error) { r.fontAsks++; return r.fontAnswer, nil },
		kind:       iconfont.Symbols,
		have:       func(iconfont.Kind) bool { return r.have },
		askSeen:    func() (bool, error) { r.seenAsks++; return r.seen, nil },
		hasIcons:   func() bool { return r.icons },
		setupIcons: func(k iconfont.Kind, _ func(done, total int64)) (string, error) {
			r.fonts++
			r.kinds = append(r.kinds, k)
			return "note of the setup", r.fontErr
		},
		setWinEnv: func(n, v string) error { r.winEnv = append(r.winEnv, n+"="+v); return nil },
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
			if got := strings.Contains(out, "Want ouija's built-in AI assistant too"); got != c.hint {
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
	if !strings.Contains(out, "assistant setup did not finish") || !strings.Contains(out, "Want ouija's built-in AI assistant too") {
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
	if r.setups != 1 || strings.Contains(out, "talk to ouija's built-in AI assistant\n") && !strings.Contains(out, "Want ouija's built-in AI assistant too") {
		t.Errorf("%+v\n%s", r, out)
	}
	if !strings.Contains(out, "Want ouija's built-in AI assistant too") {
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
			if c.yes != strings.Contains(out, "ouija added to your PATH") {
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

func TestFontStep(t *testing.T) {
	for name, c := range map[string]struct {
		r           installRecord
		interactive bool
		with, no    bool
		asks, fonts int
		want        string
	}{
		"asked and yes":     {installRecord{fontAnswer: true}, true, false, false, 1, 1, "icon font installed"},
		"asked and no":      {installRecord{}, true, false, false, 1, 0, "ouija install --with-font"},
		"already drawn":     {installRecord{icons: true}, true, false, false, 0, 0, "already shows them"},
		"no terminal":       {installRecord{}, false, false, false, 0, 0, "ouija install --with-font"},
		"--with-font":       {installRecord{icons: true}, false, true, false, 0, 1, "icon font installed"},
		"--no-font":         {installRecord{}, true, false, true, 0, 0, ""},
		"a failed download": {installRecord{fontAnswer: true, fontErr: errors.New("offline")}, true, false, false, 1, 1, "was not installed: offline"},
	} {
		t.Run(name, func(t *testing.T) {
			r := c.r
			r.pathAnswer = true
			p := r.plan(t.TempDir(), c.interactive)
			p.withFont, p.noFont, p.noChat = c.with, c.no, true
			out := runPlan(t, p)
			if r.fontAsks != c.asks || r.fonts != c.fonts {
				t.Errorf("asked %d, installed %d\n%s", r.fontAsks, r.fonts, out)
			}
			if !strings.Contains(out, c.want) {
				t.Errorf("missing %q in:\n%s", c.want, out)
			}
		})
	}
}

// Where a terminal cannot be asked, an explicit --with-font that the user then
// sees working turns the icons on, in
// the shell's rc file or the Windows user environment.
func TestFontStepTurnsIconsOn(t *testing.T) {
	home := t.TempDir()
	r := &installRecord{fontAnswer: true, pathAnswer: true, seen: true}
	p := r.plan(home, true)
	p.goos, p.noChat, p.withFont = "darwin", true, true
	runPlan(t, p)
	if data, _ := os.ReadFile(filepath.Join(home, ".zshrc")); !strings.Contains(string(data), "export OUIJA_ICONS=nerd") {
		t.Errorf("rc: %q", data)
	}
	r = &installRecord{fontAnswer: true, pathAnswer: true, seen: true}
	p = r.plan(t.TempDir(), true)
	p.goos, p.shell, p.dir, p.noChat, p.withFont = "windows", "", `C:\ouija`, true, true
	p.addWinPath = func(string) error { return nil }
	runPlan(t, p)
	if len(r.winEnv) != 1 || r.winEnv[0] != "OUIJA_ICONS=nerd" {
		t.Errorf("env: %v", r.winEnv)
	}
}

// When the sample shows squares, nothing is turned on, and the user is told what
// their terminal needs: on Linux, which looks at the fonts itself, the plain
// symbols are asked for.
func TestFontStepSquares(t *testing.T) {
	for name, c := range map[string]struct {
		goos string
		term terminalKind
		want string
		rc   bool
	}{
		"iterm":    {"darwin", terminalKind{program: "iTerm.app"}, "Symbols Nerd Font Mono", false},
		"terminal": {"darwin", terminalKind{program: "Apple_Terminal"}, "brew install --cask", false},
		"windows":  {"windows", terminalKind{windowsTerminal: true}, "Cascadia Code NF", false},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			r := &installRecord{fontAnswer: true, pathAnswer: true}
			p := r.plan(home, true)
			p.goos, p.term, p.noChat, p.withFont = c.goos, c.term, true, true
			if c.goos == "windows" {
				p.shell, p.dir = "", `C:\ouija`
				p.addWinPath = func(string) error { return nil }
			}
			out := runPlan(t, p)
			if !strings.Contains(out, c.want) || !strings.Contains(out, "keeps the plain symbols") {
				t.Errorf("missing %q in:\n%s", c.want, out)
			}
			if len(r.winEnv) != 0 {
				t.Errorf("turned something on: %v", r.winEnv)
			}
			data, _ := os.ReadFile(filepath.Join(home, ".zshrc"))
			if strings.Contains(string(data), "OUIJA_ICONS=nerd") || strings.Contains(string(data), "OUIJA_ICONS=plain") != c.rc {
				t.Errorf("rc file: %q", data)
			}
		})
	}
}

// Off Linux ouija cannot see the fonts: nothing is asked, installed or turned
// on, and the plain symbols stay, which every terminal shows. On Linux the font
// is all there is to do, and no question follows.
func TestFontStepOnlyOnLinuxByItself(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		home := t.TempDir()
		r := &installRecord{fontAnswer: true, pathAnswer: true}
		p := r.plan(home, true)
		p.goos, p.noChat, p.kind = goos, true, iconfont.None
		if goos == "windows" {
			p.shell, p.dir = "", `C:\ouija`
			p.addWinPath = func(string) error { return nil }
		}
		out := runPlan(t, p)
		if r.fontAsks != 0 || r.fonts != 0 || len(r.winEnv) != 0 || !strings.Contains(out, "the plain symbols") {
			t.Errorf("%s: %+v\n%s", goos, r, out)
		}
	}
	r := &installRecord{fontAnswer: true, pathAnswer: true}
	p := r.plan(t.TempDir(), true)
	p.noChat = true
	out := runPlan(t, p)
	if r.fonts != 1 || r.seenAsks != 0 || !strings.Contains(out, "note of the setup") {
		t.Errorf("linux: %+v\n%s", r, out)
	}
}

// Where ouija can set the terminal up (Windows Terminal, Terminal.app), it asks
// first and then sets that terminal up; where the font is already there it does
// not ask at all.
func TestFontStepSetsUpTheTerminals(t *testing.T) {
	for name, c := range map[string]struct {
		kind iconfont.Kind
		goos string
	}{"windows terminal": {iconfont.WindowsTerminal, "windows"}, "terminal.app": {iconfont.AppleTerminal, "darwin"}} {
		t.Run(name, func(t *testing.T) {
			r := &installRecord{fontAnswer: true, pathAnswer: true}
			p := r.plan(t.TempDir(), true)
			p.goos, p.kind, p.noChat = c.goos, c.kind, true
			if c.goos == "windows" {
				p.shell, p.dir = "", `C:\ouija`
				p.addWinPath = func(string) error { return nil }
			}
			out := runPlan(t, p)
			if r.fontAsks != 1 || len(r.kinds) != 1 || r.kinds[0] != c.kind || r.seenAsks != 0 || !strings.Contains(out, "note of the setup") {
				t.Errorf("%+v\n%s", r, out)
			}
		})
	}
}

func TestFontStepDoesNotAskAgainWhenInstalled(t *testing.T) {
	r := &installRecord{fontAnswer: true, pathAnswer: true, have: true}
	p := r.plan(t.TempDir(), true)
	p.noChat = true
	out := runPlan(t, p)
	if r.fontAsks != 0 || r.fonts != 0 || !strings.Contains(out, "already installed") {
		t.Errorf("%+v\n%s", r, out)
	}
}

func TestRemoveFontGoesAlone(t *testing.T) {
	for _, with := range []string{"--with-font", "--no-font", "--with-chat", "--no-chat"} {
		if err := Install([]string{"--remove-font", with}); err == nil || !strings.Contains(err.Error(), "goes alone") {
			t.Errorf("%s: %v", with, err)
		}
	}
}
