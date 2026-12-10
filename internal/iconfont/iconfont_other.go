// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package iconfont

import "errors"

// registerUserFont is the Windows registry's: other systems find a font by its
// folder.
func registerUserFont(string, string) error { return nil }

// SetUserEnv is the Windows user environment, in the registry; other systems
// keep variables in the shell's rc file.
func SetUserEnv(string, string) error {
	return errors.New("the user environment in the registry is Windows only")
}

// BroadcastEnvironment tells open windows the environment changed: Windows only.
func BroadcastEnvironment() {}

// unregisterUserFonts and DeleteUserEnv are the Windows registry's.
func unregisterUserFonts(string, []string) error { return nil }

// hadUserEnv is the Windows environment: nothing here.
func hadUserEnv(string) bool { return false }

func DeleteUserEnv(string) error {
	return errors.New("the user environment in the registry is Windows only")
}
