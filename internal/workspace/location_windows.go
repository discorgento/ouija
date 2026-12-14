// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// listAge is how long a list of the processes serves: taking one at each
	// draw would be slow.
	listAge = 500 * time.Millisecond
	// commandLineRoom fits the longest command line and what comes before it.
	commandLineRoom = 66 * 1024
)

var processes struct {
	sync.Mutex
	taken time.Time
	list  []process
}

// Location returns the name of what runs under the pane's program, see
// underShell, and a folder: that process's when it is an agent, or else the
// program's.
func (p *Pane) Location() (dir, command string) {
	if p.Exited() {
		return "", ""
	}
	pid, command := p.under()
	return folderOf(pid), command
}

// Foreground is the process of the agent the pane runs, or 0 with none: Windows
// has no foreground command to ask for.
func (p *Pane) Foreground() int {
	if p.Exited() {
		return 0
	}
	if pid, _ := p.under(); pid != uint32(p.cmd.Process.Pid) {
		return int(pid)
	}
	return 0
}

// under is what runs under the pane's program, and the process whose folder is
// the pane's: that one if it is an agent, or else the program.
func (p *Pane) under() (pid uint32, command string) {
	shell := uint32(p.cmd.Process.Pid)
	found, command := underShell(listProcesses(), shell, arguments)
	if isAgentName(command) {
		return found, command
	}
	return shell, command
}

// folderOf is the current folder of a process, or "" when it cannot be read, as
// with one that runs as administrator. It is in the process's own memory.
func folderOf(pid uint32) string {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(process) }()
	// A 32-bit program keeps its folder elsewhere: what is read here would be
	// the one it started in.
	var wow64 bool
	if windows.IsWow64Process(process, &wow64) != nil || wow64 {
		return ""
	}
	var basic windows.PROCESS_BASIC_INFORMATION
	if windows.NtQueryInformationProcess(process, windows.ProcessBasicInformation,
		unsafe.Pointer(&basic), uint32(unsafe.Sizeof(basic)), nil) != nil {
		return ""
	}
	// Addresses in that process are kept as numbers, never as Go pointers.
	read := func(address uintptr, to unsafe.Pointer, size uintptr) bool {
		return windows.ReadProcessMemory(process, address, (*byte)(to), size, nil) == nil
	}
	var parameters uintptr
	if !read(uintptr(unsafe.Pointer(basic.PebBaseAddress))+unsafe.Offsetof(windows.PEB{}.ProcessParameters),
		unsafe.Pointer(&parameters), unsafe.Sizeof(parameters)) {
		return ""
	}
	var folder struct { // a windows.NTUnicodeString
		length, room uint16 // in bytes
		buffer       uintptr
	}
	if !read(parameters+unsafe.Offsetof(windows.RTL_USER_PROCESS_PARAMETERS{}.CurrentDirectory),
		unsafe.Pointer(&folder), unsafe.Sizeof(folder)) || folder.length < 2 {
		return ""
	}
	path := make([]uint16, folder.length/2)
	if !read(folder.buffer, unsafe.Pointer(&path[0]), uintptr(len(path))*2) {
		return ""
	}
	return filepath.Clean(windows.UTF16ToString(path)) // without the last separator
}

// listProcesses lists the system's processes, as of listAge ago at most.
func listProcesses() []process {
	processes.Lock()
	defer processes.Unlock()
	if time.Since(processes.taken) < listAge {
		return processes.list
	}
	processes.taken, processes.list = time.Now(), nil
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		name := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
		processes.list = append(processes.list, process{pid: entry.ProcessID,
			parent: entry.ParentProcessID, name: strings.TrimSuffix(name, ".exe")})
	}
	return processes.list
}

// arguments are those of a script run by node, the only ones that name it.
func arguments(p process) []string {
	if p.name != "node" {
		return nil
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.pid)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	buf := make([]byte, commandLineRoom)
	var size uint32
	if err := windows.NtQueryInformationProcess(handle, windows.ProcessCommandLineInformation,
		unsafe.Pointer(&buf[0]), uint32(len(buf)), &size); err != nil {
		return nil
	}
	args, err := windows.DecomposeCommandLine((*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String())
	if err != nil {
		return nil
	}
	return args
}

// seesCommands reports whether what runs in a terminal can be told: not when the processes cannot be listed.
func seesCommands() bool { return len(listProcesses()) > 0 }
