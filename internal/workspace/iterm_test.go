// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import "testing"

func TestITermProfileDrawsPowerline(t *testing.T) {
	prefs := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>New Bookmarks</key>
	<array>
		<dict>
			<key>Draw Powerline Glyphs</key><true/>
			<key>Keyboard Map</key><dict><key>Name</key><string>Plain</string></dict>
			<key>Name</key><string>Default</string>
		</dict>
		<dict>
			<key>Name</key><string>Plain</string>
			<key>Draw Powerline Glyphs</key><false/>
			<key>Unlimited Scrollback</key><true/>
		</dict>
	</array>
</dict></plist>`)
	for profile, want := range map[string]bool{"Default": true, "Plain": false, "Missing": false} {
		if got := profileDraws(prefs, profile); got != want {
			t.Errorf("profileDraws(%q) = %v, want %v", profile, got, want)
		}
	}
	if profileDraws([]byte("not a list"), "Default") {
		t.Error("what is not a list draws")
	}
}
