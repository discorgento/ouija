// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package termsettle reads off what the terminal still sends for a program
// that followed the mouse once it has closed, so the shell after it does not
// get it as typed text.
//
// Bubble Tea stops reading input before it turns the mouse off, and drains
// the input on exit only when it asked the terminal something in the last
// second. A mouse moving while ouija closed left its reports waiting for the
// shell, which printed them as "35;82;26M35;80;26M…"; a terminal slow to draw
// the last screen, such as GNOME Terminal, keeps reporting until it gets to
// the mouse off.
package termsettle

import "time"

// Wait is how long Settle waits for the terminal to answer: past a slow SSH
// link, since an answer coming after it would be the shell's to read in turn.
// Only a terminal that never answers costs it.
const Wait = time.Second
