// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"context"
	"encoding/xml"
	"os"
	"os/exec"
	"time"
)

// itermDraws reports whether the iTerm2 ouija runs in draws the Powerline
// symbols by itself: it can, but only where the profile says so.
func itermDraws() bool {
	profile := os.Getenv("ITERM_PROFILE")
	if os.Getenv("TERM_PROGRAM") != "iTerm.app" || profile == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	prefs, err := exec.CommandContext(ctx, "defaults", "export", "com.googlecode.iterm2", "-").Output()
	return err == nil && profileDraws(prefs, profile)
}

// profileDraws reports whether prefs, iTerm2's preferences as a property list
// in XML, turn "Draw Powerline Glyphs" on in the named profile.
func profileDraws(prefs []byte, profile string) bool {
	// What is known of each dictionary open at this point of the list.
	type dict struct {
		key, name string
		draws     bool
	}
	var open []dict
	list := xml.NewDecoder(bytes.NewReader(prefs))
	for {
		token, err := list.Token()
		if err != nil {
			return false
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "dict" {
				open = append(open, dict{})
				continue
			}
			if len(open) == 0 {
				continue
			}
			d := &open[len(open)-1]
			switch t.Name.Local {
			case "key", "string":
				var value string
				if list.DecodeElement(&value, &t) != nil {
					return false
				}
				if t.Name.Local == "key" {
					d.key = value
				} else if d.key == "Name" {
					d.name = value
				}
			case "true":
				d.draws = d.draws || d.key == "Draw Powerline Glyphs"
			}
		case xml.EndElement:
			if t.Name.Local == "dict" && len(open) > 0 {
				if d := open[len(open)-1]; d.draws && d.name == profile {
					return true
				}
				open = open[:len(open)-1]
			}
		}
	}
}
