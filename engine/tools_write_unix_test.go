// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// write_file and edit_file rewrite the file in place: an executable script
// stays executable, and a shorter content leaves no tail of the old one.
func TestWriteAndEditKeepModeAndTruncate(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "run.sh")
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho a long line\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if res := writeFileTool(context.Background(), root, map[string]any{"path": "run.sh", "content": "#!/bin/sh\n"}); res.Error != nil {
		t.Fatal(res.Error)
	}
	if res := editFileTool(context.Background(), root, map[string]any{"path": "run.sh", "oldString": "sh\n", "newString": "sh\nx\n"}); res.Error != nil {
		t.Fatal(res.Error)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "#!/bin/sh\nx\n" {
		t.Errorf("content = %q", b)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, want 0755", fi.Mode().Perm())
	}
}
