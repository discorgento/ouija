// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { ChatShot, ClosingShot, FilesShot, WorkingShot } from './terminal/LiveShots';
import Link from 'next/link';
import { DOCS_URL, REPO_URL } from '@/lib/constants';
import { FooterWordmark } from './FooterWordmark';

const AGENT_CHIPS = ['claude', 'codex', 'opencode', 'gemini', 'aider', 'copilot', 'cursor-agent', 'your shell'];

const TILES = [
  { icon: '#i-split', title: 'Splits', text: 'Up to four terminals in a tab. One writes, another reviews.' },
  { icon: '#i-folder', title: 'Projects', text: 'Each with its own tabs and git branch. You add them; ouija never scans your disk.' },
  { icon: '#i-bell', title: 'Alerts', text: 'A sound when an agent finishes, fails or needs you.' },
  {
    icon: '#i-restore',
    title: 'Restore',
    text: 'Reopen ouija and your projects, tabs and agents are back, mid-conversation.',
  },
  { icon: '#i-code', title: 'Changes', text: 'Review what your agents wrote, commit, push and switch branches.' },
  { icon: '#i-layers', title: 'Containers', text: 'Your Docker containers with their logs and what they take. Start, stop, limit or open a shell.' },
  { icon: '#i-book', title: 'Notes', text: 'A page for each tab, only for you, that stays with it.' },
  { icon: '#i-plug', title: 'Limbo', text: 'Rest a tab to free its memory, and invoke it back mid-conversation.' },
  { icon: '#i-pin', title: 'Pins', text: 'Pinned tabs and projects stay first and ask before closing.' },
  { icon: '#i-search', title: 'Go to', text: <>Press <code>/</code> and type the name of a project or tab.</> },
  { icon: '#i-mouse', title: 'Mouse too', text: 'Click, drag to reorder, drag over text to copy.' },
  { icon: '#i-download', title: 'Self-updating', text: 'Downloads new versions in the background. Press u to switch to the new one.' },
];

export function AgentsStrip() {
  return (
    <div className="works">
      <span className="l">Any agent you can summon in a terminal:</span>
      {AGENT_CHIPS.map((chip) => (
        <span className="chip" key={chip}>
          {chip}
        </span>
      ))}
    </div>
  );
}

export function FreedomSection() {
  return (
    <section id="freedom">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Nothing locked in</p>
          <h2>
            Any terminal. Any agent.
            <br />
            No IDE required.
          </h2>
          <p className="sub">
            Run your agents, read the code and send them the exact line, all in ouija. Keep the tools you already
            like.
          </p>
        </div>
        <div className="three">
          <div className="tcard">
            <b>Any terminal</b>
            <p>Ghostty, GNOME, Terminator or the one you already use, with your font and background.</p>
          </div>
          <div className="tcard">
            <b>Any agent</b>
            <p>claude, codex, gemini, aider or any other that runs in a terminal. Several at once, side by side.</p>
          </div>
          <div className="tcard">
            <b>Your editor</b>
            <p>
              Open a file in vim, helix or whatever <code>$EDITOR</code> says, in a tab of ouija. Or in an app of your
              system.
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}

export function FeaturesSection() {
  return (
    <section id="features">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Workspace</p>
          <h2>A home for restless agents.</h2>
        </div>
        <div className="tiles">
          {TILES.map((t) => (
            <div className="tile" key={t.title}>
              <svg className="ic">
                <use href={t.icon} />
              </svg>
              <h3>{t.title}</h3>
              <p>{t.text}</p>
            </div>
          ))}
        </div>

        <div className="row">
          <div className="text">
            <h3>Know who is calling.</h3>
            <p>
              Every agent is listed by project with its state. Press <code>a</code> to jump to the one that is
              waiting.
            </p>
            <div className="states">
              <span className="state idle">
                <i>●</i>idle
              </span>
              <span className="state working">
                <i>⠹</i>working
              </span>
              <span className="state done">
                <i>✓</i>done
              </span>
              <span className="state error">
                <i>✗</i>error
              </span>
              <span className="state waiting">
                <i>!</i>waiting
              </span>
            </div>
          </div>
          <WorkingShot />
        </div>

        <div className="row flip">
          <div className="text">
            <h3>Nothing closes by surprise.</h3>
            <p>
              Closing anything that still runs asks first, and your files are never touched. Closed a tab by mistake?{' '}
              <code>T</code> brings it back.
            </p>
          </div>
          <ClosingShot />
        </div>
      </div>
    </section>
  );
}

export function FilesSection() {
  return (
    <section id="files">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Files</p>
          <h2>Read the code. Tell the agent.</h2>
          <p className="sub">
            Find a file, read it and send the exact line to your agent, without leaving the terminal. To edit it,
            open it in your own editor.
          </p>
        </div>
        <FilesShot />
        <div className="three">
          <div className="tcard">
            <span className="tn">1</span>
            <b>Find it</b>
            <p>
              Click <code>files</code> or press <kbd>Alt+Shift+E</kbd>. The files your terminal just named come first.
            </p>
          </div>
          <div className="tcard">
            <span className="tn">2</span>
            <b>Read it</b>
            <p>In colors, over your terminals, which stay as they were. Click a line to mark it.</p>
          </div>
          <div className="tcard">
            <span className="tn">3</span>
            <b>Send it</b>
            <p>
              <kbd>Enter</kbd> types the file, the line or the folder into the agent. Nothing is sent until you press
              it there.
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}

export function AlertsSection() {
  return (
    <section id="alerts" className="spot">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Notifications</p>
          <h2>Hear who is calling.</h2>
          <p className="sub">
            Run five agents and watch one. ouija tells you when another is done, fails or needs you, with a tone, a
            balloon and an inbox. Nothing covers the terminal you work in.
          </p>
        </div>
        <div className="three">
          <div className="tcard">
            <span className="tn">1</span>
            <b>A tone</b>
            <p>
              Three notes rising when it is done, two falling when it fails, a double knock when it needs you. Soft, and
              made by ouija itself, so it is the same on every system.
            </p>
          </div>
          <div className="tcard">
            <span className="tn">2</span>
            <b>A balloon</b>
            <p>
              It slides in under the bell, so it covers no terminal, waits while the mouse is over it and leaves by
              itself. Click it to go to the agent.
            </p>
          </div>
          <div className="tcard">
            <span className="tn">3</span>
            <b>An inbox</b>
            <p>
              The bell counts what you have not opened. Press <kbd>Alt+Shift+I</kbd> anywhere to list it, newest
              first, and go to any agent with a click or <kbd>Enter</kbd>.
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}

export function KeysSection() {
  return (
    <section id="keys">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Keys</p>
          <h2>Spell it out.</h2>
          <p className="sub">
            <kbd>Ctrl+Q</kbd> leaves a terminal for the board. <kbd>?</kbd> there lists every key.
          </p>
        </div>
        <div className="keys">
          <div className="key">
            <div className="caps">
              <kbd>Alt+Shift</kbd>
              <kbd>←</kbd>
              <kbd>→</kbd>
            </div>
            <p>Previous or next tab</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>Alt+Shift</kbd>
              <kbd>↑</kbd>
              <kbd>↓</kbd>
            </div>
            <p>Previous or next project</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>a</kbd>
            </div>
            <p>Go to the agent that needs you</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>n</kbd>
              <kbd>t</kbd>
              <kbd>s</kbd>
            </div>
            <p>New project, tab or split</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>p</kbd>
              <kbd>P</kbd>
            </div>
            <p>Pin the tab, or the project</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>T</kbd>
              <kbd>C</kbd>
            </div>
            <p>Bring back a closed tab, or choose one</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>o</kbd>
              <kbd>O</kbd>
            </div>
            <p>Rest a tab in Limbo, then invoke it back</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>/</kbd>
            </div>
            <p>Go to a project or tab by name</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>f</kbd>
            </div>
            <p>Find text in the terminal&apos;s output</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>e</kbd>
            </div>
            <p>Look at a file and send it to the agent</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>g</kbd>
            </div>
            <p>See what changed, and commit</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>D</kbd>
            </div>
            <p>See your containers and their logs</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>B</kbd>
            </div>
            <p>Write notes for the tab</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>w</kbd>
            </div>
            <p>Turn plugins on or off</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>i</kbd>
            </div>
            <p>Open what the agents told you</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>z</kbd>
            </div>
            <p>Zoom one terminal of a split</p>
          </div>
        </div>
        <p className="small head-c">
          Every key and mouse action: <Link href="/docs/cli#ouija">CLI reference</Link>.
        </p>
      </div>
    </section>
  );
}

export function LimitsSection() {
  const next = [
    {
      icon: '#i-folder',
      title: 'One branch per agent',
      text: 'Each agent works in its own git worktree, so none steps on another. See every diff and keep the one you like.',
    },
    {
      icon: '#i-split',
      title: 'Agents race',
      text: 'Send the same task to claude, codex and gemini side by side, then compare what each one did.',
    },
    {
      icon: '#i-bell',
      title: 'Answer from your phone',
      text: 'When an agent needs you, the alert reaches your phone and you approve or reply from there.',
    },
    {
      icon: '#i-restore',
      title: 'Agents that keep going',
      text: 'Close ouija and your agents keep working, so a long task survives.',
    },
  ];

  return (
    <section id="roadmap">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Roadmap</p>
          <h2>What comes next.</h2>
        </div>
        <div className="limits">
          {next.map((l) => (
            <div className="limit" key={l.title}>
              <svg className="ic">
                <use href={l.icon} />
              </svg>
              <b>{l.title}</b>
              <p>{l.text}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

export function HarnessSection() {
  return (
    <section id="harness">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Also included</p>
          <h2>ouija has an agent of its own.</h2>
          <p className="sub">
            Run <code>ouija setup</code> once, then <code>ouija chat</code> in any terminal of the workspace, like
            you would <code>claude</code> or <code>codex</code>.
          </p>
        </div>
        <div className="two">
          <ChatShot />
          <div className="pts">
            <div className="pt">
              <svg className="ic">
                <use href="#i-chat" />
              </svg>
              <div>
                <b>Chat</b>
                <span>Talk to your project in the terminal. Every edit waits for your OK.</span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-shield" />
              </svg>
              <div>
                <b>Sandboxed</b>
                <span>On Linux and macOS, by default its commands have no network and write only in the project.</span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-cpu" />
              </svg>
              <div>
                <b>Any model</b>
                <span>Anthropic, OpenAI, OpenRouter, OpenCode, or free local models with Ollama.</span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-code" />
              </svg>
              <div>
                <b>Totems</b>
                <span>
                  Ready-made commands, like <code>ouija review</code> and <code>ouija task</code>. Each step is
                  code, so the model cannot skip it.
                </span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-plug" />
              </svg>
              <div>
                <b>In your editor</b>
                <span>Use the totems from Claude Code, Cursor or OpenCode (via MCP).</span>
              </div>
            </div>
          </div>
        </div>
        <div className="links head-c" style={{ justifyContent: 'center' }}>
          <Link href="/docs/chat">Chat →</Link>
          <Link href="/docs/totems">Totems →</Link>
          <Link href="/docs/security">Security →</Link>
        </div>
      </div>
    </section>
  );
}


export function Footer() {
  return (
    <footer>
      <div className="wrap">
        <div className="made">
          <a className="brand" href="https://discorgento.com/" aria-label="discorgento">
            <svg className="dglogo" viewBox="0 0 100 100" aria-hidden="true">
              <path
                fill="none"
                stroke="currentColor"
                strokeOpacity=".35"
                strokeWidth="2"
                d="M50 1C87.5 1 99 12.5 99 50S87.5 99 50 99 1 87.5 1 50 12.5 1 50 1Z"
              />
              <circle cx="40" cy="58" r="15.5" fill="none" stroke="currentColor" strokeWidth="11" />
              <path fill="currentColor" d="M50 25.5a5.5 5.5 0 0 1 11 0V79H50Z" />
              <path fill="#ec6737" d="M67 70h10v9H67z" />
            </svg>
            discorgento
            <span className="cursor" aria-hidden="true" />
          </a>
          <span className="love">
            made with <b title="love" aria-label="love">&lt;3</b> by the{' '}
            <a href="https://discorgento.com/">discorgento</a> community
          </span>
          <span className="legal">
            ouija · oui + ja = yes, yes · <a href={`${REPO_URL}/blob/main/LICENSE`}>MIT</a> · © 2026 discorgento
          </span>
        </div>
        <nav>
          <a href={REPO_URL}>GitHub</a>
          <Link href={DOCS_URL}>Docs</Link>
          <a href={`${REPO_URL}/blob/main/CHANGELOG.md`}>Changelog</a>
          <a href={`${REPO_URL}/releases`}>Releases</a>
          <a href={`${REPO_URL}/blob/main/SECURITY.md`}>Security</a>
        </nav>
      </div>
      <FooterWordmark />
    </footer>
  );
}
