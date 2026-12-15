// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Kind says how the icons can be had in the terminal ouija runs in. Only where
// ouija can do it for the user without guessing is there a kind: the other
// terminals keep the plain symbols, which every terminal shows.
type Kind int

const (
	// None: this terminal cannot be set up from here.
	None Kind = iota
	// Symbols: the whole Nerd Font put in the folder of fonts, which Linux terminals
	// take the icons from through fontconfig; the font of the terminal is not changed.
	Symbols
	// WindowsTerminal: a whole Nerd Font, set as the font of its default profiles
	// through a JSON fragment, a file of ouija's own that its settings are not
	// touched for.
	WindowsTerminal
	// AppleTerminal: a whole Nerd Font, set as the font of Terminal's default
	// profile.
	AppleTerminal
	// WSLTerminal: ouija inside WSL, drawn by Windows Terminal: the whole font
	// is installed on the Windows side, from here.
	WSLTerminal
	// ITerm: iTerm2, which puts back its own settings when it quits: ouija installs the
	// font and the user chooses it in the profile.
	ITerm
)

// ITermFont is where the font is chosen in iTerm2.
const ITermFont = "iTerm2 > Settings > Profiles > Text > Font"

// itermNote is what is left to do in iTerm2 once the font is there.
const itermNote = "Font installed. Now choose Hack Nerd Font Mono in " + ITermFont +
	", then quit iTerm2 (Cmd+Q) and open it again: the icons come by themselves."

// Detect is the kind for a terminal: Linux where the screen is this machine's, the
// Windows Terminal and Terminal.app where their variables say so.
func Detect(goos string, getenv func(string) string) Kind {
	switch goos {
	case "linux":
		if getenv("WSL_DISTRO_NAME") != "" || getenv("WSL_INTEROP") != "" {
			if getenv("WT_SESSION") != "" {
				return WSLTerminal
			}
			return None // a console of WSL that is not Windows Terminal: not set up from here
		}
		if getenv("SSH_CONNECTION") == "" && getenv("TERM") != "linux" {
			return Symbols
		}
	case "windows":
		if getenv("WT_SESSION") != "" {
			return WindowsTerminal
		}
	case "darwin":
		switch getenv("TERM_PROGRAM") {
		case "Apple_Terminal":
			return AppleTerminal
		case "iTerm.app":
			return ITerm
		}
	}
	return None
}

// Have reports whether the font that kind installs is already in the user's font
// folder, or on a Mac and on Windows any Nerd Font, so that none is offered: whoever has
// one chose it, and ouija does not put another in its place unasked.
func Have(k Kind, goos, home string) bool {
	switch k {
	case WSLTerminal:
		return haveWSL()
	case AppleTerminal, WindowsTerminal, ITerm:
		return HasNerdFont(Folders(goos, home)...)
	}
	_, err := os.Stat(filepath.Join(Folder(goos, home, os.Getenv("LOCALAPPDATA")), hackFiles[0]))
	return err == nil
}

// HasNerdFont reports whether one of the folders has the file of a Nerd Font.
func HasNerdFont(dirs ...string) bool {
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue // no such folder: no font in it
		}
		for _, e := range entries {
			if IsNerdName(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))) {
				return true
			}
		}
	}
	return false
}

// Folders are where the fonts of a Mac or of Windows are: the user's own and the ones for
// everybody.
func Folders(goos, home string) []string {
	dirs := []string{Folder(goos, home, os.Getenv("LOCALAPPDATA"))}
	switch goos {
	case "darwin":
		dirs = append(dirs, "/Library/Fonts")
	case "windows":
		if root := os.Getenv("SystemRoot"); root != "" {
			dirs = append(dirs, filepath.Join(root, "Fonts"))
		}
	}
	return dirs
}

// Terminal is how the terminal is called.
func (k Kind) Terminal() string {
	switch k {
	case WindowsTerminal, WSLTerminal:
		return "Windows Terminal"
	case AppleTerminal:
		return "Terminal"
	case ITerm:
		return "iTerm2"
	}
	return "your terminal"
}

// Size is the download, as the user is told.
func (k Kind) Size() string { return "19 MB" }

// Describe is what installing does, for the user to read before saying yes.
func (k Kind) Describe() []string {
	switch k {
	case WindowsTerminal:
		return []string{
			"Installs Hack Nerd Font (" + k.Size() + ", for you only) and sets it as the font of the",
			"PowerShell, Command Prompt, Git Bash and WSL profiles of Windows Terminal, in a",
			"file of ouija's: your settings.json is not touched. To undo, run",
			"ouija font remove.",
		}
	case WSLTerminal:
		return []string{
			"Installs Hack Nerd Font (" + k.Size() + ", for you only) on Windows and sets it as the",
			"font of Windows Terminal, which draws this screen, in a file of ouija's:",
			"your settings.json is not touched. To undo, run ouija font remove.",
		}
	case AppleTerminal:
		return []string{
			"Installs Hack Nerd Font (" + k.Size() + ", for you only) and sets it as the font of",
			"Terminal's default profile. To undo, run ouija font remove.",
		}
	case ITerm:
		return []string{
			"Installs Hack Nerd Font (" + k.Size() + ", for you only). You then choose it in",
			"the settings of iTerm2, which ouija does not change. To undo, run",
			"ouija font remove.",
		}
	}
	return []string{
		"Installs Hack Nerd Font (" + k.Size() + ") in your own folder (no administrator),",
		"for your terminal to take the icons from. Your terminal's font does not change.",
	}
}

// the full font of the terminals that must be set to one.
const (
	hackURL    = "https://github.com/ryanoasis/nerd-fonts/releases/download/" + version + "/Hack.zip"
	hackSHA256 = "fa24da7de7cefe7766614d27762570b20453c852fc1d5b657111666df9a5e449"
	hackMax    = 64 << 20
)

// hackFiles are the styles installed: a terminal needs the bold ones too, or it
// draws them by smearing the regular.
var hackFiles = []string{"HackNerdFontMono-Regular.ttf", "HackNerdFontMono-Bold.ttf", "HackNerdFontMono-Italic.ttf", "HackNerdFontMono-BoldItalic.ttf"}

// osascript runs an AppleScript and returns what it printed; tests replace it.
var osascript = func(ctx context.Context, script string) (string, error) {
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).CombinedOutput()
	said := strings.TrimSpace(string(out))
	if err != nil && said != "" {
		// What osascript says (not allowed to control Terminal, a timeout) is the
		// only clue to why it failed.
		return said, fmt.Errorf("%w: %s", err, said)
	}
	return said, err
}

// pause waits between the tries of setTerminalFont; tests replace it.
var pause = func(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// setTerminalFont makes the font the one of Terminal's default profile and checks
// that Terminal took it: a font that was only just copied to the font folder is not
// known to the system for a moment, and Terminal then keeps its own without a word.
func setTerminalFont(ctx context.Context, postScriptName string) error {
	var got string
	for try := 0; try < 10; try++ {
		if try > 0 {
			pause(ctx, 2*time.Second)
		}
		if _, err := osascript(ctx, FontScript(postScriptName)); err != nil {
			return err
		}
		var err error
		if got, err = osascript(ctx, FontReadScript); err != nil {
			return err
		}
		if strings.EqualFold(got, postScriptName) {
			return nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return fmt.Errorf("Terminal did not take the font (it says %q)", got)
}

// Setup does everything for the icons in a terminal of kind k, and returns what
// to tell the user. The sets that ask the terminal to use the font also turn
// OUIJA_ICONS=nerd on, since ouija cannot tell what such a terminal draws.
func Setup(ctx context.Context, k Kind, goos, home, shell string, onBytes func(done, total int64)) (string, error) {
	switch k {
	case Symbols:
		if err := installHack(ctx, goos, home, onBytes); err != nil {
			return "", err
		}
		return "The icons come by themselves the next time you start your terminal (it reads fonts only when it starts).", nil
	case ITerm:
		if err := installHack(ctx, goos, home, onBytes); err != nil {
			return "", err
		}
		return itermNote, nil
	case WindowsTerminal, AppleTerminal:
		return setupFull(ctx, k, goos, home, shell, onBytes)
	case WSLTerminal:
		return setupWSL(ctx, home, shell, onBytes)
	}
	return "", errors.New("this terminal cannot be set up from here")
}

// putHack downloads the Hack Nerd Font Mono, checks it against the pinned checksum
// and puts the files it lacks in folder. It returns the files, those the user had
// already included, which stay as they are.
func putHack(ctx context.Context, folder string, onBytes func(done, total int64)) ([]string, error) {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	archive, err := fetch(ctx, hackURL, hackSHA256, os.TempDir(), hackMax, onBytes)
	if err != nil {
		return nil, err
	}
	defer os.Remove(archive)
	var files []string
	for _, name := range hackFiles {
		file := filepath.Join(folder, name)
		if _, err := os.Stat(file); err != nil { // a font the user has already stays as it is
			if file, err = unpackAs(archive, name, folder, name); err != nil {
				return nil, fmt.Errorf("install the font: %w", err)
			}
			if err := claim(folder, name, false); err != nil {
				return nil, err
			}
		}
		files = append(files, file)
	}
	return files, nil
}

func setupFull(ctx context.Context, k Kind, goos, home, shell string, onBytes func(done, total int64)) (string, error) {
	folder := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	files, err := putHack(ctx, folder, onBytes)
	if err != nil {
		return "", err
	}
	var regular string
	for _, file := range files {
		family, full, _, err := Names(file)
		if err != nil {
			return "", fmt.Errorf("install the font: %w", err)
		}
		if k == WindowsTerminal {
			if err := registerUserFont(file, full); err != nil {
				return "", err
			}
		}
		if strings.HasSuffix(file, "-Regular.ttf") {
			regular = family
		}
	}
	family, _, ps, err := Names(filepath.Join(folder, hackFiles[0]))
	if err != nil || regular == "" {
		return "", errors.New("could not read the font's name")
	}
	switch k {
	case WindowsTerminal:
		if err := writeFragment(home, family, wslProfiles(ctx)...); err != nil {
			return "", err
		}
		// Not every Windows Terminal reads the fragment, and a font that is not set is
		// a box on the screen: it is set in the settings of the user too, and read back.
		if _, err := SetSettingsFont(localAppData(home), family); err != nil {
			return "", fmt.Errorf("set the font of Windows Terminal: %w", err)
		}
	case AppleTerminal:
		if err := setTerminalFont(ctx, ps); err != nil {
			return "", fmt.Errorf("set the font of Terminal: %w", err)
		}
	}
	set := func(name, value string) error { return SetUserEnv(name, value) }
	if _, err := Set(shell, home, goos, "nerd", set); err != nil {
		return "Font installed and set: open a new " + k.Terminal() + " window. ouija keeps the plain symbols: your settings could not be changed.", nil
	}
	how := "close every window of it"
	if k == AppleTerminal {
		how = "quit it (Cmd+Q)" // closing the windows leaves it running
	}
	return "Font installed and set. The icons come by themselves the next time you start " + k.Terminal() + ": " + how + " and open it again.", nil
}

// FontReadScript is the AppleScript that asks Terminal which font its default profile has.
const FontReadScript = `tell application "Terminal" to get font name of default settings`

// FontScript is the AppleScript that sets the font of Terminal's default profile.
func FontScript(postScriptName string) string {
	return `tell application "Terminal" to set font name of default settings to "` + strings.ReplaceAll(postScriptName, `"`, "") + `"`
}

// the profiles Windows Terminal makes itself, by their fixed GUIDs: Windows
// PowerShell, PowerShell, Command Prompt, and Git Bash.
var wtProfiles = []string{
	"{61c54bbd-c2c6-5271-96e7-009a87ff44bf}",
	"{574e775e-4f2a-5b96-ac1e-a2962a402336}",
	"{0caa0dad-35be-5f56-a8ff-afceeeaa6101}",
	"{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}", // Git Bash, when Git for Windows is there
}

// Fragment is the JSON file that makes Windows Terminal use face on its default
// profiles. A setting of the user's own in settings.json wins over it.
func Fragment(face string, more ...string) []byte {
	var b strings.Builder
	b.WriteString("{\n  \"profiles\": [")
	for i, guid := range append(append([]string{}, wtProfiles...), more...) {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n    { \"updates\": %q, \"font\": { \"face\": %q } }", guid, face)
	}
	b.WriteString("\n  ]\n}\n")
	return []byte(b.String())
}

// localAppData is %LOCALAPPDATA% of the user.
func localAppData(home string) string {
	if base := os.Getenv("LOCALAPPDATA"); base != "" {
		return base
	}
	return filepath.Join(home, "AppData", "Local")
}

func writeFragment(home, face string, more ...string) error {
	base := localAppData(home)
	dir := filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "ouija")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "ouija.json"), Fragment(face, more...), 0o644)
}

// Names reads the names of a TrueType font from its name table: the family, the
// full name and the PostScript name, which is how each system calls it.
func Names(file string) (family, full, postScript string, err error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", "", "", err
	}
	return namesOf(data)
}

func namesOf(d []byte) (family, full, postScript string, err error) {
	bad := errors.New("not a TrueType font")
	if len(d) < 12 {
		return "", "", "", bad
	}
	tables := int(binary.BigEndian.Uint16(d[4:6]))
	for i := range tables {
		rec := 12 + 16*i
		if rec+16 > len(d) {
			return "", "", "", bad
		}
		if string(d[rec:rec+4]) != "name" {
			continue
		}
		off, size := int(binary.BigEndian.Uint32(d[rec+8:])), int(binary.BigEndian.Uint32(d[rec+12:]))
		if off < 0 || size < 6 || off+size > len(d) {
			return "", "", "", bad
		}
		t := d[off : off+size]
		count, strs := int(binary.BigEndian.Uint16(t[2:])), int(binary.BigEndian.Uint16(t[4:]))
		for j := range count {
			r := 6 + 12*j
			if r+12 > len(t) {
				break
			}
			platform, id := binary.BigEndian.Uint16(t[r:]), binary.BigEndian.Uint16(t[r+6:])
			length, at := int(binary.BigEndian.Uint16(t[r+8:])), int(binary.BigEndian.Uint16(t[r+10:]))
			if platform != 3 || strs+at+length > len(t) || length%2 != 0 { // Windows names, UTF-16
				continue
			}
			u := make([]rune, 0, length/2)
			for k := 0; k < length; k += 2 {
				u = append(u, rune(binary.BigEndian.Uint16(t[strs+at+k:])))
			}
			switch id {
			case 1:
				family = string(u)
			case 4:
				full = string(u)
			case 6:
				postScript = string(u)
			}
		}
		if family == "" || full == "" || postScript == "" {
			return "", "", "", errors.New("the font has no name")
		}
		return family, full, postScript, nil
	}
	return "", "", "", bad
}
