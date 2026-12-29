🔮 ouija docs · [Index](../index.md)

---

# Look At and Edit Files

> Read, search, edit and send your project's files without leaving the
> workspace. Audience: user

## Open the card

Click **files** on the tab bar, press `e` on the board, or press `Alt+Shift+E`
anywhere. A card opens over the screen, with the files on the left and the one
selected on the right. Your terminal keeps running under it, at the same size.

Before you type, the card lists the files the terminal named most recently, so
the one your agent just mentioned is at the top.

## Find and browse

| To | Do |
|---|---|
| Find a file | Type part of its name or path. Add `:42` to go to line 42 |
| Find text in the files | `Ctrl+T`, or click **in files**. See [Search in every file](#search-in-every-file) |
| Browse folders | With nothing typed the project is a tree: click a folder, or press `→`, to open it in place, and again, or `←`, to close it. `Tab` lists that folder alone, and `←` goes back. Typing `src/` lists that folder |
| Choose another | `↑` and `↓`, or click it |
| Scroll | The wheel, `PgUp` and `PgDn`, or drag the scrollbar |
| Resize the list | Drag the line between the list and the file |

## Search in every file

Press `Ctrl+T`, or click **in files** beside the close button, and type. What you
have selected is searched for at once. Press `Ctrl+T`, the button or `Esc` to
go back to the search by name, as you left it.

The lines found come under the name of their file, with how many times the file
has the text, and the total is written over the list. Click a file, or mark it
and press `←` or `→`, to fold its lines away or show them again.

| To | Do |
|---|---|
| Choose a line | `↑` and `↓`, or click it. The file shows as text at that line |
| Send it to your agent | `Enter`, which types `src/cart.go:14` |
| Read the file whole | `Tab`, and `Esc` to come back to the list |
| Edit it | `Ctrl+E` |

The text is searched as written, whatever the case, from 2 characters on. There
are no patterns, and nothing is replaced across files.

Left out:

- what `.gitignore` names, in the project, above it in the repository and in
  `.git/info/exclude`. Your global ignore file is not read, and a file that git
  tracks although it is ignored is left out too;
- `.git`, `node_modules` and `vendor`, ignored or not. The search by name still
  finds what is in `vendor`;
- binary files, symbolic links, pipes, and protected files such as `.env` and
  private keys;
- changes not saved: the files are searched as they are on disk.

It stops at 500 lines, at 50 lines of one file, shown as `50+`, at 20,000 files
and after 30 seconds, and skips files over 1 MiB. The list says when one of these
cut something.

## Read and copy

| To | Do |
|---|---|
| Start typing | Click in the text |
| Select | Drag, `Shift`+click, or double-click a word |
| Copy | Click **copy** or press `Ctrl+C` |
| Mark a line | Click its number. Click it again to take the mark off |
| Choose lines to send | Select them, by drag or `Shift`+click |
| Send it to your agent | `Enter`, or click **send** |
| Open it in another app | Click **open with…**, or press `Ctrl+O` |
| Show it in your file manager | Click **show folder** |
| Close the card | `Esc`, `×`, or click outside it |

**send** types where the file is into the agent of the tab, the one in focus or
else one beside it: `README.md` for a file, `README.md:12` for a marked line,
`README.md:9-18` for the lines selected, `docs/` for a folder. The button says
which. Nothing is submitted: finish your question and press `Enter` yourself. In
a tab with no agent the button is dimmed, and pointing at it says why.

Point the mouse at a button to see its key.

## Read and edit Markdown

A `.md` or `.markdown` file can be seen rendered: titles, lists, tables, quotes
and code blocks laid out and colored, with no `#`, `**` or `|` marks. Images are
not drawn. Choose the file in the list and it shows rendered beside it; the list
stays, to go on through the folders. Press `→` or `Tab` on the file, or click
it, for the arrows to scroll it instead of moving through the list.

Control and invisible characters that the file writes as entities, such as
`&#x202e;`, are left out of the rendered file, as they are of the text.

Three buttons at the top right choose how the file is shown, and `Alt+M` goes
to the next one:

| Button | Shows |
|---|---|
| **view** | The rendered file alone |
| **split** | The text on the left and the rendered file on the right, changing as you type |
| **src** | The text alone |

- **split** needs room: about 81 columns for the file, beside the list. In a
  narrower card the button is not shown, and **view** and **src** remain.
- The choice is kept for each file while ouija runs. Only Markdown, JSON,
  JSON Lines, YAML, CSV, TSV, log, TOML and diff files have these buttons. Some
  have one more: **fold** for [JSON Lines](#read-and-edit-json-lines) and
  [diffs](#read-diffs-and-patches), and **tree** for JSON and YAML files that
  [describe an API](#read-openapi-files). `Alt+Z` presses either.
- In **view**, scroll with the wheel, `↑` `↓`, `j` `k`, `PgUp` `PgDn`, `Space`,
  `Home` and `End`. Select with the mouse and copy with `Ctrl+C`: you get the
  text as it looks, without color. With nothing selected, `Ctrl+C` copies the
  whole file as Markdown text, not as rendered.
- `Ctrl+E` (edit), `Ctrl+H` (replace), `Ctrl+F` (search) and `Ctrl+G` (go to a
  line) bring the text back: beside the rendered file where there is room,
  alone where there is not. A letter typed over the rendered file does nothing.
- In **split**, scrolling one column brings the other to the same place, and so
  does moving the cursor or going to a line. While you type, the rendered file
  follows the text.
- While you edit a Markdown file its long lines wrap at the width of the column
  instead of scrolling sideways. The file itself is not changed: only the
  screen breaks the lines, and list items continue under their text. Other
  files still scroll sideways.
- Use a top-level `mermaid` fence to draw a diagram in plain text. Fences inside
  lists or quotes stay as code. Ouija draws these diagrams:
  - `sequenceDiagram` supports participants and actors, aliases, a title on the
    first line after the declaration, numbered messages, self-messages,
    activations, notes and nested `loop`, `alt`/`else`, `opt`, `par`/`and`,
    `critical`/`option` and `break` blocks. Write `participant PS as Payment Service`
    and use `PS` in messages. Use one statement per line.
  - `flowchart` and `graph` support `TD`, `TB` and `LR`. Nodes can be rectangles,
    rounded boxes, stadiums, decisions, cylinders or circles. Links can be
    solid, dotted or thick, with optional labels and arrows. You can chain
    links, group endpoints with `&`, draw cycles and nest subgraphs. Ouija
    ignores `classDef`, `class`, `style`, `linkStyle` and `:::` because they
    only affect styling.
  - A wide left-to-right flowchart gets a second drawing from top to bottom.
    If that drawing is narrower, the preview uses it and adds a note. The
    column clips any remaining overflow.
  - Invalid or unsupported diagrams stay as code. Examples include front
    matter, bidirectional arrows, sequence `rect`, `box`, `create`, `destroy`,
    `link`, `links`, `accTitle` and `accDescr`, and flowcharts with `RL`, `BT`,
    `click`, asymmetric nodes, empty subgraphs, links to subgraph frames or
    a separate direction inside a subgraph.
  - The preview accepts up to 100 lines and 8 KiB per diagram. Sequences allow
    30 participants and 200 statements. Flowcharts allow 50 nodes, 100 links
    and 10 subgraphs up to five levels deep. Diagrams that exceed those limits
    or require an excessively large drawing stay as code.
- The rendered file shows what you have typed and not saved, not what is on
  disk. When your agent writes the file, it is rendered again from where you
  were.
- Each block your agent changed gets a bar at its left, lit when it comes and
  then a quiet green that stays, and a mark on the scrollbar. `Alt+N` and
  `Alt+P` go to the next and previous change, and the line under the title
  counts them. A block you change yourself loses its bar, and so does the file
  when you leave it.

<p align="center">
  <img src="../../assets/screens/workspace-files-mermaid.png" alt="A Markdown file in split: its text on the left, and on the right a flowchart and a sequence diagram drawn with box characters" width="800">
</p>

## Read and edit JSON

A `.json` file opens in **src**. Press `Tab` or `→` on the file to give it
keyboard focus. The list stays visible when there is room. Press `Esc` to
return to the list. `Enter` keeps its usual **send** action.

Press `Alt+M` once for **view** and again
for **split**, or click **split** to edit the source beside the read-only
preview. The card remembers your choice for that file. If the two columns
no longer fit, it shows the source until there is room again.

Even on a single line, objects and arrays expand in the preview. Keys stay
in order, including duplicates, and numbers keep their spelling. Long strings
wrap in the preview. The editor scrolls sideways. Scroll the preview to read
a long value. Saving writes only the source, with your edits.

An empty file shows “An empty file.” until your first edit. The preview then
expects one JSON value. A syntax error shows its line and column
until you fix it or undo the change. The preview accepts up to 1 MiB and 64
nested objects or arrays. Beyond either limit it shows a notice. You can
still read the source up to the usual 1 MiB limit.

A file that describes an API shows [a summary of it](#read-openapi-files)
instead of the tree.

<p align="center">
  <img src="../../assets/screens/workspace-files-json.png" alt="A JSON file of one line in split: the source on the left, and on the right its objects and arrays indented, with keys, strings and numbers in their own colors" width="800">
</p>

## Read and edit YAML

A `.yaml` or `.yml` file opens in **src**, like JSON, with the same **view**,
**split** and **src** buttons and the same keys. The preview is read-only:
saving writes only the source, so comments, order and spacing stay as they
were. Edit one value and the diff is that value.

The preview reads a subset of YAML 1.2 and shows the text as it was written.
Nothing is converted: `yes`, `no`, `on`, `off`, `1_000` and dates are plain
text, as in the core schema. Only the color changes:

| Color | Values |
|---|---|
| Number | decimal, `0o` and `0x` integers, floats with exponent, `.inf`, `-.inf`, `.nan` |
| Boolean | `true` and `false`, in lower, Title or UPPER case |
| Null | `null`, `Null`, `NULL`, `~` |
| Text | everything else, including every quoted scalar |

What it reads:

- maps with plain or quoted keys, indented with spaces, nested to any depth up
  to the limit below;
- block sequences with `- `, including sequences of maps and of sequences, and
  a `- ` in the same column as its key;
- plain, single-quoted and double-quoted scalars. Double-quoted escapes are
  shown as escapes, so a `\u001b` in a string cannot reach your terminal. Quoted
  text may go on for several lines, and is shown joined as YAML reads it: a line
  break is a space, and a blank line is a `\n`. Its lines have to be indented past
  the key they belong to, as the standard asks;
- `|` and `>` blocks, with `-`, `+` and an indentation digit. Each line of the
  block is shown as written, not folded;
- flow collections on one line, `[a, b]` and `{a: 1, b: 2}`, nested up to two
  levels;
- several documents. With more than one, each gets a `── document N ──` line.
  A document with nothing in it shows `null`. Comments stay in the source.

What it does not read is flagged where it appears, in amber, and the rest of
the document goes on: `! alias not supported (line 2)`. These are anchors `&`,
aliases `*`, merge keys `<<`, tags `!`, complex keys `? `, empty keys, `%`
directives,
flow collections over several lines, plain scalars over several lines and flow
nested deeper than two levels. An alias or a merge is never expanded: the
preview shows the note, not the value it points to. Open the source to read it.

Each syntax error gives its line, column and a short reason, for example
`Invalid YAML at 2:1: duplicate key`. Other reasons include
`tab in indentation`, `inconsistent indentation`, `unclosed quote` and
`missing ":"`. In a file of one document the
preview is only that message. With several, only the document with the error
becomes the message and the next `---` at the start of a line picks up the
reading.

An empty file shows “An empty file.” until your first edit, and a file with
only comments shows “No YAML content.” The preview accepts up to 1 MiB and 64
levels of maps and sequences. Beyond either limit it shows a notice. You can
still read the source up to the usual 1 MiB limit.

A file that describes an API shows [a summary of it](#read-openapi-files)
instead of the tree.

<p align="center">
  <img src="../../assets/screens/workspace-files-yaml.png" alt="A YAML file in split: the source on the left, and on the right its keys, numbers, booleans and a block colored, with an amber note where an anchor is not supported" width="800">
</p>

## Read and edit JSON Lines

A `.jsonl` or `.ndjson` file opens in **src**, with the same **view**, **split**
and **src** buttons and keys as JSON. Each line is a JSON value of its own, and
the preview shows one record per line, numbered with its line in the source:
`#12  {"id": 7, "ok": true}`. A blank line is left out of the preview and kept
in the source, so the numbers always match the editor's.

A record that fits the width stays on its row. One that does not opens as JSON
does, one member per row, and so does each object or array inside it that does
not fit its own row; the ones that fit stay on one row, as
`"roles": ["admin", "dev"]`. Keys stay in order, including duplicates, and
numbers keep their spelling.

The **fold** button, beside **src**, or `Alt+Z`, folds every object or array
inside a record to `{…3 keys}` or `[…2 items]`, and the top level shows its
first 20 members or items, then `…N more`. Press it again to open them. The
choice is kept for each file while ouija runs, and the button is filled while
the file is folded.

A line that is not valid JSON, or that holds two values, shows
`#N  Invalid JSON at column C` in amber, and the other records go on as usual.
A line over 256 KiB shows `#N  line over 256 KiB not shown`. A byte order mark
at the start and CRLF line breaks are accepted. An empty file shows “An empty
file.” until your first edit, and a file with only blank lines shows “No JSON
Lines content.” The preview accepts up to 1 MiB, like the other formats.

The preview is a generic reader of JSON Lines. It does not relate one record to
another, so it is not a view of Claude Code sessions: no session ids, tokens or
tool calls.

<p align="center">
  <img src="../../assets/screens/workspace-files-jsonl.png" alt="A JSON Lines file in split: the source on the left, and on the right the numbered records, short ones on one row and long ones opened one member per row, with an amber note where a line is not valid JSON" width="800">
</p>

## Read and edit CSV and TSV

A `.csv` or `.tsv` file opens in **src**, with the same **view**, **split** and
**src** buttons and keys as JSON. The preview is a read-only table beside the
text: edit a cell in the source and the diff is that cell. A `.csv` is parted by
commas and a `.tsv` by tabs; the delimiter is never guessed from the content.

The table follows the room it has, and no value is cut:

1. Each column takes the width of its longest value.
2. When they do not fit, the wide columns shrink and their values wrap inside
   the cell.
3. When that is still too narrow, the space around the separators goes too.
4. When a wide column would have fewer than 6 cells, each record is shown as one
   field per row, `name │ value`. Try **view** for a table with more room.

<p align="center">
  <img src="../../assets/screens/workspace-files-csv-fields.png" alt="A CSV file of nine columns in split: too wide for a table, so on the right each record shows one field per row, after the name of its column" width="800">
</p>

`#12` at the left is the line of the source where the record starts. A line
break inside a cell shows as a gray `⏎` and a tab as a gray `⇥`. Blank lines
are left out of the preview and kept in the source.

The first line names the columns when the file has at least two records and that
line has the usual number of fields, none of them a number and none empty. The
first field alone may be empty, as in files with an index column. Otherwise the
columns are numbered `1`, `2`, `3` in gray and the first line is data. So a
header with years, `city,2019,2020`, is read as data, and the first line of a
file with only text and no header is read as a header.

A record with more or fewer fields than most is still shown whole, with `≠12` in
amber and a note such as `3 fields, expected 4`. A record with a quoting error
becomes a note with its position and reason, for example
`#8  Invalid CSV at 10:15: text after a closing quote`, and the preview goes on at the
line after the one it starts on. A quote left open can end at a quote further
down, so the position may be some lines after the record's own.

A byte order mark at the start and CRLF line breaks are accepted. An empty file
shows “An empty file.” until your first edit, and a file with only blank lines
shows “No CSV content.” The preview accepts up to 1 MiB, like the other formats,
and stops drawing at 262,144 rows or 32 MiB of table, colors included; a note
then says from which line to read in the source. It does not sort, filter or edit, and the header scrolls with the
table.

<p align="center">
  <img src="../../assets/screens/workspace-files-csv.png" alt="A CSV file in split: the source on the left, and on the right a table with the names of the columns, a long value wrapped in its cell, a line break shown as a symbol, and amber notes where a record has a field missing and where a quote is left open" width="800">
</p>

## Read log files

A `.log` file opens in **src**, with the same **view**, **split** and **src**
buttons and keys as JSON. The preview is read-only and shows every line of the
source, in order, blank ones too, with its number at the left. No line is
hidden, joined or cut short: a long one wraps at its spaces, and a word longer
than a row goes on in the next. Only spaces at the end of a line are left out.
Times are shown as written.
Only the extension `.log` has a preview, not `.out`, `.err`, `.txt` or `.log.1`.

What it recognizes in a line:

| Part | Recognized | Color |
|---|---|---|
| Time, at the start of the line | `2026-12-27T10:00:00Z`, `2026/12/27 10:00:00`, `27/12/2026 10:00:00`, `27-Dec-2026 10:00:00`, `Dec 27 10:00:00`, `Dec 27, 2026 10:00:00 AM`, `10:00:00`, `time=…`, seconds since 1970, with or without `[ ]` around | Gray |
| Low level | `TRACE`, `DEBUG`, `VERBOSE` | Gray |
| Information | `INFO`, `NOTICE` | Lavender |
| Warning | `WARN`, `WARNING` | Amber |
| Error | `ERROR`, `ERR`, `SEVERE` | Red |
| Worst | `FATAL`, `CRITICAL`, `PANIC`, `ALERT`, `EMERGENCY` | Bold red |

A level counts when it is a word of its own in the first 80 characters. In
lowercase or mixed case it also has to be marked as a level, as in `[info]`,
`level=error` or `warning:`, so that “an error occurred” stays plain text. The
first one in the line wins: `INFO: the last error 500` is information.

Lines that go on from the one above, such as a stack trace, are grouped under it
with a bar in the color of its level:

```
#4  2026-12-27T10:02:30Z ERROR payment refused
#5  │ java.lang.IllegalStateException: no gateway
#6  │   at com.shop.pay.Gateway.charge(Gateway.java:88)
#7  │ Caused by: java.net.ConnectException: refused
#8  │   ... 12 more
```

- Lines that start with a space or a tab, `at `, `Caused by:`, `... 12 more` or
  `goroutine ` belong to the line with a time or a level above them, in gray.
- Other lines right under it, with no time or level of their own, belong to it
  too, in the normal color, up to the first blank line. So a line that has
  nothing to do with an error, but comes right after it, is shown in its group.
- `panic: ` starts a group of its own. So does a Python `Traceback`, unless the
  line above it is a warning or worse.

Of a file over 1 MiB, the source and the preview both show the first part, and
the first row of the preview says `Only the first 1 MiB is shown.` The end of
the file is not shown: use **open with…** to read it. The preview stops drawing
at 262,144 rows, and a note then says from which line to read in the source.

A file with the colors of a program in it, such as `\x1b[31m`, can be read but not
edited here. The preview leaves out what remains of those codes, `[31m`, and the
source keeps it. A number between brackets, `[5m]`, is taken for text and stays. A byte order mark at the start and CRLF line breaks are
accepted. An empty file shows “An empty file.” until your first edit, and a file
with only blank lines shows “No log content.” The preview does not follow the
end of the file, filter by level, change time zones or format JSON inside a line.

<p align="center">
  <img src="../../assets/screens/workspace-files-log.png" alt="A log file in split: the source on the left, and on the right each line with its number, the time in gray and the level in color, a stack trace grouped under its error with a red bar, and a panic in a group of its own" width="800">
</p>

## Read TOML files

A `.toml` file opens in **src**, with the same **view**, **split** and **src**
buttons and keys as JSON. So do `Cargo.lock`, `poetry.lock` and `uv.lock`, by
their whole name. Other `.lock` files have no preview, since many are not TOML.
The preview is read-only: saving writes only the source, with your edits.

Everything is shown in the order of the file:

- a table, `[server]`, and an entry of an array of tables, `[[worker]]`, are
  headers with their keys indented under them. Entries are numbered, `#2`;
- numbers keep their spelling, `8_080` or `0xFF`. Dates and times are checked,
  down to leap years, but not converted to another format or time zone;
- a list or an inline table that fits the width stays on its row. One that does
  not opens one item per row, and so does each one inside it;
- a text of several lines is shown whole under a gray `"""`, one row per line,
  and long lines wrap. The gray quotes are the same for `'''`. Inside a list that
  fits on its row it stays there, in quotes, with its line breaks as `\n`;
- strings in double quotes show escapes such as `\n` as escapes. Control and
  invisible characters, such as a `\u001b`, are left out;
- comments are only in the source.

| Color | Values |
|---|---|
| Lavender | Headers, in bold, and keys |
| Green | Text |
| Amber | Numbers, `inf` and `nan` |
| Pink | `true` and `false` |
| Orange | Dates and times |

The preview accepts TOML 1.0 and 1.1 and does not say which one a file needs. A
tool that reads only 1.0 may refuse a file that looks fine here, for example one
with an inline table over several lines or a time without seconds.

An error does not hide the rest of the file. It is a note in amber with its line
and column, in the place where it is, and reading goes on at the next line:

- What cannot be read is replaced by the note, such as
  `Invalid TOML at 8:8: number with a leading zero`. Lines in a row that cannot
  be read share one note, the first.
- What can be read but clashes with something above it, such as
  `duplicate key` or `the table is already defined`, is shown as written with
  the note under it. A key repeated inside an inline table counts too.
- After a `"""` or `'''` that is never closed, lines of the text may be read as
  keys. Close it and they go back to being text.

A byte order mark at the start and CRLF line breaks are accepted. An empty file
shows “An empty file.” until your first edit, and a file with only comments shows
“No TOML content.” The preview accepts up to 1 MiB, like the other formats, and
32 lists or inline tables one inside another; a value nested deeper becomes a
note. It stops drawing at 262,144 rows, even inside a list or a text, and a note
then says from which line to read in the source. It does not know what the keys of
a `Cargo.toml` or a `pyproject.toml` mean, and checks them against no schema.

<p align="center">
  <img src="../../assets/screens/workspace-files-toml.png" alt="A TOML file in split: the source on the left, and on the right its tables as headers with the keys indented under them, a long list opened one item per row, a date in orange, and amber notes where a number is not valid and where a key is repeated" width="800">
</p>

## Read OpenAPI files

A `.json`, `.yaml` or `.yml` file that describes an API opens in **src**, with
the same buttons and keys as the others, and its preview is a summary of the API
instead of the tree. What counts is the first level of the file, not its name:
`openapi` with a version 3, such as `3.0.4` or `3.1.0`, or `swagger` with `2.0`.
Any other JSON or YAML shows as before.

```
Pet store  1.0.30  OpenAPI 3.0.4
https://pets.example/v3  Production

/pets/{petId}
  GET     Find a pet by its id
          petId*  path
          200  The pet
          404  → #/components/responses/NotFound
  PUT     deprecated  Change a pet
          body  application/json, application/xml
          200  The pet as it is now

components
  schemas  6
  Open tree to see them.
```

- The title, the version of the API and the version of the format are on the
  first row, and the servers under it. For Swagger 2.0 the address is put
  together from `schemes`, `host` and `basePath`.
- Each path has its methods under it. The text beside a method is its `summary`
  or, without one, the first line of its `description`, or else its
  `operationId`.
- Under a method are its parameters, with a red `*` when they are required and
  the place they go in; the content types of its body; and its responses, each
  with the first line of its description. The parameters of a path are shown in
  each of its methods. In OpenAPI 3.2 the method `query` is one more; those under
  `additionalOperations` are not drawn, and a note says so.
- `webhooks` show as paths do. Of `components`, or `definitions` and the like in
  Swagger 2.0, there is only how many of each kind.
- Paths, methods and components keep the order of the file. They are not grouped
  by tag.

| Color | Methods and responses |
|---|---|
| Green | `GET`, and responses `2xx` |
| Amber | `POST`, and responses `4xx` |
| Orange | `PUT` and `PATCH` |
| Red | `DELETE`, and responses `5xx` |
| Gray | Other methods and responses |

The **tree** button, beside **src**, or `Alt+Z`, shows the whole file as the
other JSON and YAML files, and pressing it again brings the summary back. The
choice is kept for each file while ouija runs, and the button is filled while the
tree is shown.

What the summary does not do:

- It does not follow references. A `$ref` shows where it points to,
  `→ #/components/responses/NotFound`, and no other file or address is opened.
- It does not show schemas, so neither the type of a parameter nor the fields of
  a body: they are only in the tree. Examples, security, tags, links to other
  documentation and keys that start with `x-` are only there too.
- It does not validate the API. It only says so when it cannot show something
  because it has another shape than expected, in amber where it would be, and goes
  on: `Unexpected shape in paths./pets.get.parameters (line 12).` A file with no
  such note can still be invalid.
- It does not send requests.

The limits are those of JSON and YAML. A file over 1 MiB shows only a notice, with
neither summary nor tree; the descriptions of the GitHub and Stripe APIs are
larger than that. A syntax error shows its message in place of the summary, and
what the YAML preview [does not read](#read-and-edit-yaml), such as an alias, is
flagged where the summary would show it. Of a YAML file with several documents, only
the first is looked at, under the note `Only the first document is shown.` The
summary stops at 262,144 rows, and a note then says from which line to read in
the source.

<p align="center">
  <img src="../../assets/screens/workspace-files-openapi.png" alt="An OpenAPI file in split: the YAML source on the left, and on the right its title, its server and each path in bold with the methods in their own colors, their parameters, content types and responses under them" width="800">
</p>

## Read diffs and patches

A `.diff` or `.patch` file opens in **src**, with the same **view**, **split** and
**src** buttons and keys as JSON. It can come from `git diff`, `git format-patch`,
`git log -p` or `diff -u`. The preview is read-only and only shows the patch: it
does not apply it or open the files it names. For the changes of your own project,
use the [**changes** card](./workspace.md#review-and-commit-changes).

```
2 files changed  +3 −1

src/cart.go  +1  −1
  ⋯   func Total(items []Item) int {
 14       for _, item := range items {
 15 −         total += item.Price
 15 +         total += item.Price * item.Quantity
 16       }

docs/cart.md  new  +2
  ⋯
  1 + # Cart
  2 + How the total is counted.
```

- The first row counts the files and the lines added and removed, and each file
  has its own count beside its path.
- `new`, `deleted`, `renamed`, `copied`, `mode changed` and `binary`, in orange,
  say what else happened to a file. A renamed or copied one shows its old path
  first, `docs/guide.md → docs/cart-guide.md`. The content of a binary file is not
  shown.
- `⋯` starts each block of lines, with the title that the patch gives it, often
  the function it is in.
- Added lines have a green background and removed ones a red one. The number is
  that of the line in the new file or, for a removed line, in the old one.
- A long line wraps under its own start, and nothing is cut.
- Of a patch made by `git format-patch`, the sender, the date, the subject in bold
  and the message are shown, with what was written under its `---`. The table of
  files and the signature with the version of git are only in the source. Other text
  around the files, as in `git log -p`, is shown in gray.

The **fold** button, beside **src**, or `Alt+Z`, leaves only the first row and one
row for each file, with the notes about it. Press it again to see the lines. The
choice is kept for each file while ouija runs, and the button is filled while the
patch is folded.

The header of a block, `@@ -12,5 +12,6 @@`, says how many lines the block has. After
an edit by hand it may no longer match, and `git apply` then refuses the patch. The
preview shows all the lines and a note in amber under the title of the block:
`! block of 5 old and 7 new lines, not the 5 and 6 of its header (line 5)`. The line
is that of the header in the source. Nothing is corrected: change the numbers there.
A header that cannot be read gets the note `! block header not valid (line 5)`, and
the lines under it show as plain text up to the next header. A patch with no notes
may still not apply to your files.

What it does not show:

- Combined diffs, which git makes for a merge, and the older format of `diff -c`. A
  note says so in their place, `! combined diff not supported (line 9)`, and reading
  goes on at the next line that starts with `diff`, or at the next mail.
- Colors for the language of the code, the words that changed inside a line, and
  the old and new text side by side.
- Characters that cannot be seen. When only the line break of a line changed, from
  LF to CRLF, its old and new text look the same.

Selecting copies the text as it looks, with the numbers. To copy lines as they are
in the patch, use **src**.

A byte order mark at the start and CRLF line breaks are accepted. A patch with mixed
line breaks, as one for a file with CRLF often is, can be read but not
[edited here](#not-losing-work). An empty file shows “An empty file.” until your first
edit, a file with only blank lines shows “No diff content.”, and text with no diff in
it is shown under the note `! no diff found`. The preview accepts up to 1 MiB, like
the other formats, and stops drawing at 262,144 rows; a note then says from which
line to read in the source.

<p align="center">
  <img src="../../assets/screens/workspace-files-diff.png" alt="A patch in split: the source on the left, and on the right the count of files and lines, the path of each file in bold, and its lines numbered, with the added ones on green and the removed ones on red" width="800">
</p>

## Search, replace and jump

| To | Do |
|---|---|
| Search in the file | `Ctrl+F`, or click **find** at the top right |
| Next or previous match | `Enter` or `Shift+Enter`, or click the arrows |
| Replace | `Ctrl+H`. `Tab` goes to the second field, `Enter` replaces one, `Alt+Enter` all |
| Go to a line | `Ctrl+G`, or add `:42` to the file name |
| Close | `Esc` or `×` |

The search ignores case. What you have selected is searched for at once. To
search all the files, see [Search in every file](#search-in-every-file).

## Edit

Click in the text, or press `Ctrl+E`. **EDITING** shows beside the file name.

| To | Do |
|---|---|
| Save | `Ctrl+S` |
| Copy, cut, paste | `Ctrl+C`, `Ctrl+X`, `Ctrl+V`. With nothing selected, copy and cut take the line |
| Undo, redo | `Ctrl+Z`, `Ctrl+Y` |
| Indent, unindent | `Tab`, `Shift+Tab` |
| Comment or uncomment | `Ctrl+/` |
| Move the line up or down | `Alt+↑`, `Alt+↓` |
| Duplicate the line | `Ctrl+D` |
| Select a whole line | Click its number |
| Send the line, or the lines selected, to your agent | Click **send**, after saving |
| Go back to reading | `Esc` |

## Not losing work

- What you do not save is kept, even if you close the card or quit ouija. The
  file shows `●`, and coming back to it brings you to the line you were on.
- The margin marks what changed: amber for a line changed, green for a new one,
  red where lines were removed. **next change** goes through them.
- **discard** asks for a second click, and **restore** brings the changes back
  while ouija runs.
- When your agent writes the file you are looking at, it is read again. With
  changes of yours not saved, they are left as they are and you are told.
- Saving asks twice before writing over a file that changed on disk, or through
  a link that leads outside the project. A read-only file is not written.

Changes not saved are kept in ouija's state folder
(`~/.local/state/ouija/drafts`), readable only by you. They hold the text of
your files, so delete the folder if that matters.

Files that could not be written back exactly as they were are not edited here:
binary or non-UTF-8 files, those with hidden characters or mixed line breaks,
and those over 1 MB. Use **open with…** for them.

## What it does not do

There are no multiple cursors, completion or language server. Outside Markdown,
long lines scroll sideways while editing and wrap while reading. The rendered
file cannot be edited or searched: press `Ctrl+E` or `Ctrl+F` to bring the
text, and only `.md`, `.markdown`, `.json`, `.jsonl`, `.ndjson`, `.yaml`,
`.yml`, `.csv`, `.tsv`, `.log`, `.toml`, `.diff` and `.patch` files, and
`Cargo.lock`, `poetry.lock` and `uv.lock`, have one.

---

🔮 ouija docs — [Index](../index.md) · [How the file editor works](../explanation/file-editor.md)
