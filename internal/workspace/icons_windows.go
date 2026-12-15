// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// loadedBy: only Linux terminals are asked about the fonts of the machine.
func loadedBy(string) bool { return true }

// lacksFallback: only Linux terminals are asked about their fonts.
func lacksFallback() bool { return false }

// terminalProc: no Windows terminal is told apart by its process but Windows Terminal
// (fontTerminal).
func terminalProc() (started time.Time, comm string, ok bool) { return time.Time{}, "", false }

// fontTerminal is the terminal whose font the installer sets: Windows Terminal. One
// process has all its windows, and it is not always an ancestor of ouija (a console that
// Windows hands over to it is not): of the ones running, the first to start counts.
func fontTerminal() (started time.Time, ok bool) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return time.Time{}, false
	}
	defer windows.CloseHandle(snap) //nolint:errcheck // nothing to do about it
	e := windows.ProcessEntry32{}
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if !strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), "WindowsTerminal.exe") {
			continue
		}
		at, err := processStart(e.ProcessID)
		if err != nil {
			// Another user's, or one that runs as administrator: it may be this one.
			return time.Time{}, false
		}
		if !ok || at.Before(started) {
			started, ok = at, true
		}
	}
	return started, ok
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	getAncestor      = user32.NewProc("GetAncestor")
	getConsoleWindow = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")
)

// inWindowsTerminal reports whether the window ouija runs in is one of Windows Terminal.
// A console opened from the Start menu is handed over to it, and then has none of its
// variables; but Windows Terminal makes its window the owner of the one that the console
// has for show, and only its windows are of that class.
var inWindowsTerminal = sync.OnceValue(func() bool {
	console, _, _ := getConsoleWindow.Call()
	if console == 0 || getAncestor.Find() != nil {
		return false
	}
	const rootOwner = 3 // GA_ROOTOWNER
	window, _, _ := getAncestor.Call(console, rootOwner)
	if window == 0 {
		return false
	}
	var class [64]uint16
	n, err := windows.GetClassName(windows.HWND(window), &class[0], int32(len(class)))
	return err == nil && windows.UTF16ToString(class[:n]) == "CASCADIA_HOSTING_WINDOW_CLASS"
})

// processStart is when the process started.
func processStart(pid uint32) (time.Time, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return time.Time{}, err
	}
	defer windows.CloseHandle(h) //nolint:errcheck // nothing to do about it
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, created.Nanoseconds()), nil
}

// fileTime is when the file came to be where it is: the later of its creation and its
// last change.
func fileTime(fi os.FileInfo) time.Time {
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		if made := time.Unix(0, d.CreationTime.Nanoseconds()); made.After(fi.ModTime()) {
			return made
		}
	}
	return fi.ModTime()
}
