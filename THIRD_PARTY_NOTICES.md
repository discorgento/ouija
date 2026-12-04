# Third-party notices

ouija itself is [MIT](LICENSE) licensed. It is built on, and ships with, the open source work listed below. Each keeps its own copyright and license.

## Fonts

The site and the generated docs use these fonts under the [SIL Open Font License 1.1](https://openfontlicense.org/). The OFL allows redistribution and requires keeping the copyright notice with the font.

| Font | Copyright | Source |
|---|---|---|
| Inter | © The Inter Project Authors | <https://github.com/rsms/inter> |
| JetBrains Mono | © The JetBrains Mono Project Authors | <https://github.com/JetBrains/JetBrainsMono> |
| Geist Mono | © Vercel, in collaboration with basement.studio | <https://github.com/vercel/geist-font> |

## Go dependencies

Linked into the `ouija` and `ouija-mcp` binaries. The full license text of each module is in its own repository (and in the Go module cache); the list below is generated from `go list -deps ./cmd/...`.

### Apache-2.0

- github.com/ebitengine/oto/v3 v3.5.1
- github.com/ebitengine/purego v0.11.0

### BSD-3-Clause

- github.com/atotto/clipboard v0.1.4
- github.com/gorilla/css v1.0.1
- github.com/microcosm-cc/bluemonday v1.0.27
- golang.org/x/net v0.62.0
- golang.org/x/sync v0.25.0
- golang.org/x/sys v0.50.0
- golang.org/x/text v0.43.0
- mvdan.cc/sh/v3 v3.14.1

### BSD-3-Clause (or GPL-2.0-only)

- kernel.org/pub/linux/libs/security/libcap/psx v1.2.78

### MIT

- charm.land/bubbles/v2 v2.2.2
- charm.land/bubbletea/v2 v2.2.0
- charm.land/glamour/v2 v2.0.1
- charm.land/huh/v2 v2.0.3
- charm.land/lipgloss/v2 v2.1.1
- github.com/alecthomas/chroma/v2 v2.27.0
- github.com/aymerick/douceur v0.2.0
- github.com/catppuccin/go v0.3.0
- github.com/charmbracelet/colorprofile v0.4.3
- github.com/charmbracelet/ultraviolet v0.0.0-20261008173134-6b8d4baf91b4
- github.com/charmbracelet/x/ansi v0.12.0
- github.com/charmbracelet/x/conpty v0.2.0
- github.com/charmbracelet/x/exp/ordered v0.1.0
- github.com/charmbracelet/x/exp/slice v0.1.0
- github.com/charmbracelet/x/exp/strings v0.1.0
- github.com/charmbracelet/x/termios v0.1.1
- github.com/charmbracelet/x/term v0.2.2
- github.com/charmbracelet/x/vt v0.1.0
- github.com/charmbracelet/x/windows v0.2.2
- github.com/charmbracelet/x/xpty v0.1.4
- github.com/clipperhouse/displaywidth v0.11.0
- github.com/clipperhouse/uax29/v2 v2.7.0
- github.com/creack/pty v1.1.24
- github.com/dlclark/regexp2/v2 v2.8.4
- github.com/dustin/go-humanize v1.1.0
- github.com/jfreymuth/pulse v0.1.3
- github.com/landlock-lsm/go-landlock v0.11.2
- github.com/lucasb-eyer/go-colorful v1.4.1
- github.com/mattn/go-runewidth v0.0.31
- github.com/mitchellh/hashstructure/v2 v2.0.2
- github.com/muesli/cancelreader v0.2.2
- github.com/rivo/uniseg v0.4.8-0.20261110175422-3a370411ca06
- github.com/xo/terminfo v1.2.0
- github.com/yuin/goldmark-emoji v1.0.6
- github.com/yuin/goldmark v1.8.6

`libcap/psx` is offered under BSD-3-Clause **or** GPL-2.0-only; ouija uses it under the BSD-3-Clause terms.
