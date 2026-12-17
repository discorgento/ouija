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
| Browse folders | With nothing typed the project is a tree: click a folder, or press `→`, to open it in place, and again, or `←`, to close it. `Tab` lists that folder alone, and `←` goes back. Typing `src/` lists that folder |
| Choose another | `↑` and `↓`, or click it |
| Scroll | The wheel, `PgUp` and `PgDn`, or drag the scrollbar |
| Resize the list | Drag the line between the list and the file |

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

Three buttons at the top right choose how the file is shown, and `Alt+M` goes
to the next one:

| Button | Shows |
|---|---|
| **view** | The rendered file alone |
| **split** | The text on the left and the rendered file on the right, changing as you type |
| **src** | The text alone |

- **split** needs room: about 81 columns for the file, beside the list. In a
  narrower card the button is not shown, and **view** and **src** remain.
- The choice is kept for each file while ouija runs. Files that are not Markdown
  have no buttons.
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
- A fenced block written as `mermaid` is drawn as a diagram, with box
  characters and no colors, in place of its code. `flowchart` (or `graph`) and
  `sequenceDiagram` are the ones that are tried. Ouija draws sequence diagrams with its
  own renderer and tries the diagram library for unsupported syntax. A flowchart written
  left-to-right that is wider than the column is drawn top-down instead, with a
  note under it, as the same graph is narrower that way. A diagram still wider
  than the column is cut at its edge. When it cannot be drawn (another type of
  diagram, a link with no node at one end, a shape that is not closed, a source
  of 100 lines or 8 KiB or more, a flowchart of more than 60 links) the block
  stays as the code it was written as. Only a block at the top level of the file
  is drawn, not one inside a list or a quote.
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

## Search, replace and jump

| To | Do |
|---|---|
| Search in the file | `Ctrl+F`, or click **find** at the top right |
| Next or previous match | `Enter` or `Shift+Enter`, or click the arrows |
| Replace | `Ctrl+H`. `Tab` goes to the second field, `Enter` replaces one, `Alt+Enter` all |
| Go to a line | `Ctrl+G`, or add `:42` to the file name |
| Close | `Esc` or `×` |

The search ignores case. What you have selected is searched for at once.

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
text, and only `.md` and `.markdown` files have one.

---

🔮 ouija docs — [Index](../index.md) · [How the file editor works](../explanation/file-editor.md)
