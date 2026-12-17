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

Linked into the `ouija` and `ouija-mcp` binaries. The full license text of each module is in its own repository (and in the Go module cache); the list below comes from `go list -deps ./cmd/...`. Versions are left out on purpose, so a dependency bump does not make it stale; the exact versions and texts are in `THIRD_PARTY_LICENSES.txt`, shipped in every release archive.

### Apache-2.0

- github.com/ebitengine/oto/v3
- github.com/ebitengine/purego

### BSD-3-Clause

- github.com/atotto/clipboard
- github.com/bits-and-blooms/bitset
- github.com/gorilla/css
- github.com/jezek/xgb
- github.com/microcosm-cc/bluemonday
- github.com/srwiley/oksvg
- github.com/srwiley/rasterx
- golang.org/x/image
- golang.org/x/net
- golang.org/x/sync
- golang.org/x/sys
- golang.org/x/text
- mvdan.cc/sh/v3

### BSD-3-Clause (or GPL-2.0-only)

- kernel.org/pub/linux/libs/security/libcap/psx

### MIT

- github.com/AlexanderGrooff/mermaid-ascii
- github.com/elliotchance/orderedmap/v2
- github.com/gookit/color
- github.com/sirupsen/logrus
- charm.land/bubbles/v2
- charm.land/bubbletea/v2
- charm.land/glamour/v2
- charm.land/huh/v2
- charm.land/lipgloss/v2
- github.com/alecthomas/chroma/v2
- github.com/aymerick/douceur
- github.com/catppuccin/go
- github.com/charmbracelet/colorprofile
- github.com/charmbracelet/harmonica
- github.com/charmbracelet/ultraviolet
- github.com/charmbracelet/x/ansi
- github.com/charmbracelet/x/conpty
- github.com/charmbracelet/x/exp/ordered
- github.com/charmbracelet/x/exp/slice
- github.com/charmbracelet/x/exp/strings
- github.com/charmbracelet/x/termios
- github.com/charmbracelet/x/term
- charm.land/cvt
- github.com/charmbracelet/x/windows
- github.com/charmbracelet/x/xpty
- github.com/clipperhouse/displaywidth
- github.com/clipperhouse/uax29/v2
- github.com/creack/pty
- github.com/dlclark/regexp2/v2
- github.com/dustin/go-humanize
- github.com/jfreymuth/pulse
- github.com/landlock-lsm/go-landlock
- github.com/lucasb-eyer/go-colorful
- github.com/mattn/go-runewidth
- github.com/mitchellh/hashstructure/v2
- github.com/muesli/cancelreader
- github.com/rivo/uniseg
- github.com/sahilm/fuzzy
- github.com/xo/terminfo
- github.com/yuin/goldmark-emoji
- github.com/yuin/goldmark

`libcap/psx` is offered under BSD-3-Clause **or** GPL-2.0-only; ouija uses it under the BSD-3-Clause terms.
