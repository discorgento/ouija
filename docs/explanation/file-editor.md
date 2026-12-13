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

## Keeping it quick

The screen is redrawn at every mouse move, and `Settle` runs after every
message, so neither may do work proportional to the file when nothing changed:

- colors are asked for once per version of the text (`doc.version`);
- where each wrapped row starts is computed once per width;
- the text is compared by lines already split, not rebuilt on each key.

`bench_test.go` measures typing and selecting in a file of 30,000 lines:

```sh
go test ./internal/workspace/plugins/files -run XXX -bench . -benchmem
```

---

🔮 ouija docs — [Index](../index.md) · [Look at and edit files](../how-to/files.md)
