package workspace

import (
	"testing"
	"time"
)

func TestPaneLocationOnWindows(t *testing.T) {
	p, err := StartPane([]string{"cmd.exe", "/c", "ping -n 30 127.0.0.1"}, t.TempDir(), 80, 24,
		make(chan struct{}, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	var command string
	for deadline := time.Now().Add(10 * time.Second); command != "ping"; time.Sleep(100 * time.Millisecond) {
		if _, command = p.Location(); time.Now().After(deadline) {
			t.Fatalf("command = %q", command)
		}
	}
}
