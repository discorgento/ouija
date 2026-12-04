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
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vt"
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
	cmd   *exec.Cmd
	pty   xpty.Pty
	emu   *vt.SafeEmulator
	done  chan struct{} // closed when the process exits
	err   error         // the process's exit error, read after done

	outputDone chan struct{} // closed when nothing writes to emu any more
	inputDone  chan struct{} // closed when nothing reads from emu any more
	closeOnce  sync.Once

	lastOut atomic.Int64  // when the program last wrote, as UnixNano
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
	w, h = max(w, 1), max(h, 1)
	p, err := xpty.NewPty(w, h)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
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
	pane := &Pane{Title: strings.Join(argv, " "), cmd: cmd, pty: p,
		emu: vt.NewSafeEmulator(w, h), done: make(chan struct{}),
		outputDone: make(chan struct{}), inputDone: make(chan struct{}), sizeW: w, sizeH: h,
		keep: historyKeep, slack: historySlack}
	pane.emu.SetScrollbackSize(pane.keep + pane.slack)
	pane.lastOut.Store(time.Now().UnixNano())

	// Set before anything is written: the emulator calls these from Write.
	pane.emu.SetCallbacks(vt.Callbacks{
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
		var strs stringFilter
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
		p.emu.Paste(s)
	}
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

// programName is what a process is called: its name, or for one run by node the
// script's. args are the arguments, each ended by a zero byte.
func programName(name, args string) string {
	if name != "node" && name != "MainThread" {
		return name
	}
	for i, a := range strings.Split(args, "\x00") {
		if i > 0 && a != "" && !strings.HasPrefix(a, "-") {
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
		if wait(p.outputDone, closeTimeout) && wait(p.inputDone, closeTimeout) {
			_ = p.emu.Close()
		}
	})
}

// stringFilter drops the non-ASCII bytes inside string sequences (titles,
// hyperlinks, notifications…) before they reach the emulator. Its parser ends
// such a string at the byte 0x9C even in the middle of a UTF-8 character, and
// prints the rest on the screen. Nothing here uses what those strings say. The
// zero value is ready; it keeps its place from one chunk of output to the next.
type stringFilter struct{ state filterState }

type filterState int

const (
	inText   filterState = iota
	inEscape             // after ESC
	inOSC                // an operating system command, which BEL also ends
	inString             // DCS, SOS, PM or APC
)

// filter rewrites b in place and returns what is left of it.
func (f *stringFilter) filter(b []byte) []byte {
	out := b[:0]
	for _, c := range b {
		inside := f.state == inOSC || f.state == inString
		if inside && c >= 0x80 {
			continue
		}
		switch {
		case c == 0x1b: // also the start of the string terminator, ESC \
			f.state = inEscape
		case c == 0x18 || c == 0x1a: // CAN and SUB cancel any sequence
			f.state = inText
		case c == 0x07 && f.state == inOSC:
			f.state = inText
		case f.state == inEscape && c == ']':
			f.state = inOSC
		case f.state == inEscape && (c == 'P' || c == 'X' || c == '^' || c == '_'):
			f.state = inString
		case f.state == inEscape && c >= 0x20:
			f.state = inText
		}
		out = append(out, c)
	}
	return out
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
