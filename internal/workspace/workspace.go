// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/update"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/all"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// branchAge is how long a project's branch is shown before it is read again.
const branchAge = 2 * time.Second

// agentNames are the commands the workspace knows as agents. They never change.
var agentNames = []string{"claude", "opencode", "codex", "ouija", "gemini", "aider", "copilot", "cursor-agent", "crush", "amp", "agy", "goose", "qwen", "kimi"}

// userAgents are the commands the user named in the config as agents too
// (`ouija agents`). Set once by addAgents, before the workspace opens.
var userAgents []string

// addAgents lists the commands the user named in the config as agents too. They
// start again by their name alone.
func addAgents(names []string) {
	for _, name := range names {
		if ouijaconfig.ValidAgentName(name) && !isAgentName(name) {
			userAgents = append(userAgents, name)
		}
	}
}

// isAgentName reports whether command is listed as an agent.
func isAgentName(command string) bool {
	return slices.Contains(agentNames, command) || slices.Contains(userAgents, command)
}

// allAgents are the commands listed as agents: those known, then the user's.
func allAgents() []string { return slices.Concat(agentNames, userAgents) }

// terminal is a shell, and whatever the user runs in it.
type terminal struct {
	dir     string // where the shell was last seen
	located bool   // dir is where its program is, not only where it started
	command string // what it runs in the foreground
	pane    paneView
	// summoned is what is left of the flash of a terminal just opened.
	summoned int

	entered string // the line last given to the shell; never saved
	// enteredArgs are the flags of entered when ouija typed it, which it knows
	// without reading them back: the line holds the ones that resume too.
	enteredArgs  []string
	ourLine      bool   // entered is a line ouija typed
	launcher     string // the name on it that started the agent it runs
	otherAccount bool   // that agent keeps its records outside the usual folder

	args []string // the flags it was started with; see launchArgs

	title    string    // what its program last called the terminal
	name     string    // what the user called it; empty is automatic
	progress bool      // its program says, with OSC 9;4, that it is at work
	calls    uint64    // how many calls for the user (bells, notifications) were seen
	said     state     // what the agent said it does, with `ouija status`
	saying   bool      // it has said it
	state    state     // what the agent it runs is doing
	next     state     // seen since then, and not shown yet; see observe
	since    time.Time // zero while there is none
	done     bool      // it stopped working, and the user has not been back

	activity activity
	reopen   *savedAgent // the agent on its way back, until it is seen
	queued   string      // what waits to be typed into the shell, once it is ready
	queuedAt time.Time   // since when
	record   savedAgent  // the conversation it was last read to be in
	noted    time.Time   // when
	draft    []rune      // the line being typed to the agent
	unseen   bool        // the agent pasted into it something ouija did not get
	task     string      // the last one sent to it; never saved
	asked    bool        // the user sent it something it has not finished
	// answeredBy is the model and effort of the last answer in record's
	// conversation, where the agent tells.
	answeredBy string
}

// isAgent reports whether t runs an agent.
func isAgent(t *terminal) bool {
	return !t.pane.Exited() && isAgentName(t.command)
}

// tab is one or more terminals shown together.
type tab struct {
	terms []*terminal
	focus int
	title string // the name the user gave it; empty is automatic
	zoom  bool   // the focused terminal takes the whole tab
	split Split  // where its dividers stand
	// pinned tabs come first and stay among themselves; closing one asks to unpin it.
	pinned bool
	seen   time.Time // when it was last in sight; zero until the clock starts
	kept   bool      // the user chose to keep it out of Limbo, until the next visit
	note   string    // its page of liber: the user's own notes, never the agent's
}

func (t *tab) current() *terminal { return t.terms[t.focus] }

// project is a set of tabs, named after the folder of its first terminal
// unless the user gives it a name.
type project struct {
	tabs   []*tab
	active int
	title  string    // the name the user gave it; empty is automatic
	named  *terminal // the one that was first when the tabs were reordered
	top    int       // the first tab in sight, while the active one allows
	// pinned projects come first and stay among themselves; deleting one asks to unpin it.
	pinned bool
	// scrolled is the active tab when the user scrolled the bar by hand, and
	// scrolledAt its place then: while both hold, the bar stays where they left
	// it, even with the active tab out of sight.
	scrolled   *tab
	scrolledAt int
}

func (p *project) current() *tab { return p.tabs[p.active] }

// byHand reports whether the bar stays where the user scrolled it.
func (p *project) byHand() bool {
	return p.scrolled != nil && p.scrolled == p.current() && p.scrolledAt == p.active
}

// namesake is the terminal whose folder names the project: the first one, or,
// after the tabs were reordered, the one that was, while it is there.
func (p *project) namesake() *terminal {
	if p.named != nil && slices.Contains(p.terms(), p.named) {
		return p.named
	}
	return p.tabs[0].terms[0]
}

func (p *project) dir() string { return p.namesake().dir }

// terms lists the terminals of every tab.
func (p *project) terms() (all []*terminal) {
	for _, t := range p.tabs {
		all = append(all, t.terms...)
	}
	return all
}

// running counts the terminals that have not ended.
func running(terms []*terminal) (n int) {
	for _, t := range terms {
		if !t.pane.Exited() {
			n++
		}
	}
	return n
}

// agent is a terminal that runs one, and where it is.
type agent struct {
	project   *project
	tab, term int
	name      string
}

// paneView is what the screen needs from a pane.
type paneView interface {
	Resize(w, h int)
	SendKey(tea.KeyPressMsg)
	Paste(string)
	Render() string
	Exited() bool
	Close()
}

// cursorPane is a pane with a cursor to show.
type cursorPane interface {
	Cursor() (x, y int, visible bool)
}

// redrawMsg says that some pane's screen may have changed.
type redrawMsg struct{}

// locatedPane is a pane that knows where its program is.
type locatedPane interface {
	Location() (dir, command string)
}

// screenPane is a pane that can tell the plain text on its screen.
type screenPane interface {
	Screen() []string
}

// titlePane is a pane that has a title: what its program says of itself.
type titlePane interface {
	ProgramTitle() string
}

// progressPane is a pane whose program may say, with OSC 9;4, that it is at work.
// Both ends of what it says belong to the program that said it: they are
// forgotten with the state.
type progressPane interface {
	InProgress() bool
	ResetSignals()
}

// callPane is a pane whose program may call for the user, with a bell or a
// notification.
type callPane interface {
	Calls() uint64
}

// heard is the user back at t: what its agent said, but that it works, is
// over, and its screen tells again until it says more. An agent that only says
// when it is done, as Codex does, is then seen at work.
func (t *terminal) heard() {
	if sp, ok := t.pane.(sayingPane); ok && t.saying && t.said != stateWorking {
		sp.ForgetSaid()
		t.said, t.saying = 0, false
	}
}

// interrupted is the user stopping t's agent: an agent says it works when it
// starts, but not always when it is stopped, so what it said is over and its
// screen tells again.
func (t *terminal) interrupted() {
	if sp, ok := t.pane.(sayingPane); ok && t.saying {
		sp.ForgetSaid()
		t.said, t.saying = 0, false
	}
}

// sayingPane is a pane whose agent may say what it does, with `ouija status`.
type sayingPane interface {
	Said() (state, bool)
	ForgetSaid()
}

// mousePane is a pane that takes mouse events.
type mousePane interface {
	SendMouse(uv.MouseEvent)
	Wheel(uv.MouseWheelEvent)
}

// scrollPane is a pane that can look back at its output.
type scrollPane interface {
	Scrolled() int
}

// rollPane is a pane that scrolls through its history by itself: Roll moves the
// screen and Top says where it is, so that what was in sight can be told apart.
type rollPane interface {
	Roll(lines int) bool
	Top() int
}

// blinkMsg says that the underscore of the credit is to change: it is lit, or dark.
type blinkMsg struct{}

// statusMsg says that it is time to read the agents' screens again.
type statusMsg struct{ at time.Time }

// startFunc starts a command; see startTerminal.
type startFunc func(argv []string, dir string, w, h int, changed chan<- struct{}) paneView

type branch struct {
	name string
	read time.Time
}

// workspace is the home screen: a sidebar with the projects and the agents and,
// beside it, the selected project's tabs and the terminals of the active one.
type workspace struct {
	projects []*project
	shell    []string
	dir      string // where a new project's first terminal starts
	// installed are the agents found on the PATH, which the welcome offers to start.
	installed []string
	find      func() []string // looks for them again; nil does not
	foundAt   time.Time       // when it last looked
	closed    []closedTab     // the tabs closed last, the latest at the end
	limbo     []resting       // the tabs at rest, the oldest first
	// restAfter is how long a tab stays out of sight, idle, before ouija asks to
	// rest it; 0 is off.
	restAfter time.Duration
	home      string
	claude    string // where Claude Code keeps its records
	start     startFunc
	changed   chan struct{}
	branches  map[string]branch // by folder

	width, height int
	cursor        int // 0 is the button, then the projects
	top           int // the first project in sight, while the cursor allows
	// The lists of the sidebar, where the wheel left them: they stay there while
	// the selection and the focus are the ones they were then.
	listHand   *handScroll
	agentHand  *handScroll
	agentFrom  int // the first line of the agents the wheel asked for
	railHand   *handScroll
	railFrom   int     // the first line of the rail the wheel asked for
	held       *drag   // what the left button is dragging, if anything
	sizing     *sizing // the divider the left button is dragging, if any
	grabbed    grab    // the last divider taken, to tell a double click
	selecting  *selection
	creditOn   bool      // the mouse is over the credit
	creditAt   time.Time // since when
	creditSeed uint32    // of the symbols of the effect, new at each time
	blinkSince time.Time // when the underscore of the credit began to blink: its first time on the screen
	passing    *passing  // a drag that a program has, until the button is let go
	bar        *barDrag  // the scrollbar of a terminal, held until the button is let go
	note       string    // what was just done, on the status line until the next key or click
	// clipboard writes to the system's clipboard; nil leaves it to the terminal.
	clipboard func(string) error
	copies    bool          // the terminal is known to take what is copied through it
	copiedFor time.Duration // how long "copied" shows; zero leaves it to the next key
	copyCount int           // tells the last copy from the ones before
	copiedOn  plugins.Card  // the card that last asked to copy
	typing    bool          // keys go to the focused terminal of the selected project
	collapsed bool          // the sidebar is hidden
	// agentRows are the rows of the agents' list as set by dragging its rule;
	// zero leaves it to ouija.
	agentRows    int
	agentSizing  bool      // the rule is held
	agentGrabbed time.Time // when it was taken last
	sideBar      *sideDrag // a scrollbar of the sidebar, held
	plugins      []plugins.Plugin
	pluginsOff   map[string]bool // by name: those the user turned off
	openCard     plugins.Card    // that of a tool, while open
	openedBy     plugins.Plugin  // whose it is
	gitOn        bool            // git is there to run
	moves        motion          // paces the frames of the mouse moving
	// openOutside hands a file to the system's app for it.
	openOutside func(string) error
	editor      string // the one files are opened with; "" asks
	goos        string // the system, whose apps are asked for
	program     string // the terminal ouija runs in, TERM_PROGRAM
	optionNoted bool   // a Mac's Option key was heard typing symbols, and said so
	defaultApp  func(path string) string
	lookPath    func(string) (string, error)
	launch      func([]string) error // starts a program with a window of its own
	muted       bool                 // no bell or sound when an agent has news
	volume      int                  // the level of the tones, 0 to volumeMax
	dialog      *dialog              // the question that waits for an answer, if any
	tabMenu     *tabMenu             // the menu of a tab, open under it
	menuHeld    bool                 // the button pressed over the menu, or to close it, is still down
	lastCopy    *selection           // what the last drag over a terminal copied, until the screen changes
	dragged     *dragged             // the last drag a program kept: it copied by itself, and the text is not ours
	// readClipboard reads the system's clipboard; nil, nothing can be asked of it.
	readClipboard func() (string, error)
	help          bool          // the list of keys is shown
	mouseAt       Rect          // the cell the mouse is over; empty until it moves
	rounded       bool          // the terminal draws the round ends of the pills
	background    color.Color   // painted in place of the terminal's, if not nil
	icons         icons         // the symbols of the buttons, for what the terminal can draw
	shape         string        // the shape of the mouse pointer asked of the terminal; "" is its own
	moving        bool          // the welcome is animating
	tick          int           // how far the animation went
	run           int           // which run of the animation this is
	reading       bool          // the agents' screens are being read, one read after another
	blurred       bool          // the terminal said its window lost the focus
	inbox         []*note       // what the agents told and the user has not gone to; the oldest first
	inboxOpen     bool          // the list is open on the right
	noticeHeld    bool          // the button pressed over the bell, balloon or inbox is still down
	inboxKeyed    bool          // a key picked an entry, so it shows
	inboxSel      int           // the entry the keys act on, from the newest
	inboxTop      int           // the first entry in sight of the open list, from the newest
	limboOpen     bool          // the list of the tabs at rest is open on the right
	limboHeld     bool          // the button pressed over the moon or its list is still down
	limboKeyed    bool          // a key picked a tab of it, so it shows
	limboSel      int           // the tab the keys act on, in limboOrder
	limboTop      int           // the first line in sight of the open list
	moonFrame     int           // what is left of the flash of the moon, as a tab goes to rest
	flashing      bool          // the clock of the flash runs
	summoning     bool          // the clock of the flash of new terminals runs
	flames        fire          // under the welcome
	fireOn        bool          // its clock runs
	glow          int           // turns of the fire's clock since the intro, for the logo's shine
	fireTop       int           // the line the whole fire would start at, or -1 when it is not drawn
	logoAt        Rect          // where the welcome's logo is, or empty when it is not in sight
	spelling      *spelling     // what the planchette spells on the welcome, if anything
	spellOn       bool          // its clock runs
	banner        *note         // the news in the bar over the status line
	bannerLeft    time.Duration // before the bar leaves
	bannerFrame   int           // of its slide in
	noting        bool          // the clock of the bar runs
	noteDelay     time.Duration // how long the turn of the clock that runs lasts
	// drawable swaps the symbols no font here has for plainer ones; nil when none is missing.
	drawable *strings.Replacer
	spin     int // how far the spinner of the working agents went

	statePath string // where the workspace is saved; "" saves nothing
	saved     []byte // what the file holds
	savedAt   time.Time
	saveErr   error

	// check looks for a new release and says when to look again; nil does not.
	check       func() (update.Status, time.Duration)
	newer       update.Status // what it found
	checkAt     time.Time     // when to look again
	checkSeq    int           // which wait for it is in force
	restartable bool          // ouija can start itself again here
	restarting  bool          // it is quitting to do that

	// installIcons installs the icon font and says what to tell; nil does not
	// offer it. iconsAsked is that it was offered once.
	installIcons func() (string, error)
	iconKind     iconfont.Kind // how, and so what the offer says
	iconsAsked   bool
}

func newWorkspace(shell []string, dir string, start startFunc) *workspace {
	w := makeWorkspace(shell, dir, start)
	// The one that turns the others on and off comes first, and is never off.
	w.plugins = append([]plugins.Plugin{&pluginManager{w: w}}, w.plugins...)
	return w
}

func makeWorkspace(shell []string, dir string, start startFunc) *workspace {
	home, _ := os.UserHomeDir()
	return &workspace{shell: shell, dir: dir, home: home, claude: claudeDir(), start: start,
		changed: make(chan struct{}, 1), branches: map[string]branch{}, installed: installedAgents(),
		find: installedAgents, foundAt: time.Now(), restAfter: restDefault, icons: plainIcons, plugins: all.Plugins(),
		openOutside: openOutside, lookPath: exec.LookPath, goos: runtime.GOOS, program: os.Getenv("TERM_PROGRAM"), defaultApp: defaultApp, launch: func(argv []string) error { return runDetached(argv, 150*time.Millisecond) },
		volume: volumeDefault}
}

// lookEvery is how long the agents found stand before the PATH is looked at
// again, for one installed while ouija runs.
const lookEvery = 5 * time.Second

// offered lists the agents the welcome offers: those on the PATH, the ones used
// in the projects first, and otherwise in the order of agentNames.
func (w *workspace) offered() []string {
	if w.find != nil && time.Since(w.foundAt) >= lookEvery {
		w.installed, w.foundAt = w.find(), time.Now()
	}
	used := map[string]int{}
	for _, t := range w.terms() {
		switch {
		case isAgent(t):
			used[t.command]++
		case t.reopen != nil:
			used[t.reopen.Name]++
		}
	}
	list := slices.Clone(w.installed)
	slices.SortStableFunc(list, func(a, b string) int { return used[b] - used[a] })
	return list
}

// installedAgents lists the agents that can be started from the PATH, in the
// order of agentNames. ouija itself is not one to offer from inside ouija.
func installedAgents() (found []string) {
	for _, name := range allAgents() {
		if _, err := exec.LookPath(name); err == nil && name != "ouija" {
			found = append(found, name)
		}
	}
	return found
}

// startAgent opens a project where ouija was started and types the agent's name
// into its shell, as the user would.
func (w *workspace) startAgent(name string) {
	w.newProject()
	t := w.focused()
	t.entered, t.ourLine = name, false
	t.pane.Paste(name)
	t.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
}

// Init starts waiting for the terminals, the welcome's animation and the first
// look for a new release, and asks the terminal for its background.
func (w *workspace) Init() tea.Cmd {
	return tea.Batch(w.waitForChange(), w.animate(), w.checkUpdate(), blinkTick(w.blinkSince), tea.RequestBackgroundColor)
}

func (w *workspace) waitForChange() tea.Cmd {
	changed := w.changed
	return func() tea.Msg {
		<-changed
		return redrawMsg{}
	}
}

// terms lists every terminal.
func (w *workspace) terms() (all []*terminal) {
	for _, p := range w.projects {
		all = append(all, p.terms()...)
	}
	return all
}

// close saves the workspace, for the last time, and ends every terminal.
func (w *workspace) close() {
	w.closeCard() // one with something still to write does it now
	w.locate()    // while the terminals can still tell where they are
	w.noteSessions(true)
	w.save()
	// A save with the terminals ended would forget their agents.
	w.statePath = ""
	for _, t := range w.terms() {
		t.pane.Close()
	}
}

// selected returns the project under the cursor, or nil on the button.
func (w *workspace) selected() *project {
	if w.cursor >= 1 && w.cursor <= len(w.projects) {
		return w.projects[w.cursor-1]
	}
	return nil
}

// focused returns the terminal in sight that has the focus, or nil.
func (w *workspace) focused() *terminal {
	if p := w.selected(); p != nil {
		return p.current().current()
	}
	return nil
}

// startShell opens a terminal in dir, sized as the last of a tab of that many
// terminals split as s says.
func (w *workspace) startShell(dir string, splits int, s Split) *terminal {
	width, height := inside(w.splitBoxes(splits, s)[splits-1]).Size()
	return summon(&terminal{dir: dir, pane: w.start(w.shell, dir, width, height, w.changed)})
}

// resize gives each terminal the size of its place.
func (w *workspace) resize() {
	for _, p := range w.projects {
		for _, t := range p.tabs {
			w.resizeTab(t)
		}
	}
}

func (w *workspace) resizeTab(t *tab) {
	for i, box := range w.boxes(t) {
		// A terminal out of sight keeps its size.
		if !t.zoomed() || i == t.focus {
			t.terms[i].pane.Resize(inside(box).Size())
		}
	}
}

// zoomed reports whether t shows its focused terminal alone.
func (t *tab) zoomed() bool { return t.zoom && len(t.terms) > 1 }

// zoom shows the focused terminal of p's tab alone, or all of them again.
func (w *workspace) zoom(p *project) {
	t := p.current()
	if len(t.terms) > 1 {
		t.zoom = !t.zoom
		w.resizeTab(t)
	}
}

// newProject opens a project with one terminal and goes into it.
func (w *workspace) newProject() {
	p := &project{}
	w.projects = append(w.projects, p)
	w.cursor = len(w.projects)
	w.newTab(p, w.dir)
}

// newTab opens a tab with a terminal in dir and goes into it.
func (w *workspace) newTab(p *project, dir string) {
	p.tabs = append(p.tabs, &tab{terms: []*terminal{w.startShell(dir, 1, Split{})}})
	p.active, w.typing = len(p.tabs)-1, true
}

// split adds a terminal beside the others of p's tab, in the focused one's
// folder, and goes into it.
func (w *workspace) split(p *project) {
	t := p.current()
	if len(t.terms) >= maxPanes {
		return
	}
	t.zoom = false // the new one is to be seen beside the others
	t.terms = append(t.terms, w.startShell(t.current().dir, len(t.terms)+1, t.split))
	t.focus, w.typing = len(t.terms)-1, true
	w.resizeTab(t)
}

// closeTerm ends the terminal i of p's tab ti; a tab goes with its last one.
func (w *workspace) closeTerm(p *project, ti, i int) {
	t := p.tabs[ti]
	if len(t.terms) == 1 {
		w.closeTab(p, ti)
		return
	}
	t.terms[i].pane.Close()
	t.terms = slices.Delete(t.terms, i, i+1)
	t.focus = after(t.focus, i, len(t.terms))
	w.resizeTab(t)
}

// shortestShellLife is how long a terminal's program must have run before its
// end counts as the user leaving it. A program that ends sooner failed to start
// (a broken rc file, a bad $SHELL): closing it would hide the message it left,
// and for a restored project would drop the tabs saved with it on the next save.
// The value is a judgement, not a measurement: a person cannot open a terminal
// and leave it in less than a few seconds, and one who does can close it by hand.
const shortestShellLife = 3 * time.Second

// livedPane is a pane that knows how long its program ran.
type livedPane interface {
	Lifetime() time.Duration
}

// reapEnded closes the terminals whose program has exited, so that leaving a
// shell with `exit` leaves its terminal, its tab and its project, as the last
// one of each does. It waits while a dialog is open: the dialog holds the
// positions of what it will close, and they must not move under it.
func (w *workspace) reapEnded() {
	if w.dialog != nil {
		return
	}
	for {
		p, ti, i, found := w.findEnded()
		if !found {
			return
		}
		w.closeTerm(p, ti, i)
	}
}

// findEnded is the first terminal that reapEnded may close, and where it is.
func (w *workspace) findEnded() (*project, int, int, bool) {
	for _, p := range w.projects {
		for ti, t := range p.tabs {
			// What is pinned does not close by accident: its last terminal stays,
			// showing that it ended, until the user unpins and closes it.
			if len(t.terms) == 1 && (t.pinned || p.pinned && len(p.tabs) == 1) {
				continue
			}
			for i, term := range t.terms {
				if exitedOnItsOwn(term) {
					return p, ti, i, true
				}
			}
		}
	}
	return nil, 0, 0, false
}

// exitedOnItsOwn tells a terminal whose program ran and ended from one that
// only reports itself ended: a command that did not start, a restored terminal
// still asleep, or a program that ended as soon as it began.
func exitedOnItsOwn(t *terminal) bool {
	if !t.pane.Exited() || asleep(t) {
		return false
	}
	if _, failed := t.pane.(failedPane); failed {
		return false
	}
	if l, ok := t.pane.(livedPane); ok && l.Lifetime() < shortestShellLife {
		return false
	}
	return true
}

// closeTab ends p's tab i, kept to bring back; a project goes with its last one.
func (w *workspace) closeTab(p *project, i int) {
	t := p.tabs[i]
	w.remember(p, i)
	if t.note != "" { // said whether the plugin is on or not: the page is lost all the same
		w.note = w.tabName(t) + " closed, with its liber page. T brings it back until you quit."
		// The card of notes is over the status line, and would go on to another
		// tab's page without a word.
		if w.openCard != nil && w.openedBy.Info().Notes {
			w.closeCard()
		}
	}
	w.dropTab(p, i)
}

// dropTab ends p's tab i and takes it off the bar; a project goes with its last
// one.
func (w *workspace) dropTab(p *project, i int) {
	if len(p.tabs) == 1 {
		w.deleteProject(p)
		return
	}
	for _, t := range p.tabs[i].terms {
		t.pane.Close()
	}
	p.tabs = slices.Delete(p.tabs, i, i+1)
	p.active = after(p.active, i, len(p.tabs))
}

// after is where an index into a list of what is now n items points once the
// item at deleted is gone: at the same item, or at a neighbor of it.
func after(index, deleted, n int) int {
	if deleted < index {
		index--
	}
	return max(min(index, n-1), 0)
}

// deleteProject ends p's terminals and takes it off the list, keeping the
// cursor on what it was on.
func (w *workspace) deleteProject(p *project) {
	selected := w.selected()
	for _, t := range p.terms() {
		t.pane.Close()
	}
	w.projects = slices.DeleteFunc(w.projects, func(other *project) bool { return other == p })
	switch {
	case selected == p:
		w.cursor, w.typing = min(w.cursor, len(w.projects)), false
	case selected != nil:
		w.cursor = slices.Index(w.projects, selected) + 1
	}
}

// ask runs do, asking first while any of the terminals it ends runs.
func (w *workspace) ask(ends []*terminal, title, action string, notes []string, do func()) {
	n := running(ends)
	if n == 0 {
		do()
		return
	}
	w.dialog = &dialog{
		title:  title,
		body:   append([]string{fmt.Sprintf("Ends %s and what runs there.", count(n))}, notes...),
		action: action,
		act:    func() tea.Cmd { do(); return nil },
	}
}

// pagesGo says, if any of tabs has a page of liber, that it goes with them.
func pagesGo(tabs []*tab) []string {
	n := 0
	for _, t := range tabs {
		if t.note != "" {
			n++
		}
	}
	switch n {
	case 0:
		return nil
	case 1:
		return []string{"Its liber page goes with it."}
	}
	return []string{fmt.Sprintf("Its %d liber pages go with it.", n)}
}

func count(n int) string {
	if n == 1 {
		return "1 terminal"
	}
	return fmt.Sprintf("%d terminals", n)
}

// refusePinned stops the closing of what is pinned, and offers to let it go.
func (w *workspace) refusePinned(title string, unpin func()) {
	w.dialog = &dialog{
		title:  title,
		body:   []string{"Pinned things do not close by accident.", "Unpin it first to close it."},
		action: "Unpin",
		act:    func() tea.Cmd { unpin(); return nil },
		safe:   true,
	}
}

func (w *workspace) askCloseTerm(p *project, ti, i int) {
	if tab := p.tabs[ti]; tab.pinned && len(tab.terms) == 1 {
		w.askCloseTab(p, ti)
		return
	}
	t := p.tabs[ti].terms[i]
	var notes []string
	if tab := p.tabs[ti]; len(tab.terms) == 1 && tab.note != "" { // the tab goes with it
		notes = []string{"Its liber page goes with it: T brings it back until you quit."}
	}
	w.ask([]*terminal{t}, "Close this terminal ("+w.termName(t)+")?", "Close", notes,
		func() { w.closeTerm(p, ti, i) })
}

func (w *workspace) askCloseTab(p *project, i int) {
	if t := p.tabs[i]; t.pinned {
		w.refusePinned(fmt.Sprintf("Tab %d (%s) is pinned", i+1, w.tabName(t)), func() { w.pinTab(p, t) })
		return
	}
	var notes []string
	if p.tabs[i].note != "" {
		notes = []string{"Its liber page goes with it: T brings it back until you quit."}
	}
	w.ask(p.tabs[i].terms, fmt.Sprintf("Close tab %d (%s)?", i+1, w.tabName(p.tabs[i])), "Close tab", notes,
		func() { w.closeTab(p, i) })
}

func (w *workspace) askDelete(p *project) {
	if p.pinned {
		w.refusePinned("Project "+w.name(p)+" is pinned", func() { w.pinProject(p) })
		return
	}
	title, notes := "Remove project "+w.name(p)+" from ouija?", append([]string{"Your files are not touched."}, pagesGo(p.tabs)...)
	if pages := pagesGo(p.tabs); pages != nil && running(p.terms()) == 0 {
		// Nothing ends, but a removed project is not kept to bring back: its
		// pages would go unannounced.
		w.dialog = &dialog{title: title, body: pages, action: "Remove project",
			act: func() tea.Cmd { w.deleteProject(p); return nil }}
		return
	}
	w.ask(p.terms(), title, "Remove project", notes, func() { w.deleteProject(p) })
}

// askQuit quits, asking first while any terminal runs.
func (w *workspace) askQuit() tea.Cmd {
	quit := func() tea.Cmd { w.close(); return tea.Quit }
	n := running(w.terms())
	if n == 0 {
		return quit()
	}
	w.dialog = &dialog{
		title:  "Quit ouija?",
		body:   []string{fmt.Sprintf("Ends %s and what runs there.", count(n))},
		action: "Quit",
		act:    quit,
	}
	return nil
}

// askRenameTab opens the box that renames p's tab i.
func (w *workspace) askRenameTab(p *project, i int) tea.Cmd {
	t := p.tabs[i]
	return w.askName("Rename tab", w.paneName(t.current())+others(t), &t.title)
}

// askRenamePane opens the box that renames terminal j of p's tab i.
func (w *workspace) askRenamePane(p *project, i, j int) tea.Cmd {
	term := p.tabs[i].terms[j]
	return w.askName("Rename terminal", w.termName(term), &term.name)
}

// askRenameProject opens the box that renames p.
func (w *workspace) askRenameProject(p *project) tea.Cmd {
	return w.askName("Rename project", w.folderName(p), &p.title)
}

// askName opens a box with a field for title; automatic is the name shown while
// there is none. It returns the command that makes the cursor blink.
func (w *workspace) askName(heading, automatic string, title *string) tea.Cmd {
	input := textinput.New()
	input.CharLimit = maxTitle
	if ansi.StringWidth(automatic) > 0 { // textinput panics on one with no width
		input.Placeholder = automatic
	}
	styles := input.Styles()
	styles.Focused.Prompt = paint(theme.Lavender)
	styles.Focused.Text = paint(theme.Bright)
	styles.Focused.Placeholder = paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	w.dialog = &dialog{
		title:    heading,
		input:    &input,
		body:     []string{"Leave empty for the automatic name."},
		action:   "Save",
		onAction: true,
		act:      func() tea.Cmd { *title = cleanTitle(input.Value()); return nil },
	}
	w.fitField()
	input.SetValue(*title)
	input.CursorEnd()
	return input.Focus()
}

// cleanTitle is a given name fit to be shown: one line, safe, not too long.
func cleanTitle(s string) string {
	r := []rune(strings.Join(strings.Fields(termsafe.Clean(s)), " "))
	// Cleaned again: the cut may leave a joiner with nothing to join.
	return strings.TrimSpace(termsafe.Clean(string(r[:min(len(r), maxTitle)])))
}

// maxNote bounds a tab's page of liber, in bytes.
const maxNote = 64 << 10

// cleanNote is a note as it may be kept and shown: with no character a terminal
// acts on but new lines and tabs, and no longer than maxNote.
func cleanNote(s string) string {
	s = termsafe.Clean(s)
	if len(s) > maxNote {
		cut := maxNote
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut]
	}
	// Cleaned again: the cut may leave a joiner with nothing to join.
	return termsafe.Clean(s)
}

// editing reports whether a box with a field is open.
func (w *workspace) editing() bool { return w.dialog != nil && w.dialog.input != nil }

// edit hands a message to the field of the box.
func (w *workspace) edit(msg tea.Msg) (cmd tea.Cmd) {
	*w.dialog.input, cmd = w.dialog.input.Update(msg)
	return cmd
}

// fitField gives the field of the box the room the box has for it.
func (w *workspace) fitField() {
	box, _, _ := w.dialogLayout()
	input := w.dialog.input
	// The margins, the border, the prompt and the cursor take their columns.
	input.SetWidth(max(box.W-7-ansi.StringWidth(input.Prompt), 1))
	input.SetCursor(input.Position()) // what is in sight depends on the width
}

// answer closes the dialog, doing what it asked about if yes.
func (w *workspace) answer(yes bool) tea.Cmd {
	d := w.dialog
	w.dialog = nil
	if yes {
		return d.act()
	}
	return nil
}

// agents lists the terminals running one, in the order of the projects.
func (w *workspace) agents() (list []agent) {
	for _, p := range w.projects {
		for ti, t := range p.tabs {
			for i, term := range t.terms {
				if isAgent(term) {
					list = append(list, agent{p, ti, i, term.command})
				}
			}
		}
	}
	return list
}

// agentLine is a line of the agents list: the folder of a project, open, or one
// of the agents in it.
type agentLine struct {
	agent        // only its project, on a folder's line
	folder, last bool
	tag          string // its tab, and its place in it: see tabTag
	task         string // on a line of its own, under the agent's
}

// agentLines lists the agents under the folders of their projects.
func (w *workspace) agentLines() (lines []agentLine) {
	list := w.agents()
	for i, a := range list {
		if i == 0 || list[i-1].project != a.project {
			lines = append(lines, agentLine{agent: agent{project: a.project}, folder: true})
		}
		last := i == len(list)-1 || list[i+1].project != a.project
		lines = append(lines, agentLine{agent: a, last: last, tag: tabTag(a, list)})
		if task := a.project.tabs[a.tab].terms[a.term].task; task != "" {
			lines = append(lines, agentLine{agent: a, last: last, task: task})
		}
	}
	return lines
}

// tabTag is the tab of a as the tab bar numbers it, "#2", with its place in the
// tab when other agents share it: "#2[1]".
func tabTag(a agent, list []agent) string {
	together := 0
	for _, other := range list {
		if other.project == a.project && other.tab == a.tab {
			together++
		}
	}
	if together > 1 {
		return fmt.Sprintf("#%d[%d]", a.tab+1, a.term+1)
	}
	return fmt.Sprintf("#%d", a.tab+1)
}

// agentName is the name the user gave the tab of a, or else what runs in it.
func agentName(a agent) string {
	return termsafe.Clean(cmp.Or(a.project.tabs[a.tab].title, a.name))
}

// agentOf finds the agent that runs in t, among all of them.
func (w *workspace) agentOf(t *terminal) (a agent, list []agent, ok bool) {
	list = w.agents()
	i := slices.IndexFunc(list, func(a agent) bool { return a.project.tabs[a.tab].terms[a.term] == t })
	if i < 0 {
		return agent{}, list, false
	}
	return list[i], list, true
}

// watching reports whether the user is at t: typing into it, in a window that
// has the focus for all the terminal tells.
func (w *workspace) watching(t *terminal) bool {
	return w.typing && !w.blurred && w.dialog == nil && !w.help && !w.cardOpen() && t == w.focused()
}

// nextRead schedules the next read of the agents' screens.
func nextRead() tea.Cmd {
	return tea.Tick(readEvery, func(at time.Time) tea.Msg { return statusMsg{at} })
}

// readStates takes note of what each agent is doing, in sight or not, and
// returns the most pressing news of those the user is not watching; see observe.
func (w *workspace) readStates(now time.Time) state {
	news, _, _ := w.readNews(now)
	return news
}

// readNews is readStates, with the agent that the news is from, and the most
// pressing news of the agent in sight, which is only to be heard: the user is
// looking at it, so it is told by sound and not by the balloon or the inbox.
func (w *workspace) readNews(now time.Time) (news state, from *terminal, seen state) {
	w.locate()
	for _, t := range w.terms() {
		if p, ok := t.pane.(screenPane); ok && isAgent(t) {
			t.title, t.progress = "", false
			if tp, ok := t.pane.(titlePane); ok {
				t.title = tp.ProgramTitle()
			}
			if pp, ok := t.pane.(progressPane); ok {
				t.progress = pp.InProgress()
			}
			if cp, ok := t.pane.(callPane); ok {
				if n := cp.Calls(); n != t.calls {
					t.calls = n
					t.activity.called = t.activity.called || t.activity.hush == 0
				}
			}
			t.activity.hush = max(t.activity.hush-1, 0)
			t.said, t.saying = 0, false
			if sp, ok := t.pane.(sayingPane); ok {
				t.said, t.saying = sp.Said()
			}
			told := t.observe(t.see(p.Screen()), now)
			switch {
			case w.watching(t):
				seen = max(seen, told)
			case told > news:
				news, from = told, t
			}
		} else {
			t.forget()
		}
	}
	return news, from, seen
}

// show goes to an agent's terminal.
func (w *workspace) show(a agent) {
	w.cursor = slices.Index(w.projects, a.project) + 1
	a.project.active = a.tab
	a.project.tabs[a.tab].focus = a.term
	w.typing = true
}

// attend goes to the agent that needs the user the most: one that waits, then
// one that failed, then one that is done; among equals, the next one down the
// list. Typing into one of them, it goes to another.
func (w *workspace) attend() {
	list := w.agents()
	current := slices.IndexFunc(list, w.isFocused)
	best, most := -1, stateWorking
	for i := range list {
		j := (current + 1 + i) % len(list)
		if j == current && w.typing {
			continue
		}
		a := list[j]
		if s := a.project.tabs[a.tab].terms[a.term].shown(); s > most {
			best, most = j, s
		}
	}
	if best >= 0 {
		w.show(list[best])
	}
}

// waiting counts the agents that wait for the user.
func (w *workspace) waiting() (n int) {
	for _, t := range w.terms() {
		if isAgent(t) && t.shown() == stateWaiting {
			n++
		}
	}
	return n
}

// toggleSidebar hides or shows the sidebar.
func (w *workspace) toggleSidebar() {
	w.collapsed = !w.collapsed
	w.resize()
}

// saveEvery spaces out the saves that follow the terminals' output, which says
// where they moved to.
const saveEvery = time.Second

// Update handles the messages. Then it opens the terminals the user went into,
// saves what changed, starts reading the agents' screens once there is one, and
// plays the welcome again when it comes back into sight.
func (w *workspace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	away := w.selected() != nil
	before := w.focused()
	model, cmd := w.update(msg)
	w.keepScroll()
	// The focus moved within a zoomed tab: the one now in sight takes its size.
	if p := w.selected(); p != nil && p.current().zoomed() && w.focused() != before {
		w.resizeTab(p.current())
	}
	if w.typing && w.dialog == nil {
		w.wake()
	}
	switch msg.(type) {
	case animMsg, blinkMsg, scrambleMsg, statusMsg, updateMsg, checkDueMsg, motionMsg, moonMsg, barEdgeMsg, summonMsg, fireMsg, spellMsg, tea.MouseMotionMsg: // nothing to remember
	case redrawMsg:
		if time.Since(w.savedAt) >= saveEvery {
			w.savedAt = time.Now()
			w.save()
		}
	default:
		w.save()
	}
	if w.typing && w.dialog == nil && !w.help && !w.cardOpen() {
		switch msg.(type) {
		case tea.KeyPressMsg, tea.PasteMsg, tea.MouseClickMsg:
			w.focused().done = false // the user is back
			w.focused().activity.touched = true
			w.focused().activity.called = false // and has answered the call
			w.focused().activity.hush = callHush
			w.focused().heard()
			if k, ok := msg.(tea.KeyPressMsg); ok && (k.Keystroke() == "esc" || k.Keystroke() == "ctrl+c") {
				w.focused().interrupted()
			}
		case tea.MouseMsg:
			w.focused().activity.touched = true
		}
	}
	cmd = tea.Batch(cmd, w.creditIntro())
	if !w.reading && (len(w.agents()) > 0 || w.queuedAny()) {
		w.reading = true
		cmd = tea.Batch(cmd, nextRead())
	}
	if away && w.selected() == nil {
		cmd = tea.Batch(cmd, w.animate())
	}
	if w.moonFrame > 0 && !w.flashing { // a tab went to rest, however it went
		w.flashing = true
		cmd = tea.Batch(cmd, moonTick())
	}
	if !w.summoning && w.summoningAny() {
		w.summoning = true
		cmd = tea.Batch(cmd, summonTick())
	}
	cmd = tea.Batch(cmd, w.kindle(), w.afterPlugins(), w.pace(msg))
	if s := w.spelling; s != nil && !w.spellOn {
		w.spellOn = true
		cmd = tea.Batch(cmd, s.tick())
	}
	return model, cmd
}

// keepScroll takes note of how far the lists are scrolled. They move only to
// keep the selection in sight, so what is clicked or dragged stays in its place.
func (w *workspace) keepScroll() {
	w.top = w.sidebarRows().first
	if p := w.selected(); p != nil {
		if !p.byHand() { // the user went to another tab: the bar follows it again
			p.scrolled = nil
		}
		if first, _, ok := w.tabsInSight(p); ok {
			p.top = first
		}
	}
}

// update handles the keys, the mouse, the screen size and the terminals'
// changes.
func (w *workspace) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case animMsg:
		return w, w.step(msg)
	case updateMsg:
		return w, w.noteUpdate(msg)
	case iconsDoneMsg:
		w.iconsDone(msg)
	case checkDueMsg:
		return w, w.checkIfDue(msg.seq)
	case uncopiedMsg:
		if msg.n != w.copyCount {
			break
		}
		if w.copiedOn == w.openCard {
			w.say("")
		}
		if strings.HasPrefix(w.note, "copied ") {
			w.note = ""
		}
	case copiedMsg:
		if msg.err != nil && !w.copies {
			w.note = "not pasting? Shift+drag selects"
			if w.copiedOn == w.openCard {
				w.say(w.note)
			}
			w.copiedOn = nil // the card keeps a warning until the user goes on
		}
	case tea.FocusMsg:
		w.blurred = false
	case tea.BlurMsg:
		w.blurred = true
	case redrawMsg:
		w.reapEnded()
		w.locate() // an agent may have just started
		return w, w.waitForChange()
	case edgeMsg:
		return w, w.roll(msg.s)
	case noteMsg:
		return w, w.stepNote()
	case moonMsg:
		return w, w.stepMoon()
	case summonMsg:
		return w, w.stepSummon()
	case fireMsg:
		return w, w.stepFire(msg)
	case spellMsg:
		cmd := w.stepSpell(msg.s)
		if cmd == nil {
			w.spellOn = false
		}
		return w, cmd
	case barEdgeMsg:
		return w, w.stepEnd(msg.held)
	case scrambleMsg:
		return w, w.scrambleStep()
	case blinkMsg:
		return w, blinkTick(w.blinkSince) // the screen is drawn again after each message
	case statusMsg:
		news, from, seen := w.readNews(msg.at)
		w.dropStaleNotes()
		w.markSeen(msg.at)
		if news != stateRunning {
			seen = stateRunning // one sound at a time: that of the agent out of sight
		}
		sound := tea.Batch(w.announce(news, from, msg.at), w.chime(seen), w.suggest(msg.at))
		w.spin++
		w.typeQueued(msg.at)
		if len(w.agents()) == 0 && !w.queuedAny() {
			w.reading = false
			return w, sound
		}
		return w, tea.Batch(sound, nextRead())
	case appChosenMsg:
		return w, w.appChosen(msg)
	case plugins.Msg:
		return w, w.deliver(msg)
	case tea.BackgroundColorMsg:
		// One that does not answer is taken for dark, as most are.
		ui.Light = w.background == nil && !msg.IsDark()
		return w, nil
	case tea.ColorProfileMsg:
		ui.Few = msg.Profile == colorprofile.ANSI
		return w, nil
	case tea.WindowSizeMsg:
		w.width, w.height = msg.Width, msg.Height
		w.selecting, w.passing, w.bar = nil, nil, nil // their terminal is not where it was
		w.forgetCopy()
		w.resize()
		w.reopen() // the first time there is a size to give them
		if w.editing() {
			w.fitField()
		}
		if w.openCard != nil {
			w.openCard.Update(msg)
		}
		w.menuOpen() // the menu of a tab closes with no room left for it
	case tea.PasteMsg:
		switch {
		case w.editing():
			return w, w.edit(msg)
		case w.openCard != nil:
			return w, w.openCard.Update(msg)
		case w.typing && w.dialog == nil && !w.help && w.tabMenu == nil:
			if t := w.focused(); isAgent(t) {
				t.write(msg.Content)
			}
			w.focused().pane.Paste(msg.Content)
		}
	case feedbackOpenedMsg:
		return w, w.feedbackOpened(msg)
	case tea.MouseMsg:
		cmd := w.mouse(msg)
		return w, tea.Batch(cmd, w.pointer(msg.Mouse()), w.creditMouse(msg.Mouse()))
	case tea.KeyPressMsg:
		w.held, w.sizing, w.selecting, w.passing, w.bar, w.note = nil, nil, nil, nil, nil, ""
		w.forgetCopy()
		w.agentSizing, w.sideBar = false, nil
		w.noteOptionKey(msg)
		if w.inboxOpen && ouijaKey(msg) {
			w.inboxOpen = false // the key is for ouija, and goes on to do its part
		}
		if w.limboOpen && limboLets(msg) {
			w.limboOpen = false // and from Limbo too
		}
		// The menu of a tab does the same, and lets Alt+Shift+I through too.
		if w.tabMenu != nil && (ouijaKey(msg) || isKey(msg, "alt+shift+i")) {
			w.tabMenu = nil
		}
		own := w.openCard != nil && isKey(msg, w.openedBy.Info().Chord) // that of the open card
		if w.openCard != nil && ouijaKey(msg) && !isKey(msg, "ctrl+q") && !own {
			w.closeCard()
		}
		chord := w.pluginFor(func(i plugins.Info) bool { return isKey(msg, i.Chord) })
		switch {
		case w.help: // any key closes it
			w.help = false
		case w.dialog != nil:
			return w, w.dialogKey(msg)
		case w.menuOpen():
			return w, w.tabMenuKey(msg)
		case w.inboxOpen:
			return w, w.inboxKey(msg)
		case w.limboOpen:
			return w, w.limboKey(msg)
		// A card keeps the keys but the chords of ouija, which close it and do
		// their part.
		case w.openCard != nil && (!ouijaKey(msg) || isKey(msg, "ctrl+q") || own):
			if own {
				w.closeCard()
				break
			}
			return w, w.openCard.Update(msg)
		case chord != nil:
			return w, w.openPlugin(chord)
		case isKey(msg, "alt+shift+i"):
			w.openInbox()
		case isKey(msg, "alt+shift+o"):
			w.openLimbo()
		case isKey(msg, "alt+shift+f"):
			return w, w.askSwitch()
		case isKey(msg, "alt+shift+s"):
			return w, w.askFind()
		case w.scrollKey(msg):
		case w.jump(msg):
		case !w.typing:
			return w, w.menuKey(msg.String())
		case msg.String() == "ctrl+q": // the one key ouija keeps
			w.typing = false
		default:
			w.focused().reopen, w.focused().queued = nil, "" // the user has the terminal now
			if t := w.focused(); isAgent(t) {
				shown := ""
				if p, ok := t.pane.(promptPane); ok && msg.Keystroke() == "enter" {
					shown = p.Prompt() // before the key takes it away
				}
				t.typed(msg, shown)
			} else if p, ok := t.pane.(linePane); ok && t.command == "" && msg.Keystroke() == "enter" {
				t.entered, t.ourLine = p.Line(), false // before the shell takes it
			}
			w.focused().pane.SendKey(msg)
		}
	default:
		// The field replies to itself, to paste and to blink its cursor.
		if w.openCard != nil && w.dialog == nil {
			return w, w.openCard.Update(msg)
		}
		if w.editing() {
			return w, w.edit(msg)
		}
	}
	return w, nil
}

// dialogKey answers the dialog. A box with a field keeps every key but enter
// and esc for it.
func (w *workspace) dialogKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if w.editing() {
		switch key {
		case "enter":
			return w.answer(true)
		case "esc":
			return w.answer(false)
		case "up", "ctrl+p", "down", "ctrl+n":
			if move := w.dialog.onMove; move != nil {
				move(map[bool]int{true: -1, false: 1}[key == "up" || key == "ctrl+p"])
				return nil
			}
		}
		cmd := w.edit(msg)
		if w.dialog.onEdit != nil {
			w.dialog.onEdit()
		}
		return cmd
	}
	switch key {
	case "y":
		return w.answer(true)
	case "n", "esc":
		return w.answer(false)
	case "left", "right", "tab", "h", "l":
		w.dialog.onAction = !w.dialog.onAction
	case "enter":
		return w.answer(w.dialog.onAction)
	}
	return nil
}

// step moves i by d around a list of n items.
func step(i, d, n int) int { return (i + d + n) % n }

// jump changes tab or project, or goes to who needs the user, with the keys that
// work from a terminal too, and reports whether k was one of them.
func (w *workspace) jump(k tea.KeyPressMsg) bool {
	k.Mod &^= lockMods
	var tabs, projects int
	switch k.Keystroke() {
	case "alt+shift+left":
		tabs = -1
	case "alt+shift+right":
		tabs = 1
	case "alt+shift+up":
		projects = -1
	case "alt+shift+down":
		projects = 1
	case "alt+shift+a":
		w.attend()
		return true
	case "alt+shift+z":
		if p := w.selected(); p != nil {
			w.zoom(p)
		}
		return true
	case "alt+shift+t":
		w.reopenClosed()
		return true
	default:
		return false
	}
	p := w.selected()
	switch {
	case tabs != 0 && p != nil:
		p.active = step(p.active, tabs, len(p.tabs))
	case projects != 0 && len(w.projects) > 0:
		at := w.cursor - 1
		if p == nil && projects > 0 {
			at = -1
		} else if p == nil {
			at = 0
		}
		w.cursor = step(at, projects, len(w.projects)) + 1
	}
	return true
}

func (w *workspace) menuKey(key string) tea.Cmd {
	p := w.selected()
	if t := w.pluginFor(func(i plugins.Info) bool { return i.Letter == key }); t != nil {
		return w.openPlugin(t)
	}
	switch key {
	case "up", "k":
		w.cursor = max(w.cursor-1, 0)
	case "down", "j":
		w.cursor = min(w.cursor+1, len(w.projects))
	case "n":
		w.newProject()
	case "i":
		w.openInbox()
	case "O":
		w.openLimbo()
	case "T":
		w.reopenClosed()
	case "C":
		return w.askReopen()
	case "/":
		return w.askSwitch()
	case "f", "ctrl+f":
		return w.askFind()
	case "a":
		w.attend()
		return nil
	case "b":
		w.toggleSidebar()
	case "m":
		w.toggleMute()
	case "[":
		return w.stepVolume(-1)
	case "]":
		return w.stepVolume(1)
	case "?":
		w.help = true
	case "F":
		return w.askFeedback()
	case "u":
		return w.actOnUpdate()
	case "q", "ctrl+q", "ctrl+c":
		return w.askQuit()
	case "enter":
		if p == nil {
			w.newProject()
		} else {
			w.typing = true
		}
	}
	if p == nil {
		return nil
	}
	t := p.current()
	switch key {
	case "left", "h":
		p.active = step(p.active, -1, len(p.tabs))
	case "right", "l":
		p.active = step(p.active, 1, len(p.tabs))
	case "tab":
		t.focus = step(t.focus, 1, len(t.terms))
	case "shift+tab":
		t.focus = step(t.focus, -1, len(t.terms))
	case "t":
		w.newTab(p, t.current().dir)
	case "s":
		w.split(p)
	case "z":
		w.zoom(p)
	case "<":
		w.nudge(t, -1, 0)
	case ">":
		w.nudge(t, 1, 0)
	case "-":
		w.nudge(t, 0, -1)
	case "+":
		w.nudge(t, 0, 1)
	case "=":
		w.evenOut(t)
	case "shift+up", "K":
		w.moveProject(p, w.cursor-2)
	case "shift+down", "J":
		w.moveProject(p, w.cursor)
	case "shift+left", "H":
		w.moveTab(p, t, p.active-1)
	case "shift+right", "L":
		w.moveTab(p, t, p.active+1)
	case "p":
		w.pinTab(p, t)
	case "P":
		w.pinProject(p)
	case "x":
		w.askCloseTerm(p, p.active, t.focus)
	case "o":
		w.askRest(p, p.active)
	case "d", "delete":
		w.askDelete(p)
	case "r":
		return w.askRenameTab(p, p.active)
	case "R":
		return w.askRenameProject(p)
	case "N":
		return w.askRenamePane(p, p.active, t.focus)
	}
	return nil
}

// mouse acts on the dialog, the sidebar, the tab bar and the terminals.
func (w *workspace) mouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	_, click := msg.(tea.MouseClickMsg)
	left := click && m.Button == tea.MouseLeft
	right := click && m.Button == tea.MouseRight
	w.mouseAt = Rect{X: m.X, Y: m.Y, W: 1, H: 1}
	if _, wheel := msg.(tea.MouseWheelMsg); wheel || click && !right {
		w.forgetCopy() // the screen is not as it was, or the click is for something else
	}
	if cmd, taken := w.dragMouse(msg); taken {
		return cmd
	}
	if w.sideBarMouse(msg) {
		return nil
	}
	if w.agentSizeMouse(msg) {
		return nil
	}
	if w.sizeMouse(msg) {
		return nil
	}
	if cmd, taken := w.selectMouse(msg); taken {
		return cmd
	}
	if w.passMouse(msg) || w.barMouse(msg) {
		return nil
	}
	if w.selected() == nil && w.dialog == nil && !w.help {
		w.stir(m.X, m.Y, left)
	}
	// The mouse moving on its own only lights what it is over.
	if _, motion := msg.(tea.MouseMotionMsg); motion && m.Button == tea.MouseNone {
		if c, ok := w.openCard.(plugins.Dragger); ok {
			c.LetGo()
		}
		return nil
	}
	if click {
		w.note = ""
	}
	if w.help {
		if click {
			w.help = false
		}
		return nil
	}
	if click && w.throughCard(m) {
		w.closeCard() // and the click goes on, to where it was aimed
	}
	// Before the dialog: an item may open one, and the release is still the menu's.
	if cmd, taken := w.tabMenuMouse(msg); taken {
		return cmd
	}
	// The release of a click on the inbox or Limbo is theirs, even once the click
	// opened a dialog; the rest is the dialog's while it is open.
	_, release := msg.(tea.MouseReleaseMsg)
	if (release || w.dialog == nil) && (w.noticeMouse(msg) || w.limboMouse(msg)) {
		return nil
	}
	// The toolbar is in sight under a card, so it takes its clicks first.
	if _, click := msg.(tea.MouseClickMsg); click && msg.Mouse().Button == tea.MouseLeft &&
		w.dialog == nil && w.tabMenu == nil && !w.help {
		if t, ok := w.pluginAt(msg.Mouse().X, msg.Mouse().Y); ok {
			return w.clickPlugin(t)
		}
		if w.creditRect().Has(msg.Mouse().X, msg.Mouse().Y) {
			return w.openCredit()
		}
		if w.feedbackRect().Has(msg.Mouse().X, msg.Mouse().Y) {
			return w.askFeedback()
		}
	}
	if w.openCard != nil && w.dialog == nil {
		return w.openCard.Update(msg)
	}
	if w.dialog != nil {
		box, yes, no := w.dialogLayout()
		if p := w.dialog.pick; left && p != nil {
			if i := m.Y - box.Y - pickRow; i >= 0 && i < p.rows && p.first+i < len(p.shown) &&
				m.X > box.X && m.X < box.X+box.W-1 {
				p.at = p.first + i
				return w.answer(true)
			}
		}
		switch {
		case left && yes.Has(m.X, m.Y):
			return w.answer(true)
		case left && no.Has(m.X, m.Y):
			return w.answer(false)
		}
		return nil
	}
	a := w.layout()
	switch p := w.selected(); {
	case a.side.Has(m.X, m.Y):
		return w.sidebarMouse(msg)
	case w.railShown() && m.X <= railW:
		return w.railMouse(msg)
	case left && w.collapsed && m.Y == w.logoRow() && m.X < w.expanderWidth():
		w.toggleSidebar()
	case p == nil:
		_, button, agents := w.welcome()
		switch {
		case !left:
		case button.Has(m.X, m.Y):
			w.newProject()
		case w.logoAt.Has(m.X, m.Y):
			w.answerClick() // the board answers
		default:
			for _, a := range agents {
				if a.place.Has(m.X, m.Y) {
					name := a.name
					if !w.spell(strings.ToUpper(name), 0, func() { w.startAgent(name) }) {
						w.startAgent(name)
					}
					break
				}
			}
		}
	case a.tabs.Has(m.X, m.Y):
		if _, wheel := msg.(tea.MouseWheelMsg); wheel {
			w.wheelBar(p, m.Button)
		}
		if left || right {
			return w.barClick(p, m.X, m.Button)
		}
	case left && w.grabDivider(p.current(), m.X, m.Y):
	default:
		return w.paneMouse(p, msg)
	}
	return nil
}

// handScroll is what was selected when the wheel scrolled a list of the sidebar:
// moving to another one makes the list follow the selection again.
type handScroll struct {
	cursor  int
	focused *terminal
}

func (w *workspace) byWheel(h *handScroll) bool {
	return h != nil && h.cursor == w.cursor && h.focused == w.focused()
}

// wheelSidebar scrolls the list under the mouse by one, whether typing or not,
// and reports whether it had anything out of sight.
func (w *workspace) wheelSidebar(y, by int) bool {
	s := w.sidebarRows()
	hand := &handScroll{w.cursor, w.focused()}
	if s.showAgents && y >= s.agentTop-3 {
		last := len(w.agentLines()) - s.agents
		if last <= 0 {
			return false
		}
		w.agentFrom, w.agentHand = min(max(s.agentFirst+by, 0), last), hand
		return true
	}
	last := len(w.projects) - s.count
	if s.count == 0 || last <= 0 {
		return false
	}
	w.top, w.listHand = min(max(s.first+by, 0), last), hand
	return true
}

// wheelStep is which way a turn of the wheel moves a list of the sidebar.
func wheelStep(b tea.MouseButton) int {
	switch b {
	case tea.MouseWheelUp:
		return -1
	case tea.MouseWheelDown:
		return 1
	}
	return 0
}

// sidebarMouse acts on the sidebar. The right button only renames projects.
func (w *workspace) sidebarMouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		by := wheelStep(m.Button)
		// With everything in sight, the wheel moves the selection in the menu.
		if by != 0 && !w.wheelSidebar(m.Y, by) && !w.typing {
			w.cursor = min(max(w.cursor+by, 0), len(w.projects))
		}
		return nil
	}
	if _, click := msg.(tea.MouseClickMsg); !click || m.Button != tea.MouseLeft && m.Button != tea.MouseRight {
		return nil
	}
	side := w.layout().side
	s := w.sidebarRows()
	project, agentAt := s.first+(m.Y-listRow)/cardRows, s.agentFirst+m.Y-s.agentTop
	onCard := m.Y >= listRow && project < s.first+s.count
	if m.Button == tea.MouseRight {
		if onCard {
			return w.askRenameProject(w.projects[project])
		}
		return nil
	}
	if cmd, hit := w.soundClick(side.W, m.X, m.Y); hit {
		return cmd
	}
	switch {
	case w.grabSideBar(m):
	case w.grabAgentRule(m.X, m.Y):
	case w.muteButton(side.W).Has(m.X, m.Y):
		w.toggleMute()
	case w.searchButton(side.W).Has(m.X, m.Y):
		return w.askSwitch()
	case m.Y == w.logoRow() && m.X >= side.W-closeWidth-1:
		w.toggleSidebar()
	case (w.canApply() || w.hasProblem()) && w.updatePlace().Has(m.X, m.Y):
		return w.actOnUpdate()
	case m.Y == buttonRow:
		w.newProject()
	case onCard:
		y := listRow + (project-s.first)*cardRows
		switch {
		case w.cardPin(side.W, y).Has(m.X, m.Y):
			w.pinProject(w.projects[project])
		case deleteButton(side.W, y).Has(m.X, m.Y):
			w.askDelete(w.projects[project])
		default:
			w.cursor, w.typing = project+1, true
			w.held = &drag{project: w.projects[project]}
		}
	case s.agents > 0 && m.Y >= s.agentTop && agentAt < s.agentFirst+s.agents:
		if l := w.agentLines()[agentAt]; l.folder {
			w.cursor, w.typing = slices.Index(w.projects, l.project)+1, true
			w.held = &drag{project: l.project, header: true} // a drag moves it
		} else {
			held := &drag{project: l.project, agent: l.project.tabs[l.tab].terms[l.term]}
			w.show(l.agent)
			w.held = held // a drag moves it
		}
	default:
		w.typing = false
	}
	return nil
}

// barClick acts on a click at the column x of the tab bar. The right button only
// opens the menu of a tab.
func (w *workspace) barClick(p *project, x int, button tea.MouseButton) tea.Cmd {
	for _, l := range w.tabLabels(p) {
		end := l.x + l.width()
		switch {
		case x < l.x || x >= end:
		case button == tea.MouseRight:
			if l.tab >= 0 {
				w.openTabMenu(p, l.tab)
			}
		case l.tab == addTab:
			w.newTab(p, p.current().current().dir)
		case l.tab == addSplit:
			w.split(p)
		case l.tab == reopenTab:
			return w.clickReopen()
		case l.tab == moreLeft:
			w.scrollBar(p, -1)
		case l.tab == moreRight:
			w.scrollBar(p, 1)
		case x == end-2:
			w.askCloseTab(p, l.tab)
		case x == w.icons.pinAt(end):
			w.pinTab(p, p.tabs[l.tab])
		default:
			p.active, w.typing = l.tab, true
			w.held = &drag{project: p, tab: p.tabs[l.tab], from: l.tab}
		}
	}
	return nil
}

// paneMouse acts on the terminals: a click goes into one, or closes it, a drag
// may select its text, and what else happens over its screen is passed on. A
// right click on a header, short of the ×, asks for the terminal's name, and
// leaves the focus where it is.
func (w *workspace) paneMouse(p *project, msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	t := p.current()
	_, click := msg.(tea.MouseClickMsg)
	_, wheel := msg.(tea.MouseWheelMsg)
	for i, box := range w.boxes(t) {
		if !box.Has(m.X, m.Y) {
			continue
		}
		if click {
			if m.Button == tea.MouseLeft && headerButton(box).Has(m.X, m.Y) {
				w.askCloseTerm(p, p.active, i)
				return nil
			}
			if m.Button == tea.MouseRight && m.Y == box.Y+1 && m.X > box.X && m.X < box.X+box.W-1 &&
				!headerButton(box).Has(m.X, m.Y) {
				return w.askRenamePane(p, p.active, i)
			}
			t.focus, w.typing = i, true
		}
		screen := inside(box)
		if click && m.Button == tea.MouseRight && screen.Has(m.X, m.Y) && w.openTextMenu(p, t, t.terms[i], screen, m) {
			return nil
		}
		if click && m.Button == tea.MouseLeft && w.grabBar(t, i, box, m) {
			t.focus, w.typing = i, true
			return nil
		}
		if click && m.Button == tea.MouseLeft && screen.Has(m.X, m.Y) && selectable(t.terms[i]) {
			w.selecting = startSelection(t.terms[i], screen, m.X, m.Y)
			return nil
		}
		if click && m.Button == tea.MouseLeft && screen.Has(m.X, m.Y) && keepsDrag(t.terms[i]) {
			w.passing = &passing{term: t.terms[i], screen: screen, from: cell{m.X - screen.X, m.Y - screen.Y}}
		}
		// With shift the wheel scrolls the output of ouija, though the program
		// asked for the mouse, as in the terminals that hold the history.
		if r, ok := t.terms[i].pane.(rollPane); ok && wheel && m.Mod.Contains(tea.ModShift) && screen.Has(m.X, m.Y) {
			switch m.Button {
			case tea.MouseWheelUp:
				r.Roll(wheelLines)
			case tea.MouseWheelDown:
				r.Roll(-wheelLines)
			}
			return nil
		}
		pane, ok := t.terms[i].pane.(mousePane)
		// Only the wheel reaches a terminal the keys do not go to.
		if !ok || !screen.Has(m.X, m.Y) || !(wheel || w.typing && i == t.focus) {
			return nil
		}
		event := uv.Mouse{X: m.X - screen.X, Y: m.Y - screen.Y, Button: m.Button, Mod: m.Mod}
		switch msg.(type) {
		case tea.MouseClickMsg:
			pane.SendMouse(uv.MouseClickEvent(event))
		case tea.MouseReleaseMsg:
			pane.SendMouse(uv.MouseReleaseEvent(event))
		case tea.MouseWheelMsg:
			pane.Wheel(uv.MouseWheelEvent(event))
		case tea.MouseMotionMsg:
			pane.SendMouse(uv.MouseMotionEvent(event))
		}
		return nil
	}
	return nil
}

// scrollKey scrolls the focused terminal back through its output by a page with
// shift+pgup, and forward with shift+pgdown, whether it is typed into or not, and
// whatever the program does with the mouse and the wheel: it is the way to the
// history when they go elsewhere. It reports whether it took the key.
func (w *workspace) scrollKey(msg tea.KeyPressMsg) bool {
	dir := 0
	switch msg.String() {
	case "shift+pgup":
		dir = 1
	case "shift+pgdown":
		dir = -1
	default:
		return false
	}
	p, t := w.selected(), w.focused()
	if p == nil || t == nil {
		return false
	}
	if r, ok := t.pane.(rollPane); ok {
		page := 1
		if boxes := w.boxes(p.current()); p.current().focus < len(boxes) {
			page = max(inside(boxes[p.current().focus]).H-1, 1)
		}
		r.Roll(dir * page)
	}
	return true // the terminal never sees it: it is not a key of the program
}

// locate notes where each terminal is now and what it runs.
func (w *workspace) locate() {
	for _, t := range w.terms() {
		l, ok := t.pane.(locatedPane)
		if !ok {
			continue
		}
		dir, command := l.Location()
		if command != t.command {
			t.forget()
			// What the program set belongs to the one that is gone.
			if p, ok := t.pane.(progressPane); ok {
				p.ResetSignals()
			}
			t.located, t.otherAccount = false, false
			if isAgentName(command) {
				t.launcher = launcherIn(t.entered, command)
				if t.ourLine {
					t.args = t.enteredArgs
				} else {
					t.args = launchArgs(t.entered, t.launcher)
				}
			}
		}
		if dir != "" {
			t.dir, t.located = dir, true // an ended terminal keeps its last one
		}
		t.command = command
		if t.reopen != nil && isAgent(t) && t.command == t.reopen.Name {
			// It is back, in the folder it was saved with.
			t.record, t.reopen, t.located = *t.reopen, nil, true
		}
	}
}

// branch is the git branch of dir, read again once it is old.
func (w *workspace) branch(dir string) string {
	b, ok := w.branches[dir]
	if !ok || time.Since(b.read) > branchAge {
		b = branch{gitBranch(dir), time.Now()}
		w.branches[dir] = b
	}
	return b.name
}

// within reports whether path is dir or inside it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}
