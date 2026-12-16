// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// sessionEvery spaces out the reads of which conversation an agent is in.
const sessionEvery = 2 * time.Second

// reopenCommands start each agent where it was left, as far as it can: those
// with no way known to resume just start. Only what is here and the flags that
// cleanArgs allows, under a name that isCalled allows, is ever typed into a
// terminal, whatever the saved file says.
var reopenCommands = map[string]string{
	"claude":       "claude --continue",
	"opencode":     "opencode --continue",
	"codex":        "codex resume --last",
	"ouija":        "ouija chat --continue",
	"aider":        "aider --restore-chat-history",
	"copilot":      "copilot --continue",
	"cursor-agent": "cursor-agent resume",
	"gemini":       "gemini --resume latest",
	"crush":        "crush --continue",
	"amp":          "amp",
	"agy":          "agy --continue",
	"goose":        "goose session --resume",
	"qwen":         "qwen --continue",
	"kimi":         "kimi --continue",
}

// sessionID is what the name of a conversation may look like: it goes into a
// command line.
var sessionID = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z-]{0,63}$`)

// namePart is what may be around an agent's name in another name of it.
var namePart = regexp.MustCompile(`^[0-9A-Za-z_-]{0,32}$`)

// isCalled reports whether word may be what the agent is called: its name, or
// one that holds it, such as an alias for a second account. It goes into a
// command line.
func isCalled(word, agent string) bool {
	before, after, ok := strings.Cut(word, agent)
	return ok && !strings.HasPrefix(word, "-") && namePart.MatchString(before) && namePart.MatchString(after)
}

// launcherIn is the name on a shell's line that starts the agent, or "": the
// last such word before its flags, as what comes before it is the prompt's.
func launcherIn(line, agent string) (name string) {
	for _, word := range strings.Fields(line) {
		if name != "" && strings.HasPrefix(word, "-") {
			break
		}
		if isCalled(word, agent) {
			name = word
		}
	}
	return name
}

// skipFlag turns Claude Code's permission prompts off. It is the one flag that
// stays when a prompt follows it, and one that old saved files hold on its own.
const skipFlag = "--dangerously-skip-permissions"

// maxArgs bounds the words of flags kept for an agent.
const maxArgs = 12

var (
	// flagWord is a flag as typed: dashes, a name, and maybe =value. It has no
	// character a shell reads as more than text.
	flagWord = regexp.MustCompile(`^--?[0-9A-Za-z][0-9A-Za-z_.-]{0,63}(=[0-9A-Za-z_./:@,+-]{0,128})?$`)
	// valueWord is what may follow a flag as its value.
	valueWord = regexp.MustCompile(`^[0-9A-Za-z_./:@,+][0-9A-Za-z_./:@,+-]{0,127}$`)
)

// flagsThatChoose are the flags that pick the conversation or the mode, which
// reopening picks itself, or that do not open the agent at all. They are never
// kept: a value they take goes with them.
var flagsThatChoose = []string{"resume", "r", "continue", "c", "session", "session-id",
	"restore-chat-history", "fork-session", "from-pr", "print", "p", "version", "v", "help", "h"}

// chooses reports whether flag, as typed, is one of flagsThatChoose.
func chooses(flag string) bool {
	name, _, _ := strings.Cut(strings.TrimLeft(flag, "-"), "=")
	return slices.Contains(flagsThatChoose, name)
}

// launchArgs are the flags the line gives to what it starts by name, as typed,
// to start the agent again with them. It keeps only flags and the one value a
// flag may take, made of safe characters, up to the first word that is
// anything else: a quote, a comment, the next command or the prompt. A word
// after a flag may be its value or the start of a prompt; where that cannot be
// told the flag is left out, except a switch (see isSwitch), which takes no value.
func launchArgs(line, name string) []string {
	words := strings.Fields(line)
	i := len(words) - 1
	for i >= 0 && (name == "" || words[i] != name) {
		i--
	}
	if i < 0 {
		return nil
	}
	rest := words[i+1:]
	bare := func(j int) bool {
		return j < len(rest) && valueWord.MatchString(rest[j]) && !flagWord.MatchString(rest[j])
	}
	var args []string
	for j := 0; j < len(rest) && len(args) < maxArgs; j++ {
		flag := rest[j]
		if !flagWord.MatchString(flag) {
			break
		}
		var value string
		ambiguous := false
		if !strings.Contains(flag, "=") && j+1 < len(rest) && !isSwitch(flag) {
			switch {
			case bare(j+1) && !bare(j+2):
				value, j = rest[j+1], j+1 // a value: a flag, a quote or the end follows
			case flagWord.MatchString(rest[j+1]): // a flag with no value
			default:
				ambiguous = true // a prompt may follow, or a quoted value
			}
		}
		switch {
		case ambiguous:
			return args
		case chooses(flag):
		case value != "":
			args = append(args, flag, value)
		default:
			args = append(args, flag)
		}
	}
	return args
}

// switchWords are what a flag that turns the agent's questions or its sandbox off
// is named by, in the agents' own words. Such a flag is a switch: it takes no
// value, so what follows it is not one.
var switchWords = []string{"dangerously", "yolo", "bypass", "skip-permissions", "auto-approve",
	"always-approve", "no-sandbox"}

// isSwitch reports whether flag is one of those.
func isSwitch(flag string) bool {
	flag = strings.ToLower(flag)
	return !strings.Contains(flag, "=") && slices.ContainsFunc(switchWords, func(w string) bool { return strings.Contains(flag, w) })
}

// cleanArgs are args as they may be typed: a flag and its value in turn, each
// of safe characters. One that is not, as in a file edited by hand, cancels all.
func cleanArgs(args []string) []string {
	if len(args) > maxArgs {
		return nil
	}
	for i, a := range args {
		isFlag := flagWord.MatchString(a)
		switch {
		case isFlag && chooses(a):
			return nil
		case isFlag, i > 0 && valueWord.MatchString(a) && flagWord.MatchString(args[i-1]) && !strings.Contains(args[i-1], "="):
		default:
			return nil
		}
	}
	return args
}

// savedAgent is an agent that ran in a terminal, to be started again.
type savedAgent struct {
	Name string `json:"name,omitempty"`
	// Alias is the other name it was started with.
	Alias string `json:"alias,omitempty"`
	// Args are the flags it was started with, see launchArgs.
	Args []string `json:"args,omitempty"`
	// SkipPermissions is how older files tell that Claude Code was started with
	// skipFlag; it is read, and no longer written.
	SkipPermissions bool `json:"skipPermissions,omitempty"`
	// Session names its conversation, where the agent tells.
	Session string `json:"session,omitempty"`
	// Fresh says that nothing had been said yet: there is nothing to resume.
	Fresh bool `json:"fresh,omitempty"`
}

// flags are the flags it is started with: those saved that may be typed, and
// skipFlag for a file that tells it the old way.
func (a savedAgent) flags() []string {
	args := cleanArgs(slices.Clone(a.Args))
	if a.Name == "claude" && a.SkipPermissions && !slices.Contains(args, skipFlag) {
		args = append([]string{skipFlag}, args...)
	}
	return args
}

// command is what is typed to start a again, or "" for what is not an agent.
func (a savedAgent) command() string {
	command := reopenCommands[a.Name]
	if command == "" && slices.Contains(userAgents, a.Name) {
		command = a.Name // the user's own: no conversation to resume
	}
	if a.Name == "claude" {
		switch {
		case a.Fresh:
			command = a.Name
		case sessionID.MatchString(a.Session):
			command = a.Name + " --resume " + a.Session
		}
	}
	// Every command starts with the agent's name.
	if command != "" && isCalled(a.Alias, a.Name) {
		command = a.Alias + strings.TrimPrefix(command, a.Name)
	}
	args := a.flags()
	if command != "" && len(args) > 0 {
		name, rest, _ := strings.Cut(command, " ")
		command = strings.TrimSpace(name + " " + strings.Join(args, " ") + " " + rest)
	}
	return command
}

// foregroundPane is a pane that can tell the process it runs in the foreground.
type foregroundPane interface {
	Foreground() int
}

// claudeDir is where Claude Code keeps its records.
func claudeDir() string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// claudeSession reads, from the records in dir, the conversation the Claude Code
// process pid is in, the folder it is in and the file it is written down in, ""
// while there is none. Two of them in one folder are told apart this way. ok is
// false when there is no such record.
func claudeSession(dir string, pid int) (a savedAgent, folder, file string, ok bool) {
	data, err := os.ReadFile(filepath.Join(dir, "sessions", strconv.Itoa(pid)+".json"))
	var record struct {
		SessionID string `json:"sessionId"`
		Cwd       string `json:"cwd"`
	}
	if err != nil || json.Unmarshal(data, &record) != nil || !sessionID.MatchString(record.SessionID) {
		return savedAgent{}, "", "", false
	}
	// A conversation is written down once something is said in it.
	said, _ := filepath.Glob(filepath.Join(dir, "projects", "*", record.SessionID+".jsonl"))
	a = savedAgent{Name: "claude", Session: record.SessionID}
	if len(said) == 0 {
		return savedAgent{Name: "claude", Fresh: true}, record.Cwd, "", true
	}
	return a, record.Cwd, said[0], true
}

// session is claudeSession looked for in every folder Claude Code may keep its
// records in: the usual one and those in the home folder named like it, as for a
// second account. The latest record wins; other says that it is not in the usual
// folder.
func (w *workspace) session(pid int) (a savedAgent, folder, file string, other, ok bool) {
	dirs := []string{w.claude}
	entries, _ := os.ReadDir(w.home)
	for _, e := range entries {
		if dir := filepath.Join(w.home, e.Name()); e.IsDir() && strings.HasPrefix(e.Name(), ".claude") && dir != w.claude {
			dirs = append(dirs, dir)
		}
	}
	var latest time.Time
	for i, dir := range dirs {
		info, err := os.Stat(filepath.Join(dir, "sessions", strconv.Itoa(pid)+".json"))
		if err != nil || ok && !info.ModTime().After(latest) {
			continue
		}
		if found, at, log, read := claudeSession(dir, pid); read {
			a, folder, file, other, ok, latest = found, at, log, i > 0, true, info.ModTime()
		}
	}
	return a, folder, file, other, ok
}

// noteSessions notes which conversation each agent that tells is in, and
// what answers in it; at once, or else for those not read lately.
func (w *workspace) noteSessions(atOnce bool) {
	for _, t := range w.terms() {
		p, ok := t.pane.(foregroundPane)
		if !ok || !isAgent(t) || t.command != "claude" || !atOnce && time.Since(t.noted) < sessionEvery {
			continue
		}
		t.noted = time.Now()
		pid := p.Foreground()
		if pid <= 0 {
			continue
		}
		if a, folder, file, other, ok := w.session(pid); ok {
			if a.Session != t.record.Session {
				t.answeredBy = "" // the other conversation's
			}
			if by, answered := claudeAnswer(file); answered {
				t.answeredBy = by
			}
			t.record, t.otherAccount = a, other
			// Where the process's folder could not be read, the record says it.
			if !t.located && filepath.IsAbs(folder) && isDir(folder) {
				t.dir, t.located = filepath.Clean(folder), true
			}
		}
	}
}

// agentOf is the agent to start again in t, if any: the one it runs, where its
// folder is known, or the one that is still on its way back.
func agentOf(t *terminal) savedAgent {
	switch {
	case t.reopen != nil:
		return *t.reopen
	case !isAgent(t) || !t.located: // started elsewhere, it would resume another's work
		return savedAgent{}
	}
	a := savedAgent{Name: t.command}
	if t.record.Name == t.command {
		a = t.record
	}
	// With no name to open another account by, "claude" would open the usual one.
	if t.launcher == "" && t.otherAccount {
		return savedAgent{}
	}
	if a.Alias = t.launcher; a.Alias == a.Name {
		a.Alias = ""
	}
	a.Args, a.SkipPermissions = t.args, false
	return a
}

// resumesLatest reports whether a comes back in the latest conversation of its
// folder, which another agent of the same kind there would also pick. Only
// Claude Code, which tells its own, and an agent that has no conversation to
// resume, do not.
func (a savedAgent) resumesLatest() bool {
	switch command := a.command(); {
	case command == "", a.Name == "amp":
		return false
	case a.Name == "claude":
		return !a.Fresh && !sessionID.MatchString(a.Session)
	}
	return true
}

// shareKey says which conversation an agent resumes: its kind, the account it is
// started by and its folder.
func shareKey(name, alias, dir string) string {
	if alias == name {
		alias = ""
	}
	return name + "\x00" + alias + "\x00" + filepath.Clean(dir)
}

// reopen starts again the agents of the terminals restored with one, in sight or
// not. The others stay asleep until the user goes in, as do those whose folder is
// gone: it may be back by the next run. Of two agents that would resume the same
// conversation, the one already running or the first one starts, and the other
// stays asleep: two of them would write to it at once.
func (w *workspace) reopen() {
	taken := map[string]bool{}
	for _, t := range w.terms() {
		if isAgent(t) {
			taken[shareKey(t.command, t.launcher, t.dir)] = true
		}
	}
	left := 0
	for _, p := range w.projects {
		for _, t := range p.tabs {
			boxes := w.boxes(t)
			for i, term := range t.terms {
				if !asleep(term) || term.reopen == nil || !isDir(term.dir) {
					continue
				}
				if key := shareKey(term.reopen.Name, term.reopen.Alias, term.dir); term.reopen.resumesLatest() {
					if taken[key] {
						left++
						continue
					}
					taken[key] = true
				}
				w.open(term, boxes[i])
				term.entered, term.ourLine = term.reopen.command(), true // how it is started this time
				term.enteredArgs = term.reopen.flags()
				w.queue(term)
			}
		}
	}
	if left > 0 {
		w.note = fmt.Sprintf("%d agent(s) left asleep: they would resume the conversation of another in the same folder.", left)
	}
}

const (
	// shellQuiet is how long a shell must write nothing to be taken as waiting.
	shellQuiet = 300 * time.Millisecond
	// shellWait is how long a quiet shell that shows no prompt is waited for: it
	// may ask something, or draw a prompt ouija does not know.
	shellWait = 3 * time.Second
	// shellGiveUp is how long a shell that keeps writing is waited for.
	shellGiveUp = 8 * time.Second
)

// quietPane is a pane that can tell how long its program has been silent.
type quietPane interface {
	Quiet() time.Duration
}

// queue types t.entered into the shell of t: at once for a pane that cannot tell
// when its shell is ready, and else when it is, see typeQueued.
func (w *workspace) queue(t *terminal) {
	_, quiet := t.pane.(quietPane)
	_, line := t.pane.(linePane)
	if !quiet || !line {
		w.typeEntered(t)
		return
	}
	t.queued, t.queuedAt = t.entered, time.Now()
}

// typeEntered types what was queued, as the user would.
func (w *workspace) typeEntered(t *terminal) {
	t.pane.Paste(t.entered)
	t.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	t.queued = ""
}

// queuedAny reports whether any terminal waits for its shell to be ready.
func (w *workspace) queuedAny() bool {
	return slices.ContainsFunc(w.terms(), func(t *terminal) bool { return t.queued != "" })
}

// promptLike reports whether line, the one the cursor is on, ends as a shell's
// prompt does.
func promptLike(line string) bool {
	line = strings.TrimRight(line, " \u00a0")
	r, _ := utf8.DecodeLastRuneInString(line)
	return line != "" && strings.ContainsRune("$%#>❯›»➜λ→", r)
}

// typeQueued types into each shell that has become ready what waits for it. A
// shell is ready once it has been quiet and shows its prompt: one that reads an
// answer first, as a startup file may ask, would take the command for it. With
// no prompt to see, it gets the command after shellWait of quiet, or at last
// after shellGiveUp.
func (w *workspace) typeQueued(now time.Time) {
	for _, t := range w.terms() {
		if t.queued == "" {
			continue
		}
		if t.pane.Exited() {
			t.queued = ""
			continue
		}
		if fp, ok := t.pane.(foregroundPane); ok && t.queuedGone > 0 {
			if fp.Foreground() == t.queuedGone && now.Sub(t.queuedAt) < shellGiveUp {
				continue // the program it replaces is still leaving
			}
			t.queuedGone, t.queuedAt = 0, now
		}
		quiet, _ := t.pane.(quietPane)
		line, _ := t.pane.(linePane)
		waited, silent := now.Sub(t.queuedAt), quiet.Quiet() >= shellQuiet
		if silent && promptLike(line.Line()) || silent && waited >= shellWait || waited >= shellGiveUp {
			w.typeEntered(t)
		}
	}
}
