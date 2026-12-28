// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"runtime"
	"strings"
)

// basicGlyphs reports whether a character is one that the fonts of terminals have had
// for decades (the WGL4 set, in what ouija draws of it): letters, lines, blocks, arrows
// and a few signs. It is all that is sure in a terminal that draws only its own font.
func basicGlyphs(r rune) bool {
	return r < 0x180 || r >= 0x2500 && r <= 0x2503 || r >= 0x2190 && r <= 0x2195 ||
		strings.ContainsRune("┌┐└┘├┤┬┴┼▀▄█▌▐░▒▓■□▪▫▲►▼◄◊○●♥♪–—‘’“”„†•…‹›−√≈≡∂∆∑∫Ωπƒˇ˙˚˝", r)
}

// plainer is, for each symbol of ouija that a font may lack, what stands for it, the
// best first and then one every font has, each as wide as the symbol: a symbol no font
// has is a box with its code in it, or nothing. A test keeps it whole.
var plainer = map[rune][]string{
	'🔮': {"◆ ", "* "},
	'✉': {"@"}, '⚑': {"^"}, '☾': {"("}, '⌕': {"?"}, '⎇': {"#"}, '♪': {"~"}, '◫': {"|"},
	'↶': {"<"}, '↻': {"*"}, '◷': {"o"}, '⇄': {"↔", "="}, '↗': {"^"}, '↵': {"<"},
	'⏎': {"<"}, '⇥': {"→", ">"}, '≠': {"!"}, '⋯': {"…", "."},
	'☑': {"■", "#"}, '☐': {"□", "."},
	'✓': {"√", "v"}, '✗': {"x"}, '✕': {"x"}, '▤': {"≡", "="}, '◧': {"-"}, '▣': {"■", "#"}, '✎': {"¶"},
	'▸': {"►", ">"}, '▶': {"►", ">"}, '▾': {"▼", "v"}, '❯': {"›", ">"}, '➜': {"→", ">"},
	'⎿': {"└", "L"}, '⏺': {"●", "*"}, '◉': {"●", "*"}, '◐': {"●", "*"},
	'◆': {"◊", "*"}, '◇': {"◊", "*"}, '◈': {"◊", "*"}, '✦': {"*"}, '✧': {"*"}, '❖': {"*"},
	'λ': {"L"}, '\ufffd': {"?"},
	'━': {"─", "-"}, '┃': {"│", "|"}, '╌': {"─", "-"}, '╹': {"│", "|"},
	'╭': {"┌", "+"}, '╮': {"┐", "+"}, '╯': {"┘", "+"}, '╰': {"└", "+"},
	'▎': {"▌", "|"}, '▂': {"▄", "."}, '▆': {"█", "|"},
	'⠋': {"|"}, '⠙': {"/"}, '⠹': {"-"}, '⠸': {"\\"}, '⠼': {"|"}, '⠴': {"/"}, '⠦': {"-"},
	'⠧': {"\\"}, '⠇': {"|"}, '⠏': {"/"}, '⠿': {"*"},
	'⣀': {"▂", "."}, '⣤': {"▄", ":"}, '⣶': {"▆", "|"}, '⣿': {"█", "#"},
	'●': {"*"}, '○': {"o"}, '■': {"#"}, '□': {"."}, '▲': {"^"}, '♥': {"*"}, '◊': {"*"},
	'‹': {"<"}, '›': {">"}, '…': {"."}, '•': {"·"}, '–': {"-"}, '—': {"-"}, '−': {"-"},
	'←': {"<"}, '↑': {"^"}, '→': {">"}, '↓': {"v"}, '↔': {"="}, '↕': {":"},
	'≡': {"="}, '≈': {"~"}, '√': {"v"}, '█': {"#"}, '▄': {"_"}, '▀': {"\""}, '▌': {"|"},
}

// onlyDrawn is what makes the screen of symbols the terminal can draw: each one that
// covered denies becomes the first of plainer that it has. It is nil when nothing is
// missing, which is the case of most machines, and the screen is left alone.
func onlyDrawn(covered func(rune) bool) *strings.Replacer {
	if covered == nil {
		return nil
	}
	var swaps []string
	for r, signs := range plainer {
		if covered(r) {
			continue
		}
		sign := signs[len(signs)-1]
		for _, s := range signs {
			if !strings.ContainsFunc(s, func(r rune) bool { return !covered(r) }) {
				sign = s
				break
			}
		}
		swaps = append(swaps, string(r), sign)
	}
	if len(swaps) == 0 {
		return nil
	}
	return strings.NewReplacer(swaps...)
}

// machineGlyphs tells which characters the terminal can draw, or is nil where that
// cannot be known from here and the symbols stay as they are: over SSH and in WSL the
// fonts of this machine are not the ones on screen, and macOS and Windows find a symbol
// in the fonts they come with. Tests replace it.
var machineGlyphs = func() func(rune) bool {
	if runtime.GOOS != "linux" || os.Getenv("SSH_CONNECTION") != "" ||
		os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "" || roundTerminal() {
		return nil
	}
	if lacksFallback() || os.Getenv("TERM") == "linux" {
		return basicGlyphs
	}
	return fontGlyphs()
}
