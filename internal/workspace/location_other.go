//go:build !linux && !darwin && !windows

package workspace

// Location tells nothing on this system.
func (p *Pane) Location() (dir, command string) { return "", "" }
