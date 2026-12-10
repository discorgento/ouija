// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build windows

package iconfont

import (
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// registerUserFont tells Windows about a font file in the user's own font
// folder: the registry value that keeps it across sign-ins (no administrator),
// then the font for this session, and a message so open programs look again.
func registerUserFont(file, name string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows NT\CurrentVersion\Fonts`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue(name+" (TrueType)", file); err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	_, _, _ = windows.NewLazySystemDLL("gdi32.dll").NewProc("AddFontResourceW").Call(uintptr(unsafe.Pointer(path)))
	const (
		hwndBroadcast = 0xffff
		wmFontChange  = 0x001d
	)
	_, _, _ = windows.NewLazySystemDLL("user32.dll").NewProc("SendNotifyMessageW").Call(hwndBroadcast, wmFontChange, 0, 0)
	return nil
}

// SetUserEnv sets a variable of the user's environment, which lives in the
// registry, for the terminals opened from now on.
func SetUserEnv(name, value string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue(name, value); err != nil {
		return err
	}
	BroadcastEnvironment()
	return nil
}

// BroadcastEnvironment tells the open windows (Explorer, which starts the new
// terminals) that the environment changed, so they read the PATH again. A
// failure only means that a new terminal may need a sign-out to see it.
func BroadcastEnvironment() {
	env, err := windows.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	proc := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001a
		smtoAbortIfHung = 0x0002
	)
	var result uintptr
	_, _, _ = proc.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(env)),
		smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
}

// unregisterUserFonts removes the registry entries of the fonts in folder.
func unregisterUserFonts(folder string, owned []string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows NT\CurrentVersion\Fonts`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, err := k.ReadValueNames(-1)
	if err != nil {
		return err
	}
	for _, name := range names {
		if path, _, err := k.GetStringValue(name); err == nil && strings.EqualFold(filepath.Dir(path), folder) && slices.ContainsFunc(owned, func(o string) bool { return strings.EqualFold(o, filepath.Base(path)) }) {
			if err := k.DeleteValue(name); err != nil {
				return err
			}
		}
	}
	return nil
}

// hadUserEnv reports whether the user's environment has the variable.
func hadUserEnv(name string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(name)
	return err == nil
}

// DeleteUserEnv removes a variable of the user's environment.
func DeleteUserEnv(name string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(name); err != nil {
		return err
	}
	BroadcastEnvironment()
	return nil
}
