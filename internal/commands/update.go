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
	out := colorprofile.NewWriter(os.Stdout, os.Environ())
	if installInteractive() { // a script that reads the output gets only the lines
		switch {
		case *rollback:
			title(out, "update", "going back")
		case *check:
			title(out, "update", "is there a newer one?")
		default:
			title(out, "update", "the latest release")
		}
	}
	if *rollback {
		return runRollback(ctx, update.New(), out)
	}
	return runUpdate(ctx, update.New(), *check, out)
}

func runRollback(ctx context.Context, u updater, w io.Writer) error {
	from, to, err := u.Rollback(ctx)
	if err != nil {
		return err
	}
	done(w, fmt.Sprintf("back to ouija %s (was %s)", to, from))
	aside(w, fmt.Sprintf("%s is not installed on its own again, a later release is; `ouija update` installs the latest now", from))
	aside(w, "an ouija that is open keeps its version until you start it again")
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
		working(w, fmt.Sprintf("latest release: ouija %s (running %s)", latest.Version, u.Current()))
		aside(w, unmanaged.Error())
		return nil
	}
	if latest.Pending != "" {
		heads(w, fmt.Sprintf("ouija %s is published, but its files for this machine are not ready: try again in a few minutes", latest.Pending))
	}
	have, err := u.OnDisk(ctx)
	if err != nil {
		return fmt.Errorf("ask the installed ouija its version: %w", err)
	}
	if !update.Newer(latest.Version, have) {
		done(w, fmt.Sprintf("ouija %s is up to date", have))
		if have != u.Current() {
			aside(w, fmt.Sprintf("the open ouija is still %s: start it again to use %s", u.Current(), have))
		}
		return nil
	}
	if check {
		heads(w, fmt.Sprintf("ouija %s is available (installed: %s)", latest.Version, have))
		run(w, "ouija update")
		return nil
	}
	working(w, fmt.Sprintf("updating ouija %s → %s…", have, latest.Version))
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
	done(w, fmt.Sprintf("ouija %s installed in %s (%s)", latest.Version, u.Dir(), how))
	aside(w, "an ouija that is open keeps its version until you start it again")
	if hint := iconsHint(); hint != "" {
		aside(w, hint)
	}
	return nil
}
