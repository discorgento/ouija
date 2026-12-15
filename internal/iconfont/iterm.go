// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"bytes"
	"context"
	"encoding/xml"
	"os/exec"
	"strings"
)

// iTerm2 keeps its profiles in its preferences, which tell the font of each. ouija reads
// them and never writes them: iTerm2 puts back its own when it quits.

// itermPrefs gives the preferences of iTerm2 as a property list in XML; tests replace it.
var itermPrefs = func(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "defaults", "export", "com.googlecode.iterm2", "-").Output()
}

// itermFontOK is whether the profile of this session of iTerm2 draws the icons with a
// Nerd Font that the Mac has, with every one of chars in it. A profile that the
// preferences do not have (a dynamic one, of a file) cannot be looked at, and is a no.
func itermFontOK(ctx context.Context, profile, chars string) bool {
	if profile == "" {
		return false
	}
	prefs, err := itermPrefs(ctx)
	if err != nil {
		return false
	}
	fonts := itermFonts(prefs, profile)
	for _, name := range fonts {
		if !IsNerdName(name) {
			return false
		}
		if got, err := fontScript(ctx, fontCheckScript(name, chars)); err != nil || got != "yes" {
			return false
		}
	}
	return len(fonts) > 0
}

// itermFonts are the PostScript names of the fonts that the profiles of that name (two
// may share it) draw the icons with, "" for one that does not say: the font for
// non-ASCII text, unless the profile says it does not use it, and then the font of the
// text. A profile that says nothing uses it: that is the default of iTerm2.
func itermFonts(prefs []byte, profile string) (fonts []string) {
	// What is known of each dictionary open at this point of the list.
	type dict struct {
		key, name, text, other string
		oneFont                bool // the font of the text draws everything
		ranges                 bool // some characters have a font of their own
	}
	// "HackNFM-Regular 12": the name, and the size after the last space.
	family := func(font string) string {
		if at := strings.LastIndexByte(font, ' '); at > 0 {
			return font[:at]
		}
		return font
	}
	var open []dict
	list := xml.NewDecoder(bytes.NewReader(prefs))
	for {
		token, err := list.Token()
		if err != nil {
			return fonts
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
			case "key", "string", "integer":
				var value string
				if list.DecodeElement(&value, &t) != nil {
					return nil
				}
				switch {
				case t.Name.Local == "key":
					d.key = value
				case d.key == "Name":
					d.name = value
				case d.key == "Normal Font":
					d.text = family(value)
				case d.key == "Non Ascii Font":
					d.other = family(value)
				case d.key == "Use Non-ASCII Font":
					d.oneFont = value == "0"
				case d.key == "Special Font Config":
					d.ranges = value != ""
				}
			case "false":
				d.oneFont = d.oneFont || d.key == "Use Non-ASCII Font"
			}
		case xml.EndElement:
			if t.Name.Local != "dict" || len(open) == 0 {
				continue
			}
			d := open[len(open)-1]
			open = open[:len(open)-1]
			// Other dictionaries of the list have a name too; only a profile has a font.
			if d.name != profile || d.text == "" && d.other == "" {
				continue
			}
			switch {
			case d.oneFont:
				fonts = append(fonts, d.text)
			case d.ranges:
				fonts = append(fonts, "") // the icons may be among those characters
			default:
				fonts = append(fonts, d.other)
			}
		}
	}
}
