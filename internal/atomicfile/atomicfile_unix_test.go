// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteKeepsModeOfAForeignFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "editor.json")
	if err := os.WriteFile(p, []byte("{}"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, []byte(`{"x":1}`), 0o644, true); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v; want the file's own 0640 kept", st.Mode().Perm())
	}
}
