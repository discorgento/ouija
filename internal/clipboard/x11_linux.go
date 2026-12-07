// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package clipboard

import (
	"encoding/binary"
	"errors"
	"io"
	"log"
	"slices"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// On X11, and on Wayland through XWayland, the clipboard is not a place the text
// is left in: the program that copied keeps it, and hands it over to each one
// that pastes. So hold keeps a window of its own, never shown, that answers for
// as long as ouija runs.

// maxHeld bounds the text: more than this does not fit in one X request, and
// handing it over in parts is not done here.
const maxHeld = 200_000

var (
	mu   sync.Mutex
	held *owner
)

// owner is the window the clipboard asks for the text.
type owner struct {
	conn               *xgb.Conn
	window             xproto.Window
	clipboard, targets xproto.Atom
	types              []xproto.Atom // the forms the text is given in
	text               []byte        // guarded by mu
}

func init() {
	xgb.Logger = log.New(io.Discard, "", 0) // it would write over the screen
}

// hold takes the clipboard and keeps text for it.
func hold(text string) error {
	if len(text) > maxHeld {
		return errors.New("too much text for the clipboard")
	}
	mu.Lock()
	defer mu.Unlock()
	if held == nil {
		o, err := newOwner()
		if err != nil {
			return err
		}
		held = o
		go o.serve()
	}
	held.text = []byte(text)
	return xproto.SetSelectionOwnerChecked(held.conn, held.window, held.clipboard, xproto.TimeCurrentTime).Check()
}

func newOwner() (o *owner, err error) {
	conn, err := xgb.NewConn() // fails with no DISPLAY
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			conn.Close()
		}
	}()
	o = &owner{conn: conn}
	atom := func(name string) xproto.Atom {
		r, e := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if e != nil {
			err = e
			return xproto.AtomNone
		}
		return r.Atom
	}
	o.clipboard, o.targets = atom("CLIPBOARD"), atom("TARGETS")
	o.types = []xproto.Atom{atom("UTF8_STRING"), atom("text/plain;charset=utf-8"), atom("text/plain"), atom("TEXT"), xproto.AtomString}
	if err != nil {
		return nil, err
	}
	if o.window, err = xproto.NewWindowId(conn); err != nil {
		return nil, err
	}
	screen := xproto.Setup(conn).DefaultScreen(conn)
	err = xproto.CreateWindowChecked(conn, 0, o.window, screen.Root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, screen.RootVisual, 0, nil).Check()
	return o, err
}

// serve answers those who paste, until the X server is gone.
func (o *owner) serve() {
	for {
		event, err := o.conn.WaitForEvent()
		if event == nil && err == nil { // the connection closed
			mu.Lock()
			held = nil // the next copy connects again
			mu.Unlock()
			return
		}
		asked, ok := event.(xproto.SelectionRequestEvent)
		if !ok {
			continue // an error, such as a window gone before its answer
		}
		mu.Lock()
		text := o.text
		mu.Unlock()
		property := asked.Property
		if property == xproto.AtomNone { // an old client
			property = asked.Target
		}
		if kind, format, data, ok := o.give(asked.Target, text); ok {
			xproto.ChangeProperty(o.conn, xproto.PropModeReplace, asked.Requestor, property,
				kind, format, uint32(len(data))/uint32(format/8), data)
		} else {
			property = xproto.AtomNone // refused
		}
		answer := xproto.SelectionNotifyEvent{Time: asked.Time, Requestor: asked.Requestor,
			Selection: asked.Selection, Target: asked.Target, Property: property}
		xproto.SendEvent(o.conn, false, asked.Requestor, 0, string(answer.Bytes()))
	}
}

// give is what to answer to a request for text in the form target: the list of
// the forms there are, or the text in one of them.
func (o *owner) give(target xproto.Atom, text []byte) (kind xproto.Atom, format byte, data []byte, ok bool) {
	switch {
	case target == o.targets:
		for _, a := range append([]xproto.Atom{o.targets}, o.types...) {
			data = binary.LittleEndian.AppendUint32(data, uint32(a))
		}
		return xproto.AtomAtom, 32, data, true
	case slices.Contains(o.types, target):
		return target, 8, text, true
	}
	return xproto.AtomNone, 0, nil, false
}
