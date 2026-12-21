🔮 ouija docs · [Index](../index.md)

---

# Use the workspace

> Running your coding agents side by side with `ouija`: projects, tabs, splits,
> and what comes back. Audience: user

```sh
ouija
```

<p align="center">
  <img src="../../assets/workspace.gif" alt="The ouija workspace: a new project opens a terminal, claude starts in it, codex joins it side by side, opencode runs in a second project, and a shortcut goes back" width="800">
</p>

Run it on a terminal. Piped or scripted, `ouija` prints the help instead.

## Open a project

Choose **+ New project** (click it, press `n`, or press `Enter` on the welcome
screen). A terminal opens with your shell, in the directory ouija started in.
`cd` into the project's folder and run what you want there.

The welcome screen also has a button for each agent ouija finds on your `PATH`
(up to four: `claude`, `codex`, `opencode`…). Clicking one has the planchette
spell its name under the logo, then opens a project in the same directory and
starts the agent in it, as if you had typed its name. Click the logo itself and
the board answers.
The ones your projects already run come first, and ouija looks at the `PATH`
again every few seconds, so an agent you install while it runs shows up.

Unless you [give it a name](#rename-tabs-and-projects), the sidebar names the
project after the folder of its first terminal. It also shows the git branch
checked out there. Nothing is guessed or scanned: a project is what you open.

## Add tabs and splits

| You want | Do |
|---|---|
| Another terminal on a screen of its own | **+** on the tab bar, or `t` on the board |
| Another terminal beside the current one | **split**, or `s` on the board |

To give one terminal of a split tab the whole space, press `z` on the board or
`Alt+Shift+Z` anywhere, and again to see them all. Splitting ends the zoom.

To give one terminal more room than the others, drag the divider between them:
the gap between two columns, or the borders between two rows. With four
terminals, each row has its own divider between its columns, so the top two and
the bottom two are sized apart. Where two dividers meet, you move both at once.
The borders of a divider light up under the mouse. From the board, `<` and `>`
move the divider between the columns of the row you are in, `-` and `+` the one
between the rows, and `=` splits the tab evenly again, as does a double click on
a divider. A terminal keeps at least a few columns and rows. Each tab keeps its
own sizes, also after a restart, and they follow the window when it is resized.

A tab holds up to four terminals. A new one starts in the folder of the terminal
it was opened from. Unless you give it a name, the tab is named after what its
focused terminal runs.

To learn what a button of the tab bar does, rest the mouse on it: a line under
it says what it does and its key, as `Split · s` on the board, or
`Split · ctrl+q s` while you type in a terminal.

When the tabs do not all fit on the bar, a marker at each end counts the ones
out of sight on that side: `‹2` before the tabs and `3›` after them. Click a
marker, or turn the wheel over the bar, to scroll to the next tab on that side.
You stay in the tab you are in, even if it scrolls out of sight; going to
another tab brings the bar back to it.

<p align="center">
  <img src="../../assets/screens/workspace-split.png" alt="Two projects in the sidebar, claude and codex side by side in the first, and the three running agents listed by project, with what each is doing" width="800">
</p>

## Rename tabs and projects

| You want to rename | Do |
|---|---|
| A tab | Right click it and choose **Rename**, or press `r` on the board for the active one |
| A project | Right click its card, or press `R` (`Shift+R`) on the board for the selected one |
| A terminal of a split tab | Right click its header, or press `N` (`Shift+N`) on the board for the focused one |

Type the name, then press `Enter` or click **Save**. `Esc` or **Cancel** keeps
the old one. Right click does not switch to what you rename. With the sidebar
hidden, rename a project with `R`.

On the board, `Space` opens the menu of the active tab; with the mouse, right
click any tab. It opens under the tab: **Rename** `r`, **Pin** `p`
(**Unpin** on a pinned tab), **Rest in Limbo** `o`, **Remind me…** `m` and **Close**
`x`. Click an item or press its letter, or pick one with `↑` `↓` and press `Enter`. `Esc` or a
click away closes the menu.

A name you give stays, whatever the folder or the command becomes, and comes
back the next time. A split tab still shows ` +N` after it, and a tab keeps the
color of what it runs. To go back to the automatic name, save the field empty.
A name has at most 40 characters.

The name of a terminal replaces the command in its header; the folder stays
beside it. A tab with no name of its own takes the name of its focused terminal.

## Order your projects and tabs

Drag a project's card up or down the list (or its line on the rail, with the
sidebar hidden),
a project by its name in the list of agents,
an agent up or down among those of its project (its tab moves with it), or a tab along the tab bar. What you
are dragging lights up until you release it. To take a tab to a place out of
sight, hold it over the marker at that end of the bar, `‹2` or `3›`: it moves
one place at a time and the bar scrolls with it. A tab that only crosses the end
of the bar, on its way to **☾ limbo**, stays among the tabs in sight.

From the keys, on the board:

| To move | Press |
|---|---|
| The selected project up or down | `Shift+↑` / `Shift+↓`, or `K` / `J` |
| The active tab left or right | `Shift+←` / `Shift+→`, or `H` / `L` |

Only the order changes, and it comes back the next time. A project keeps its
name, folder and branch, even with another tab first.

## Pin projects and tabs

Press `p` on the board to pin the active tab and `P` (`Shift+P`) to pin the
selected project, or click the flag (`⚑`) beside its `×`. A pinned one turns
pink and moves to the front of its list, and it stays among the pinned ones
when you drag it or move it with the keys.

A pinned project or tab does not close by accident: `×`, `x` or `d` ask you to
**Unpin** it first. Pin again to let it go. Pins come back the next time.

## Bring back a closed tab

ouija remembers the last 10 tabs you closed, until you quit. Press `T` on the board, or `Alt+Shift+T`
anywhere, to bring back the last one, in its place and with its agents started
again in their conversations. Press `C` on the board to choose which of the closed
tabs to bring back, or click the button for it on the tab bar.

## Rest tabs in Limbo

A tab you will need later keeps its agents running until then, and they take
memory. Lay it to rest in **Limbo** instead: its terminals end and free what
they took. When you invoke it, it comes back in its place, with its agents in
their conversations. Its screen and scrollback do not come back.

| To rest | Do |
|---|---|
| The active tab | Press `o` on the board |
| Any tab | Right click it and choose **Rest in Limbo** |
| Any tab | Drag it onto **☾ limbo**, which sits after **split** on the tab bar |
| A tab ouija asks about | Click **Rest** on its notification ([below](#rest-the-tabs-ouija-asks-about)) |

While you drag a tab that can rest, **☾ limbo** stands out. Over it, the tab
goes back to where you took it from and shows `☾` instead of its arrows: let go
there, it rests from that place, and comes back to it when invoked. Moved off
it, the tab follows the mouse again.

The tab leaves the bar, **☾ limbo** flashes, and the others are numbered again,
as when a tab closes. With its last tab, the project leaves the sidebar, and
comes back with it. What its agents told you leaves the inbox. The status line
says `☾ auth-fix rests in Limbo.`

If one of its agents is working or waiting for you, ouija asks first, since
resting stops it. Its conversation is kept. Press `y` or click **Rest** to go
ahead.

Only agents rest, and only those ouija can start again in their conversations,
so that resting never loses one. A tab with a shell, another program, or an
agent ouija cannot resume stays on the bar, and the status line names the
terminal as the sidebar does: `Only agents rest in Limbo: #2[2] runs a shell.`
A pinned tab does not rest either: unpin it first. In the menu of a tab that
cannot rest, **Rest in Limbo** is dimmed, with the reason under it. Over
**☾ limbo**, a tab that cannot rest shows a red `✗`: releasing it there leaves
the tab in its place, and the status line says why.

<p align="center">
  <img src="../../assets/screens/workspace-limbo.png" alt="The Limbo list: one tab at rest, with its agent, its project and how long ago it was laid to rest" width="800">
</p>

### Invoke a tab back

While tabs rest, **☾ limbo** on the tab bar counts them (`☾ limbo 3`). Click it, press `O` (`Shift+O`) on the
board, or press `Alt+Shift+O` anywhere to open the Limbo list under it. It shows
the tabs at rest under their projects, the most recent first, with their agents
and how long they have rested. Empty, it says what Limbo is for and how to send a tab there.

| You want to | Do |
|---|---|
| Invoke a tab | Click it, or pick it with `↑` `↓` (or `j` `k`) and press `Enter` |
| Forget a tab | Click its `×`, right click it, or pick it and press `x` |
| Close the list | `Esc`, `O`, **☾ limbo**, or a click away |

The tab under the mouse, or picked, reads `invoke` in place of its age. An
invoked tab goes back into its project, in its place, and you go into it. Its
agents start again in their conversations, as they do when ouija opens
([Come back later](#come-back-later)). The status line says
`auth-fix invoked from Limbo.`

Forgetting asks first. The agent keeps the conversation, but ouija will not
bring the tab back.

Limbo is kept between runs. A tab stays in it until you invoke or forget it, and
nothing in it starts until then. On a screen too small for the list, it does not
open.

### Rest the tabs ouija asks about

When a tab has been out of sight for two hours by default, ouija asks whether
to rest it, with a balloon under the envelope: `☾ auth-fix · api` and
`idle for 2h, rest it?`, with **Rest** and **Keep**. It makes no sound and rings
no bell. It counts in `✉` and stays in the inbox list with the same buttons.
There, `o` rests the tab, `x` keeps it, and a click on the entry goes to the tab.

ouija asks only about a tab that can rest and is not pinned, whose agents are
neither working nor waiting, with nothing of theirs unread in the inbox. Only
the time with ouija open counts. Dismissing a tab's news without going to it
starts its time again.

**Keep** leaves the tab alone until your next visit: once you have been in it
and left, the time starts again. The question also leaves when you go into the
tab, when one of its agents starts working, waits or sends news, and when the
tab closes or rests.

The Limbo list sets how long ouija waits: under the tabs at rest, it reads
`auto-rest: ask after 2h ‹›`. Click `‹` or `›`, or press `←` or `→` while the
list is open, to choose `off`, `1h`, `2h` (the default), `4h` or `8h`. The
choice is kept for the next run.

## Go to a project or tab by name

Press `/` on the board, or `Alt+Shift+F` anywhere. Type to filter, move with `↑`
and `↓`, and press `Enter` to go there.

## Find text in the output

Press `f` or `Ctrl+F` on the board, or `Alt+Shift+S` anywhere. Type, and the box lists
the lines of the terminal's output that have it, the newest first. Move with `↑` and
`↓`, and press `Enter` to scroll the terminal to that line, which shows in the middle
of its screen. A terminal remembers its last 10000 lines; a program that uses the
whole screen, as Claude Code in fullscreen, keeps its own history, so search in it.

## Turn plugins on or off

The last line starts with **plugins**, and the plugins you use stand beside it.
Click it, press `w` on the board, or press `Alt+Shift+W` anywhere. A box lists the
others with a switch each: move with `↑` `↓`, turn one on or off with `Space` (or
click it), and press `a` to turn all on, or all off when all are on. It takes
effect at once.

A plugin that is off has no button and no key, and does nothing in the
background. What you chose is kept between runs. **plugins** itself is always
there, so that you can bring one back. A plugin that is on may still show no
button: in a project that has nothing for it, as **changes** outside a git
repository, or without its program, as **docker** where Docker is not installed.
The box then reads **unavailable** and says what it needs. Restart ouija after
installing the program.

<p align="center">
  <img src="../../assets/screens/workspace-plugins.png" alt="The box of plugins: files, changes, docker and liber, each with its key and a switch" width="800">
</p>

A click away from a box closes it. On a project, an agent, a tab, a button of the
tab bar or of the sidebar, **✉** or **☾ limbo**, the same click also goes there
or does it. On a `×`, a pin, a terminal or a blank place, it only closes the
box. An editor open in the box of files stays running. The balloon of news shows
over a box. The lists of **✉** and **☾ limbo** close the same way, and a button of the last
line takes its click through them.

## Review and commit changes

Click **changes** (it shows how many files changed), press `g` on the board, or press
`Alt+Shift+G` anywhere, in a project that is a git repository. A card opens with
two blocks on the left, **CHANGES** and **HISTORY**, and the diff of the one
marked on the right.

- **Mark what to commit.** `Space` marks a file, or a hunk once you are in the diff
  (`→`); `a` marks all. Type a message with `c`, and `Enter` commits.
  `p` pulls (only where it takes no merge), `P` pushes, `d` discards the file or
  hunk after asking, and `s` types where it is into the agent of the tab.
- **The history is a graph.** Each commit has its place on the lines that join
  them, each line in a color of its own, so that branches and merges can be
  followed. The branch you are on, the other branches, the remotes and the
  tags show as badges: blue, green, gray and yellow. A commit not sent yet is `○`.
- **Each block scrolls on its own.** The wheel moves the block it is over, and the
  heading says which rows are in sight (`13–22 of 40`).
- **Drag the divider.** Hold the heading of **HISTORY** and drag it up or down to
  give more room to one block or the other. `=` gives the sizes back to the card.
- **Branches.** `b`, or a click on the name of the branch in the heading, shows
  the branches in place of the changes: the ones of this repository, then those of
  the remotes, with how far each is from what it follows. `enter` goes to the one
  marked (one of a remote becomes a local branch that follows it), `n` makes a new
  one from where you are, `d` deletes a local one after you say `y`, and `f`
  fetches. The right button on a branch opens its menu: go to it, make a new
  branch from it, merge it into the one you are on, or delete it. A merge asks
  first. If the branches clash, the card lists the conflicted files and shows
  **abort merge** in the heading: solve the files in your editor, mark them with
  `space` (a file that still has its `<<<<<<<` marks is refused), and commit, or
  abort to get the branch back as it was. When git refuses, the reason shows in a box in
  the middle of the card, whole, and the first key reads it away. Git decides what is safe: a switch that would lose your changes is
  refused, and a branch with commits that are nowhere else is kept, since ouija
  never forces a delete.
- **Drag the line between the lists and the diff** to the left or right; it
  turns thick and pink when the mouse is on it, and a click one cell to either
  side takes it too. The
  list in **files** and in **docker** has the same line, and none of them can be
  dragged so far that the list or what stands beside it is lost. Each card
  keeps its width when you close it and open it again, until ouija quits.

<p align="center">
  <img src="../../assets/screens/workspace-changes.png" alt="The changes card: three files with one marked to commit, the history as a graph below them, and the diff of the marked file beside them" width="800">
</p>

## Look at your containers

Click **docker** (it shows how many containers run), press `D` (`Shift+D`) on the
board, or press `Alt+Shift+D` anywhere. The button is there when the `docker`
command is on your `PATH`. A card opens with every container of the machine on the
left, not only those of the project, and the state, ports, image and last 200 lines
of the log of the one marked on the right. Both are read again every two seconds.

The containers are grouped by Compose project, those with something running first,
and the ones of no project under **others**. A group with nothing running starts
folded.

| To | Do |
|---|---|
| Choose a container or a group | `↑` `↓`, or click it |
| Fold or open a group | `←` `→` or `Enter` on its heading, or click it |
| Scroll the log | `PgUp` and `PgDn`, or the wheel over it |
| Follow the log as it is written | `Enter`, or click **logs** |
| Open a shell inside the container | `s`, or click **shell** (`bash` where there is one, else `sh`) |
| Start it, or stop it | `Space`, or click **start** / **stop**. Stopping asks first: press `y` |
| Restart it | `r`, or click **restart**. It does not ask |
| Limit its CPU and memory | `m`, or click **limit**: drag the sliders, or move them with `←` `→` (`Tab` goes to the other), then `Enter` or **apply**. At their end the limit is none |
| Copy its address | Click the IP beside its ports |
| Close the card | `Esc`, or click outside it |

On the heading of a group, `Space` and `r` act on all its containers.

Beside each running container are the CPU and the memory it takes, and the one marked says its address in its networks. A limit is set
with `docker update`, with as much swap as memory: a process over it is killed,
and a container Compose recreates loses it, so put what must stay in the compose
file. It is not there for Windows containers.

A shell or a followed log runs inside the card and takes every key but `Ctrl+Q`,
which goes back to the list. **to tab** moves it to a tab of the project, where it
goes on. A shell keeps running when you go back or close the card: press `s` on the
same container to return to it.

<p align="center">
  <img src="../../assets/screens/workspace-docker.png" alt="The docker card: the containers of a project with their ports, and the logs of the one selected, with its buttons" width="800">
</p>

## When ouija asks you to trust something

The **changes** and **docker** plugins run `git` and `docker` for you. Both can be
pointed, by a setting that is not in ouija, at something that is not yours, so
ouija asks before it uses them there. It asks once for each, and only when
there is something to ask about: a normal repository and a Docker on your own
machine never ask.

**A repository whose config runs programs.** A repository's own `.git/config`
can name programs that git runs: to filter a file, to send, to sign. A folder
copied from somewhere else (a zip, `cp`, `rsync`; not `git clone`, which does
not carry the config) may hold one that is not yours. If the config names one
that ouija cannot tell is yours, the card of **changes** says which setting it
is, and uses no git there until you press `t` and then `y`. The ones ouija knows
as yours do not ask: `git-lfs`, a plain `ssh` with options, a credential helper
by name. A hook in `.git/hooks` (a file that is not a `.sample`) stops only what
runs it, which is to commit or push; looking at the changes still works. If the
programs or a hook change afterwards, ouija asks again.

**A Docker on another machine.** Docker goes to the machine that `DOCKER_HOST`
names, or else the one of the context in use (`docker context ls`). ouija reads
that, and nothing else. If it is not on your machine, the **docker** card says so,
and sends nothing there until you press `t` and then `y`. A Docker reached with
`ssh://`, or with TLS (`DOCKER_TLS_VERIFY=1`), asks. One reached with `tcp://` and
no encryption is never used: anyone on the way could answer in its place. Use
`ssh://` or TLS.

Your answer lasts until ouija closes, and covers only that repository, with the
config it has now, or that address. It is not saved: the next run asks again.

## Look at files

To read a file or point your agent at it, click **files** on the tab bar, press
`e` on the board, or press `Alt+Shift+E` anywhere. A card opens over the screen,
with the files on the left and the one selected on the right. Your terminal keeps
running under it, at the same size.

The card finds and shows files, copies from them, searches them, edits and saves
them, and sends where they are to your agent. See
[Look at and edit files](files.md) for all of it.

<p align="center">
  <img src="../../assets/screens/workspace-files.png" alt="The file card: two files found by name, and the code of the first beside them, with the button that sends it to the agent" width="800">
</p>

## Keep notes in liber

Each tab has a page of **liber** for what you want to remember about it: what is
left to do, a token that expires, why the tab is there. It is yours alone:
nothing of it reaches an agent unless you send it, as below.

Click **liber** on the last line, press `B` on the board, or press `Alt+Shift+L`
anywhere. A box opens on the right with the page of the tab in sight; type in it.
`Esc`, the same key or its `×` closes it. What you type is kept as you type it. Go to
another tab with the box open and it shows that tab's page.

Drag over the page and release to copy, as over a terminal; a line that only
wraps in the box is copied whole, and holding the mouse above or below the text
scrolls it, as do the wheel and the bar at its right on a long page. What was
copied stays marked until you type, paste or click. A click puts the cursor
there, and your own paste key adds what you copied elsewhere.

Right-click the page to send text to the agent of the tab, or to a shell at its
prompt: **Send to agent** (**Send to terminal** for a shell), or `S`. It types
the text on the prompt and closes the box, so that you read it and press `Enter`
yourself. It sends what is marked, when the click is on the mark, and otherwise
the line under the click, whole even where the box wraps it. The text goes on
one line, since a line break would submit it.

The text goes to the terminal in focus, if it is an agent or a shell at its
prompt, and otherwise to an agent beside it. It never goes to a program that is
running, such as an editor, which would take it as keys. Telling a shell at its
prompt from one running a program works on Linux, macOS and Windows. It cannot
see inside a terminal whose own program is WSL or SSH, nor, on Windows, a
PowerShell command that waits for input: there the text is typed as at a prompt. With nowhere to send
it, or nothing on the line, the menu says so and sends nothing. `Esc` closes the
menu and leaves the box open.

The other way round, right-click text you just copied from a terminal to
[send it to liber](#copy-text).

A tab with a page shows `✎` beside its name, and in **☾ limbo** the first line
of the page follows the tab's name, to remind you why it rests.

The page is the tab's, and goes where the tab goes:

| The tab | Its page |
|---|---|
| ouija quits and opens again | Stays |
| Rests in Limbo, then is invoked | Rests and comes back with it |
| Is closed | Goes to the closed tabs: `T` brings it back, until you quit ouija or 10 more tabs close |
| Is forgotten in Limbo | Is gone. The question says so |
| Its project is removed | Is gone. The question says so, even when nothing runs there |

When a tab with a page closes, ouija says so: in the question it asks, or on the
status line when it asks none, as when its last program ends. Turning **liber**
off hides the button and the `✎`, and keeps every page.

<p align="center">
  <img src="../../assets/screens/workspace-liber.png" alt="The notes of a tab, in a box over the right half of the workspace" width="800">
</p>

## Remind yourself to come back

Leaving a tab and afraid to forget it? Right click it, choose **Remind me…** (or
press `m`) and type how long to wait: minutes (`90`), or `45m`, `1h30`. What you
type is what counts, and the box shows it as **In 1h30m** before you press
`Enter`. With nothing typed it suggests 15 minutes, 30 minutes, 1 hour, 2 hours
and 4 hours: `↑` `↓` pick one. It is always a wait from now, never a time of day.

A second box asks for a note, if you want one: what you are coming back to do.
`Enter` on an empty field skips it, and `Esc` sets no reminder.

While a reminder waits, the tab shows `◷` beside its name. Its menu then says
**Cancel reminder** (`m`), with the time left and the note on its last line: move
onto the item to see it when another item is dimmed there with its reason.

When the time comes, ouija tells you the way it tells you that an agent needs you,
and never moves you: the bell and the tone (unless sound is off), and a balloon
with the tab and your note, kept in the inbox until you open it. Click it to go to
the tab.

A reminder goes where the tab goes:

| The tab | Its reminder |
|---|---|
| ouija quits and opens again | Stays. One that came due meanwhile shows when ouija opens |
| Rests in Limbo | Keeps waiting there, and `◷` marks it in the list. Its balloon invokes the tab back |
| Is forgotten in Limbo | Is gone, with its balloon |
| Is closed | Waits with the closed tab: `T` brings it back, and the reminder with it |

A reminder you have not read stays in the inbox even if you invoke its tab from
the list of Limbo, and when the inbox is full other notes leave before it.

A reminder you have not read also comes again when ouija reopens. If the tab
closes while you are still setting one, the box closes and nothing is set.

## Find your agents

The lower half of the sidebar lists every terminal running a known agent, under
the name of its project. A click on an agent goes to it, and one on the project
opens the project. Each agent goes by its tab, numbered as the tab bar numbers
it, and the name you gave the tab, or else the agent's own: `#2 auth-fix`, or
`#1 claude` for a tab with no name. Agents that share a tab also say their place
in it, `#3[1] api` and `#3[2] api`. The names it knows are in the
[CLI reference](../reference/cli.md#ouija).

Each agent has its own color, picked from its name and used on its tab, on the
border of its terminal and on its project's card.

Under each agent, the list shows the last thing you asked of it, taken from what
you type or paste, and from its message box on the screen when you press `Enter`, so it works with any of them. Answers like `y`, `yes` or `2` and `/`
commands do not replace it, and editing in the middle of a line may leave it inexact. It is shown
only: ouija does not save it. Do not type secrets to an agent with others
watching.

Drag the line over **AGENTS** to give the list more or fewer rows. ouija keeps
the height between runs, and a double click on the line leaves it to ouija again.

## Fold the sidebar

`b`, or a click on `«`, folds the sidebar into a narrow rail: each project with
its agents under it, a bar beside the current one, and the same marks the list
uses. Projects of one name are numbered. A click goes to a project or an agent,
the mouse over one says its whole name, and `»` shows the sidebar whole. Beside
`+ new`, `!2` counts the agents that wait, even those out of sight.

A window too small for the rail (under 70 columns or 12 rows) hides the sidebar
altogether, and the button that brings it back says how many agents wait
(`» ! 2`).

### See what each one is doing

| Marker | In the list | The agent |
|---|---|---|
| `●` | `idle` | Is quiet |
| spinner | `working` | Is generating or running tools |
| `✓` | `done` | Stopped working, and you have not been back |
| `✗` red | `error` | Ended on an error |
| `!` amber | `waiting` | Needs an approval or an answer |

A new agent shows `●` and no word for a few seconds. The markers also show on
the tab, which takes the most pressing one inside it, on the terminal's header
and on the project's card, one for each agent. A card shows four at most, the
most pressing first, and how many more there are. With motion turned off, a
working agent shows a still `⠿`.

The header of a terminal with `claude` also shows the model and the effort of
its last answer, as `claude (opus 5.5 · high)`. After a `/model` or a `/effort`,
it changes with the next answer.

While an agent waits for you, or is done and you have not been back, the names
of its tab and project change color slowly, as if breathing, until you go to
it. A tab or project you just opened lights up for a moment, so your eye finds
it.

When an agent is done, fails or starts waiting, ouija rings the terminal's bell
and plays a soft tone that ouija makes itself, through the audio of the system, so
it is the same on Linux, macOS and Windows and needs no player or sound file. Each
news has its own: three notes rising when an agent is done, two falling when it
fails, and a double knock when it waits for you. Where there is no audio, the bell
alone tells you. The terminal you are typing into is
heard too, but gets no balloon and nothing in the envelope, since it is in sight.

What an agent tells you is kept until you go to it, and shows in two places.

- **An envelope ✉** at the end of the tab bar, always there. It counts what you have
  not opened and turns amber when news comes in.
- **A balloon under the envelope**, pointing to it, so it covers nothing of the
  terminal you work in: `✓ #2 auth-fix is done` and `api — fix the login`, naming
  the agent as the sidebar does and following its tab if you move or rename it. It slides in,
  waits while the mouse is over it, and leaves by itself after eight seconds. Click
  it to go to the agent, `+2 more` to open the list, `×` or right click to hide it.
  The news stays in the list.
- **The list, under the envelope, on the right.** Click the envelope, or press `i` on the
  board or `Alt+Shift+I` anywhere. It shows each agent that has not been opened, the
  newest first, with its project, its task and how long ago. Click an entry to go
  to its agent, which closes the list and clears the entry; its `×` or a right
  click clears it without going. `clear all` (or `c`)
  empties it. With the keyboard, `↑` `↓` (or `j` `k`) pick an entry, `Enter` goes
  to it and `x` clears it; the wheel scrolls. `Esc`, `i`, the envelope or a click
  away closes it, and so does a key of ouija itself, `Ctrl+Q` or an `Alt+Shift`
  chord, which then does its part.

An entry leaves the list on its own when the agent goes on or you go to it, and
news from an agent takes the place of what it told before. Two projects with the
same name are told apart as `api #1` and `api #2`. Both are ouija's own, so they
work in every terminal; on a screen too small for the list, it does not open.

News never takes you anywhere on its own, so what you are typing stays with the
agent you are typing to. To go to the one that sent it, click the balloon or its
line in the list.

Press `m` on the board, or click `♪ on` in the AGENTS heading, to mute the
bell and the sound; it then reads `♪ off`, in red, and the choice is kept for the next run.

If the sound is too loud, turn it down without silencing it. In the AGENTS
heading, beside `on` / `off`, `-` and `+` (or `[` and `]` on the board) lower and raise the volume of
the tones, and the staircase next to them lights up as it rises; click a step to
go straight to it. The levels run from 0 (no tones) to 4, the one where the tones
were before there was a volume; a workspace that never set it starts at 3. Each
change to a level above 0 plays a sample. The terminal's bell has no volume,
because the terminal rings it, so it stays with `m`. The controls are left out when
the heading has no room for them, as with "waiting" on a narrow sidebar, and the
keys still work. The volume is kept
for the next run.

The heading counts the agents that wait (`AGENTS · 1 waiting`). Press `a` on the
board, or `Alt+Shift+A` anywhere, to go to the one that needs you most: waiting
first, then error, then done. Press it again for another. `done` clears once you
type into that terminal, click it or go into it.

> **ouija reads the screen, so it can be wrong.** After you send an agent
> something, a screen that keeps changing means working, and `done` follows once
> it stops; a few common phrases tell approvals, questions and errors. The three
> bottom lines are left out, since a status line with a clock or a cost keeps
> changing when the work is done. An agent that animates the title of its
> terminal with a braille spinner, or sets its progress (OSC 9;4), shows as
> working while it does, and one that rings the bell or sends a notification
> (OSC 9, 777 or 99) shows as done until you type into it: the same for every
> agent, on every system and in every terminal. A question above the line that
> says the agent works, such as one quoted in a command it runs, is not taken
> for one. An agent that works without drawing anything looks done, and an
> approval or error worded in another way looks done or idle. To be sure, [let
> the agent say what it does](#let-the-agent-say-what-it-does).

## Let the agent say what it does

An agent with hooks can tell ouija itself, with `ouija status working`,
`waiting`, `done` or `idle`: then its screen is not read, and nothing is surer,
on every system and in every terminal. Each terminal of the workspace names
itself in `OUIJA_PANE`; out of the workspace the command does nothing, so the
hooks can stay set for every run. `waiting`, `done` and `idle` last until you
type into the terminal, and then its screen tells again until the agent says
more: an agent that only says when it is done still shows at work. `working`
lasts until the agent says more, until you press `Esc` or `Ctrl+C` in its
terminal, since an agent you stop does not always say so, or until a minute
goes by with no sign of work: no motion on its screen, no spinner in its title,
no progress. To check that a terminal hears it, run `ouija doctor` there.

Claude Code, in `~/.claude/settings.json`:

```json
{
  "hooks": {
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "ouija status working" }] }],
    "PostToolUse": [{ "hooks": [{ "type": "command", "command": "ouija status working" }] }],
    "PermissionRequest": [{ "hooks": [{ "type": "command", "command": "ouija status waiting" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "ouija status done" }] }]
  }
}
```

Codex, in `~/.codex/config.toml`, says when its turn is over:

```toml
notify = ["ouija", "status", "done"]
```

Any other agent: run the same commands from the hooks it has, at the start of
its work, when it asks for an approval, and at its end.

## Move between board and terminal

The status line says where your keys go:

- **TERMINAL** — to the program. ouija keeps only `Ctrl+Q`, which returns to the
  board, and these `Alt+Shift` chords:

  | Chord | Does |
  |---|---|
  | `Alt+Shift+←` `→` / `↑` `↓` | Change tab / project |
  | `Alt+Shift+A` | Go to the agent that needs you |
  | `Alt+Shift+Z` | Zoom a terminal of a split tab |
  | `Alt+Shift+T` | Bring back the tab closed last |
  | `Alt+Shift+F` | Go to a project or tab by name |
  | `Alt+Shift+S` | Find text in the output |
  | `Alt+Shift+I` | Open what the agents told you |
  | `Alt+Shift+O` | Open Limbo |
  | `Alt+Shift+E` | Look at the project's files |
  | `Alt+Shift+G` | Review and commit changes |
  | `Alt+Shift+D` | Look at your containers |
  | `Alt+Shift+L` | Write notes for the tab |
  | `Alt+Shift+W` | Turn plugins on or off |

  On a Mac, `Alt` is the Option key, and ouija writes the chords that way on its
  own screens: `Option+Shift+A`, `Option+Shift+Z`, and so on. See
  [On a Mac](#on-a-mac) if they do nothing.

- **BOARD** — to ouija. Move with the arrows, and press `?` for every key.

The mouse works in both. In a small window the sidebar cannot show every project
or agent: `↑2 ↓3` beside a heading counts those above and below, and the wheel
over the list scrolls to them, as does dragging the bar at its right edge. The wheel scrolls back through a terminal's output;
programs that ask for the mouse receive it instead. A terminal with a history shows
a bar at the right of its text: click it to scroll there, or drag it. It works for
any program, and so do `Shift+PgUp` / `Shift+PgDn` and `Shift+wheel`.

### On a Mac

Linux and Windows send `Alt` to the program as it is. On a Mac the Option key types
symbols (`Option+Shift+W` types `„`), and a terminal sends it as `Alt` only if you ask it to.
Until then the `Alt+Shift` chords do nothing; the first time ouija sees Option
typing a symbol it says so on the status line, with the setting of your terminal.
The same keys never need it: press `Ctrl+Q`, then the letter of the board.

| Terminal | Setting |
|---|---|
| Ghostty | `macos-option-as-alt = true` (or `left`, to keep the right Option for symbols) |
| iTerm2 | Profiles › Keys › **Left Option key: Esc+** |
| Terminal | Settings › Profiles › Keyboard › **Use Option as Meta key** |
| kitty | `macos_option_as_alt yes` |

## Copy text

Drag over a terminal's text and release: what is marked is copied. The selection
stays inside that terminal, and its screen holds still while you drag. Once
copied, it stays marked, over whatever the screen shows by then, until you press
a key, click or turn the wheel.

- Hold the mouse at the top or bottom edge of the terminal, or past it, and the
  screen scrolls and goes on selecting through the earlier output. Release to
  copy all of it.
- Lines break where they do on the screen.
- Agents get your clicks as before, but a drag over them selects. Claude Code in
  fullscreen (`"tui": "fullscreen"`) is the exception: it keeps its own history,
  which ouija cannot see, so the drag is Claude's. Drag to the top or bottom of
  its screen and it scrolls and keeps selecting, then copies all of it. Other
  programs that ask for the mouse, such as editors, keep the drag too: use
  theirs, or hold `Shift`.
- Right-click what you just copied to **Send to liber** (or press `S`): the text
  goes to the end of the tab's [liber](#keep-notes-in-liber) page, on lines of its
  own, and the page opens there for you to read it (`Esc` closes it). The terminal
  does not see the click. A key, another click or the wheel
  and the selection is forgotten, so a right click is the program's again. A page
  that is full, or liber turned off, says so and takes nothing.
  Where a program keeps the drag, as Claude Code in fullscreen does, ouija does
  not see what it copied. It sees where the drag went, so a right click on it
  reads the system's clipboard, only then, and shows its first line in the menu
  before anything is written. It needs `wl-paste`, `xclip`, `xsel` or `pbpaste`;
  with none, the menu says it cannot read the clipboard.
- `Shift`+drag selects with your own terminal (in most terminals), across
  everything on the screen.

ouija copies through the system's clipboard and through the terminal (OSC 52),
which also works over SSH where the terminal allows it. Nothing needs installing:
on Linux ouija uses `wl-clipboard`, `xclip` or `xsel` if there is one, and
otherwise holds the text itself, through X11 or XWayland. Where it cannot, such
as over SSH in a terminal without OSC 52, it says so: `Shift`+drag then selects
with your terminal.

The full list is in the [CLI reference](../reference/cli.md#ouija).

## Close things

Every project, tab and terminal has a `×`. When something in it still runs,
ouija asks first, with **Cancel** selected. Press `y` to go ahead. Removing a
project takes it off the list and ends its terminals; your files stay.

<p align="center">
  <img src="../../assets/screens/workspace-delete.png" alt="The question asked before removing a project: how many terminals end, and that files are not touched" width="800">
</p>

When the program in a terminal ends, as when you type `exit` in its shell, the
terminal closes the same way, with no question: the last terminal of a tab closes
the tab, and the last tab closes the project. A tab closed this way can be
[brought back](#bring-back-a-closed-tab). Three things stay
open, showing `(exited)`, so that you can read what is on them:

- the last terminal of a pinned tab, and of the only tab of a pinned project;
- a command that did not start, which shows why;
- a program that ended within three seconds of starting, which means it failed
  to start, for instance a shell with an error in its rc file.

## Come back later

ouija saves the projects, their tabs, the names you gave them, the folder of each
terminal, the agent that ran in it and the flags you gave it. The next run opens on the project you were
on and **starts every agent again**, in sight or not, resuming its conversation:

| Agent | Started again with |
|---|---|
| `claude` | `claude --resume <id>`, its own conversation; `claude --continue` where ouija cannot tell which |
| `opencode` | `opencode --continue` |
| `codex` | `codex resume --last` |
| `ouija` | `ouija chat --continue` |
| `aider` | `aider --restore-chat-history` |
| `copilot` | `copilot --continue` |
| `cursor-agent` | `cursor-agent resume` |
| `gemini` | `gemini --resume latest` |
| `crush` | `crush --continue` |
| `amp` | `amp`, with no conversation |
| `agy` | `agy --continue` (Antigravity) |
| `goose` | `goose session --resume` |
| `qwen` | `qwen --continue` |
| `kimi` | `kimi --continue` |

Any other agent: `ouija agents add my-agent` (see [`ouija agents`](../reference/cli.md#ouija-agents-list--add-name--remove-name)),
or `"agents": ["my-agent"]` in the config (see the
[config schema](../reference/config-schema.md)). The workspace lists it like the
others from its next start, and starts it again by that name, with no
conversation to resume.

If you start an agent by another name, such as a `claude2` or `codex2` alias for
a second account, ouija starts it again by that name. It reads the name from the
line you enter in the shell, and only keeps one that contains the agent's own,
such as `claude-work` or `mycodex`; an alias such as `cc` is not recognized.
The program that runs must still carry the agent's name: a script or link that
keeps another one is not seen as an agent.

The flags you type after an agent's name come back with it, for every agent:
`claude --model opus` returns as `claude --model opus --continue`, and an agent
you started with a flag that turns its permission prompts off, such as Claude
Code's `--dangerously-skip-permissions`, comes back without asking for
permission, with no confirmation from ouija. An agent you started without them
comes back without them.

Only plain flags are kept, and the one value a flag takes: letters, digits and
`_ . / : @ , + - =`. Reading stops at the first word that is anything else, such
as a quote, a `;` or `$(…)`, or at a prompt. Where a word after a flag could be
its value or the start of a prompt, the flag is left out, so a task is never
sent again. The flags that turn an agent's questions or sandbox off take no
value, so they are kept before a prompt: those named with `dangerously`, `yolo`,
`bypass`, `skip-permissions`, `auto-approve`, `always-approve` or `no-sandbox`.

The flags that choose the conversation or do not open the agent (`--resume`,
`--continue`, `-p`, `--help`…) are never kept, and neither are variables. The
flags go right after the agent's name, before what ouija adds to resume, as in
`codex --yolo resume --last`. A saved file with anything else in it has all its
flags ignored.

For `claude`, ouija looks for the conversation in `~/.claude` and in the other
folders of your home named `.claude…`. A second account kept elsewhere resumes
its latest conversation instead.

An agent you quit before closing ouija is not started again. Except for
`claude`, two terminals of one agent in the same folder would resume the same,
latest, conversation, and write to it at once: only one of them starts, and the
other stays asleep, with a note, until you go in. An agent already running
counts as the first. The commands for agents other than `claude`, `opencode` and
`ouija` come from their documentation and have not been tried.

The command is typed into the shell once the shell is quiet and shows its
prompt, so that a startup file that asks something first, such as an update
prompt, does not take the command for its answer. A shell with no prompt ouija
recognizes gets it after three seconds of quiet, and any shell after eight. If
you type into the terminal before that, nothing more is typed for you.

An agent is started again only in the folder it ran in. One whose folder ouija
could not read, such as a program running as administrator on Windows, is not
started again. If a folder is gone, its terminal comes back asleep, and the agent
starts on a later run once the folder is back. Going into that terminal before
then opens a shell in the directory ouija started in, and forgets the agent.

The other terminals come back **asleep**: each opens only when you go into its
tab, in the folder it was in. Other programs are not restarted.

Only one workspace is open at a time. A second `ouija` says so and exits; other
commands, such as `ouija chat`, still run.

Closing ouija, or a terminal, ends every process in it: they are asked to end
first, as a closed terminal would, and a third of a second later what is left
is killed, in the shell's group and in the one running in front. A program that
starts a session of its own, such as a daemon, is not reached. On Windows ouija
ends the program it started, and not each process under it. The file it saves,
and its location, are in the [CLI reference](../reference/cli.md#ouija).

## Report a problem or send feedback

Press `F`, or click **feedback** at the foot of the sidebar. ouija shows what the
report carries, and **Open** takes you to a new issue on GitHub, which you read
and send yourself; that needs a GitHub account. It carries the version of ouija,
the system, the name of the terminal and the names of the open agents that ouija
knows, never the ones you added, and nothing from your sessions. With no browser,
ouija copies the link and shows it.

## Know the limits

Something does not work as described here? See
[Fix common problems](troubleshooting.md).

- **No sandbox.** The programs run with your own permissions. See
  [Security](../explanation/security.md#the-workspace-is-not-confined).
- **Agents on macOS and Windows are untried.** ouija looks for them there too,
  but only Linux has been used with real agents. Windows does not say which
  program is in the foreground, so one left in the background is listed too.
- **Agent states are a reading of the screen** unless the agent
  [says what it does](#let-the-agent-say-what-it-does).
- **Keys your terminal keeps** never reach ouija. Check your terminal's
  shortcuts if one does nothing.
- Some emoji built from several characters can shift a terminal's border.

---

🔮 ouija docs — [Index](../index.md) · [CLI](../reference/cli.md)
