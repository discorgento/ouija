// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build windows

package commands

import (
	"errors"
	"golang.org/x/sys/windows/registry"
	"strings"

	"github.com/discorgento/ouija/internal/iconfont"
)

// addToUserPath puts dir at the end of the user's PATH, which lives in the
// registry (no administrator needed), unless it is already there. The value
// keeps its type, so a PATH that uses %VARIABLES% still does.
func addToUserPath(dir string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	cur, typ, err := k.GetStringValue("Path")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	want := strings.TrimRight(dir, `\/`)
	for _, e := range strings.Split(cur, ";") {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(e), `\/`), want) {
			return nil
		}
	}
	next := dir
	if t := strings.TrimRight(cur, ";"); t != "" {
		next = t + ";" + dir
	}
	if typ == registry.SZ {
		err = k.SetStringValue("Path", next)
	} else {
		err = k.SetExpandStringValue("Path", next)
	}
	if err != nil {
		return err
	}
	iconfont.BroadcastEnvironment()
	return nil
}

// removeFromUserPath takes dir off the user's PATH, the undo of addToUserPath.
func removeFromUserPath(dir string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	cur, typ, err := k.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	want := strings.TrimRight(dir, `\/`)
	var kept []string
	for _, e := range strings.Split(cur, ";") {
		if !strings.EqualFold(strings.TrimRight(strings.TrimSpace(e), `\/`), want) {
			kept = append(kept, e)
		}
	}
	if len(kept) == len(strings.Split(cur, ";")) {
		return nil
	}
	next := strings.Join(kept, ";")
	if typ == registry.SZ {
		err = k.SetStringValue("Path", next)
	} else {
		err = k.SetExpandStringValue("Path", next)
	}
	if err != nil {
		return err
	}
	iconfont.BroadcastEnvironment()
	return nil
}
