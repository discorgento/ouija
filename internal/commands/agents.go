// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"fmt"
	"os/exec"
	"slices"

	"github.com/discorgento/ouija/internal/ouijaconfig"
)

// Agents implements `ouija agents [list | add <name>… | remove <name>…]`: the
// commands the workspace lists as agents besides the ones it knows. They are
// kept in the global config, as `agents`, and no project's config can set them.
func Agents(args []string) error {
	cfg, err := ouijaconfig.Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		cfg = &ouijaconfig.Config{}
	}
	if len(args) == 0 || args[0] == "list" {
		if len(args) > 1 {
			return fmt.Errorf("unexpected arguments: %v (usage: ouija agents [list | add <name>… | remove <name>…])", args[1:])
		}
		if len(cfg.Agents) == 0 {
			fmt.Println("no agents added; the workspace knows the usual ones. Add one with `ouija agents add <name>`")
			return nil
		}
		for _, name := range cfg.Agents {
			fmt.Println(name)
		}
		return nil
	}
	names := args[1:]
	if len(names) == 0 {
		return fmt.Errorf("%s needs at least one name (usage: ouija agents [list | add <name>… | remove <name>…])", args[0])
	}
	switch args[0] {
	case "add":
		for _, name := range names {
			if !ouijaconfig.ValidAgentName(name) {
				return fmt.Errorf("%q cannot be an agent: use the command's plain name (letters, digits, . _ -, at most 32)", name)
			}
		}
		for _, name := range names {
			if slices.Contains(cfg.Agents, name) {
				fmt.Printf("%s is already added\n", name)
				continue
			}
			cfg.Agents = append(cfg.Agents, name)
			fmt.Printf("added %s\n", name)
			// An alias of the shell is not in PATH, and a command may be installed
			// later: it is only a warning.
			if _, err := exec.LookPath(name); err != nil {
				fmt.Printf("  %s is not in PATH: fine for an alias of your shell, else check the name\n", name)
			}
		}
	case "remove", "rm":
		for _, name := range names {
			i := slices.Index(cfg.Agents, name)
			if i < 0 {
				fmt.Printf("%s was not added\n", name)
				continue
			}
			cfg.Agents = slices.Delete(cfg.Agents, i, i+1)
			fmt.Printf("removed %s\n", name)
		}
	default:
		return fmt.Errorf("unknown subcommand %q (usage: ouija agents [list | add <name>… | remove <name>…])", args[0])
	}
	if err := ouijaconfig.Save(cfg); err != nil {
		return err
	}
	fmt.Println("the workspace lists them from its next start")
	return nil
}
