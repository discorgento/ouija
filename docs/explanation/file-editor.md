🔮 ouija docs · [Index](../index.md)

---

# The File Editor

> How the files card reads, edits and saves, and why it is built this way.
> Audience: developer

## Where it lives

The files plugin is `internal/workspace/plugins/files`. It talks to the
workspace only through `plugins.Host`.

| File | Holds |
|---|---|
| `plugin.go` | What outlives the card: editors, unsaved drafts, the list's width |
| `card.go` | State of an open card and how messages are routed |
| `search.go` | The list of files and folders |
| `view.go` | Layout and drawing |
| `input.go` | Keys and mouse while reading |
| `viewer.go`, `select.go` | The file being read: wrapping, colors, selection, copy |
| `buffer.go` | Text being edited: cursor, selection, undo. No screen, no files |
| `doc.go` | Loading and saving |
| `edit.go` | The editor's keys, mouse and drawing |
| `changes.go` | Line comparison and the marks in the margin |
| `find.go` | Search in the file |
| `scroll.go` | Scrollbars |
| `lines.go` | Comment, move, duplicate and replace |
| `persist.go` | Drafts written to disk |
| `reload.go` | Reading again what changed on disk |
| `markdown.go` | Cutting a `.md` into blocks |
| `preview.go` | Rendering the blocks with the style of the chat, the cache of what each renders to, and the rows each takes |
| `diagram.go` | Drawing a Mermaid block as text, the only file that knows the library that does it |
| `linemap.go` | Which row of the rendered file a line of the text is at, and back |
| `preview_pane.go` | The rendered file as a column: asking for it, drawing, selecting, copying |
| `modes.go` | The three ways of showing a `.md` and the buttons for them |
| `softwrap.go`, `softwrap_edit.go` | Wrapping the lines of a `.md` while editing |
| `sync.go` | Keeping the two columns of the split at the same place |

## Two views of one file

**Reading** shows a file of any kind that is text: cleaned by
`internal/termsafe`, wrapped to the width, colored in the background. Selection
is kept in lines and cells.

**Editing** works on a `doc`: lines of runes, with tabs and line breaks as the
file has them. It does not wrap; it scrolls sideways. Selection is kept in
lines and runes.

Leaving the editor writes its text back to the reading view, so there is one
thing on screen whether or not it is saved.

## Buffer and undo

A line is never changed in place, only replaced. An undo snapshot is therefore
a copy of the list of lines, not of their text. Letters typed in a row count as
one change. The number of snapshots is bounded, and further bounded for long
files (`maxUndos`, `maxUndoRows`).

## Drafts

A `doc` with changes is kept in `Plugin.drafts`, by path, until it is saved or
discarded. Cards come and go; the drafts stay. Half a second after a change,
and when the card closes, each is written to `ouija/drafts` in the state folder
(mode `0600`), with the text it was read from, and read back at the next start.

`Settle` compares the time and size of the file shown with those last seen, and
reads it again when they differ, unless there is a draft.

## Saving safely

A file is editable only if it can be written back byte for byte: valid UTF-8, at
most 1 MB, nothing `termsafe.Clean` would drop, and line breaks all of one kind.
The byte order mark and `CRLF` are restored on save.

`doc.save` refuses a read-only file, and asks twice before writing over a file
that changed on disk or through a link that leaves the project. It writes with
`internal/atomicfile`, which replaces the file in one step and keeps its mode.

**Trade-offs:** the replaced file is a new one, so hard links are broken and
extended attributes are not carried over. A change made between the check and
the write is lost.

## Marks in the margin

`compare` trims the lines equal at both ends and runs Myers' algorithm on the
rest, so its cost follows how much differs rather than how long the file is.
Past `maxDistance` differing lines it marks the whole differing region.

## Markdown

A `.md` or `.markdown` file can also be shown rendered, beside its text or in
its place. Three choices shape it.

**Blocks, not the whole file.** `markdown.go` cuts the text into blocks (a
paragraph, a list, a table, a fenced code block, a heading) and each is rendered
by itself with glamour, in the style of the chat without the `#` of the
headings. A block is cached by its text and the width, so a key typed in one
paragraph renders that paragraph and takes the rest from the cache
(`maxCachedBlocks`). The render runs off the main loop, one at a time: while it
runs, an answer for text that has since changed is dropped and the next `Settle`
asks again.

**Diagrams are blocks too.** A block that is fenced as `mermaid` goes to
`diagram.go` instead of glamour, and what it returns is cached and cleaned like
any other block. Ouija draws sequence diagrams in `internal/mermaid`. A syntax error
keeps the source visible as code. For unsupported sequence syntax and other
diagram types, `diagram.go` calls the diagram library. The library draws some incomplete sources without
a word (a link with no node at one end), so the source is checked first and a
wrong diagram is never shown in place of the code. A left-to-right flowchart
wider than the column is drawn again top-down, which is narrower for the same
graph; whatever is still wider is cut by the column like any other row. If
anything fails, the block takes the path it had before. A diagram takes more
rows than the lines it came from, so the map below is only as exact as a straight
line inside it.

**A map between the two.** Each block knows the lines it came from and the rows
it takes, so `linemap.go` turns a line of the text, with a fraction, into a row
of the rendered file and back. It is straight inside a block and exact at its
edges. It is what puts the line you asked for at the top, keeps the place when
the file is read again, and aligns the columns.

**Aligning without a loop.** In the split, `sync.go` keeps where each column was
at the last drawing. A column that is not where it was has been moved by the
user, and the other one is brought to its place. What the sync moves is recorded
after the drawing, so it is never taken for the user moving it. The comparison is
made when drawing because the cursor scrolls the text there. If both moved, or a
new render arrived, the text wins, as it is where you type.

**Wrapping only here.** `softwrap.go` wraps the lines of a `.md` on the screen
and keeps them whole in the text, because prose is read and written where it
wraps. In code a line has a meaning at its own length, so it keeps scrolling
sideways. The index of rows is rebuilt only for the lines that changed.

**What reaches the terminal.** The text goes through `termsafe` when the file is
read, and the rows glamour makes from it are filtered again to keep only the
codes that set color and weight, so nothing else can reach the terminal.

## Keeping it quick

The screen is redrawn at every mouse move, and `Settle` runs after every
message, so neither may do work proportional to the file when nothing changed:

- colors are asked for once per version of the text (`doc.version`);
- where each wrapped row starts is computed once per width;
- the text is compared by lines already split, not rebuilt on each key;
- of a Markdown file, only the block that changed is rendered again.

`bench_test.go` measures typing and selecting in a file of 30,000 lines, typing in
a Markdown one and typing in the split; `preview_test.go` measures rendering,
with and without the cache of blocks:

```sh
go test ./internal/workspace/plugins/files -run XXX -bench . -benchmem
```

---

🔮 ouija docs — [Index](../index.md) · [Look at and edit files](../how-to/files.md)
