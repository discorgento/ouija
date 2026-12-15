// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"
	"errors"
	"flag"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/term"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

var show = flag.Bool("show", false, "print the card")

type room struct {
	ran    [][]string
	kept   int
	last   *program
	closed bool
	width  int
	icons  ui.Icons // those in use; plain ones when empty
}

func (r *room) Area() ui.Rect {
	w := r.width
	if w == 0 {
		w = 130
	}
	return ui.Rect{W: w, H: 24}
}
func (r *room) Height() int { return 24 }
func (r *room) Look() ui.Look {
	if r.icons.Close != "" {
		return ui.Look{Icons: r.icons}
	}
	return ui.Look{Icons: ui.Icons{Close: "×"}}
}
func (r *room) Dir() string                          { return "." }
func (r *room) Home() string                         { return "." }
func (r *room) Short(path string) string             { return path }
func (r *room) Terminal(int) (string, []string)      { return ".", nil }
func (r *room) CanSend() bool                        { return false }
func (r *room) Send(string, bool, int) string        { return "" }
func (r *room) SendText(string) string               { return "" }
func (r *room) TextTarget() string                   { return "" }
func (r *room) Edit(string, int, string) tea.Cmd     { return nil }
func (r *room) OpenOutside(string) string            { return "" }
func (r *room) Keep(plugins.Program, string, string) { r.kept++ }
func (r *room) Tab() plugins.Tab                     { return nil }
func (r *room) Start(argv []string, _ string, _, _ int) plugins.Program {
	r.ran = append(r.ran, argv)
	r.last = &program{}
	return r.last
}
func (r *room) Close() { r.closed = true }

var _ plugins.Host = (*room)(nil)

// program is a fake one running in a terminal.
type program struct {
	keys           []string
	exited, closed bool
}

func (p *program) Resize(int, int)           {}
func (p *program) SendKey(k tea.KeyPressMsg) { p.keys = append(p.keys, k.String()) }
func (p *program) Paste(string)              {}
func (p *program) Render() string            { return "root@db:/#" }
func (p *program) Exited() bool              { return p.exited }
func (p *program) Close()                    { p.closed = true }

const sample = "a1\tshop-nginx-1\trunning\tUp 2 hours\t0.0.0.0:80->80/tcp, [::]:80->80/tcp, 0.0.0.0:443->443/tcp\tnginx:1.27\tshop\tnginx\n" +
	"a2\tshop-php-1\trunning\tUp About an hour (healthy)\t9000/tcp\tphp:8.4-fpm\tshop\tphp\n" +
	"a3\tshop-db-1\trunning\tUp 5 minutes (unhealthy)\t127.0.0.1:3306->3306/tcp\tmariadb:11\tshop\tdb\n" +
	"b1\tblog-redis-1\texited\tExited (1) 3 days ago\t\tredis:7\tblog\tredis\n" +
	"c1\tevil\x1b]52;c;x\x07\texited\tExited (0) 2 weeks ago\t\talpine\t\t\n"

// fake answers as docker would, and notes what it was asked.
func fake(asked *[][]string) runner {
	return func(_ context.Context, args ...string) ([]byte, []byte, error) {
		*asked = append(*asked, args)
		switch args[0] {
		case "ps":
			return []byte(sample), nil, nil
		case "logs":
			return []byte("ready to accept\n\x1b[32mok\x1b[0m\n"), []byte("[Warning] slow\nERROR 42\n"), nil
		}
		return nil, nil, nil
	}
}

// answer runs what the card asked for, but for the ticks.
func answer(c plugins.Card, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, each := range msg {
			answer(c, each)
		}
	case plugins.Msg:
		if _, tick := msg.Body.(tickMsg); !tick {
			answer(c, c.Update(msg.Body))
		}
	}
}

func opened(t *testing.T, r *room) (*Card, *[][]string) {
	t.Helper()
	asked := &[][]string{}
	p := &Plugin{run: fake(asked), found: true, goos: "linux", shells: map[string]*session{}}
	card := &Card{host: r, plugin: p, folded: map[string]bool{}}
	answer(card, card.read())
	return card, asked
}

func screen(c *Card) string { return ansi.Strip(strings.Join(c.Draw(), "\n")) }

func press(c *Card, keys ...string) {
	for _, k := range keys {
		msg := tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
		switch k {
		case "up":
			msg = tea.KeyPressMsg{Code: tea.KeyUp}
		case "down":
			msg = tea.KeyPressMsg{Code: tea.KeyDown}
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "space":
			msg = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
		}
		answer(c, c.Update(msg))
	}
}

func TestListsEveryContainerByProject(t *testing.T) {
	c, _ := opened(t, &room{})
	got := screen(c)
	for _, want := range []string{"3 running", "2 stopped", "▾ shop", "3/3", "▸ blog", "others", "nginx", ":80 :443", "ERROR 42", "[Warning] slow", "ok"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q", want)
		}
	}
	if *show {
		os.Stdout.WriteString(strings.Join(c.Draw(), "\n") + "\n")
	}
	if t.Failed() {
		t.Log("\n" + got)
	}
	for _, line := range c.Draw() {
		if w := ansi.StringWidth(line); w != 130 {
			t.Fatalf("a line of %d cells: %q", w, line)
		}
	}
}

func TestStopAsksFirst(t *testing.T) {
	c, asked := opened(t, &room{})
	stops := func() (n int) {
		for _, a := range *asked {
			if a[0] == "stop" {
				n++
			}
		}
		return n
	}
	press(c, "space")
	if !strings.Contains(screen(c), "Stop db?") {
		t.Fatalf("not asked\n%s", screen(c))
	}
	press(c, "n")
	if stops() != 0 {
		t.Fatal("stopped without a yes")
	}
	press(c, "space", "y")
	if stops() != 1 || !strings.Contains(screen(c), "Stopped db.") {
		t.Fatalf("%q\n%s", *asked, screen(c))
	}
}

// The heading of a group acts on all of it.
func TestGroupActions(t *testing.T) {
	c, asked := opened(t, &room{})
	press(c, "up", "r")
	if !slices.ContainsFunc(*asked, func(a []string) bool { return slices.Equal(a, []string{"restart", "a3", "a1", "a2"}) }) {
		t.Fatalf("%q", *asked)
	}
}

// The shell runs in the card, keeps every key but ctrl+q, stays when the card is
// left, and can go to a tab.
func TestShellRunsInTheCard(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	press(c, "s")
	shell := r.last
	if len(r.ran) != 1 || r.ran[0][3] != "a3" || !strings.Contains(screen(c), "root@db:/#") {
		t.Fatalf("%q\n%s", r.ran, screen(c))
	}
	c.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	c.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if !slices.Equal(shell.keys, []string{"esc", "q"}) || r.closed {
		t.Fatalf("keys %q, closed %v", shell.keys, r.closed)
	}
	c.Update(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	if shell.closed || !strings.Contains(screen(c), ">_") {
		t.Fatalf("the shell did not stay\n%s", screen(c))
	}
	press(c, "s") // back to the same one
	if len(r.ran) != 1 {
		t.Fatalf("started again: %q", r.ran)
	}
	c.around(term.ToTab)
	if r.kept != 1 || shell.closed || c.plugin.showing != nil {
		t.Fatalf("kept %d, closed %v", r.kept, shell.closed)
	}
}

func TestLogsAreFollowedInTheCardAndEndWithIt(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	press(c, "enter")
	logs := r.last
	if len(r.ran) != 1 || r.ran[0][len(r.ran[0])-1] != "a3" {
		t.Fatalf("%q", r.ran)
	}
	c.Update(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	if !logs.closed {
		t.Fatal("the logs were left running")
	}
}

// What ends at once stays in sight, to say why; later it goes back by itself.
func TestEndedProgram(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	press(c, "s")
	r.last.exited = true
	c.Settle()
	if c.plugin.showing == nil || !strings.Contains(screen(c), "It ended.") {
		t.Fatalf("left at once\n%s", screen(c))
	}
	c.plugin.showing.Started = time.Now().Add(-time.Minute)
	c.Settle()
	if c.plugin.showing != nil || !strings.Contains(screen(c), "sh db ended.") {
		t.Fatalf("still there\n%s", screen(c))
	}
}

// A stopped one has no shell to enter.
func TestNoShellInAStoppedOne(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	press(c, "G", "enter", "down", "s")
	if len(r.ran) != 0 || !strings.Contains(screen(c), "is not running") {
		t.Fatalf("%q\n%s", r.ran, screen(c))
	}
}

func TestSaysDockerDidNotAnswer(t *testing.T) {
	p := &Plugin{found: true, run: func(context.Context, ...string) ([]byte, []byte, error) {
		return nil, []byte("Cannot connect to the Docker daemon\nmore"), errors.New("exit status 1")
	}}
	c := &Card{host: &room{}, plugin: p, folded: map[string]bool{}}
	answer(c, c.read())
	if got := screen(c); !strings.Contains(got, "did not answer") || !strings.Contains(got, "Cannot connect") {
		t.Fatal(got)
	}
}

func TestFitsAnyWidth(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	for r.width = 24; r.width < 200; r.width++ {
		for _, line := range c.Draw() {
			if w := ansi.StringWidth(line); w != r.width {
				t.Fatalf("width %d: a line of %d cells", r.width, w)
			}
		}
	}
}

func TestParseDropsIDsThatAreNotHex(t *testing.T) {
	line := func(id string) string { return id + "\tn\trunning\tUp 1 hour\t\timg\t\t\n" }
	for _, id := range []string{"-rf", "a1 & calc", "a1;b", "", "ZZ", "a1\"b"} {
		if got := parse(line(id)); len(got) != 0 {
			t.Errorf("id %q was kept", id)
		}
	}
	if got := parse(line("0a9f3c")); len(got) != 1 {
		t.Errorf("a hex id was dropped")
	}
}

// The line between the list and the detail is taken by the mouse and moved.
func TestListMovesWithItsDivider(t *testing.T) {
	c, _ := opened(t, &room{})
	a := c.areas()
	if a.list.W == 0 || a.detail.W == 0 {
		t.Fatalf("no list and detail side by side: %+v", a)
	}
	x := a.list.X + a.list.W
	if !c.Hand(x, a.list.Y) {
		t.Fatal("the divider shows no hand")
	}
	c.Update(tea.MouseClickMsg{X: x, Y: a.list.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 9, Y: a.list.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: x + 9, Y: a.list.Y, Button: tea.MouseLeft})
	if got := c.areas().list.W; got != a.list.W+9 {
		t.Fatalf("list is %d wide after the drag, want %d", got, a.list.W+9)
	}
	c.Update(tea.MouseMotionMsg{X: x, Y: a.list.Y, Button: tea.MouseLeft})
	if got := c.areas().list.W; got != a.list.W+9 {
		t.Fatalf("list moved after release: %d", got)
	}
	// A card opened again is as wide as the user left it.
	again := &Card{host: c.host, plugin: c.plugin, folded: map[string]bool{}}
	if got := again.areas().list.W; got != a.list.W+9 {
		t.Fatalf("a new card has the list %d wide, want %d", got, a.list.W+9)
	}
}

// What Docker refuses shows in a box in the middle of the card, and the first key
// reads it away and does nothing else.
func TestAFailedActionShowsInTheMiddle(t *testing.T) {
	asked := &[][]string{}
	good := fake(asked)
	run := func(ctx context.Context, args ...string) ([]byte, []byte, error) {
		if args[0] == "restart" {
			return nil, []byte("Error response from daemon: container is marked for removal\nand cannot be restarted"), errors.New("exit status 1")
		}
		return good(ctx, args...)
	}
	p := &Plugin{run: run, found: true, goos: "linux", shells: map[string]*session{}}
	c := &Card{host: &room{}, plugin: p, folded: map[string]bool{}}
	answer(c, c.read())
	press(c, "down")
	answer(c, c.Update(tea.KeyPressMsg{Code: 'r', Text: "r"}))
	got := screen(c)
	if !strings.Contains(got, "Docker did not do that") || !strings.Contains(got, "marked for removal") {
		t.Fatalf("no box with the reason\n%s", got)
	}
	sel := c.sel
	c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if strings.Contains(screen(c), "Docker did not do that") || c.sel != sel {
		t.Fatalf("the key did more than read the box away (sel %d, was %d)", c.sel, sel)
	}
}

// The logs have a scrollbar at their right edge that the mouse takes and drags,
// like the one of a terminal.
func TestTheBarOfTheLogsScrollsThem(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	one, _ := c.current()
	for i := range 200 {
		c.logs = append(c.logs, "line "+strconv.Itoa(i))
	}
	c.logsOf = one.id
	c.Draw()
	at := c.logsAt
	if at.H == 0 {
		t.Fatal("the logs were not drawn")
	}
	x := at.X + at.W
	answer(c, c.Update(tea.MouseClickMsg{X: x, Y: at.Y, Button: tea.MouseLeft}))
	if c.back == 0 || !c.bar.Held() {
		t.Fatalf("a click at the top of the bar left the logs at %d lines back, held %v", c.back, c.bar.Held())
	}
	top := c.back
	answer(c, c.Update(tea.MouseMotionMsg{X: x, Y: at.Y + at.H - 1, Button: tea.MouseLeft}))
	if c.back >= top || c.back != 0 {
		t.Fatalf("dragging to the bottom left %d lines back, from %d", c.back, top)
	}
	answer(c, c.Update(tea.MouseReleaseMsg{X: x, Y: at.Y + at.H - 1, Button: tea.MouseLeft}))
	if c.bar.Held() {
		t.Fatal("the bar was not let go")
	}
}

// With no logs to go back through, a click in the column is not a bar.
func TestNoBarForLogsThatFit(t *testing.T) {
	r := &room{}
	c, _ := opened(t, r)
	one, _ := c.current()
	c.logs, c.logsOf = []string{"one"}, one.id
	c.Draw()
	answer(c, c.Update(tea.MouseClickMsg{X: c.logsAt.X + c.logsAt.W, Y: c.logsAt.Y, Button: tea.MouseLeft}))
	if c.bar.Held() || c.back != 0 {
		t.Fatal("a bar was taken with nothing behind")
	}
}

func (r *room) Copy(string) tea.Cmd { return nil }
