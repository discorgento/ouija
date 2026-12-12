// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// What each container that runs takes of the machine, and the most it may.

// measureFor is how long docker may take to say it: it watches for a moment.
const measureFor = 10 * time.Second

// usage is what a container takes now.
type usage struct{ cpu, mem string }

// usageMsg are those of the containers that run, by ID.
type usageMsg map[string]usage

// measure reads them, one reading at a time: one takes about as long as the card
// waits to read again.
func (c *Card) measure() tea.Cmd {
	if c.measuring {
		return nil
	}
	c.measuring = true
	run := c.plugin.run
	return plugins.Reply(c, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), measureFor)
		defer cancel()
		out, _, err := run(ctx, "stats", "--no-stream", "--format", "{{.ID}}\t{{.CPUPerc}}\t{{.MemUsage}}")
		if err != nil {
			return usageMsg(nil)
		}
		return parseUsage(string(out))
	})
}

func parseUsage(out string) usageMsg {
	all := usageMsg{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(f) != 3 || !validID(f[0]) {
			continue
		}
		used, _, _ := strings.Cut(f[2], "/") // of how much there is
		u := usage{cpu: ui.OneLine(f[1]), mem: ui.OneLine(strings.TrimSpace(used))}
		if n, err := strconv.ParseFloat(strings.TrimSuffix(u.cpu, "%"), 64); err == nil {
			u.cpu = strconv.FormatFloat(n, 'f', 0, 64) + "%"
		}
		all[f[0]] = u
	}
	return all
}

// limitForm sets the most a container may take, with two sliders that go from
// little to all the machine has: there, the limit is none.
type limitForm struct {
	id, name string
	ready    bool   // what the machine has and what the container may take are read
	wrong    string // why they could not be
	cores    int    // of the machine
	memory   int    // of the machine, in MB
	cpu, mem int    // the steps the sliders are at
	onMem    bool   // the memory's slider is the one the arrows move
	held     int    // the slider the mouse drags: 1 the CPU's, 2 the memory's
	tracks   [2]ui.Rect
	apply    ui.Rect
	cancel   ui.Rect
}

// limitsMsg are what a machine has and what a container may take of it.
type limitsMsg struct {
	id            string
	cores, memory int // of the machine; memory in MB
	cpus          float64
	mem           int // the container's limits, in MB; 0 for none
	err           error
}

// readLimits asks docker what the machine has and what id may take now.
func readLimits(run runner, id string) limitsMsg {
	ctx, cancel := context.WithTimeout(context.Background(), listFor)
	defer cancel()
	msg := limitsMsg{id: id}
	out, errs, err := run(ctx, "info", "--format", "{{.NCPU}} {{.MemTotal}}")
	if err != nil {
		msg.err = failure(errs, err)
		return msg
	}
	var cores, bytes int64
	if _, err := fmt.Sscan(string(out), &cores, &bytes); err != nil || cores < 1 || bytes < 1<<28 {
		msg.err = errors.New("docker did not say what the machine has")
		return msg
	}
	msg.cores, msg.memory = int(min(cores, 1024)), int(min(bytes>>20, 1<<24))
	out, errs, err = run(ctx, "inspect", "--format", "{{.HostConfig.NanoCpus}} {{.HostConfig.Memory}}", id)
	if err != nil {
		msg.err = failure(errs, err)
		return msg
	}
	var nano, mem int64
	if _, err := fmt.Sscan(string(out), &nano, &mem); err == nil {
		msg.cpus, msg.mem = float64(nano)/1e9, int(mem>>20)
	}
	return msg
}

// cpuSteps are the cores a container may take, by half: the last is all.
func (f *limitForm) cpuSteps() int { return 2 * f.cores }

// cpuAt is the cores of step i, from the first at half of one.
func (f *limitForm) cpuAt(i int) float64 { return float64(i+1) / 2 }

// memSteps go by 256 MB up to 1 GB, then by 1 GB; the last is all.
func (f *limitForm) memSteps() int { return 4 + max(f.memory/1024-1, 0) }

func (f *limitForm) memAt(i int) int {
	if i < 4 {
		return 256 * (i + 1)
	}
	return min(1024*(i-2), f.memory)
}

// take puts the sliders where the container's limits are.
func (f *limitForm) take(msg limitsMsg) {
	f.ready, f.cores, f.memory = true, msg.cores, msg.memory
	if msg.err != nil {
		f.ready, f.wrong = false, msg.err.Error()
		return
	}
	f.cpu, f.mem = f.cpuSteps()-1, f.memSteps()-1
	if msg.cpus > 0 {
		for f.cpu > 0 && f.cpuAt(f.cpu-1) >= msg.cpus {
			f.cpu--
		}
	}
	if msg.mem > 0 {
		for f.mem > 0 && f.memAt(f.mem-1) >= msg.mem {
			f.mem--
		}
	}
}

// args are those of docker update for where the sliders are. At the end of
// one, the limit is all the machine has, which is none.
func (f *limitForm) args() []string {
	cpus := strconv.FormatFloat(f.cpuAt(f.cpu), 'f', -1, 64)
	args := []string{"update", "--cpus", cpus}
	if f.mem == f.memSteps()-1 {
		args = append(args, "--memory", strconv.Itoa(f.memory)+"m", "--memory-swap", "-1")
	} else {
		// With as much swap again, as docker gives by default. Left as it was,
		// it may be under the new limit, which docker refuses.
		n := f.memAt(f.mem)
		args = append(args, "--memory", strconv.Itoa(n)+"m", "--memory-swap", strconv.Itoa(2*n)+"m")
	}
	return append(args, f.id)
}

func (f *limitForm) cpuLabel() string {
	if f.cpu == f.cpuSteps()-1 {
		return "no limit · " + plural(f.cores, "core")
	}
	return strconv.FormatFloat(f.cpuAt(f.cpu), 'f', -1, 64) + " of " + plural(f.cores, "core")
}

func size(mb int) string {
	if mb < 1024 {
		return strconv.Itoa(mb) + " MB"
	}
	return strconv.FormatFloat(float64(mb)/1024, 'f', -1, 64) + " GB"
}

func (f *limitForm) memLabel() string {
	if f.mem == f.memSteps()-1 {
		return "no limit · " + size(f.memory)
	}
	return size(f.memAt(f.mem)) + " of " + size(f.memory)
}

// move takes the slider the arrows are on by n steps.
func (f *limitForm) move(n int) {
	if f.onMem {
		f.mem = max(min(f.mem+n, f.memSteps()-1), 0)
	} else {
		f.cpu = max(min(f.cpu+n, f.cpuSteps()-1), 0)
	}
}

// point puts slider i (0 the CPU's) at the step under x.
func (f *limitForm) point(i, x int) {
	t := f.tracks[i]
	if t.W < 2 {
		return
	}
	steps := []int{f.cpuSteps(), f.memSteps()}[i]
	at := max(min((x-t.X)*(steps-1)*2/(t.W-1)+1, 2*(steps-1)), 0) / 2 // to the nearest
	f.onMem = i == 1
	if i == 0 {
		f.cpu = at
	} else {
		f.mem = at
	}
}

// askLimit opens the form for the container marked, where there is room for it,
// and reads what it may take.
func (c *Card) askLimit() tea.Cmd {
	one, ok := c.current()
	if !ok || !one.running() || c.areas().detail.W == 0 || c.busy != "" {
		return nil
	}
	c.limit = &limitForm{id: one.id, name: one.short()}
	run, id := c.plugin.run, one.id
	return plugins.Reply(c, func() tea.Msg { return readLimits(run, id) })
}

// limitKey moves the sliders: enter applies them and esc leaves them.
func (c *Card) limitKey(key string) tea.Cmd {
	f := c.limit
	switch key {
	case "esc", "ctrl+q", "ctrl+c":
		c.limit = nil
	case "tab", "shift+tab", "up", "down", "k", "j":
		f.onMem = !f.onMem
	case "left", "h", "-":
		f.move(-1)
	case "right", "l", "+", "=":
		f.move(1)
	case "home":
		f.move(-1 << 20)
	case "end":
		f.move(1 << 20)
	case "enter":
		return c.applyLimit()
	}
	return nil
}

// limitMouse takes a click or a drag inside the form; it reports whether it was
// one of its own.
func (c *Card) limitMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	f, m := c.limit, msg.Mouse()
	switch msg.(type) {
	case tea.MouseClickMsg:
		for i, t := range f.tracks {
			if f.ready && t.W > 0 && t.Y == m.Y && m.X >= t.X-2 && m.X < t.X+t.W+2 {
				f.held = i + 1
				f.point(i, m.X)
				return nil, true
			}
		}
		switch {
		case f.apply.Has(m.X, m.Y):
			return c.applyLimit(), true
		case f.cancel.Has(m.X, m.Y):
			c.limit = nil
			return nil, true
		}
	case tea.MouseMotionMsg:
		if f.held > 0 && m.Button == tea.MouseLeft {
			f.point(f.held-1, m.X)
			return nil, true
		}
		f.held = 0
	case tea.MouseReleaseMsg:
		f.held = 0
	}
	return nil, false
}

func (c *Card) applyLimit() tea.Cmd {
	f := c.limit
	if !f.ready {
		return nil
	}
	args := f.args()
	c.limit, c.busy, c.said = nil, "Limiting "+f.name+"…", ""
	run, said := c.plugin.run, "Limited "+f.name+": "+f.cpuLabel()+", "+f.memLabel()+"."
	return plugins.Reply(c, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), actFor)
		defer cancel()
		_, errs, err := run(ctx, args...)
		if err != nil {
			err = failure(errs, err)
		}
		return doneMsg{said, err}
	})
}

// draw is the form, in place of the logs, at the top of at; it notes where its
// sliders and buttons are.
func (f *limitForm) draw(at ui.Rect, look ui.Look) (lines []string) {
	muted := ui.Paint(theme.Muted)
	note := func(fg color.Color, s string) string {
		return "  " + ui.Paint(fg).Render(ansi.Truncate(s, max(at.W-3, 1), "…"))
	}
	lines = append(lines, muted.Bold(true).Render(" LIMIT"))
	if !f.ready {
		if f.wrong != "" {
			lines = append(lines, note(theme.Amber, f.wrong))
		} else {
			lines = append(lines, note(theme.Muted, "Reading what the machine has…"))
		}
		lines = append(lines, "", note(theme.Muted, "esc cancel"))
		return fit(lines, at.W)
	}
	track := max(min(at.W-36, 40), 8)
	slider := func(i int, label, value string, step, steps int) string {
		on := f.onMem == (i == 1)
		style, knob := ui.Paint(theme.Silver), ui.Paint(theme.Lavender)
		if on {
			style, knob = ui.Paint(theme.Bright).Bold(true), ui.Paint(theme.Pink)
		}
		f.tracks[i] = ui.Rect{X: at.X + 12, Y: at.Y + 2 + 2*i, W: track, H: 1}
		pos := 0
		if steps > 1 {
			pos = step * (track - 1) / (steps - 1)
		}
		bar := ui.Paint(theme.Purple).Render(strings.Repeat("━", pos)) + knob.Render("●") +
			ui.Paint(ui.Border).Render(strings.Repeat("─", track-1-pos))
		mark := "  "
		if on {
			mark = ui.Paint(theme.Pink).Render("▌ ")
		}
		return mark + ui.Line(style.Render(label), 8, nil) + "  " + bar + "  " + style.Render(value)
	}
	lines = append(lines,
		"",
		slider(0, "CPU", f.cpuLabel(), f.cpu, f.cpuSteps()),
		"",
		slider(1, "Memory", f.memLabel(), f.mem, f.memSteps()),
		"",
	)
	y := at.Y + len(lines)
	// The × is the one of the icons in use, as on the other buttons.
	apply, cancel := " apply ", " "+look.Icons.Close+" cancel "
	f.apply = ui.Rect{X: at.X + 2, Y: y, W: ansi.StringWidth(apply), H: 1}
	f.cancel = ui.Rect{X: f.apply.X + f.apply.W + 1, Y: y, W: ansi.StringWidth(cancel), H: 1}
	pill := func(label string, r ui.Rect, main bool) string {
		fg, fill := color.Color(theme.Lavender), color.Color(ui.Selected)
		if main {
			fg, fill = theme.Bright, theme.Purple
		}
		if look.Hovered(r) {
			fg, fill = theme.Bright, theme.Pink
		}
		return look.Pill(label, fg, fill)
	}
	lines = append(lines, "  "+pill(apply, f.apply, true)+" "+pill(cancel, f.cancel, false),
		"",
		note(theme.Muted, "drag or ← → · tab the other · enter apply · esc cancel"),
		note(theme.Muted, "A process over its memory limit is killed."),
		note(theme.Muted, "Lost if Compose recreates it: keep it in the compose file."),
	)
	return fit(lines, at.W)
}

func fit(lines []string, width int) []string {
	for i := range lines {
		lines[i] = ui.Line(lines[i], width, nil)
	}
	return lines
}
