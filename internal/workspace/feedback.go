// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"net/url"
	"runtime"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/version"
)

// newIssueURL is where a report or a piece of feedback goes: a new issue the
// person reads and sends themselves.
const newIssueURL = "https://github.com/discorgento/ouija/issues/new"

// maxIssueURL keeps the link well under what GitHub takes: past its limit the
// page does not open at all.
const maxIssueURL = 6000

// feedbackLabel is the button that asks for a report or a piece of feedback.
const feedbackLabel = " feedback "

// feedbackRect is where that button is: at the end of the rule over the
// version, at the foot of the sidebar, or empty when the sidebar is hidden.
func (w *workspace) feedbackRect() Rect {
	side := w.layout().side
	if side.W == 0 || w.height < 4 {
		return Rect{}
	}
	n := ansi.StringWidth(feedbackLabel)
	return Rect{X: max(side.W-1-n, 0), Y: w.logoRow() - 1, W: n, H: 1}
}

// feedbackFacts are the only things a report carries: what runs ouija and the
// names of the agents open, never what was said in a session. Only the agents
// ouija knows are named: the name of one the user added may tell of their work.
func (w *workspace) feedbackFacts() []string {
	facts := []string{
		"ouija " + version.Version,
		runtime.GOOS + "/" + runtime.GOARCH,
	}
	if w.program != "" {
		facts = append(facts, "terminal: "+termsafe.Clean(w.program))
	}
	var names []string
	for _, t := range w.terms() {
		if isAgent(t) && slices.Contains(agentNames, t.command) && !slices.Contains(names, t.command) {
			names = append(names, t.command)
		}
	}
	slices.Sort(names)
	if len(names) > 0 {
		facts = append(facts, "agents: "+strings.Join(names, ", "))
	}
	return facts
}

// feedbackURL is the new issue with the facts already in it.
func (w *workspace) feedbackURL() string {
	body := "<!-- Tell what happened, or what you would like. Delete this line. -->\n\n\n---\n" +
		strings.Join(w.feedbackFacts(), "\n") + "\n"
	q := url.Values{"body": {body}}
	u := newIssueURL + "?" + q.Encode()
	if len(u) > maxIssueURL {
		u = newIssueURL
	}
	return u
}

// askFeedback says what a report carries, and opens the new issue if asked.
func (w *workspace) askFeedback() tea.Cmd {
	w.dialog = &dialog{
		title: "Report a problem or send feedback",
		body: wrapDialog(
			"Opens a new issue on GitHub in your browser. You read it and send it yourself.",
			"It carries only: "+strings.Join(w.feedbackFacts(), ", ")+".",
			"Nothing from your sessions goes in it.",
		),
		action:   "Open",
		safe:     true,
		onAction: true,
		act:      w.openFeedback,
	}
	return nil
}

// feedbackOpenedMsg says whether the browser took the link.
type feedbackOpenedMsg struct {
	url string
	err error
}

// openFeedback opens the issue. The system takes a while to find there is no
// browser, so it is not waited for.
func (w *workspace) openFeedback() tea.Cmd {
	open, u := w.openOutside, w.feedbackURL()
	return func() tea.Msg { return feedbackOpenedMsg{u, open(u)} }
}

// feedbackOpened tells what came of it. With no browser the link is copied, as a
// selection is, and shown, as nothing tells whether the copy arrived.
func (w *workspace) feedbackOpened(msg feedbackOpenedMsg) tea.Cmd {
	if msg.err == nil {
		w.note = "Opened GitHub in your browser."
		return nil
	}
	cmd := w.copy(msg.url)
	w.note = "copied the link: open it in a browser"
	w.tell("Open this link in a browser", msg.url, "Or go to "+newIssueURL)
	return cmd
}
