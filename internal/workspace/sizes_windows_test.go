// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tellSizes says "ready", then the size of its console, rows then columns,
// each time the console puts a window buffer size event in its input: how a
// Windows program hears that its console was resized (ConPTY's included),
// once it asks for them with ENABLE_WINDOW_INPUT.
func tellSizes() {
	in, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	if err != nil {
		fail(err)
	}
	var mode uint32
	if err := windows.GetConsoleMode(in, &mode); err != nil {
		fail(err)
	}
	if err := windows.SetConsoleMode(in, mode|windows.ENABLE_WINDOW_INPUT); err != nil {
		fail(err)
	}
	read := windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")
	fmt.Print("ready\r\n")
	// An INPUT_RECORD: the event type, then, at offset 4, the event; for a
	// window buffer size event, its size as a COORD (columns, then rows).
	var rec [20]byte
	for {
		var n uint32
		if ok, _, err := read.Call(uintptr(in), uintptr(unsafe.Pointer(&rec[0])), 1, uintptr(unsafe.Pointer(&n))); ok == 0 {
			fail(err)
		}
		if n == 1 && binary.LittleEndian.Uint16(rec[0:]) == windows.WINDOW_BUFFER_SIZE_EVENT {
			cols, rows := int16(binary.LittleEndian.Uint16(rec[4:])), int16(binary.LittleEndian.Uint16(rec[6:]))
			fmt.Printf("size %d %d\r\n", rows, cols)
		}
	}
}

func fail(err error) {
	fmt.Printf("tellSizes: %v\r\n", err)
	os.Exit(1)
}
