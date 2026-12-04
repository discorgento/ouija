// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import "testing"

// The sandboxed child reads the policy its parent wrote: it has to be this very
// build, which the path of the binary no longer is once an update replaces it.
func TestSandboxReexecsTheRunningImage(t *testing.T) {
	cmd, err := reexecShell(t.Context(), sandboxPolicy{}, "true")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != "/proc/self/exe" {
		t.Fatalf("re-exec runs %q; want the running image, /proc/self/exe", cmd.Path)
	}
}
