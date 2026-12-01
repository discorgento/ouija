package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
)

// sessionEvery spaces out the reads of which conversation an agent is in.
const sessionEvery = 2 * time.Second

// reopenCommands start each agent where it was left, as far as it can: those
// with no way known to resume just start. Only what is here is ever typed into a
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
}

// sessionID is what the name of a conversation may look like: it goes into a
// command line.
var sessionID = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z-]{0,63}$`)

// savedAgent is an agent that ran in a terminal, to be started again.
type savedAgent struct {
	Name string `json:"name,omitempty"`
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
			return "claude"
		case sessionID.MatchString(a.Session):
			return "claude --resume " + a.Session
		}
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
		if a, folder, ok := claudeSession(w.claude, pid); ok {
			t.record = a
			// Where the folder is not followed, the record says it.
			if runtime.GOOS != "linux" && filepath.IsAbs(folder) {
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
	case t.record.Name == t.command:
		return t.record
	}
	return savedAgent{Name: t.command}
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
				// The shell reads it once it is ready.
				term.pane.Paste(term.reopen.command())
				term.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
		}
	}
}
