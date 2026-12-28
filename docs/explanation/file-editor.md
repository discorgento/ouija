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
| `kind.go` | Choosing a preview by file extension, or by name for some lock files |
| `json.go` | Reading JSON tokens and tracking source lines |
| `yaml.go`, `yaml_value.go` | Reading a subset of YAML: documents, blocks, scalars, flow on one line |
| `yaml_render.go` | Drawing the YAML nodes as rows, with a span per source line and the warning rows |
| `jsonl.go` | Reading JSON Lines one line at a time: the compact record, its number and the cache of records |
| `csv.go` | Reading CSV and TSV: the records, the header rule, the errors and the width of each column |
| `csv_table.go` | Drawing the records as a table fitted to the width, or as one field per row |
| `csv_cells.go` | How many cells a value takes on the screen, and wrapping it |
| `log.go` | Drawing a log: the groups, the colors, wrapping, the limits and a span per line |
| `log_line.go` | Recognizing the time, the level and the mark of a line that goes on from another |
| `toml.go` | Reading TOML one statement at a time: headers and pairs, what each table has defined, and going on after an error |
| `toml_value.go` | Reading the keys and values of TOML |
| `toml_render.go` | Drawing the statements of TOML as rows, the limit and a span per statement |
| `openapi_tree.go` | Telling whether a file describes an API, and reading JSON into the nodes of YAML |
| `openapi.go` | Reading from those nodes what the summary of an API shows, for OpenAPI 3 and Swagger 2.0 |
| `openapi_render.go` | Drawing the summary: the sections, the columns, the colors and a span per part |
| `diff.go` | Reading a patch: its files, their blocks and lines, the mail around them, and the counts that do not match |
| `diff_path.go` | The names of a file of a patch, decoded from quotes, and what happened to it |
| `diff_render.go` | Drawing a patch, whole or as the list of its files, with a span per line |
| `rows.go` | The writers that color, indent and wrap rows: one for JSON, JSON Lines and YAML, and one with a limit of rows for TOML, OpenAPI and diffs |
| `markdown.go` | Cutting a `.md` into blocks |
| `preview.go` | Rendering the blocks with the style of the chat, the cache of what each renders to, and the rows each takes |
| `diagram.go` | Reading Mermaid fences, calling `internal/mermaid` and retrying wide flowcharts top-down |
| `linemap.go` | Which row of the rendered file a line of the text is at, and back |
| `preview_pane.go` | The rendered file as a column: asking for it, drawing, selecting, copying |
| `modes.go` | The three ways of showing Markdown, JSON, JSON Lines, YAML, CSV, TSV, a log, TOML or a diff and the buttons for them |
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

**Diagrams are blocks too.** For a top-level `mermaid` fence, `diagram.go`
checks the source size and passes the text and column width to
`internal/mermaid`. The package draws sequence diagrams and top-down or
left-to-right flowcharts in plain text. Each call owns its layout, so preview
workers can draw different blocks concurrently. If a left-to-right flowchart
overflows, the preview tries it top-down and keeps the narrower drawing.
The column clips any remaining overflow.

The preview cleans and caches the rows like any other block. A syntax error,
unsupported feature, size limit or drawing failure leaves the block visible
as code. The [files guide](../how-to/files.md) lists supported constructs and
limits. A diagram can occupy more rows than its source, so the line map
interpolates within the block.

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

## JSON

A comma or a closing bracket can change the meaning of everything that
follows. JSON therefore goes through one decoder for the whole document
instead of the Markdown block cache. Reading tokens with `UseNumber` keeps
key order, repeated keys and number spellings. The next token after the
root must be EOF. Decoded strings pass through `termsafe.Clean` and the
finished rows through `onlySGR`. The renderer only receives a string.

The preview key includes the format, width and source version. A mouse move
reuses the result. A syntax error replaces the entire preview until a new
version renders. The size and depth limits bound each pass.

An empty file keeps its reader note in the preview until the first edit.
In split mode the preview key takes the note from the current document so
that a draft or a reload cannot inherit a stale note from the reader.

Each source line starting a key or value at any depth gets one span. The map
uses the first row of that span when following the source. All rows of a
compact document point back to line one. The split tracks source lines
directly because the JSON editor scrolls horizontally.

Each edit that reaches the preview worker triggers a full parse. In
`BenchmarkTypingJSON` on a Ryzen 5 5600 with Go 1.27.5 on Linux, changing
one digit, rendering and drawing took about 32 ms and allocated 29 MB for
30,000 lines. A single line of 1 MiB with one long string took 50 ms and
allocated 27 MB. A malformed document of 30,000 lines with a trailing comma
took 20 ms and allocated 16 MB. These figures include temporary allocations
and vary with the number and shape of the values.

## YAML

YAML is the second data format, so what JSON and YAML both use was moved out
of the JSON code and nothing else. `previewKind.data()` and `sizeNote()` stand
where the code asked `kind == jsonFormat`; `previewDoc.discrete` (once `json`)
selects the token-start map in `linemap.go`; `doc.emptyNote()` (once
`jsonNote`) keeps the empty file note; and `rows.go` holds the writer that
colors, indents and wraps rows. The JSON tests pass as they were.

The standard library has no YAML, so `yaml.go` reads a documented subset by
hand. The text is cut in documents at `---` and `...` on the start of a line,
which is also where reading resumes after a document with an error. Each
document is read by indentation into nodes that keep their source line. The
first error stops that document and carries its line and column. Nothing is
converted: a scalar is shown as written and only its color depends on the
YAML 1.2 core schema.

Quoted text may take several lines and is folded as YAML folds it, which is what
the program that reads the file gets. A line no deeper than the key it belongs to
ends the search for the closing quote, so a quote left open is reported where it
opens and not at the next quote of the file. The exception is a line with only the
closing quote, which many people leave at the margin. Common readers take text at
the margin too, against the standard; here it is an error, for the reason above.

What is outside the subset is never read by half. An anchor, alias, merge key,
tag, complex key, empty key, directive, flow over several lines or plain scalar
over several lines becomes a note: a row of `! <feature> not supported (line N)` placed
where the thing was, which `previewDoc.notes` lists so that `drawPreview`
paints only those rows amber. `warn` still paints a whole preview, for when it
is only a message. An alias is never followed, so a file cannot make the
preview grow by pointing at itself. A tag over a block keeps the block and
notes the tag; over an inline value it leaves the value out.

Text is cleaned after its escapes are decoded: double-quoted scalars are shown
with `strconv.Quote` over `termsafe.Clean`, so an escape stays visible and
cannot reach the terminal, and the finished rows go through `onlySGR`. The
limits are the ones of JSON, 1 MiB and 64 levels, counted over maps and
sequences. A line that holds only properties recurses without gaining indent,
so it is counted too. A flow collection with something outside the subset is
skipped to where it closes, or only its line when it never does. A file can open
one on every line and close none, so `flowEnd` works out once, from the last
line up, which ones close. `FuzzParseYAML` checks that no input panics, takes
more than two seconds, or leaves spans out of order. It found an invalid byte
that the row writer measured as three, and a note whose line came before its
value.

In `BenchmarkTypingYAML` on the machine above, changing one digit, rendering and
drawing took about 36 ms and allocated 64 MB for 30,000 lines of a sequence of
maps. A 1 MiB single value took 42 ms and 21 MB. A document of 30,000 lines
with an error on the last took 21 ms and 46 MB. Selecting with the mouse asks
for no new render: `BenchmarkSelectingYAML` takes 0.65 ms on 30,000 lines.

## JSON Lines

JSON Lines is the second reader of JSON, so only two things moved out of the
JSON code: the five token colors, now a type that `jsonPreview` embeds, and the
function that finds the line and column of a syntax error. The JSON tests pass
as they were.

Unlike JSON, a line cannot change the meaning of the next one, so each line is
read on its own: `json.Valid` first, then the tokens with `UseNumber`, which keep
key order, repeated keys and number spellings. A line with two values or text
after its value fails `json.Valid`, and `encoding/json` gives the offset that
becomes the column of the note. The note never shows the line. Strings and keys
pass through `termsafe.Clean` before `strconv.Quote`, and the rows of a record
through `onlySGR`.

A valid line is read into a flat list of tokens, each container keeping the
count of its members and where they end, and then drawn. A value that fits on
the row in course stays there; one that does not opens one member per row,
indented as in JSON, and the same choice is made again for each member, so a
short array stays on the row of its key. Trying a value on one row stops as
soon as the row is full, so a long record costs one row per container tried.
Past the depth JSON draws, a container is drawn as its count. A token goes to
the next row whole when it fits one, and keeps room for the comma or colon
after it, so the wrap does not cut `"key"` in two.
A row never ends with the space that follows a colon: when the value after it
starts the next row, the space is cut. This only keeps the rows clean: it does
not show on the screen, and copying cuts the end of each row anyway. A space
inside a string is part of its text and stays in the row.

Folded, with the **fold** button or `Alt+Z`, every container below the top is
drawn as its count and the top shows 20 members, then `…N more`. The list then
keeps only what is drawn: a record of 250 KiB keeps some 40 tokens, not tens of
thousands, so folding a long record costs about what counting it does. Strings
are cleaned and quoted when they are drawn, not when they are read. Whether a
file is folded is kept per path in the plugin, like the view, and is part of
the key of the render, so pressing the key asks for a new one.

Each record gets one span of one source line, with `discrete` set, so every row
of a wrapped record maps back to its line and a blank line maps to the record
above. Error rows are listed in `previewDoc.notes` and painted amber, and they
do not move the spans of their neighbors.

A file of 30,000 lines read whole on every key would cost tens of milliseconds
in `encoding/json` alone, so records are kept in a cache of their own: an
instance of `blockCache` beside the Markdown one, which it does not share, so
that one never empties the other. The key is the width of the record without
its `#N`, whether it is folded, and the text of the line; a note is kept under
the same key after a
`!`, which no width starts with, so a line that stays invalid is not checked
again either. The number is added when the rows are put together, so a line
inserted in the middle reads that line only, and the records after it keep
their entries. A line over the limit is not kept. The rows drawn in one render
go through `onlySGR` in a single pass, as in JSON: each pass makes a parser
with a buffer of its own, which once per record cost gigabytes on a file read
for the first time. The cache holds 131,072 records, a file of 100,000 short
records in about 12 MiB, and the 32 MiB bound of `blockCache` counts for each
instance. A file with more records than that empties it on every render and is
read whole each time, off the main loop.

The limit of one line is 256 KiB. It is there to be read, not for speed:
reading a line of 1 MiB takes a few milliseconds, but 256 KiB already wrap to
thousands of rows of one record, and to tens of thousands when its members open
one per row. Opened, each row also carries its indent and colors, so the rows of
a deeply nested record can weigh some 50 times its text: four such lines of
245 KiB outgrow the 32 MiB of the cache, which then empties on every render, and
each render reads them again, off the main loop. A line nested deeper than 10,000 levels is
reported as invalid, since `encoding/json` stops there. `FuzzRenderJSONL`
checks that no input panics, takes more than two seconds, or leaves spans or
notes out of order.

In `BenchmarkTypingJSONL` on the machine above, changing one digit, rendering and
drawing took about 13 ms and allocated 19 MB for 30,000 different records, most
of it putting the numbered rows together; the same with an invalid last line
took 13 ms. A record of one 200 KiB string took 5.5 ms, and a line of 1 MiB,
shown as a note, 24 ms. Putting a record in the middle of 30,000 and taking it
out (`BenchmarkInsertingJSONLLine`, four keys) took 50 ms, about 13 ms a key.
`BenchmarkReadingJSONL` reads with nothing in the cache, as when a file is
opened, the width changes or the file is folded: 30,000 different records took
about 100 ms in either form, and a record of 250 KiB made of members like
`"k1":{"a":[1,2,{"b":"c"}],"d":null}` took 36 ms and 26,000 rows open, and 3 ms
and 23 rows folded. Selecting with the mouse asks for
no new render: `BenchmarkSelectingJSONL` takes 0.7 ms on 30,000 lines.

## CSV and TSV

`encoding/csv` reads the file, with the delimiter of the extension, any number
of fields per record and no lazy quotes. `FieldPos` gives the line a record
starts on and `InputOffset` where it ends, so a record with line breaks inside a
cell gets one span over all its lines. The map is `discrete`, as in JSON Lines.

After an error the reader goes on at the line after the **error**. For a quote
left open that is the end of the file, so typing one quote would empty the table.
When the error is past the line the record starts on, a new reader starts at the
line after that one. All of them share one buffer: a file of 1 MiB with an open
quote on every line needs some 209,000 readers. The lines inside a cell that was
really meant to take several are then shown as records. The notes have the
position, counted in runes, and a reason written here, never the text of the file.

The number of fields expected is the most common one, not that of the first
record: a title on the first line would otherwise mark every other record.

`drawPreview` cuts what is past the column and does not scroll sideways, so a
table wider than the preview would lose whole columns without a word. The split
of a screen of 160 columns leaves 52 cells. `csvLayouts` are tried in order, with
the narrow columns kept and the wide ones sharing the rest, down to 8 cells with
spaces around the separator and 6 without; below that each field gets a row of
its own. The limits come from counting the rows drawn for a dozen real files:
narrower columns broke almost every value and took more rows than one field per
row in some, and wider limits gave up tables that read well.

A column is only straight if every value is measured as the terminal draws it.
`runeCells`, which the other formats wrap with, counts `✅` as one cell and a flag
or a family emoji as several, so `csv_cells.go` corrects it with the runes that
differ and the sequences that join. `runeCells` itself is not changed, since the
other previews would wrap differently. Scripts that join letters with vowel signs,
and a few rare ones, can still be off.

Values pass through `termsafe.Clean` after bytes that are not UTF-8 are replaced,
and all rows go through `onlySGR` in one pass, parted by tabs, which no row has.

The whole file is read again on each change, off the main loop: a quote changes
the meaning of what follows and one value can change the width of every row, so
there is little to keep. In `BenchmarkTypingCSV` on the machine above, changing
one digit, rendering and drawing took about 44 ms and allocated 45 MB for 30,000
different records, 46 ms with a quote left open at the top, and 48 ms for one
value of 1 MiB; 10,000 records of 12 fields, one field per row, took 71 ms. An
open quote on every line of 1 MiB took 263 ms. Selecting with the mouse asks for
no new render.

The cost follows the text drawn and not the size of the file: a table pays for
every separator on every row, and one field per row repeats the names. So the
limits are 262,144 rows and 32 MiB of rows with their colors, and not a number of
records or columns. Without the second, a wide first line over a million bytes of
short records took seconds and gigabytes; with it, 274 ms. `FuzzRenderCSV` checks
that no input panics, takes more than two seconds, lets a control through, or
leaves spans or notes out of order.

## Logs

A log has no grammar, so nothing in it is an error: `log_line.go` recognizes what
it can in each line and the rest is plain text. Every line of the source is
drawn, with a span of its own, and the map is `discrete`, as in JSON Lines. Only
`.log` is taken, since `.out`, `.err` and `.txt` hold anything.

The time is only painted, never read as a date, so whether `03/04` is a day or a
month does not matter. A level in capitals counts as a word of its own in the
first 80 characters. In any other case it has to be marked, `[info]`,
`level=error` or `warning:`. In 259 log files of one desktop machine, accepting
any case changed 1,387 of 276,695 lines, and the 25 most common shapes among them
were prose or fields such as `err=-9`. Only 6 lines had a level in capitals past
the 80 characters. Those files came from editors, package managers and
installers, not from servers in production.

A head is a line with a time or a level, and the lines under it are grouped in
two ways. One with a mark, an indentation or a prefix such as `Caused by:`,
belongs to the head and is drawn in gray; no level is looked for in it. One with
no mark belongs to it only until the first blank line, and keeps the normal
color, because it may be plain output and not part of the message. Dimming
everything up to the next time grayed out up to 217 lines of common output in a
row. What is accepted:

- a line that has nothing to do with an error, right under it with no blank line
  between, is in its group: telling them apart would be guessing;
- `panic: ` opens a group, or a panic of Go would hang from the last `INFO`;
- a `Traceback` continues the group of a warning or worse, which is most often
  the message that logged it, and opens a group in red under anything else.

The bar of a group takes the first two cells of the indentation, and the rest is
kept up to a third of the width, so a deep trace still has room for its text.

The reader of the files card loads the first 1 MiB of a file, and the source
shows that. Half a JSON is not valid, so the other formats show a note in its
place; half a log reads well, so the preview draws the same part under a note.
Showing the end instead would put lines beside the source that it does not have,
and needs the reader itself to change. The note is in the span of the first line,
so that an edit or a reload at the top does not scroll it out of sight.

Text goes through `termsafe.Clean`, which takes the escape character out of a
color and leaves `[31m`. That would glue itself to the level after it, so
`logText` removes it too, and a `[0m` written on purpose goes with it. A number
before a `]` stays, as in `rate(x[5m])`, unless it is a code that ends a color.
The rows go through `onlySGR`.

There is no regular expression where lines are read: the shapes of a time are
compared byte by byte. In a prototype, 30,000 lines took 31 ms that way and 225
ms with `regexp`. There is no cache either: how a line is drawn depends on the
group above it, and reading everything again is quick enough. In
`BenchmarkTypingLog` on the machine above, changing one digit, rendering and
drawing took about 34 ms and allocated 29 MB for 30,000 different lines, 40 ms
for 500 stack traces of 40 lines and 42 ms for one line of 1 MiB. Selecting with
the mouse asks for no new render: `BenchmarkSelectingLog` takes 0.7 ms on 30,000
lines.

No line is cut short, so the limit is on the rows drawn, 262,144 as in CSV, and
it is checked inside a long line too. It is there for files of very short lines,
where the number and the colors of a row outweigh its text: 1 MiB of lines of
one letter takes 100 ms and stops at the limit, with a note of the line to go on
from.

## TOML

The standard library has no TOML, so `toml.go` and `toml_value.go` read it by
hand, the whole of 1.0 and 1.1. A file that uses something of 1.1 gets no note:
the preview is there to read the file, and which version a tool takes is not in
it. The cost is that a file refused by a tool of 1.0 looks right here.

A file is read one statement at a time, a header or a key with its value, and
each is drawn before the next is read. Each has one span, from the line it starts
on to the one its value ends on, and the map is `discrete`, as in CSV: a line
inside a long list goes to the statement it is in, and not to its item.

While a file is being typed it is invalid most of the time, so an error cannot
take the preview away, as it does in JSON. There are two kinds:

- a statement that cannot be read becomes a note, and reading goes on at the line
  after the one it *started* on. Going on where it failed would lose the rest of
  the file to one quote left open. The lines of a broken list would then give an
  error each, so those in a row share the first;
- a statement that reads well but clashes, a key or a table defined twice, is
  drawn with its note under it, also when the key is inside an inline table.

The keys under a header that clashes, or that cannot be read, go to a table of
their own. Typing `[client` over keys that are there would otherwise report them
as repeated in the table above.

What is accepted: the lines of a text whose `"""` is never closed may themselves
look like `key = value`, and are then drawn as keys. Telling them apart would be
guessing where the text was meant to end.

Reading from the second line again after each error could read the file once for
every line of it. What is read again is bounded to the size of the file, or 64 KiB for
a smaller one, and past that reading goes on after the place of the error.

A list or an inline table stays on its row when it fits, the rule of JSON Lines.
Measuring one stops at the end of the row, so a long list costs no more to
measure than a short one. Nothing is cut short, and the limit is on the rows
drawn, 262,144 as in CSV. It is checked at each row, since one list or one text
can be the whole file. Lists and inline tables are read up to 32 levels deep,
which also bounds the recursion.

`Cargo.lock`, `poetry.lock` and `uv.lock` are taken by name because `.lock` says
nothing: other tools write JSON, YAML or a format of their own in it.

Dates are checked and never turned into a time, so what is on the screen is what
is in the file. Strings in double quotes are drawn with `strconv.Quote` over
`termsafe.Clean`, as in YAML, the rest goes through `termsafe.Clean`, and the rows,
kept in one buffer, go through `onlySGR` in a single pass.

In `BenchmarkTypingTOML` on the machine above, changing one digit, rendering and
drawing took about 44 ms and allocated 38 MB for 30,000 lines, with or without an
error on the first. A list of 1 MiB takes 114 ms. The slowest found is 1 MiB of
lines that fail one by one with a good one between them, each with a note of its
own: 150 ms. `BenchmarkSelectingTOML` takes 0.7 ms on 30,000 lines, since
selecting asks for no new render; on a single line of 1 MiB the source itself
takes 70 ms, whatever the format.

## OpenAPI

OpenAPI is not one more format but another way to draw two that were there, so it
has no entry of its own in `kind.go`: the root of a JSON or YAML file decides. A
YAML file is read into nodes anyway, and looking at them takes no second read. JSON is
drawn token by token with no nodes, so they are built only when the text has
`"openapi"` or `"swagger"` in it, and every other JSON file is read once, as
before. They are the nodes of YAML, so one reader takes both formats.

Swagger 2.0 is taken too, since it is still common: of 555 descriptions found on one
development machine, most of them inside dependencies, 548 were Swagger 2.0. Paths
and responses are written the same way in both; the servers and the body are not,
and `openapi.go` turns the two into the same `apiSpec`. The drawing knows nothing
of the file.

The summary hides most of the file, the schemas first of all. So the tree is one
key away, on the button and the map of choices that fold JSON Lines.

A reference is text. Following one inside the file could make a small file draw
without end, and following one outside would open files and addresses because a
document says so. The cost is that a parameter written as a reference shows no
name and no place.

Nothing is validated. A part with an unexpected shape becomes a note in its place
and the rest goes on, because a file being typed has the wrong shape most of the
time. A syntax error still takes the whole preview, as in JSON and YAML, since
without the tree there is nothing to summarize.

The map is `discrete`, with a span for each path, method, parameter, body and
response. The parts of a method are always drawn in the same order, whatever theirs
is in the file, and the parameters of a path are drawn again in each of its
methods. The map needs its lines in order, so a part from a line above the last
one stays in the span in course. What is accepted: going to such a line in the
source brings a row nearby in the preview, not its own.

The text beside a code or a name lines up under its own start. Past half of the
width that would leave it a narrow column, so there a text that does not fit whole
goes on a row under. A reference is cut at the end of the row, because its only
space is after the arrow.

Texts are cleaned when they are read, and the rows go through `onlySGR` in one pass.
There is no limit of paths or of parameters: the size of the file bounds them. What
it does not bound are the parameters of a path, repeated for each of its eight
methods, so the rows drawn are limited to 262,144, as in CSV. The `consumes` at the
root of a Swagger file is repeated in the same way, and is cut at 512 bytes with a
`…`: the longest one in the files above has 298.

In `BenchmarkTypingOpenAPIInYAML` and `BenchmarkTypingOpenAPIInJSON`, on the machine
above, one changed digit takes about 25 ms for 30,000 lines in either format. The
time grows with the rows drawn. Files of 1 MiB made up to draw the most take longer:
191 ms with a `consumes` repeated in every method, and 146 ms with thousands of
parameters shared by eight methods. A JSON file of 1 MiB that has the word
`"openapi"` and is no API pays for the nodes and for its tree, 218 ms.

## Diff

The changes card already reads and draws diffs, but its reader takes only what
`git diff` writes for it and keeps what staging needs. A patch in a file can come
from a mail, from `diff -u` or from a hand, so `diff.go` is a reader of its own and
the two plugins share nothing but the colors of the theme.

The header of a block says how many lines it has, and one line typed makes it
wrong. `git apply` stops there and says that the patch is corrupt. The preview reads
the lines that look like the block's instead, whatever the header says, and when the
two differ a note gives both counts. It corrects nothing: the file is the user's, and
which of the two is wrong is not known here.

Reading by the look of the lines has one doubt. A removed line that starts with
`-- `, a comment in SQL or Lua, is written `--- `, as the start of another file is.
Inside a block that still lacks lines it is taken as removed, and another file starts
only when `--- `, `+++ ` and `@@ -` come in three lines in a row. Even then the first
two are content if they are exactly the lines that the block lacks. Once the counts of
the block are complete, `--- ` and `+++ ` are enough. An empty line is context while
the block lacks lines, because some mail programs drop the space it had, and ends the
block after that.

The numbers of the lines come only from the header of their block. There is one
column of them, not one for each side: in a split of 160 columns the preview has 52,
and with two columns 35% of the lines of the patches looked at would wrap, instead
of 29%. A removed line has its old number and the others the new one, as in the
changes card.

In a patch made by `git format-patch` the mail comes first and would fill the first
screen of a split. The line with the commit, the table of files, which repeats the
first row, and the signature are left out. The signature starts with `-- `, which is
also how a removed line with only `- ` is written. The version of git on the line
after it tells them apart; any other text there makes a signature only in a mail,
after a complete block, and when it does not look like more of the patch.

Folding, on the button and the map of choices that fold JSON Lines, draws one row for
each file. One patch in ten of those looked at has 13 files or more. Notes stay when
folded, so that a problem is not hidden.

The code has no colors for its language. In a prototype they took 30,000 lines from
33 ms to 689 ms for each key.

The map is `discrete`, with a span for each line of the patch that has rows. The lines
of git left out, such as `index`, belong to the span above.

Each text of the patch goes through `termsafe.Clean` before it is drawn, so that a
patch cannot send a sequence to the terminal. The rows do not go through `onlySGR`
after that, as those of the other formats do: every text in them is already clean, and
the second pass is slow on a long patch. A path in quotes and the headers of a mail
are cleaned after they are decoded.

The text of added and removed lines has a light color of its own instead of the
terminal's. The two backgrounds are dark in every theme, and on a light terminal its
dark text could not be read on them.

There is no limit of files or of lines, since the size of the file bounds them; the
rows drawn are limited to 262,144, as in a log.

The reader was compared with `git apply --numstat` on 252 patches, most of them from
pull requests of public repositories. The files and the counts are the same in 249. Of
the other three, one was edited by hand and git refuses it, and two have a line of
`diff -r` about a binary file, which git does not list. They were also the same in 700
patches that git made of random files full of lines that look like headers. Patches
written or edited by hand are hardly among them.

In `BenchmarkTypingDiff` on the machine above, changing one digit, rendering and
drawing took about 10 ms and allocated 9.6 MB for 30,000 lines. The slowest file of
1 MiB found, with only headers of blocks, took about 85 ms to read and draw.

## Keeping it quick

The screen is redrawn at every mouse move, and `Settle` runs after every
message, so neither may do work proportional to the file when nothing changed:

- colors are asked for once per version of the text (`doc.version`);
- where each wrapped row starts is computed once per width;
- the text is compared by lines already split, not rebuilt on each key;
- of a Markdown file, only the block that changed is rendered again.

`bench_test.go` measures typing and selecting in a file of 30,000 lines, typing in
a Markdown one, typing in the split and editing JSON, JSON Lines, YAML, CSV,
TOML, OpenAPI, a diff or a log (30,000 lines, a 1 MiB document and a malformed document, for JSON Lines
a line put in the middle, and for a log stack traces and lines of one letter
instead of a malformed document); `preview_test.go` measures rendering,
with and without the cache of blocks:

```sh
go test ./internal/workspace/plugins/files -run XXX -bench . -benchmem
```

---

🔮 ouija docs — [Index](../index.md) · [Look at and edit files](../how-to/files.md)
