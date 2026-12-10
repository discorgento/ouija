// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"fmt"
	"image/color"
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// The commands that do something (update, uninstall) speak in the voice of
// `ouija doctor`: a title over a rule, a mark and a line for each thing done,
// and a closing pill. These draw it.

// title opens a command's output: its name in the brand gradient and what it is
// about, over a rule.
func title(w io.Writer, name, about string) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+theme.GradientText("🔮 ouija "+name, 0)+docDim.Render("  ·  "+about))
	fmt.Fprintln(w, "  "+docDim.Render(strings.Repeat("━", 77)))
	fmt.Fprintln(w)
}

// done says something was done, with the green mark.
func done(w io.Writer, text string) { fmt.Fprintln(w, "  "+docOK.Render("✓")+" "+text) }

// working says what is being done now.
func working(w io.Writer, text string) {
	fmt.Fprintln(w, "  "+docSection.Render("◆")+" "+text)
}

// heads says something is worth a look, with the amber mark.
func heads(w io.Writer, text string) {
	fmt.Fprintln(w, "  "+docWarn.Render("!")+" "+docWarn.UnsetBold().Render(text))
}

// aside is a quieter line under another.
func aside(w io.Writer, text string) {
	width, terminal := reportWidth(w)
	if !terminal {
		width = 1 << 20
	}
	for _, l := range wrap(text, width-6) {
		fmt.Fprintln(w, "    "+docDim.Render(l))
	}
}

// run is a command to type, in pink, on a line of its own.
func run(w io.Writer, cmd string) {
	fmt.Fprintln(w, "    "+docDim.Render("→")+" "+docSection.Render(cmd))
}

// closing ends the output with a pill and a few words.
func closing(w io.Writer, bg color.Color, pill, text string) {
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s  %s\n\n", lipgloss.NewStyle().Bold(true).Foreground(theme.Surface).Background(bg).Render(" "+pill+" "), docDim.Render(text))
}
