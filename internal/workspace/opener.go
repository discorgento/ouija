// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// The files of a project may come from anyone, and the system's app for some of
// them is to run them: those are never handed to it.
var (
	runsAnywhere = []string{".desktop", ".appimage", ".jar", ".exe", ".msi"}
	runsOnMac    = []string{".app", ".command", ".tool", ".pkg", ".workflow", ".scpt", ".terminal"}
	runsOnWin    = []string{".bat", ".cmd", ".com", ".cpl", ".hta", ".js", ".jse", ".lnk", ".msc",
		".pif", ".ps1", ".py", ".pyw", ".rb", ".pl", ".reg", ".scf", ".scr", ".url", ".vbe", ".vbs", ".wsf", ".wsh"}
)

// wouldRun reports whether opening path might run it.
func wouldRun(path, goos string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() && goos != "darwin" {
		return false
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case slices.Contains(runsAnywhere, ext):
		return true
	case goos == "windows":
		return slices.Contains(runsOnWin, ext)
	case goos == "darwin" && slices.Contains(runsOnMac, ext):
		return true
	}
	return !info.IsDir() && info.Mode()&0o111 != 0
}

// openOutside hands a file or folder to the app the system has for it.
func openOutside(path string) error {
	argv := []string{"xdg-open", path}
	switch runtime.GOOS {
	case "darwin":
		argv = []string{"open", path}
	case "windows":
		argv = []string{"rundll32", "url.dll,FileProtocolHandler", path}
	}
	// Longer than for an editor: the system takes a while to find there is no app.
	return runDetached(argv, 800*time.Millisecond)
}
