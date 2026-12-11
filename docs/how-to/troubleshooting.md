🔮 ouija docs · [Index](../index.md)

---

# Fix common problems

> What to check when the workspace does not do what you expect. Audience: user

Start with `ouija doctor`, run in a terminal of the workspace. It looks at your
install, the icons and whether ouija hears what an agent says, and names the command that fixes
what it finds.

| What you see | Go to |
|---|---|
| `ouija: command not found` | [The command is not found](#the-command-is-not-found) |
| `Alt+Shift` and a letter does nothing, or types a symbol | [A key does nothing](#a-key-does-nothing) |
| An agent shows as done while it works, or the other way round | [An agent shows the wrong state](#an-agent-shows-the-wrong-state) |
| Squares in place of the icons | [The icons are squares or plain symbols](#the-icons-are-squares-or-plain-symbols) |
| A plugin has no button | [A plugin is missing](#a-plugin-is-missing) |
| An agent came back without its conversation, or not at all | [An agent did not come back](#an-agent-did-not-come-back) |
| What you drag over is not copied | [Copying does not work](#copying-does-not-work) |
| No sound when an agent is done | [There is no sound](#there-is-no-sound) |

## The command is not found

ouija is installed, but its folder is not on your `PATH`, or the terminal was
open before it was added. Open a new terminal first. If it is still not found,
run ouija by its full path and let it add itself:

```sh
~/.local/bin/ouija install
```

Installed from source or in another folder? See [Install](install.md#install-the-cli).

## A key does nothing

- **On a Mac**, the Option key types symbols until your terminal is told to send
  it as `Alt`. [One setting](workspace.md#on-a-mac) fixes it, and there is a table for each
  terminal.
- **On Linux and Windows**, your terminal or your desktop may keep the keys for itself, so
  they never reach ouija. Look for `Alt+Shift` in the shortcuts of both.
- **In every case**, the same action is on the board: press `Ctrl+Q`, then
  its letter. `?` there lists them all.

A plugin that is off has no keys either: see [below](#a-plugin-is-missing).

## An agent shows the wrong state

ouija reads the screen of an agent to tell what it is doing, so it can be wrong,
above all with an agent that works without drawing anything. Let the agent say
it instead, with [`ouija status` in its hooks](workspace.md#let-the-agent-say-what-it-does):
its screen is then not read.

An agent missing from the **AGENTS** list is one ouija does not know, or an alias
without the name of the agent in it, such as `cc`. Add it by its name:

```sh
ouija agents add my-agent
```

The workspace lists it from its next start.

## The icons are squares or plain symbols

Run `ouija doctor` and read the line **icons**: it says why ouija draws what it
does.

- **Squares** right after installing the font: the terminal has not read it yet.
  Close every window of it and open it again.
- **Plain symbols**: ouija does not know that your terminal has the icons. They work the same.
  `ouija font install` installs a font for them, where that helps.
- **On a Mac**, the steps depend on the terminal, and iTerm2 and VS Code need some by hand:
  see [On a Mac](install.md#on-a-mac).

More in [Sharper icons](install.md#sharper-icons-optional).

## A plugin is missing

Press `w` on the board, or click **plugins**. The box says which ones are off, and
why one that is on shows no button:

- **changes** needs a project that is a git repository.
- **docker** needs the `docker` command on your `PATH`.

## An agent did not come back

ouija starts an agent again only if it was running when ouija closed, and only in the
folder it ran in. These are the usual reasons it does not, or comes back in another conversation:

- You had left the agent before you closed ouija.
- Its folder is gone. The terminal stays asleep, and the agent starts on a later
  run, once the folder is back.
- Another terminal runs the same agent in the same folder. Except for `claude`,
  both would write to one conversation, so the second stays asleep until you go
  into it.
- ouija has no way to resume that agent, so it starts with no conversation.

What each agent is started with is in [Come back later](workspace.md#come-back-later).

## Copying does not work

- **Over SSH**, the copy goes through your terminal (OSC 52). Some terminals do
  not have it, and some ask you to allow it in their settings.
- **In a program that takes the mouse**, such as an editor, the drag belongs to
  it.

In both cases, hold `Shift` while you drag: your own terminal selects, and its
usual copy key works. See [Copy text](workspace.md#copy-text).

## There is no sound

Look at the **AGENTS** heading. `off` means it is muted: press `m` on the board. The
staircase is the volume: `]` raises it and plays a sample.

ouija is silent on purpose for the terminal you are typing into. Where the system
has no audio, as over SSH, only the bell of your terminal rings.

## Still stuck

Open an [issue](https://github.com/discorgento/ouija/issues) with what
`ouija version` and `ouija doctor` print, your system and your terminal. Read the output
first, and take out anything you would not share.

---

🔮 ouija docs — [Index](../index.md) · [Use the workspace](workspace.md)
