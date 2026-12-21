// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import "testing"

func TestNeedsSaysWhatIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if got := New().Info().Needs; got != "git installed" {
		t.Errorf("without git it needs %q", got)
	}
	if got := (&Plugin{}).Info().Needs; got != "a git repository" {
		t.Errorf("with git it needs %q", got)
	}
}
