// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package commands

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// install.sh is POSIX sh, which has no local variables: drawing the steps used
// the variable "name", which the script keeps the archive's name in, and a
// release could not be verified (found by CI). A step must leave every variable
// of the script as it was.
func TestInstallScriptStepKeepsTheScriptsVariables(t *testing.T) {
	src, err := os.ReadFile("../../scripts/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	fn := regexp.MustCompile(`(?s)\nstep\(\) \{.*?\n\}\n`).Find(src)
	if fn == nil {
		t.Fatal("no step() in scripts/install.sh")
	}
	// Every name the script sets outside a function, with a value to guard.
	script := "c_dim=''; c_off=''; c_ok=''; c_cur=''; name=archive.tar.gz; i=7; n=3; label=keep\n" +
		string(fn) + "\nfor s in 1 2 3 4 5 6; do step $s; done\nprintf '%s %s %s %s' \"$name\" \"$i\" \"$n\" \"$label\"\n"
	out, err := exec.Command("sh", "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.HasSuffix(string(out), "archive.tar.gz 7 3 keep") {
		t.Errorf("a step changed a variable of the script:\n%s", out)
	}
	for _, want := range []string{"Download", "Verify", "Install", "PATH", "Icons", "Chat"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the steps miss %q:\n%s", want, out)
		}
	}
}
