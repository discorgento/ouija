// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// What each container that runs takes is beside it in the list.
func TestShowsWhatEachContainerTakes(t *testing.T) {
	asked := &[][]string{}
	base := fake(asked)
	run := func(ctx context.Context, args ...string) ([]byte, []byte, error) {
		if args[0] == "stats" {
			return []byte("a1\t12.34%\t480.1MiB / 7.6GiB\n"), nil, nil
		}
		return base(ctx, args...)
	}
	c := &Card{host: &room{width: 160}, folded: map[string]bool{},
		plugin: &Plugin{run: run, found: true, goos: "linux", shells: map[string]*session{}}}
	answer(c, c.read())
	if got := screen(c); !strings.Contains(got, "12% 480.1MiB") {
		t.Fatalf("no usage\n%s", got)
	}
}

// machine answers as docker would on a machine of 8 cores and 16 GB, with the
// container limited as limits says ("0 0" for none).
func machine(asked *[][]string, info, limits string) runner {
	base := fake(asked)
	return func(ctx context.Context, args ...string) ([]byte, []byte, error) {
		switch args[0] {
		case "info":
			return []byte(info + "\n"), nil, nil
		case "inspect":
			return []byte(limits + "\n"), nil, nil
		}
		return base(ctx, args...)
	}
}

func limitCard(t *testing.T, info, limits string) (*Card, *[][]string) {
	t.Helper()
	asked := &[][]string{}
	c := &Card{host: &room{}, folded: map[string]bool{},
		plugin: &Plugin{run: machine(asked, info, limits), found: true, goos: "linux", shells: map[string]*session{}}}
	answer(c, c.read())
	return c, asked
}

func keys(c *Card, codes ...rune) {
	for _, k := range codes {
		answer(c, c.Update(tea.KeyPressMsg{Code: k}))
	}
}

func updates(asked *[][]string) (all [][]string) {
	for _, a := range *asked {
		if a[0] == "update" {
			all = append(all, a)
		}
	}
	return all
}

// m opens the sliders of a limit, at no limit for a container with none; the
// arrows move them, and enter gives docker the steps they are at.
func TestLimitsAContainer(t *testing.T) {
	c, asked := limitCard(t, "8 17179869184", "0 0")
	press(c, "m")
	got := screen(c)
	for _, want := range []string{"LIMIT", "no limit · 8 cores", "no limit · 16 GB", "apply"} {
		if !strings.Contains(got, want) {
			t.Fatalf("no %q\n%s", want, got)
		}
	}
	for range 13 {
		keys(c, tea.KeyLeft)
	}
	keys(c, tea.KeyTab, tea.KeyHome, tea.KeyRight, tea.KeyRight, tea.KeyRight)
	if got := screen(c); !strings.Contains(got, "1.5 of 8 cores") || !strings.Contains(got, "1 GB of 16 GB") {
		t.Fatalf("not moved\n%s", got)
	}
	keys(c, tea.KeyEnter)
	one := []string{"update", "--cpus", "1.5", "--memory", "1024m", "--memory-swap", "2048m", "a3"}
	if got := updates(asked); len(got) != 1 || !slices.Equal(got[0], one) {
		t.Fatalf("asked %q", got)
	}
}

// The sliders start at the limits the container has, and the mouse drags them;
// at their end the limit is none.
func TestTheSlidersFollowTheMouse(t *testing.T) {
	c, asked := limitCard(t, "8 17179869184", "2000000000 536870912")
	press(c, "m")
	if got := screen(c); !strings.Contains(got, "2 of 8 cores") || !strings.Contains(got, "512 MB of 16 GB") {
		t.Fatalf("not at the limits it has\n%s", got)
	}
	cpu, mem := c.limit.tracks[0], c.limit.tracks[1]
	answer(c, c.Update(tea.MouseClickMsg{X: cpu.X, Y: cpu.Y, Button: tea.MouseLeft}))
	answer(c, c.Update(tea.MouseMotionMsg{X: cpu.X + cpu.W + 5, Y: cpu.Y + 3, Button: tea.MouseLeft}))
	answer(c, c.Update(tea.MouseReleaseMsg{X: cpu.X + cpu.W + 5, Y: cpu.Y + 3, Button: tea.MouseLeft}))
	answer(c, c.Update(tea.MouseClickMsg{X: mem.X + mem.W - 1, Y: mem.Y, Button: tea.MouseLeft}))
	if got := screen(c); !strings.Contains(got, "no limit · 8 cores") || !strings.Contains(got, "no limit · 16 GB") {
		t.Fatalf("not dragged\n%s", got)
	}
	answer(c, c.Update(tea.MouseClickMsg{X: c.limit.apply.X, Y: c.limit.apply.Y, Button: tea.MouseLeft}))
	all := []string{"update", "--cpus", "8", "--memory", "16384m", "--memory-swap", "-1", "a3"}
	if got := updates(asked); len(got) != 1 || !slices.Equal(got[0], all) {
		t.Fatalf("asked %q", got)
	}
}

// What docker says that is not a machine never becomes a limit.
func TestLimitRefusesWhatIsNotOne(t *testing.T) {
	for _, info := range []string{"", "0 17179869184", "8 100", "-1 -1", "x y", "8"} {
		c, asked := limitCard(t, info, "0 0")
		press(c, "m", "enter")
		if got := updates(asked); len(got) != 0 || !strings.Contains(screen(c), "did not say") {
			t.Errorf("%q: asked %q\n%s", info, got, screen(c))
		}
	}
}

// The button of a limit shows beside a short name, in a card as narrow as on a
// laptop, and its key is in the footer.
func TestTheLimitButtonFits(t *testing.T) {
	c, _ := opened(t, &room{width: 106})
	got := screen(c)
	head := strings.Split(got, "\n")[3] // the line of the buttons
	if !strings.Contains(head, "restart") || !strings.Contains(head, "limit") || !strings.Contains(got, "m limit") {
		t.Errorf("no limit\n%s", got)
	}
}

// The container marked says its address, which a click copies; what does not
// read as one is left out.
func TestShowsTheAddressOfAContainer(t *testing.T) {
	asked := &[][]string{}
	base := fake(asked)
	run := func(ctx context.Context, args ...string) ([]byte, []byte, error) {
		if args[0] == "inspect" {
			return []byte("172.18.0.5 \x1b[31mevil 172.18.0.5 \n"), nil, nil
		}
		return base(ctx, args...)
	}
	r := &copier{}
	c := &Card{host: r, folded: map[string]bool{},
		plugin: &Plugin{run: run, found: true, goos: "linux", shells: map[string]*session{}}}
	answer(c, c.read())
	got := screen(c)
	if !strings.Contains(got, "172.18.0.5") || strings.Contains(got, "evil") || strings.Count(got, "172.18.0.5") != 1 {
		t.Fatalf("no address\n%s", got)
	}
	for _, z := range c.zones {
		if z.at.W == len("172.18.0.5") {
			z.do()
		}
	}
	if r.copied != "172.18.0.5" {
		t.Fatalf("copied %q", r.copied)
	}
}

type copier struct {
	room
	copied string
}

func (c *copier) Copy(s string) tea.Cmd { c.copied = s; return nil }

// The buttons of the form take the icons in use: the plain × where the terminal
// has no Nerd Font, and with one, no plain ×.
func TestTheLimitButtonsTakeTheIcons(t *testing.T) {
	plain, _ := limitCard(t, "8 17179869184", "0 0")
	press(plain, "m")
	if got := screen(plain); !strings.Contains(got, "× cancel") || !strings.Contains(got, " apply ") {
		t.Fatalf("no plain icons\n%s", got)
	}
	c, _ := limitCard(t, "8 17179869184", "0 0")
	r := c.host.(*room)
	r.icons = ui.Icons{Close: ""}
	press(c, "m")
	got := screen(c)
	if !strings.Contains(got, " cancel") || strings.Contains(got, "× cancel") || strings.Contains(got, "✓") {
		t.Fatalf("not the icons in use\n%s", got)
	}
	answer(c, c.Update(tea.MouseClickMsg{X: c.limit.cancel.X + c.limit.cancel.W - 1, Y: c.limit.cancel.Y, Button: tea.MouseLeft}))
	if c.limit != nil {
		t.Fatal("cancel did not close the form")
	}
}
