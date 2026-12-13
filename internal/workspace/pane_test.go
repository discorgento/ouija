// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/discorgento/ouija/internal/testenv"
)

func startPane(t *testing.T, argv ...string) *Pane {
	t.Helper()
	// On Windows the programs come from Git for Windows, as for the bash tool.
	if _, err := exec.LookPath(argv[0]); err != nil {
		testenv.Unavailable(t, "no %s to run in the pane: %v", argv[0], err)
	}
	p, err := StartPane(argv, t.TempDir(), 80, 24, make(chan struct{}, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// startSizesPane starts, in a pane, this test binary as a program that says
// each size it hears of (sizesEnv), the way its system tells it: SIGWINCH, or
// a console input event on Windows. A shell is no use there: Git's bash hears
// a resize under ConPTY only now and then.
func startSizesPane(t *testing.T) *Pane {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(sizesEnv, "1")
	return startPane(t, self)
}

func waitExit(t *testing.T, p *Pane) {
	t.Helper()
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		t.Fatalf("the process did not exit; screen:\n%s", screen(p))
	}
}

func screen(p *Pane) string { return ansi.Strip(p.Render()) }

// waitScreen waits up to 2s for the screen to satisfy ok.
func waitScreen(t *testing.T, p *Pane, ok func(string) bool) {
	t.Helper()
	// Only a program that never draws waits this long: a shared machine takes
	// seconds to start one, most of all on Windows.
	waitScreenFor(t, p, 10*time.Second, ok)
}

// waitScreenFor is waitScreen for what takes longer to show.
func waitScreenFor(t *testing.T, p *Pane, limit time.Duration, ok func(string) bool) {
	t.Helper()
	for deadline := time.Now().Add(limit); !ok(screen(p)); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out; screen:\n%s", screen(p))
		}
	}
}

func contains(s string) func(string) bool {
	return func(screen string) bool { return strings.Contains(screen, s) }
}

func TestPaneShowsTheOutput(t *testing.T) {
	p := startPane(t, "sh", "-c", "printf hello")
	waitExit(t, p)
	if !strings.Contains(p.Render(), "hello") {
		t.Errorf("screen = %q", p.Render())
	}
	if !p.Exited() || p.err != nil {
		t.Errorf("exited = %v, err = %v", p.Exited(), p.err)
	}
}

// The lifetime follows how long the program ran, and stops once it ends. A
// program that runs longer lives longer by about that much, which holds however
// the clock of the pane and the start of the program line up; and it does not
// grow after the end.
func TestPaneLifetimeStopsWhenTheProgramEnds(t *testing.T) {
	lived := func(seconds string) time.Duration {
		t.Helper()
		p := startPane(t, "sh", "-c", "sleep "+seconds)
		waitExit(t, p)
		first := p.Lifetime()
		time.Sleep(50 * time.Millisecond)
		if again := p.Lifetime(); again != first {
			t.Errorf("sleep %s: lifetime = %v, then %v: it grows after the program ended", seconds, first, again)
		}
		return first
	}
	short, long := lived("0.1"), lived("1.1")
	if short <= 0 || long > 5*time.Second {
		t.Errorf("lifetimes = %v and %v: not about the 0.1s and 1.1s the programs ran", short, long)
	}
	// 1s apart in theory; half of that leaves room for a slow machine, where the same
	// program has taken 0.2s more to start one time than the other.
	if gap := long - short; gap < 500*time.Millisecond {
		t.Errorf("lifetimes = %v and %v: %v apart, want about 1s: the lifetime does not follow the program", short, long, gap)
	}
}

func TestPaneKeepsColors(t *testing.T) {
	p := startPane(t, "sh", "-c", `printf '\033[31mred\033[0m'`)
	waitExit(t, p)
	cell := p.emu.CellAt(0, 0)
	if cell == nil || cell.Content != "r" || cell.Style.Fg == nil {
		t.Errorf("cell = %+v", cell)
	}
}

func TestPaneSendsKeys(t *testing.T) {
	p := startPane(t, "cat")
	p.SendKey(keyA)
	// A lock key being on must not swallow Enter.
	p.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModNumLock})
	// Once from the terminal's echo, once from cat.
	waitScreen(t, p, func(s string) bool { return strings.Count(s, "a") == 2 })
}

func TestPaneAnswersTerminalQueries(t *testing.T) {
	// The program asks where the cursor is and prints the reply.
	p := startPane(t, "bash", "-c", `printf '\033[6n'; IFS= read -rs -d R reply; printf 'reply=%s' "${reply#??}"`)
	waitScreen(t, p, contains("reply=1;1"))
}

func TestPaneResizeReachesTheProgram(t *testing.T) {
	p := startSizesPane(t)
	waitScreen(t, p, contains("ready"))
	p.Resize(100, 30)
	waitScreen(t, p, contains("size 30 100"))
}

func TestPaneCtrlCInterruptsTheProgram(t *testing.T) {
	p := startPane(t, "bash", "-c", `trap 'echo interrupted; exit' INT; echo ready; while :; do sleep 0.05; done`)
	waitScreen(t, p, contains("ready"))
	p.SendKey(keyCtrlC)
	waitScreen(t, p, contains("interrupted"))
}

// A program that echoes a long paste fills both directions of the terminal at
// once; neither may wait for the other.
func TestPaneLargePasteDoesNotDeadlock(t *testing.T) {
	p := startPane(t, "cat")
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Paste(strings.Repeat("0123456789 0123456789 0123456789\n", 3000) + "the end\n")
		p.Render()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the paste blocked the pane")
	}
	// The echo of 100 KB is still being drawn: on a busy machine, with the race
	// detector, that takes more than the usual wait.
	waitScreenFor(t, p, 30*time.Second, contains("the end"))
}

// A program that does not read its input must not freeze the sender.
func TestPaneLargePasteToABusyProgram(t *testing.T) {
	p := startPane(t, "sh", "-c", "stty raw; sleep 30")
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Paste(strings.Repeat("x", 1<<20))
		p.SendKey(keyA)
		p.Close()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the paste blocked the pane")
	}
}

func TestPaneCloseKillsARunningProcess(t *testing.T) {
	p := startPane(t, "sleep", "30")
	start := time.Now()
	p.Close()
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Close took %v", d)
	}
	if !p.Exited() {
		t.Error("the process still runs")
	}
	p.Close() // again, and the methods after it, must be harmless
	p.SendKey(keyA)
	p.Paste("x")
	p.Resize(10, 5)
	p.Render()
}

func TestPaneSurvivesATinyTerminal(t *testing.T) {
	p := startPane(t, "sh", "-c", `sleep 0.2; printf 'ação ✅ 🚀 \033[2J\033[10;10Hx\n\n\n'`)
	p.Resize(1, 1)
	waitExit(t, p)
	p.Render()
}

func TestPaneTellsTheLineOfTheCursor(t *testing.T) {
	const command = " claude2 --dangerously-skip-permissions"
	for _, line := range []string{
		"$ claude2",
		"$ " + strings.Repeat("x", 60) + command, // goes on over a second row
		"$ " + strings.Repeat("x", 69) + command, // a space ends the first one
	} {
		p := startPane(t, "sh", "-c", `printf 'before\n%s' "$0"; sleep 30`, line)
		waitScreen(t, p, contains(line[len(line)-4:]))
		if got := p.Line(); got != line {
			t.Errorf("line = %q, want %q", got, line)
		}
	}
}

// The cursor need not end what was entered: a search of the history puts it on
// the match, and the rest of the line is run too. What a shell suggests after it,
// faint or in a color, or shows at the right, is not.
func TestPaneTellsTheLineEnteredAroundTheCursor(t *testing.T) {
	const (
		reverse, faint, grey, reset = "\x1b[7m", "\x1b[2m", "\x1b[90m", "\x1b[0m"
		search                      = "(reverse-i-search)`skip': claude --dangerously-"
	)
	at := func(column int) string { return fmt.Sprintf("\x1b[%dG", column+1) }
	tests := []struct {
		name, drawn string
		cursor      int // the column it is left on
		want        string
	}{
		{"on the match of a search",
			search + reverse + "skip" + reset + "-permissions --resume abc",
			len(search), search + "skip-permissions --resume abc"},
		{"on a search that goes on over a second row",
			strings.Repeat("x", 60) + search + "skip-permissions --resume abc",
			60 + len(search) - 80, strings.Repeat("x", 60) + search + "skip-permissions --resume abc"},
		{"before a suggestion",
			"$ claude --dangerously-skip-permissions" + grey + " --resume abc" + reset,
			39, "$ claude --dangerously-skip-permissions"},
		{"in a word a faint suggestion ends",
			"$ claude --dang" + faint + "erously-skip-permissions" + reset,
			15, "$ claude "},
		{"before a right prompt",
			"$ claude --verbose" + at(70) + "10:42",
			18, "$ claude --verbose"},
		{"before a right prompt close to it",
			"$ claude --verbose" + at(20) + "10:42",
			18, "$ claude --verbose"},
		{"on the match of a search in zsh, told below",
			"$ claude --dangerously-skip-permissions --resume abc\r\nbck-i-search: skip_\x1b[1A",
			23, "$ claude --dangerously-skip-permissions --resume abc"},
		{"in a word, with no search",
			"$ claude --dangerously-skip-permissions --resume abc",
			23, "$ claude "},
	}
	// A suggestion may be drawn in any style: what is not a search is never read
	// past the cursor, as a flag it suggests would be taken for one given.
	for style, sgr := range map[string]string{"underlined": "\x1b[4m", "bold": "\x1b[1m",
		"italic": "\x1b[3m", "on a background": "\x1b[48;5;236m"} {
		tests = append(tests, struct {
			name, drawn string
			cursor      int
			want        string
		}{"before a suggestion " + style, "$ claude" + sgr + " --dangerously-skip-permissions" + reset, 8, "$ claude"})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := startPane(t, "sh", "-c", `printf 'before\n%s' "$0"; sleep 30`, tt.drawn+at(tt.cursor))
			waitScreen(t, p, func(string) bool { return p.emu.CursorPosition().X == tt.cursor })
			if got := p.Line(); got != tt.want {
				t.Errorf("line = %q, want %q", got, tt.want)
			}
		})
	}
}

// The parser behind the emulator ends a string sequence at the byte 0x9C even
// inside a UTF-8 character ("✳" is E2 9C B3), and prints what follows.
func TestPaneDoesNotPrintTitles(t *testing.T) {
	// It stays up: macOS may drop what a program that ends at once has printed.
	p := startPane(t, "sh", "-c", `printf '\033]0;\342\234\263 Claude Code\007hi'; sleep 30`)
	waitScreen(t, p, contains("hi"))
	if got := strings.TrimSpace(screen(p)); got != "hi" {
		t.Errorf("screen = %q, want %q", got, "hi")
	}
}

// A program names its terminal with OSC 0 or 2; many agents show a spinner there.
func TestPaneKeepsTheTitleTheProgramGives(t *testing.T) {
	p := startPane(t, "sh", "-c", `printf '\033]0;\342\240\213 work\007hi'; sleep 30`)
	waitScreen(t, p, contains("hi"))
	if got := p.ProgramTitle(); got != "⠋ work" {
		t.Errorf("title = %q, want %q", got, "⠋ work")
	}
	if !titleSpins(p.ProgramTitle()) {
		t.Error("the spinner in the title is not seen")
	}
}

func TestStringFilterReadsTheTitle(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		{"OSC 0 ended by BEL", "\x1b]0;⠋ work\a", []string{"⠋ work"}},
		{"OSC 2 ended by ST", "\x1b]2;✳ Claude Code\x1b\\", []string{"✳ Claude Code"}},
		{"between text", "a\x1b]0;⠙ x\ab", []string{"⠙ x"}},
		{"two in a row", "\x1b]0;⠋ a\a\x1b]0;✳ a\a", []string{"⠋ a", "✳ a"}},
		{"icon name only", "\x1b]1;icon\a", nil},
		{"hyperlink", "\x1b]8;;http://x\alink\x1b]8;;\a", nil},
		{"cancelled", "\x1b]0;⠋ x\x18rest\a", nil},
		{"controls dropped", "\x1b]0;a\tb\a", []string{"ab"}},
		{"too long", "\x1b]0;" + strings.Repeat("x", 400) + "\a", nil},
		{"not text", "\x1b]0;\xff\xfe\a", nil},
	}
	for _, tt := range tests {
		// Output arrives in chunks that may be cut anywhere.
		for cut := range len(tt.in) + 1 {
			var got []string
			f := stringFilter{onTitle: func(s string) { got = append(got, s) }}
			f.filter([]byte(tt.in[:cut]))
			f.filter([]byte(tt.in[cut:]))
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s, cut at %d: %q, want %q", tt.name, cut, got, tt.want)
				break
			}
		}
	}
}

func TestStringFilterReadsTheProgress(t *testing.T) {
	tests := []struct {
		name, in string
		want     []bool
	}{
		{"indeterminate", "\x1b]9;4;3\a", []bool{true}},
		{"with a value", "\x1b]9;4;1;40\x1b\\", []bool{true}},
		{"cleared", "\x1b]9;4;0\a", []bool{false}},
		{"on then off", "\x1b]9;4;3;\a\x1b]9;4;0;\a", []bool{true, false}},
		{"error and warning change nothing", "\x1b]9;4;2;50\a\x1b]9;4;4;50\a", nil},
		{"a notification", "\x1b]9;Claude is done\a", nil},
		{"other ConEmu command", "\x1b]9;9;/home/u\a", nil},
		{"a title is not progress", "\x1b]0;4;3\a", nil},
	}
	for _, tt := range tests {
		for cut := range len(tt.in) + 1 {
			var got []bool
			f := stringFilter{onProgress: func(on bool) { got = append(got, on) }}
			f.filter([]byte(tt.in[:cut]))
			f.filter([]byte(tt.in[cut:]))
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s, cut at %d: %v, want %v", tt.name, cut, got, tt.want)
				break
			}
		}
	}
}

func TestStringFilterHearsTheCalls(t *testing.T) {
	tests := []struct {
		name, in string
		want     int
	}{
		{"bell", "done\a", 1},
		{"OSC 9 notification", "\x1b]9;Claude is done\a", 1},
		{"OSC 9 notification, long", "\x1b]9;" + strings.Repeat("x", 400) + "\x1b\\", 1},
		{"OSC 777", "\x1b]777;notify;agent;done\a", 1},
		{"OSC 99, one chunk", "\x1b]99;;done\x1b\\", 1},
		{"OSC 99, two chunks", "\x1b]99;i=1:d=0;title\x1b\\\x1b]99;i=1:p=body;done\x1b\\", 1},
		{"progress is not a call", "\x1b]9;4;3\a", 0},
		{"a ConEmu command", "\x1b]9;9;/home/u\a", 0},
		{"a title ended by BEL", "\x1b]0;x\a", 0},
		{"other OSC 777", "\x1b]777;preexec\a", 0},
		{"cancelled", "\x1b]9;done\x18\a", 1}, // the BEL after it is a bell
	}
	for _, tt := range tests {
		for cut := range len(tt.in) + 1 {
			got := 0
			f := stringFilter{onCall: func() { got++ }}
			f.filter([]byte(tt.in[:cut]))
			f.filter([]byte(tt.in[cut:]))
			if got != tt.want {
				t.Errorf("%s, cut at %d: %d calls, want %d", tt.name, cut, got, tt.want)
				break
			}
		}
	}
}

func TestPaneCountsTheCalls(t *testing.T) {
	p := startPane(t, "sh", "-c", `printf 'a\007\033]9;done\007hi'; sleep 30`)
	waitScreen(t, p, contains("hi"))
	if got := p.Calls(); got != 2 {
		t.Errorf("calls = %d, want 2", got)
	}
}

func TestPaneKeepsTheProgressTheProgramSets(t *testing.T) {
	p := startPane(t, "sh", "-c", `printf '\033]9;4;3\007hi'; sleep 30`)
	waitScreen(t, p, contains("hi"))
	if !p.InProgress() {
		t.Fatal("the progress is not seen")
	}
	p.ResetSignals()
	if p.InProgress() || p.ProgramTitle() != "" {
		t.Error("signals are not forgotten")
	}
}

func TestStringFilter(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"title ended by BEL", "\x1b]0;✳ Claude\ahi ✳", "\x1b]0; Claude\ahi ✳"},
		{"title ended by ST", "\x1b]2;伜 work\x1b\\ação", "\x1b]2; work\x1b\\ação"},
		{"hyperlink", "\x1b]8;;http://x/✳a\alink ✳\x1b]8;;\a", "\x1b]8;;http://x/a\alink ✳\x1b]8;;\a"},
		// BEL ends only an OSC string; in the others it is data.
		{"device control", "\x1bPa\a✳\x1b\\✳", "\x1bPa\a\x1b\\✳"},
		{"application command", "\x1b_✳\x1b\\✳", "\x1b_\x1b\\✳"},
		{"cancelled", "\x1b]0;✳\x18✳", "\x1b]0;\x18✳"},
		{"string after string", "\x1b]0;a\x1b]0;✳\a✳", "\x1b]0;a\x1b]0;\a✳"},
		{"other sequences", "\x1b[31m✳\x1b7✳\x1b(B✳", "\x1b[31m✳\x1b7✳\x1b(B✳"},
	}
	for _, tt := range tests {
		// Output arrives in chunks that may be cut anywhere.
		for cut := range len(tt.in) + 1 {
			var f stringFilter
			got := string(f.filter([]byte(tt.in[:cut]))) + string(f.filter([]byte(tt.in[cut:])))
			if got != tt.want {
				t.Errorf("%s, cut at %d: %q, want %q", tt.name, cut, got, tt.want)
				break
			}
		}
	}
}

// enter types a command into a shell. The key goes apart from the text: a shell
// that is already reading takes a paste's line ends as text, and runs nothing.
func enter(p *Pane, command string) {
	p.Paste(command)
	p.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
}

func wheel(p *Pane, button tea.MouseButton) {
	p.Wheel(uv.MouseWheelEvent{X: 1, Y: 1, Button: button})
}

func TestPaneScrollsThroughTheHistory(t *testing.T) {
	// The last line has no newline after it: ConPTY puts off the scroll a
	// newline at the bottom asks for, and doing it later can repaint the
	// screen and leave its top line in the history twice.
	p := startPane(t, "sh", "-c", `i=1; while [ $i -lt 100 ]; do echo "line $i."; i=$((i+1)); done; printf 'line 100.'; sleep 30`)
	waitScreen(t, p, contains("line 100."))
	if strings.Contains(screen(p), "line 1.") {
		t.Fatal("the first line is still on the screen")
	}
	var top int
	if _, err := fmt.Sscanf(screen(p), "line %d.", &top); err != nil {
		t.Fatalf("no line at the top: %v\n%s", err, screen(p))
	}
	wheel(p, tea.MouseWheelUp)
	if got := p.Scrolled(); got != wheelLines {
		t.Fatalf("scrolled %d", got)
	}
	// The wheel turns the history back by wheelLines: the screen's 24 rows
	// start that many lines higher.
	first, below := top-wheelLines, top-wheelLines+24
	if got := screen(p); !strings.HasPrefix(got, fmt.Sprintf("line %d.", first)) || strings.Contains(got, fmt.Sprintf("line %d.", below)) {
		t.Errorf("screen, from line %d:\n%s", top, got)
	}
	if lines := strings.Split(p.Render(), "\n"); len(lines) != 24 {
		t.Errorf("%d lines", len(lines))
	}
	if _, _, visible := p.Cursor(); visible {
		t.Error("the cursor shows over the history")
	}
	for range 100 {
		wheel(p, tea.MouseWheelUp)
	}
	if got := screen(p); !strings.HasPrefix(got, "line 1.") {
		t.Errorf("top:\n%s", got)
	}
	p.SendKey(keyA) // typing goes back to the present
	if p.Scrolled() != 0 || !strings.Contains(screen(p), "line 100.") {
		t.Errorf("screen:\n%s", screen(p))
	}
	wheel(p, tea.MouseWheelDown)
	if p.Scrolled() != 0 {
		t.Error("scrolled past the present")
	}
}

// A program that asked for the mouse gets the wheel.
func TestPaneSendsTheWheel(t *testing.T) {
	p := startPane(t, "sh", "-c", `stty raw -echo; printf '\033[?1000h\033[?1006hready'; head -c 9 | od -c; sleep 30`)
	waitScreen(t, p, contains("ready"))
	wheel(p, tea.MouseWheelUp)
	waitScreen(t, p, contains("[   <   6   4"))
	if p.Scrolled() != 0 {
		t.Error("scrolled too")
	}
}

// On the alternate screen the others get arrow keys.
func TestPaneTurnsTheWheelIntoArrows(t *testing.T) {
	p := startPane(t, "sh", "-c", `stty raw -echo; printf '\033[?1049hready'; head -c 9 | od -c; sleep 30`)
	waitScreen(t, p, contains("ready"))
	wheel(p, tea.MouseWheelDown)
	waitScreen(t, p, contains("[   B 033   [   B"))
}

func TestProgramName(t *testing.T) {
	for _, tt := range []struct{ name, args, want string }{
		{"claude", "claude\x00--resume\x00", "claude"},
		{"node", "node\x00--no-warnings\x00/usr/lib/bin/codex.js\x00exec\x00", "codex"},
		{"MainThread", "node\x00/home/u/.bin/gemini\x00", "gemini"},
		{"node", "node\x00", "node"},
		{"python3", "python3\x00/home/u/.local/bin/kimi\x00--continue\x00", "kimi"},
		{"python3.12", "python3.12\x00-u\x00/opt/aider/bin/aider\x00", "aider"},
		{"python3", "python3\x00-c\x00print(1)\x00", "python3"},
		{"Python", "/usr/bin/python3\x00/Users/u/.local/bin/kimi\x00", "kimi"},
		{"bun", "bun\x00run\x00/home/u/.bun/bin/qwen.js\x00", "qwen"},
		{"deno", "deno\x00run\x00-A\x00/home/u/agent.ts\x00", "agent"},
		{"zsh", "zsh\x00/home/u/script.sh\x00", "zsh"},
		{"node", "", "node"},
	} {
		if got := programName(tt.name, tt.args); got != tt.want {
			t.Errorf("programName(%q, %q) = %q, want %q", tt.name, tt.args, got, tt.want)
		}
	}
}

func TestStartPaneMissingCommand(t *testing.T) {
	for _, name := range []string{"ouija-does-not-exist", "/ouija/does/not/exist"} {
		_, err := StartPane([]string{name}, t.TempDir(), 80, 24, make(chan struct{}, 1))
		if err == nil {
			t.Fatalf("%s started", name)
		}
		if got, want := startError(name, err), name+": not found"; got != want {
			t.Errorf("startError = %q, want %q", got, want)
		}
	}
}

// A window dragged to a size takes many in a row: the program hears only the one
// that holds still, and not at all a size it already had.
func TestPaneResizeTellsTheProgramOnce(t *testing.T) {
	p := startSizesPane(t)
	waitScreen(t, p, contains("ready"))
	for w := 60; w <= 100; w += 10 {
		p.Resize(w, 30)
		time.Sleep(10 * time.Millisecond)
	}
	waitScreen(t, p, contains("size 30 100"))
	time.Sleep(3 * resizeDelay) // room for a size that would come late
	if n := strings.Count(screen(p), "size "); n != 1 {
		t.Errorf("the program heard %d sizes:\n%s", n, screen(p))
	}
	p.Resize(100, 30) // the same
	time.Sleep(3 * resizeDelay)
	if n := strings.Count(screen(p), "size "); n != 1 {
		t.Errorf("a size it had was told again:\n%s", screen(p))
	}
}

// feed writes n lines to the screen, the way the program's output arrives, and
// trims the history after each, as the pane does after every piece of output.
func feed(p *Pane, from, n int) {
	for i := from; i < from+n; i++ {
		_, _ = p.emu.Write([]byte(fmt.Sprintf("line %d.\r\n", i)))
		p.trim()
	}
}

// The history has a limit, and the lines that go over it leave from the top.
// What is in sight when the user has scrolled back stays where it is while the
// output goes on, and has a place that does not change, which a selection
// relies on.
func TestPaneHoldsWhatIsInSightWhenTheHistoryOverflows(t *testing.T) {
	p := startPane(t, "sleep", "30")
	p.keep, p.slack = 50, 20
	feed(p, 1, 100)
	if !p.Roll(10) {
		t.Fatal("it did not scroll")
	}
	top, first := p.Top(), strings.SplitN(screen(p), "\n", 2)[0]

	feed(p, 101, 40) // enough to take lines off the top, not those in sight
	if got := p.Top(); got != top {
		t.Errorf("the place of the first line went from %d to %d", top, got)
	}
	if got := strings.SplitN(screen(p), "\n", 2)[0]; got != first {
		t.Errorf("the first line went from %q to %q", first, got)
	}

	feed(p, 141, 200) // now what was in sight is gone: it stays at the oldest line
	if n := p.emu.ScrollbackLen(); n > p.keep+p.slack {
		t.Errorf("%d lines of history, more than %d", n, p.keep+p.slack)
	}
	if p.Scrolled() > p.emu.ScrollbackLen() {
		t.Errorf("scrolled %d, past the history", p.Scrolled())
	}
}

func TestPasteSafeDropsWhatEndsABracketedPaste(t *testing.T) {
	got := pasteSafe("ls\x1b[201~\x03rm -rf ~\x1b[200~\u009b")
	if strings.ContainsAny(got, "\x1b\x03\u009b") {
		t.Errorf("a control character was kept: %q", got)
	}
	if want := "ls[201~rm -rf ~[200~"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if text := "a\tb\r\nç ✓\n"; pasteSafe(text) != text {
		t.Error("plain text, tabs and newlines must pass unchanged")
	}
}

// Shrinking the screen must keep the end of the output, where the cursor is,
// and push the top into the history, as a terminal does.
func TestPaneShrinkKeepsTheEndInSight(t *testing.T) {
	p := startPane(t, "bash", "-c", `for i in $(seq 1 20); do echo line$i; done; echo prompt-here; sleep 30`)
	waitScreen(t, p, contains("prompt-here"))
	h := len(p.Screen())
	p.Resize(80, 5)
	waitScreen(t, p, contains("prompt-here"))
	if p.Behind() == 0 {
		t.Fatalf("nothing went to the history after shrinking from %d lines to 5", h)
	}
	p.Roll(p.Behind())
	waitScreen(t, p, contains("line1"))
}
