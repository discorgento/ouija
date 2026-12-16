// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package plugins is what a plugin of the workspace's toolbar is, and all it
// sees of the workspace. A plugin is a button on the last line; the card it
// opens goes over the terminals and, while there, has the keys and the mouse.
//
// To add one: a folder here that implements Plugin, and a line in all.
package plugins

import (
	tea "charm.land/bubbletea/v2"
	"time"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// Info names a plugin, on its button and for its keys.
type Info struct {
	Name   string // on the button
	Icon   func(ui.Icons) string
	Letter string // the key of the menu
	Chord  string // the key that works anywhere
	Hint   string // over the button
	Help   string // in the list of keys
	// Needs is what Available wants of the project, said where its button is
	// not shown: "a git repository".
	Needs string
	// Notes marks the plugin whose card is the page of notes of the tab in
	// sight (Tab.Note): while it is on, the tabs with a page say so, and its
	// card closes with its tab.
	Notes bool
}

// Project is the one a plugin works on.
type Project struct {
	Dir    string
	Branch string // of its repository; "" without one, or without git
}

// Tab is the tab a card works on.
type Tab interface {
	Name() string // as on the tab bar
	// Note is the user's page of notes for the tab, which SetNote replaces.
	Note() string
	SetNote(string)
}

// Plugin is a button of the toolbar.
type Plugin interface {
	Info() Info
	// Available reports whether the button shows for the project. The keys open
	// the card all the same, which then says what is missing.
	Available(Project) bool
	Open(Host) (Card, tea.Cmd)
}

// Card is what a plugin shows while open.
type Card interface {
	// Update takes the keys, the mouse, what is pasted and the size of the
	// window, and what its field asks of itself.
	Receiver
	// Draw is the card, frame included, to go over Host.Area; nil with no room.
	Draw() []string
	// Hand reports whether the cell at x, y is clicked on.
	Hand(x, y int) bool
}

// Placer is a card that is a box of its own, over the terminals, in place of
// taking the whole of Host.Area: it says where, given that area.
type Placer interface{ Place(area ui.Rect) ui.Rect }

// Badger is a plugin with a number on its button.
type Badger interface {
	Receiver
	Badge(Project) string
	// Refresh is asked after every message, to keep the number true.
	Refresh(Project) tea.Cmd
}

// Settler is a card with work to start once a message has been taken.
type Settler interface{ Settle() tea.Cmd }

// Dragger is a card that follows the mouse with a button down. It is told when
// none is: the release that ends a drag does not always reach ouija.
type Dragger interface{ LetGo() }

// Sayer is a card that shows what came of something asked of the host.
type Sayer interface{ Say(string) }

// Closer is a card to be told it is gone.
type Closer interface{ Closed() }

// Host is what the workspace does for a card.
type Host interface {
	// Area is where the card goes.
	Area() ui.Rect
	// Height is that of the window.
	Height() int
	Look() ui.Look

	// Dir is the folder of the project.
	Dir() string
	Home() string
	// Short is a path as shown to the user.
	Short(path string) string
	// Tab is the tab in sight, or nil with none, as on the welcome screen. The
	// same tab is the same value each time.
	Tab() Tab
	// Terminal is the folder of the terminal in focus and the last lines it
	// showed.
	Terminal(lines int) (dir string, output []string)

	// CanSend reports whether there is an agent to send things to.
	CanSend() bool
	// Send types where a file or folder is into the agent, without submitting,
	// and closes the card. It returns why it could not.
	Send(path string, folder bool, line int) (why string)
	// SendText types text where TextTarget says, as Send does a path: on one
	// line, so that nothing of it submits, and without the Enter, which is the
	// user's. It closes the card, and returns why it could not.
	SendText(text string) (why string)
	// TextTarget names where SendText types: "agent", "terminal" for a shell at
	// its prompt, or "" with nowhere to type, as when a program is running.
	TextTarget() string
	// Edit asks what to open the file with; root is where an editor of the
	// terminal starts.
	Edit(path string, line int, root string) tea.Cmd
	// OpenOutside hands a path to the system's app and returns what came of it.
	OpenOutside(path string) string
	// Copy puts text in the clipboard, as a drag over a terminal does. A card
	// that is a Sayer is told what came of it: "copied", followed by "" once
	// that is old news, or a warning, which it keeps.
	Copy(text string) tea.Cmd

	// Start runs argv in a terminal of w×h cells, for the card to show.
	Start(argv []string, dir string, w, h int) Program
	// Keep moves a program started to a new tab of the project, and closes the
	// card.
	Keep(p Program, dir, title string)

	Close()
}

// Spirit is an agent of the project as the flow card sees it.
type Spirit struct {
	ID      string // its terminal's
	Name    string // unique in the project
	Agent   string
	State   string   // idle, working, done, failed, waiting, running
	Flows   []string // the IDs its answers go to, by themselves
	Waiting int      // answers waiting to reach it
	Doing   string   // what it does now, as its screen says; "" when not known
	// Role is its part in the flow: RolePlans, RoleBuilds, RoleReviews,
	// RoleTests or the user's own words; Chosen says the user set it, not the drawing.
	Role   string
	Chosen bool
}

// The roles an agent may have in a flow.
const (
	RolePlans   = "plans"   // plans and splits the work, writes no code
	RoleBuilds  = "builds"  // does the work
	RoleReviews = "reviews" // reviews what comes to it, writes no code
	RoleTests   = "tests"   // tests what comes to it, changes no code under test
)

// Board is what the workspace does for the flow card, beside Host: the agents
// of the project and the flows between them.
type Board interface {
	// Spirits are the agents open in the project in sight.
	Spirits() []Spirit
	Autonomous() bool
	SetAutonomous(on bool)
	// Flow makes the answers of from go to to, or stops it if they do. It says
	// why it could not.
	Flow(from, to string) (why string)
	// Unflow stops every flow from and to id.
	Unflow(id string)
	// Rename gives id a name, which its tab takes too; "" is the automatic one.
	Rename(id, name string)
	// SetRole gives id a role; "" goes back to the one the drawing suggests.
	SetRole(id, role string)
	// Team starts a team of agent, drawn ready: a lider, a pm and two devs,
	// the lider's answers to the pm, the pm's to both devs, theirs back to the
	// lider. lead is the lider's id, the one to write to.
	Team(agent string) (lead, why string)
	// CloseAgent asks the user, as closing its terminal does, and closes the card.
	CloseAgent(id string)
	// Stopped says why the flow stopped, "" while it runs.
	Stopped() string
	// GoTo goes to the terminal of id, and closes the card.
	GoTo(id string)
	// Agents are the ones that can be started, the most used first.
	Agents() []string
	// Summon starts agent in a new tab of the project. With after, the answers
	// of after go to it. It says why it could not.
	Summon(agent, after string) (why string)
	// Passing is the last answer seen passing, "" when it is old news.
	Passing() string
	// History is what happened in the flow, the last last.
	History() []Happening
}

// Happening is a thing that happened in a flow: an answer passing, an agent
// done, a question for the user.
type Happening struct {
	At    time.Time
	Head  string // who and what: "lider → pm", "lider asks you"
	Gist  string // the first words of what was said
	Needs bool   // it needs the user
}

// Program is one running in a terminal. One with a cursor or that takes the
// mouse has also the methods of the terminals of the workspace for that.
type Program interface {
	Resize(w, h int)
	SendKey(tea.KeyPressMsg)
	Paste(string)
	Render() string
	Exited() bool
	Close()
}

// Cursorer is a card with the cursor of the terminal in it, at x, y of the
// screen.
type Cursorer interface{ Cursor() (x, y int, ok bool) }

// Embedder is a card that shows a program of the terminal inside itself, so that
// it does not have to go to a tab.
type Embedder interface {
	Embed(argv []string, dir, file string)
}

// Receiver takes messages.
type Receiver interface{ Update(tea.Msg) tea.Cmd }

// Msg is the answer to something a card or a plugin asked for. It reaches only
// the one that asked, and is dropped if that card is gone.
type Msg struct {
	To   Receiver
	Body tea.Msg
}

// Reply runs ask on the side and brings what it returns to.
func Reply(to Receiver, ask func() tea.Msg) tea.Cmd {
	return func() tea.Msg { return Msg{to, ask()} }
}
