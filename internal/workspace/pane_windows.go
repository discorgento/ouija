package workspace

import "os/exec"

// setControllingTerminal does nothing: ConPTY attaches the process itself.
func setControllingTerminal(*exec.Cmd) {}
