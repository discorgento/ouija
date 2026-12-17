// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/charmbracelet/x/xpty"
	"golang.org/x/sys/unix"
)

// fakeTerminal is the terminal ouija runs in, as far as the mouse goes: while
// the program follows every move, the mouse keeps moving and each move is
// reported, as a hand on it would; it answers who it is (DA1). It reads what
// the program writes in order and answers in that order, as terminals do, and
// takes a while to draw each piece, as they do: the mouse goes on moving
// while the last screen is drawn, before the terminal reaches the mouse off.
type fakeTerminal struct {
	pty   *xpty.UnixPty
	mu    sync.Mutex
	out   []byte // all the program wrote
	mouse bool   // every move is reported
	asked int    // questions answered
	moves int
	stop  chan struct{}
	wg    sync.WaitGroup
}

// drawing is how long the fake terminal takes over each piece it reads.
const drawing = 3 * time.Millisecond

func newFakeTerminal(t *testing.T) *fakeTerminal {
	t.Helper()
	p, err := xpty.NewUnixPty(80, 24)
	if err != nil {
		t.Skipf("no pty here: %v", err)
	}
	ft := &fakeTerminal{pty: p, stop: make(chan struct{})}
	ft.wg.Add(2)
	go ft.read()
	go ft.move()
	t.Cleanup(func() {
		close(ft.stop)
		_ = p.Close() // ends read
		ft.wg.Wait()
	})
	return ft
}

// read takes in what the program writes, follows the mouse mode and answers.
func (ft *fakeTerminal) read() {
	defer ft.wg.Done()
	buf := make([]byte, 4096)
	for {
		n, err := ft.pty.Master().Read(buf)
		if err != nil {
			return
		}
		time.Sleep(drawing)
		ft.mu.Lock()
		ft.out = append(ft.out, buf[:n]...)
		ft.mouse = bytes.LastIndex(ft.out, []byte("\x1b[?1003h")) > bytes.LastIndex(ft.out, []byte("\x1b[?1003l"))
		for asks := bytes.Count(ft.out, []byte(askAttributes)); ft.asked < asks; ft.asked++ {
			_, _ = ft.pty.Master().WriteString("\x1b[?62;22c")
		}
		ft.mu.Unlock()
	}
}

// move reports a move of the mouse every little while the mode is on.
func (ft *fakeTerminal) move() {
	defer ft.wg.Done()
	for {
		select {
		case <-ft.stop:
			return
		case <-time.After(100 * time.Microsecond):
		}
		ft.mu.Lock()
		if ft.mouse && ft.moves < 100000 { // short of filling the terminal's input
			ft.moves++
			_, _ = fmt.Fprintf(ft.pty.Master(), "\x1b[<35;%d;%dM", 10+ft.moves%60, 5+ft.moves%15)
		}
		ft.mu.Unlock()
	}
}

// followsMouse draws a screen that follows every move, as the workspace's,
// and quits on the first move it hears of once it has been open a while.
type followsMouse struct{ open bool }

// openAWhile is longer than Bubble Tea, on quitting, still reads the answers
// to what it asked the terminal on starting, which reads the moves with them.
const openAWhile = 1200 * time.Millisecond

type openMsg struct{}

func (followsMouse) Init() tea.Cmd {
	return tea.Tick(openAWhile, func(time.Time) tea.Msg { return openMsg{} })
}

func (m followsMouse) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case openMsg:
		m.open = true
	case tea.MouseMotionMsg:
		if m.open {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m followsMouse) View() tea.View {
	// A full screen, as the workspace draws: the terminal draws it last.
	v := tea.NewView(strings.Repeat(strings.Repeat("░", 80)+"\n", 23) + strings.Repeat("░", 80))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

// leftForShell is what the shell started after the program would read: what
// waits in the terminal's input, read until it has been quiet a while.
func leftForShell(t *testing.T, tty *os.File) string {
	t.Helper()
	state, err := term.MakeRaw(tty.Fd())
	if err != nil {
		t.Fatal(err)
	}
	defer term.Restore(tty.Fd(), state) //nolint:errcheck
	var left []byte
	buf := make([]byte, 4096)
	for {
		fds := []unix.PollFd{{Fd: int32(tty.Fd()), Events: unix.POLLIN}}
		if n, err := unix.Poll(fds, 100); err != nil || n == 0 {
			return string(left)
		}
		n, err := unix.Read(int(tty.Fd()), buf)
		if err != nil || n <= 0 {
			return string(left)
		}
		left = append(left, buf[:n]...)
	}
}

// runFollowingMouse runs a program that follows the mouse in a terminal where
// the mouse keeps moving until it quits, settling the terminal after it when
// settle says to, and says what the shell after it gets.
func runFollowingMouse(t *testing.T, settle bool) string {
	t.Helper()
	ft := newFakeTerminal(t)
	tty := ft.pty.Slave()
	p := tea.NewProgram(followsMouse{}, tea.WithInput(tty), tea.WithOutput(tty),
		tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		p.Kill()
		t.Fatal("the program did not quit on a move of the mouse")
	}
	if settle {
		settleTerminal(tty, tty, settleWait)
	}
	// The shell reads while the terminal may still be drawing the last screen.
	left := leftForShell(t, tty)
	ft.mu.Lock()
	mouse := ft.mouse
	ft.mu.Unlock()
	if mouse {
		t.Fatal("the program quit leaving the mouse followed")
	}
	return left
}

func TestQuittingLeavesNoMouseMovesForTheShell(t *testing.T) {
	// The moves land in a narrow gap, so the gap is tried more than once.
	for i := range 3 {
		if left := runFollowingMouse(t, true); left != "" {
			t.Fatalf("run %d: the shell gets %q", i, left)
		}
	}
}

func TestSettlingDoesNotWaitOnATerminalThatAnswers(t *testing.T) {
	ft := newFakeTerminal(t)
	start := time.Now()
	settleTerminal(ft.pty.Slave(), ft.pty.Slave(), 5*time.Second)
	if took := time.Since(start); took > time.Second {
		t.Fatalf("settling took %v with the terminal answering at once", took)
	}
}

func TestSettlingLeavesWhatIsNotATerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	start := time.Now()
	settleTerminal(r, w, 5*time.Second)
	if time.Since(start) > time.Second {
		t.Fatal("waited on a pipe")
	}
	w.Close()
	var got strings.Builder
	buf := make([]byte, 64)
	for {
		n, err := r.Read(buf)
		got.Write(buf[:n])
		if err != nil {
			break
		}
	}
	if got.Len() != 0 {
		t.Fatalf("asked a pipe %q", got.String())
	}
}
