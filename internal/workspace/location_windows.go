package workspace

import (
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

// Location returns the name of what runs under the pane's program; see
// underShell. Windows has no foreground command, and the folder is not followed
// there.
func (p *Pane) Location() (dir, command string) {
	if p.Exited() {
		return "", ""
	}
	return "", underShell(listProcesses(), uint32(p.cmd.Process.Pid), arguments)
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
