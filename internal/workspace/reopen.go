package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// sessionEvery spaces out the reads of which conversation an agent is in.
const sessionEvery = 2 * time.Second

// reopenCommands start each agent where it was left, as far as it can: those
// with no way known to resume just start. Only what is here and skipFlag, under
// a name that isCalled allows, is ever typed into a terminal, whatever the saved
// file says.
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

// skipFlag turns Claude Code's permission prompts off. It is the one flag an
// agent is started again with, when the user gave it.
const skipFlag = "--dangerously-skip-permissions"

// skipsPermissions reports whether the line gives skipFlag to what it starts by
// name. It looks no further than a quote, a comment or the next command: the
// flag there is only text.
func skipsPermissions(line, name string) bool {
	words := strings.Fields(line)
	for i := len(words) - 1; i >= 0; i-- {
		if words[i] != name {
			continue
		}
		for _, word := range words[i+1:] {
			switch {
			case word == skipFlag:
				return true
			case word == "--" || strings.ContainsAny(word, "\"'#;&|"):
				return false
			}
		}
		return false
	}
	return false
}

// savedAgent is an agent that ran in a terminal, to be started again.
type savedAgent struct {
	Name string `json:"name,omitempty"`
	// Alias is the other name it was started with.
	Alias string `json:"alias,omitempty"`
	// SkipPermissions says that Claude Code was started with skipFlag.
	SkipPermissions bool `json:"skipPermissions,omitempty"`
	// Session names its conversation, where the agent tells.
	Session string `json:"session,omitempty"`
	// Fresh says that nothing had been said yet: there is nothing to resume.
	Fresh bool `json:"fresh,omitempty"`
}

// command is what is typed to start a again, or "" for what is not an agent.
func (a savedAgent) command() string {
	command := reopenCommands[a.Name]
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
	if a.Name == "claude" && a.SkipPermissions {
		name, rest, _ := strings.Cut(command, " ")
		command = strings.TrimSpace(name + " " + skipFlag + " " + rest)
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
// process pid is in and the folder it is in. Two of them in one folder are told
// apart this way. ok is false when there is no such record.
func claudeSession(dir string, pid int) (a savedAgent, folder string, ok bool) {
	data, err := os.ReadFile(filepath.Join(dir, "sessions", strconv.Itoa(pid)+".json"))
	var record struct {
		SessionID string `json:"sessionId"`
		Cwd       string `json:"cwd"`
	}
	if err != nil || json.Unmarshal(data, &record) != nil || !sessionID.MatchString(record.SessionID) {
		return savedAgent{}, "", false
	}
	// A conversation is written down once something is said in it.
	said, _ := filepath.Glob(filepath.Join(dir, "projects", "*", record.SessionID+".jsonl"))
	a = savedAgent{Name: "claude", Session: record.SessionID}
	if len(said) == 0 {
		a = savedAgent{Name: "claude", Fresh: true}
	}
	return a, record.Cwd, true
}

// session is claudeSession looked for in every folder Claude Code may keep its
// records in: the usual one and those in the home folder named like it, as for a
// second account. The latest record wins; other says that it is not in the usual
// folder.
func (w *workspace) session(pid int) (a savedAgent, folder string, other, ok bool) {
	dirs := []string{w.claude}
	entries, _ := os.ReadDir(w.home)
	for _, e := range entries {
		if dir := filepath.Join(w.home, e.Name()); strings.HasPrefix(e.Name(), ".claude") && dir != w.claude {
			dirs = append(dirs, dir)
		}
	}
	var latest time.Time
	for i, dir := range dirs {
		info, err := os.Stat(filepath.Join(dir, "sessions", strconv.Itoa(pid)+".json"))
		if err != nil || ok && !info.ModTime().After(latest) {
			continue
		}
		if found, at, read := claudeSession(dir, pid); read {
			a, folder, other, ok, latest = found, at, i > 0, true, info.ModTime()
		}
	}
	return a, folder, other, ok
}

// noteSessions notes which conversation each agent that tells is in; at once, or
// else for those not read lately.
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
		if a, folder, other, ok := w.session(pid); ok {
			t.record, t.otherAccount = a, other
			// Where the process's folder could not be read, the record says it.
			if !t.located && filepath.IsAbs(folder) {
				t.dir, t.located = folder, true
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
	a.SkipPermissions = a.Name == "claude" && t.skipPermissions
	return a
}

// reopen starts again the agents of the terminals restored with one, in sight or
// not. The others stay asleep until the user goes in, as do those whose folder is
// gone: it may be back by the next run.
func (w *workspace) reopen() {
	for _, p := range w.projects {
		for _, t := range p.tabs {
			boxes := w.boxes(t)
			for i, term := range t.terms {
				if !asleep(term) || term.reopen == nil || !isDir(term.dir) {
					continue
				}
				w.open(term, boxes[i])
				term.entered = term.reopen.command() // how it is started this time
				// The shell reads it once it is ready.
				term.pane.Paste(term.entered)
				term.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
		}
	}
}
