// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/charmbracelet/colorprofile"

	"github.com/discorgento/ouija/internal/app"
	"github.com/discorgento/ouija/internal/iconfont"
	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/update"
	"github.com/discorgento/ouija/internal/workspace"
)

// updater is what `ouija update` asks of internal/update; tests replace it.
type updater interface {
	Current() string
	Dir() string
	Managed() error
	OnDisk(context.Context) (string, error)
	Latest(context.Context) (update.Release, error)
	Install(context.Context, update.Release) (bool, error)
	Rollback(context.Context) (from, to string, err error)
}

// Update implements `ouija update [--check|--rollback]`: it installs the latest
// release over this one, with --check only says whether there is a newer one,
// and with --rollback puts back the version the last update replaced.
func Update(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	check := fs.Bool("check", false, "only say whether there is a newer version")
	rollback := fs.Bool("rollback", false, "put back the version the last update replaced")
	if err := fs.Parse(args); err != nil {
		return app.ErrUsage // flag already printed why
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v (usage: ouija update [--check|--rollback])", fs.Args())
	}
	if *check && *rollback {
		return errors.New("--check and --rollback do not go together")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *rollback {
		return runRollback(ctx, update.New(), os.Stdout)
	}
	return runUpdate(ctx, update.New(), *check, os.Stdout)
}

func runRollback(ctx context.Context, u updater, w io.Writer) error {
	from, to, err := u.Rollback(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "✓ back to ouija %s (was %s)\n", to, from)
	fmt.Fprintf(w, "%s is not installed on its own again, a later release is; `ouija update` installs the latest now\n", from)
	fmt.Fprintln(w, "an ouija that is open keeps its version until you start it again")
	return nil
}

// iconsHint is a line about the icon font for an ouija that draws the plain
// symbols where it could set the icons up, or "", and only the first time.
// Tests replace it.
var iconsHint = func() string {
	home, _ := os.UserHomeDir()
	kind := iconfont.Detect(runtime.GOOS, os.Getenv)
	if nerd, _, _ := workspace.Look(); nerd || kind == iconfont.None || os.Getenv("OUIJA_ICONS") != "" || iconfont.Have(kind, runtime.GOOS, home) {
		return ""
	}
	// Said once: a no to the icons is not asked again by every update.
	seen := ""
	if cfg := ouijaconfig.Path(); cfg != "" {
		seen = filepath.Join(filepath.Dir(cfg), ".icons-hint")
	}
	if seen != "" {
		if _, err := os.Stat(seen); err == nil {
			return ""
		}
		if err := os.MkdirAll(filepath.Dir(seen), 0o700); err == nil {
			_ = os.WriteFile(seen, nil, 0o600)
		}
	}
	return "new: sharper icons for " + kind.Terminal() + " (" + kind.Size() + "): run `ouija install --with-font --no-path --no-chat`"
}

func runUpdate(ctx context.Context, u updater, check bool, w io.Writer) error {
	unmanaged := u.Managed()
	if unmanaged != nil && !check {
		return unmanaged
	}
	latest, err := u.Latest(ctx)
	if err != nil {
		return err
	}
	if unmanaged != nil {
		fmt.Fprintf(w, "latest release: ouija %s (running %s)\n%v\n", latest.Version, u.Current(), unmanaged)
		return nil
	}
	if latest.Pending != "" {
		fmt.Fprintf(w, "ouija %s is published, but its files for this machine are not ready: try again in a few minutes\n", latest.Pending)
	}
	have, err := u.OnDisk(ctx)
	if err != nil {
		return fmt.Errorf("ask the installed ouija its version: %w", err)
	}
	if !update.Newer(latest.Version, have) {
		fmt.Fprintf(w, "ouija %s is up to date\n", have)
		if have != u.Current() {
			fmt.Fprintf(w, "the open ouija is still %s: start it again to use %s\n", u.Current(), have)
		}
		return nil
	}
	if check {
		fmt.Fprintf(w, "ouija %s is available (installed: %s): run `ouija update`\n", latest.Version, have)
		return nil
	}
	fmt.Fprintf(w, "updating ouija %s → %s…\n", have, latest.Version)
	var bar *fontBar
	if p, ok := u.(interface{ OnProgress(func(done, total int64)) }); ok {
		bar = newFontBar(colorprofile.NewWriter(w, os.Environ()), "downloading")
		p.OnProgress(bar.update)
	}
	verified, err := u.Install(ctx, latest)
	if bar != nil {
		bar.finish()
	}
	if err != nil {
		return err
	}
	how := "checksum and build provenance verified"
	if !verified {
		how = "checksum only: build provenance NOT verified, which takes the GitHub CLI logged in (`gh auth login`)"
	}
	fmt.Fprintf(w, "✓ ouija %s installed in %s (%s)\n", latest.Version, u.Dir(), how)
	fmt.Fprintln(w, "an ouija that is open keeps its version until you start it again")
	if hint := iconsHint(); hint != "" {
		fmt.Fprintln(w, hint)
	}
	return nil
}
