// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const itermList = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>Default Bookmark Guid</key><string>1</string>
	<key>New Bookmarks</key>
	<array>
		<dict>
			<key>Keyboard Map</key><dict><key>Name</key><string>Nerd</string></dict>
			<key>Name</key><string>Nerd</string>
			<key>Non Ascii Font</key><string>Monaco 12</string>
			<key>Normal Font</key><string>HackNFM-Regular 12</string>
			<key>Use Non-ASCII Font</key><false/>
		</dict>
		<dict><key>Name</key><string>Plain</string><key>Normal Font</key><string>Monaco 12</string></dict>
		<dict>
			<key>Name</key><string>Icons apart</string>
			<key>Non Ascii Font</key><string>JetBrainsMonoNF-Regular 13.5</string>
			<key>Normal Font</key><string>Monaco 12</string>
			<key>Use Non-ASCII Font</key><true/>
		</dict>
		<dict>
			<key>Name</key><string>Apart and plain</string>
			<key>Use Non-ASCII Font</key><integer>1</integer>
			<key>Non Ascii Font</key><string>Monaco 12</string>
			<key>Normal Font</key><string>HackNFM-Regular 12</string>
		</dict>
		<dict><key>Name</key><string>Says nothing</string><key>Normal Font</key><string>HackNFM-Regular 12</string></dict>
		<dict>
			<key>Name</key><string>Says nothing, icons apart</string>
			<key>Normal Font</key><string>Monaco 12</string>
			<key>Non Ascii Font</key><string>HackNFM-Regular 12</string>
		</dict>
		<dict>
			<key>Name</key><string>Not apart</string>
			<key>Normal Font</key><string>HackNFM-Regular 12</string>
			<key>Use Non-ASCII Font</key><integer>0</integer>
		</dict>
		<dict>
			<key>Name</key><string>Ranges</string>
			<key>Special Font Config</key><string>{"entries":[]}</string>
			<key>Non Ascii Font</key><string>HackNFM-Regular 12</string>
			<key>Normal Font</key><string>HackNFM-Regular 12</string>
			<key>Use Non-ASCII Font</key><true/>
		</dict>
		<dict><key>Name</key><string>Twice</string><key>Normal Font</key><string>HackNFM-Regular 12</string><key>Use Non-ASCII Font</key><false/></dict>
		<dict><key>Name</key><string>Twice</string><key>Normal Font</key><string>Monaco 12</string></dict>
	</array>
</dict></plist>`

func itermSays(t *testing.T, prefs string, err error) {
	t.Helper()
	old := itermPrefs
	t.Cleanup(func() { itermPrefs = old })
	itermPrefs = func(context.Context) ([]byte, error) { return []byte(prefs), err }
}

func TestFontOKOfITermFollowsTheProfile(t *testing.T) {
	itermSays(t, itermList, nil)
	macFont(t, "yes")
	for profile, want := range map[string]bool{
		"Nerd": true, "Plain": false, "Icons apart": true, "Apart and plain": false,
		// iTerm2 draws the icons with the font for non-ASCII text unless the profile says no.
		"Says nothing": false, "Says nothing, icons apart": true, "Not apart": true,
		"Ranges":  false, // some characters have another font, maybe the icons
		"Twice":   false, // ouija cannot tell which of the two this is
		"Missing": false, "": false,
	} {
		env := func(k string) string {
			return map[string]string{"TERM_PROGRAM": "iTerm.app", "ITERM_PROFILE": profile}[k]
		}
		if got := FontOK(t.Context(), "darwin", t.TempDir(), "f0f3 e0b0", env); got != want {
			t.Errorf("%q: FontOK = %v, want %v", profile, got, want)
		}
	}
}

func TestFontOKOfITermAsksTheMacForTheIcons(t *testing.T) {
	itermSays(t, itermList, nil)
	for reply, want := range map[string]bool{"yes": true, "no such font": false, "lacks f0f3": false, "ERR": false} {
		seen := macFont(t, reply)
		if got := itermFontOK(t.Context(), "Nerd", "f0f3 e0b0"); got != want {
			t.Errorf("the Mac says %q: %v, want %v", reply, got, want)
		}
		if len(*seen) != 1 || !strings.Contains((*seen)[0], `"HackNFM-Regular"`) {
			t.Errorf("asked the Mac %q", *seen)
		}
	}
	macFont(t, "yes")
	for _, prefs := range []string{"", "not a list", "<plist><dict><key>Name"} {
		itermSays(t, prefs, nil)
		if itermFontOK(t.Context(), "Nerd", "f0f3") {
			t.Errorf("icons from preferences that say nothing: %q", prefs)
		}
	}
	itermSays(t, itermList, errors.New("no preferences"))
	if itermFontOK(t.Context(), "Nerd", "f0f3") {
		t.Error("icons from preferences that cannot be read")
	}
}

// In iTerm2 ouija installs the font and the user chooses it: the note has to say so, and
// nothing is written in the shell's file, since the profile says what is drawn.
func TestSetupInITermSaysToChooseTheFont(t *testing.T) {
	home := t.TempDir()
	folder := Folder("darwin", home, "")
	if got := strings.Join(ITerm.Describe(), " "); !strings.Contains(got, "choose") || !strings.Contains(got, ITerm.Size()) {
		t.Errorf("%q", got)
	}
	if Have(ITerm, "darwin", home) {
		t.Error("a font is there before any")
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "JetBrainsMonoNerdFont-Regular.ttf"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !Have(ITerm, "darwin", home) {
		t.Error("a Nerd Font of the user's own does not count")
	}
	if !strings.Contains(itermNote, "Hack Nerd Font Mono") || !strings.Contains(itermNote, "Cmd+Q") {
		t.Errorf("%q", itermNote)
	}
}
