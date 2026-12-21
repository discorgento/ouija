// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package workspace is the screen bare `ouija` opens: projects with tabs of
// terminals, each command in its own pseudo-terminal, drawn in one Bubble Tea
// program.
package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/xpty"
)

const (
	// historyKeep is how many lines of output a terminal remembers, and
	// historySlack how many more it holds before the oldest are cut off together.
	historyKeep  = 10000
	historySlack = 2000

	// drainTimeout bounds the wait for the last output of an exited process. A
	// background child it left behind can keep the terminal open for ever.
	drainTimeout = 500 * time.Millisecond
	// hangUpGrace is how long a program has to end after the hangup before it is
	// killed.
	hangUpGrace = 300 * time.Millisecond
	// closeTimeout bounds each wait of Close.
	closeTimeout = 500 * time.Millisecond
	// inputQueue is how many chunks of input wait for a program that is not
	// reading before the sender blocks.
	inputQueue = 1024
	// lockMods are keyboard states, not modifiers: the emulator matches keys
	// exactly, so Enter with Num Lock on would send nothing.
	lockMods = tea.ModCapsLock | tea.ModNumLock | tea.ModScrollLock
	// wheelLines is how far one turn of the mouse wheel goes.
	wheelLines = 3
)

// mouseModes are the modes in which a program asks for the mouse.
var mouseModes = []ansi.Mode{ansi.ModeMouseX10, ansi.ModeMouseNormal, ansi.ModeMouseHighlight,
	ansi.ModeMouseButtonEvent, ansi.ModeMouseAnyEvent}

// Pane is one command running in its own pseudo-terminal, with a terminal
// emulator that keeps its screen.
type Pane struct {
	Title string
	id    string // names it to `ouija status`, in paneEnv
	cmd   *exec.Cmd
	pty   xpty.Pty
	emu   *cvt.SafeEmulator
	done  chan struct{} // closed when the process exits
	err   error         // the process's exit error, read after done
	// started is when the process began; ended is when it exited, set before
	// done closes and so read only after it.
	started, ended time.Time

	outputDone chan struct{} // closed when nothing writes to emu any more
	inputDone  chan struct{} // closed when nothing reads from emu any more
	closeOnce  sync.Once

	lastOut atomic.Int64  // when the program last wrote, as UnixNano
	title   atomic.Value  // the title the program gave the terminal (a string)
	working atomic.Bool   // the program says, with OSC 9;4, that it is in progress
	calls   atomic.Uint64 // how many times it has called for the user: a bell or a notification
	mouse   atomic.Uint32 // a bit for each of mouseModes that is on
	// back is how many lines up the screen is scrolled, when the scrollback
	// had length lines and dropped had gone off the top of it. All three belong
	// to whoever draws and types.
	back, length int
	seen         int64

	// The history keeps keep lines. The emulator is given slack more, and the
	// excess is cut off the top in one go after a piece of output, which counts
	// what went (dropped), so that a line has a place in all that was ever
	// written that does not change when the oldest lines leave. historyMu keeps
	// the cutting and the count together for whoever reads them.
	keep, slack int
	historyMu   sync.Mutex
	dropped     int64

	// The program is told the size once it has stopped changing: see Resize.
	sizeMu       sync.Mutex
	sizeTimer    *time.Timer
	sizeW, sizeH int // the last size the program was given
}

// StartPane starts argv in dir on a w×h terminal. changed is signalled
// (non-blocking) every time the screen may have changed.
func StartPane(argv []string, dir string, w, h int, changed chan<- struct{}) (*Pane, error) {
	if len(argv) == 0 {
		return nil, errors.New("empty command")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	// A name not found in PATH is known here, on every system: told as such,
	// not in the words of whatever would then fail to start it (ConPTY).
	if cmd.Err != nil {
		return nil, cmd.Err
	}
	w, h = max(w, 1), max(h, 1)
	p, err := xpty.NewPty(w, h)
	if err != nil {
		return nil, err
	}
	cmd.Dir = dir
	id := newPaneID()
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", paneEnv+"="+id)
	setControllingTerminal(cmd)
	if err := p.Start(cmd); err != nil {
		p.Close()
		return nil, err
	}
	// The child has its own copy of the slave side. While ours stays open,
	// reading never reaches the end of an exited program's output.
	if u, ok := p.(*xpty.UnixPty); ok {
		_ = u.Slave().Close()
	}
	pane := &Pane{Title: strings.Join(argv, " "), id: id, cmd: cmd, pty: p,
		emu: cvt.NewSafeEmulator(w, h), done: make(chan struct{}),
		outputDone: make(chan struct{}), inputDone: make(chan struct{}), sizeW: w, sizeH: h,
		keep: historyKeep, slack: historySlack, started: time.Now()}
	pane.emu.SetScrollbackSize(pane.keep + pane.slack)
	pane.lastOut.Store(time.Now().UnixNano())

	// Set before anything is written: the emulator calls these from Write.
	pane.emu.SetCallbacks(cvt.Callbacks{
		EnableMode: func(m ansi.Mode) {
			if i := slices.Index(mouseModes, m); i >= 0 {
				pane.mouse.Or(1 << i)
			}
		},
		DisableMode: func(m ansi.Mode) {
			if i := slices.Index(mouseModes, m); i >= 0 {
				pane.mouse.And(^uint32(1 << i))
			}
		},
	})

	notify := func() {
		select {
		case changed <- struct{}{}:
		default: // a redraw is already pending
		}
	}
	// 1) program output → emulator
	go func() {
		defer close(pane.outputDone)
		strs := stringFilter{
			onTitle:    func(s string) { pane.title.Store(s) },
			onProgress: func(on bool) { pane.working.Store(on) },
			onCall:     func() { pane.calls.Add(1) },
		}
		buf := make([]byte, 32*1024)
		for {
			n, err := p.Read(buf)
			if n > 0 {
				pane.lastOut.Store(time.Now().UnixNano())
				_, _ = pane.emu.Write(strs.filter(buf[:n]))
				pane.trim()
				notify()
			}
			if err != nil {
				return
			}
		}
	}()
	// 2) emulator → queue → program (keys and terminal replies). The emulator
	// writes into an unbuffered pipe while holding its lock. Reading it must
	// never wait for the program: a program blocked on its own output would
	// not read its input, and its output needs that same lock.
	input := make(chan []byte, inputQueue)
	go func() {
		defer close(pane.inputDone)
		defer close(input)
		buf := make([]byte, 32*1024)
		for {
			n, err := pane.emu.Read(buf)
			if n > 0 {
				input <- bytes.Clone(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		for b := range input {
			// After a failed write, keep emptying the queue.
			_, _ = p.Write(b)
		}
	}()
	// 3) wait for the process
	go func() {
		pane.err = xpty.WaitProcess(context.Background(), cmd)
		pane.ended = time.Now()
		wait(pane.outputDone, drainTimeout)
		close(pane.done)
		notify()
	}()
	return pane, nil
}

// resizeDelay is how long the size must hold still before the program is told.
const resizeDelay = 150 * time.Millisecond

// Quiet is how long the program has written nothing.
func (p *Pane) Quiet() time.Duration {
	return time.Since(time.Unix(0, p.lastOut.Load()))
}

// Resize changes the size of the emulator at once, so that the screen fits its
// place, and tells the program once the size has held still for resizeDelay.
// While a window is dragged it takes many sizes in a row, and a program that
// hears each one draws its text again at widths that are gone a moment later.
// It is not told of a size it already has.
func (p *Pane) Resize(w, h int) {
	p.keepEnd(h)
	p.emu.Resize(w, h)
	p.sizeMu.Lock()
	defer p.sizeMu.Unlock()
	if p.sizeTimer != nil {
		p.sizeTimer.Stop()
	}
	p.sizeTimer = time.AfterFunc(resizeDelay, func() {
		p.sizeMu.Lock()
		defer p.sizeMu.Unlock()
		if w != p.sizeW || h != p.sizeH {
			p.sizeW, p.sizeH = w, h
			_ = p.pty.Resize(w, h) // fails only once the terminal is gone
		}
	})
}

// keepEnd makes room for a screen h lines tall the way xterm does: lines that
// will not fit above the cursor go to the history, so the end of the output
// stays in sight. The emulator alone cuts the bottom off, and a program that
// is waiting for input, such as mysql, does not draw it again.
func (p *Pane) keepEnd(h int) {
	if p.Exited() || p.emu.IsAltScreen() || h < 1 {
		return
	}
	if k := p.emu.CursorPosition().Y - h + 1; k > 0 {
		_, _ = p.emu.Write([]byte(fmt.Sprintf("\x1b[%dS\x1b[%dA", k, k)))
	}
}

// SendKey types a key into the program.
func (p *Pane) SendKey(k tea.KeyPressMsg) {
	p.back = 0 // typing returns to the present
	if p.Exited() {
		return
	}
	k.Mod &^= lockMods
	k.IsRepeat = false
	if seq, ok := modifiedKey(k); ok {
		p.emu.SendText(seq)
		return
	}
	p.emu.SendKey(uv.KeyPressEvent(k))
}

// Paste pastes text into the program.
func (p *Pane) Paste(s string) {
	p.back = 0
	if !p.Exited() {
		p.emu.Paste(pasteSafe(s))
	}
}

// pasteSafe is text to paste with the control characters dropped, as xterm and
// Windows Terminal do. A paste that holds ESC [ 2 0 1 ~ would end the bracketed
// paste early, and what follows would reach the program as typed keys.
func pasteSafe(s string) string {
	if !strings.ContainsFunc(s, unsafePaste) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if unsafePaste(r) {
			return -1
		}
		return r
	}, s)
}

func unsafePaste(r rune) bool {
	return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0x7f || r >= 0x80 && r <= 0x9f
}

// SendMouse passes a mouse event, placed relative to the screen's top left
// corner, to a program that asked for them.
func (p *Pane) SendMouse(m uv.MouseEvent) {
	if !p.Exited() {
		p.emu.SendMouse(m)
	}
}

// TakesMouse reports whether a running program asked for the mouse.
func (p *Pane) TakesMouse() bool { return !p.Exited() && p.mouse.Load() != 0 }

// Wheel turns the mouse wheel over the screen. A program that asked for the
// mouse gets it; on the alternate screen the others get arrow keys, as in most
// terminals; otherwise the screen scrolls through what has left it.
func (p *Pane) Wheel(m uv.MouseWheelEvent) {
	direction := 0
	switch m.Mouse().Button {
	case uv.MouseWheelUp:
		direction = 1
	case uv.MouseWheelDown:
		direction = -1
	}
	switch {
	case p.mouse.Load() != 0:
		p.SendMouse(m)
	case direction == 0:
	case p.emu.IsAltScreen():
		arrow := uv.KeyUp
		if direction < 0 {
			arrow = uv.KeyDown
		}
		if !p.Exited() {
			for range wheelLines {
				p.emu.SendKey(uv.KeyPressEvent{Code: arrow})
			}
		}
	default:
		p.scrollTo(p.Scrolled() + direction*wheelLines)
	}
}

// Behind is how many lines the screen can be scrolled back through: none on the
// alternate screen, which keeps no lines.
func (p *Pane) Behind() int {
	if p.emu.IsAltScreen() {
		return 0
	}
	n, _ := p.history()
	return n
}

// Roll scrolls the screen n lines up, or down when n is negative, through what
// has left it, and reports whether it moved. The alternate screen has none.
func (p *Pane) Roll(n int) bool {
	if p.emu.IsAltScreen() {
		return false
	}
	before := p.Scrolled()
	p.scrollTo(before + n)
	return p.back != before
}

// scrollTo scrolls the screen back lines up, no further than the history goes.
func (p *Pane) scrollTo(back int) {
	n, dropped := p.history()
	p.back, p.length, p.seen = max(min(back, n), 0), n, dropped
}

// Top is the place of the first line in sight among all the lines that have
// been written, counting from the first: it holds still while output arrives,
// and when the oldest lines leave the history.
func (p *Pane) Top() int {
	back, n, dropped := p.scrolled()
	return int(dropped) + n - back
}

// Scrolled is how many lines up the screen is scrolled. Output that arrives
// meanwhile does not move what is in sight, until the lines in sight are the
// oldest, which are the ones that leave.
func (p *Pane) Scrolled() int {
	back, _, _ := p.scrolled()
	return back
}

// scrolled is Scrolled, with the size of the history and how many lines have
// left it, read together.
func (p *Pane) scrolled() (back, n int, dropped int64) {
	n, dropped = p.history()
	if p.back == 0 || p.emu.IsAltScreen() {
		return 0, n, dropped
	}
	// What was written since: what the history grew by, and what left it.
	p.back = max(min(p.back+n-p.length+int(dropped-p.seen), n), 0)
	p.length, p.seen = n, dropped
	return p.back, n, dropped
}

// history is how many lines the history holds, and how many have left it.
func (p *Pane) history() (n int, dropped int64) {
	p.historyMu.Lock()
	defer p.historyMu.Unlock()
	return p.emu.ScrollbackLen(), p.dropped
}

// trim cuts the history back to keep lines once it has grown by slack, and counts
// what it cut. Only the goroutine that writes the output calls it, so nothing is
// pushed in between.
func (p *Pane) trim() {
	p.historyMu.Lock()
	defer p.historyMu.Unlock()
	if over := p.emu.ScrollbackLen() - p.keep; over > 0 {
		p.emu.SetScrollbackSize(p.keep) // cuts the oldest
		p.emu.SetScrollbackSize(p.keep + p.slack)
		p.dropped += int64(over)
	}
}

// interpreters are the programs that run a script: an agent written in one is
// called by its script, not by them. MainThread is how node names its threads,
// and macOS calls Python by a capital.
var interpreters = regexp.MustCompile(`(?i)^(node|MainThread|bun|deno|py|python[0-9.]*)$`)

// programName is what a process is called: its name, or for one run by an
// interpreter (see interpreters) the script's. args are the arguments, each
// ended by a zero byte.
func programName(name, args string) string {
	if !interpreters.MatchString(name) {
		return name
	}
	for i, a := range strings.Split(args, "\x00") {
		switch {
		case i == 0 || a == "" || a == "run":
		case a == "-c": // code on the command line has no script to name
			return name
		case !strings.HasPrefix(a, "-"):
			base := filepath.Base(a)
			return strings.TrimSuffix(base, filepath.Ext(base))
		}
	}
	return name
}

// Render returns the screen, styled with ANSI sequences, from as far up as it
// is scrolled.
func (p *Pane) Render() string {
	back := p.Scrolled()
	if back == 0 {
		return p.emu.Render()
	}
	width, height := p.emu.Width(), p.emu.Height()
	now := strings.Split(p.emu.Render(), "\n")
	first := p.emu.ScrollbackLen() - back
	lines := make([]string, 0, height)
	for i := first; len(lines) < height; i++ {
		if i >= first+back { // past the history: the top of the screen
			if row := i - first - back; row < len(now) {
				lines = append(lines, now[row])
				continue
			}
			break
		}
		line := make(uv.Line, width)
		for x := range line {
			line[x] = uv.EmptyCell
			if c := p.emu.ScrollbackCellAt(x, i); c != nil {
				line[x] = *c
			}
		}
		lines = append(lines, line.Render())
	}
	return strings.Join(lines, "\n")
}

// Screen is the plain text of the live screen, however far up it is scrolled.
func (p *Pane) Screen() []string {
	return strings.Split(ansi.Strip(p.emu.Render()), "\n")
}

// Cursor returns the cursor's cell and whether it should be shown.
func (p *Pane) Cursor() (x, y int, visible bool) {
	pos := p.emu.CursorPosition()
	return pos.X, pos.Y, !p.emu.CursorHidden() && !p.Exited() && p.Scrolled() == 0
}

// ProgramTitle is the title the program has given the terminal, with OSC 0 or
// 2. Many agents animate it while they work. (Title is the command line.)
func (p *Pane) ProgramTitle() string {
	s, _ := p.title.Load().(string)
	return s
}

// InProgress reports whether the program says it is at work, with the progress
// sequence OSC 9;4 (a state other than "hidden"). Agents such as OpenCode set it
// while they work and clear it when they stop.
func (p *Pane) InProgress() bool { return p.working.Load() }

// Calls counts the times the program has called for the user: a bell, or a
// desktop notification (OSC 9, 777 or 99). Agents do it when they finish or
// need an answer, whatever the system and the terminal around ouija.
func (p *Pane) Calls() uint64 { return p.calls.Load() }

// Said is what the agent in it has said it does, with `ouija status`.
func (p *Pane) Said() (state, bool) { return readSignal(p.id) }

// ForgetSaid forgets what the agent in it has said it does.
func (p *Pane) ForgetSaid() { dropSignal(p.id) }

// ResetSignals forgets the title, the progress and the state the program had
// set: they belong to a program that is gone.
func (p *Pane) ResetSignals() {
	p.title.Store("")
	p.working.Store(false)
	dropSignal(p.id)
}

// Lifetime is how long the process ran: until it exited, or until now.
func (p *Pane) Lifetime() time.Duration {
	select {
	case <-p.done:
		return p.ended.Sub(p.started)
	default:
		return time.Since(p.started)
	}
}

// Exited reports whether the process has ended.
func (p *Pane) Exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// Close kills the process if it still runs and frees the terminal.
func (p *Pane) Close() {
	p.closeOnce.Do(func() {
		p.sizeMu.Lock()
		if p.sizeTimer != nil {
			p.sizeTimer.Stop()
		}
		p.sizeMu.Unlock()
		if !p.Exited() && p.cmd.Process != nil {
			// Ask first, so that a program can save what it holds, then end
			// what is left, in every group the terminal had.
			groups := p.groups()
			p.signalGroups(groups, syscall.SIGHUP)
			wait(p.done, hangUpGrace)
			p.signalGroups(groups, syscall.SIGKILL)
			_ = p.cmd.Process.Kill()
			wait(p.done, closeTimeout+drainTimeout)
		}
		// Close the emulator's input pipe first. Emulator.Close sets a flag
		// that Read and Write check without a lock, so it must come after the
		// goroutines that call them.
		if c, ok := p.emu.InputPipe().(io.Closer); ok {
			_ = c.Close()
		}
		_ = p.pty.Close()
		dropSignal(p.id)
		if wait(p.outputDone, closeTimeout) && wait(p.inputDone, closeTimeout) {
			_ = p.emu.Close()
		}
	})
}

// stringFilter drops the non-ASCII bytes inside string sequences (titles,
// hyperlinks, notifications…) before they reach the emulator. Its parser ends
// such a string at the byte 0x9C even in the middle of a UTF-8 character, and
// prints the rest on the screen. Before it drops them, the filter reads the
// title (OSC 0 and 2) from them: what the program calls its terminal, which
// many agents animate while they work; and the progress and the notifications
// (OSC 9, 777, 99), with the bell, by which they say they work or call for the
// user. The zero value is ready; it keeps its
// place from one chunk of output to the next.
type stringFilter struct {
	state   filterState
	onTitle func(string) // called with each title the program sets; may be nil
	// onProgress is called with each progress state (OSC 9;4) the program sets:
	// true while it is in progress, false once cleared; may be nil.
	onProgress func(bool)
	// onCall is called each time the program calls for the user: a bell, or a
	// notification (OSC 9 text, OSC 777;notify, OSC 99); may be nil.
	onCall func()

	osc      []byte // the bytes of the OSC string being read, up to maxProgramTitle+2
	fromOSC  bool   // the ESC just read may end that string (ESC \)
	overflow bool   // the string is longer than a title can be

	// What REP needs: the last non-ASCII character, and the CSI being read.
	last       []byte
	csi, plain bool
	count      int
}

// progress takes the text of an OSC 9: "4;state;value" is the progress of the
// ConEmu extension, which Windows Terminal, Ghostty and others show, and any
// other text is a notification, which says nothing about the work.
func (f *stringFilter) progress(text string) {
	rest, ok := strings.CutPrefix(text, "4;")
	if !ok {
		// "n;…" is another ConEmu command (a directory, a sleep…); the rest
		// is a notification.
		if !conEmuCommand.MatchString(text) {
			f.call()
		}
		return
	}
	if f.onProgress == nil {
		return
	}
	state, _, _ := strings.Cut(rest, ";")
	switch state {
	case "0": // hidden: cleared
		f.onProgress(false)
	case "1", "3": // normal with a value, or indeterminate: at work
		f.onProgress(true)
	}
	// 2 (error) and 4 (warning, which agents use for "waiting") say nothing sure
	// about whether the work goes on: they change nothing.
}

// maxProgramTitle is the longest title that is kept, in bytes.
const maxProgramTitle = 256

// maxRepeat is how many copies REP may add to one read: the largest parameter
// the emulator reads, and far more than a screen holds. Without one limit for
// all of them, a few kilobytes of output would ask for gigabytes.
const maxRepeat = 65535

// conEmuCommand is the start of an OSC 9 that is a ConEmu command, not a
// notification.
var conEmuCommand = regexp.MustCompile(`^[0-9]{1,2}(;|$)`)

func (f *stringFilter) call() {
	if f.onCall != nil {
		f.onCall()
	}
}

// endOSC takes the string that has just ended: a title, a progress or a
// notification is told. Only a title needs the whole string; the others are
// known by how they start, however long.
func (f *stringFilter) endOSC() {
	s, over := f.osc, f.overflow
	f.osc, f.overflow = f.osc[:0], false
	code, rest, ok := strings.Cut(string(s), ";")
	if !ok {
		return
	}
	switch code {
	case "9":
		if !over || !strings.HasPrefix(rest, "4;") {
			f.progress(rest)
		}
		return
	case "777":
		if strings.HasPrefix(rest, "notify;") {
			f.call()
		}
		return
	case "99":
		// kitty: a notification may come in chunks, d=0 on all but the last.
		meta, _, _ := strings.Cut(rest, ";")
		if !slices.Contains(strings.Split(meta, ":"), "d=0") {
			f.call()
		}
		return
	case "0", "2":
	default:
		return
	}
	if over || f.onTitle == nil {
		return
	}
	title := rest
	if !utf8.ValidString(title) {
		return
	}
	f.onTitle(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, title))
}

type filterState int

const (
	inText   filterState = iota
	inEscape             // after ESC
	inOSC                // an operating system command, which BEL also ends
	inString             // DCS, SOS, PM or APC
)

// filter returns b without what the emulator must not see, rewritten in place
// unless a repeat makes it longer.
func (f *stringFilter) filter(b []byte) []byte {
	out := b[:0]
	grown, left := false, maxRepeat
	for _, c := range b {
		was := f.state
		inside := f.state == inOSC || f.state == inString
		if f.state == inOSC && c != 0x1b && c != 0x18 && c != 0x1a && c != 0x07 {
			if len(f.osc) < maxProgramTitle+2 {
				f.osc = append(f.osc, c)
			} else {
				f.overflow = true
			}
		}
		if inside && c >= 0x80 {
			continue
		}
		switch {
		case c == 0x1b: // also the start of the string terminator, ESC \
			f.fromOSC = f.state == inOSC
			f.state = inEscape
		case c == 0x18 || c == 0x1a: // CAN and SUB cancel any sequence
			f.state, f.osc, f.overflow = inText, f.osc[:0], false
		case c == 0x07 && f.state == inText: // the bell
			f.call()
		case c == 0x07 && f.state == inOSC:
			f.state = inText
			f.endOSC()
		case f.state == inEscape && c == '\\' && f.fromOSC:
			f.state = inText
			f.endOSC()
		case f.state == inEscape && c == ']':
			f.state, f.osc, f.overflow = inOSC, f.osc[:0], false
		case f.state == inEscape && (c == 'P' || c == 'X' || c == '^' || c == '_'):
			f.state = inString
		case f.state == inEscape && c >= 0x20:
			f.state = inText
		}
		if n := f.repeat(was, c); n > 0 {
			// The expansion can outgrow what was read, so it leaves b. CAN drops
			// the part of the sequence that is already out.
			if !grown {
				out, grown = slices.Clone(out), true
			}
			n = min(n, left)
			left -= n
			out = append(append(out, 0x18), bytes.Repeat(f.last, n)...)
			continue
		}
		out = append(out, c)
	}
	return out
}

// repeat follows the text for the character that REP (CSI n b) repeats, and
// returns how many copies of it c asks for, or zero to leave c to the emulator.
// The emulator only remembers ASCII, so after any other character it would
// repeat an older one: a line drawn as "─" and REP comes out as letters.
// The emulator is to fix this (charmbracelet/cvt#61): once the version used has it,
// delete this.
func (f *stringFilter) repeat(was filterState, c byte) int {
	switch {
	case c == 0x1b || c == 0x18 || c == 0x1a:
		f.csi = false
	case was == inEscape && c == '[':
		f.csi, f.plain, f.count = true, true, 0
	case was == inEscape && c == 'c': // a full reset forgets it
		f.last = f.last[:0]
	case f.csi && c >= '0' && c <= '9':
		f.count = min(f.count*10+int(c-'0'), maxRepeat)
	case f.csi && c >= 0x20 && c < 0x40:
		f.plain = false
	case f.csi && c >= 0x40 && c < 0x7f:
		f.csi = false
		if r, _ := utf8.DecodeRune(f.last); c == 'b' && f.plain && r != utf8.RuneError && ansi.StringWidth(string(f.last)) > 0 {
			return max(f.count, 1)
		}
	case f.csi || was != inText:
	case c >= 0xc0:
		f.last = append(f.last[:0], c)
	case c >= 0x80 && len(f.last) > 0 && len(f.last) < utf8.UTFMax:
		f.last = append(f.last, c)
	case c >= 0x20 && c < 0x7f:
		f.last = f.last[:0]
	}
	return 0
}

// startError is the text a pane shows when its command could not start.
func startError(name string, err error) string {
	// A name is looked up in PATH, a path is opened: they fail differently.
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return name + ": not found"
	}
	return name + ": " + err.Error()
}

// wait reports whether c was closed within d.
func wait(c <-chan struct{}, d time.Duration) bool {
	select {
	case <-c:
		return true
	case <-time.After(d):
		return false
	}
}
