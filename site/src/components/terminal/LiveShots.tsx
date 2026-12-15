// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The screens further down the page, playing instead of standing still. They
// are drawn like the demo at the top, take no clicks and make no sound.

import { useEffect, useRef, useState, type CSSProperties, type ReactNode, type RefObject } from 'react';
import { FALLBACK_TAG } from '@/lib/constants';
import { useGitHubMeta } from '@/lib/github-meta';
import { FilesCard, sendText, type CardState } from './FilesCard';
import { GhosttyBar, Icon } from './Icons';
import { EnvelopeIcon } from './NotifierOverlay';
import { PluginBar } from './Plugins';
import { PaneName, SideFoot, SoundControls } from './SideParts';
import { AGENT_COLORS, AgentDot, renderLines, StatusWord } from './TerminalScreens';
import type { AgentStatus, TermLine } from './types';

const WIDTH = 880; // what the terminal is drawn at, then scaled to its column

/** Walks through the steps while the screen is in view, each for its own time. */
function useScene(ref: RefObject<HTMLDivElement | null>, times: readonly number[], rest: number) {
  const [step, setStep] = useState(0);
  const [frame, setFrame] = useState(0);
  const [seen, setSeen] = useState(false);
  const [still, setStill] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
    const io = new IntersectionObserver(([e]) => {
      setStill(reduced.matches);
      setSeen(e.isIntersecting);
    });
    io.observe(el);
    const fit = () => el.style.setProperty('--k', String(el.clientWidth / WIDTH));
    const ro = new ResizeObserver(fit);
    ro.observe(el);
    return () => {
      io.disconnect();
      ro.disconnect();
    };
  }, [ref]);

  useEffect(() => {
    if (!seen || still) return;
    const id = setTimeout(() => setStep((s) => (s + 1) % times.length), times[step]);
    return () => clearTimeout(id);
  }, [seen, still, step, times]);

  useEffect(() => {
    if (!seen || still) return;
    const id = setInterval(() => setFrame((f) => (f + 1) % 10), 90);
    return () => clearInterval(id);
  }, [seen, still]);

  return { step: still ? rest : step, frame };
}

function Screen({ shot, label, acc, children }: { shot: RefObject<HTMLDivElement | null>; label: string; acc: string; children: ReactNode }) {
  return (
    <div className="shot" ref={shot} role="img" aria-label={label}>
      <div className="term live" translate="no" data-fit="1" aria-hidden="true" inert style={{ '--acc': acc } as CSSProperties}>
        <GhosttyBar />
        {children}
      </div>
    </div>
  );
}

// ── the workspace ────────────────────────────────────────────────────

interface Agent {
  name: string;
  st: AgentStatus;
}

interface WorkspaceProps {
  frame: number;
  claude: AgentStatus;
  codex: AgentStatus;
  site: AgentStatus;
  claudeLines: number;
  codexLines: number;
  bell: number;
  shellTab?: boolean;
  hot?: 'project' | 'tab';
  mode?: 'term' | 'confirm' | 'menu';
  card?: CardState;
  filesHot?: boolean;
  prompt?: string; // what is typed to claude, where its field shows
}

const CLAUDE: TermLine[] = [
  [{ text: '❯ add free shipping over $50', cls: 'c-dim' }],
  [{ text: "● I'll check the cart total." }],
  [{ text: '  └ Read src/cart/total.ts', cls: 'c-dim' }],
  [{ text: '● Edit src/cart/total.ts' }],
  [{ text: '  └ ', cls: 'c-dim' }, { text: '+12', cls: 'c-ok' }, { text: ' -2', cls: 'c-dim' }],
  [{ text: '● Running the tests…' }],
  [{ text: '  └ ', cls: 'c-dim' }, { text: '✓ 48 passed', cls: 'c-ok' }],
];

const CODEX: TermLine[] = [
  [{ text: '❯ review the diff', cls: 'c-dim' }],
  [{ text: '✓', cls: 'c-ok' }, { text: ' Read 2 files' }],
  [{ text: '✓', cls: 'c-ok' }, { text: ' No problems found' }],
  [{ text: '  One nit: name the 50 as a constant.', cls: 'c-dim' }],
  [{ text: ' ' }],
  [{ text: 'Apply the fix? (y/n)', cls: 'c-warn' }],
];

function Card({ name, branch, tabs, agents, frame, on, hot }: { name: string; branch: string; tabs: number; agents: Agent[]; frame: number; on?: boolean; hot?: boolean }) {
  return (
    <div className={`proj${on ? ' on' : ''}`}>
      <div className="r">
        <span className="dot">●</span>
        <span>{name}</span>
        <span className="ntabs">
          {tabs > 1 ? `${tabs} tabs` : null}
        </span>
        <span className="muted marks">
          <span>
            <Icon name="pin" />
          </span>
          <span className={hot ? 'hot' : undefined}>
            <Icon name="close" />
          </span>
        </span>
      </div>
      <div className="br">
        <span className="muted">
          <Icon name="branch" />
        </span>
        {branch}
        <span className="mk">
          {agents.map((a) => (
            <AgentDot key={a.name} name={a.name} st={a.st} frame={frame} />
          ))}
        </span>
      </div>
    </div>
  );
}

function Pane({ name, st, frame, lines, on, prompt }: { name: string; st: AgentStatus; frame: number; lines: TermLine[]; on?: boolean; prompt?: string }) {
  return (
    <div className={`pane${on ? ' on' : ''}`}>
      <header>
        <AgentDot name={name} st={st} frame={frame} />
        <PaneName name={name} />
        <span className="cwd">~/code/online-store</span>
        <span className="x">
          <Icon name="close" />
        </span>
      </header>
      <div className="pbody">
        <div className="out">{renderLines(lines)}</div>
        {prompt === undefined ? null : (
          <>
            <div className="rule" />
            <div className="inp">
              <span className="g">❯</span>
              <span>
                {prompt}
                <span className="caret" />
              </span>
            </div>
            <div className="rule" />
          </>
        )}
      </div>
    </div>
  );
}

function Workspace(p: WorkspaceProps) {
  const store: Agent[] = [
    { name: 'claude', st: p.claude },
    { name: 'codex', st: p.codex },
  ];
  const website: Agent[] = [{ name: 'opencode', st: p.site }];
  const waiting = [...store, ...website].filter((a) => a.st === 'waiting').length;
  const shellTab = p.shellTab ?? true;

  return (
    <div className="tbody">
      <aside className="side">
        <div className="newp">
          <Icon name="plus" /> New project
        </div>
        <h5>
          PROJECTS{' '}
          <span>
            <Icon name="find" /> find
          </span>
        </h5>
        <div className="projs">
          <Card name="online-store" branch="feat/free-shipp…" tabs={shellTab ? 2 : 1} agents={store} frame={p.frame} on hot={p.hot === 'project'} />
          <Card name="website" branch="main" tabs={1} agents={website} frame={p.frame} />
        </div>
        <div className="agents">
          <h5>
            <em>
              AGENTS
              {waiting ? (
                <>
                  {' '}
                  <span className="c-dim">·</span> <span className="c-warn">{waiting} waiting</span>
                </>
              ) : null}
            </em>
            <SoundControls />
          </h5>
          {[
            { key: 'online-store', agents: store },
            { key: 'website', agents: website },
          ].map((g) => (
            <div key={g.key}>
              <div className="grp">
                <span className="c-lav">▾</span> <b>{g.key}</b>
              </div>
              {g.agents.map((a, i) => (
                <div className={`ar${a.name === 'claude' ? ' sel' : ''}`} key={a.name}>
                  <span className="tree">{i < g.agents.length - 1 ? '├─' : '└─'}</span>&nbsp;
                  <span className="wd">
                    <AgentDot name={a.name} st={a.st} frame={p.frame} />
                  </span>
                  <span className="num">#{i + 1}&nbsp;</span>
                  <span className="nm">{a.name}</span>
                  <StatusWord st={a.st} />
                </div>
              ))}
            </div>
          ))}
        </div>
        <SideFoot />
      </aside>

      <div className="main">
        <div className="tabrow">
          <span className="tab on">
            <span className="n" style={{ color: AGENT_COLORS.claude }}>
              1
            </span>
            <AgentDot name="claude" st={p.claude} frame={p.frame} /> claude +1{' '}
            <span className="flag">
              <Icon name="pin" />
            </span>{' '}
            <span className="c-dim tx">
              <Icon name="close" />
            </span>
          </span>
          {shellTab ? (
            <span className="tab">
              <span className="n" style={{ color: AGENT_COLORS.zsh }}>
                2
              </span>
              <span className="c-dim">○ </span>
              zsh{' '}
              <span className="flag">
                <Icon name="pin" />
              </span>{' '}
              <span className={`tx ${p.hot === 'tab' ? 'hot' : 'c-dim'}`}>
                <Icon name="close" />
              </span>
            </span>
          ) : null}
          <button type="button" className="plus">
            <Icon name="plus" />
          </button>
          <span className="right">
            <button type="button" className="split">
              <Icon name="split" /> split
            </button>
            <button type="button" className="limbo none">
              <Icon name="moon" /> limbo
            </button>
          </span>
          <button type="button" className={`bell${p.bell ? ' has' : ''}`}>
            <EnvelopeIcon />
            {p.bell ? <b>{p.bell}</b> : null}
          </button>
        </div>

        <div className="panes">
          <Pane name="claude" st={p.claude} frame={p.frame} lines={CLAUDE.slice(0, p.claudeLines)} prompt={p.prompt} on />
          <Pane name="codex" st={p.codex} frame={p.frame} lines={CODEX.slice(0, p.codexLines)} />
        </div>

        {p.card ? <FilesCard card={p.card} /> : null}

        <div className="sbar">
          {p.mode === 'confirm' ? (
            <>
              <span className="mode confirm">CONFIRM</span>
              <b>y</b> confirm <span>·</span>
              <b>esc</b> cancel <span>·</span>
              <b>←→ enter</b> choose
            </>
          ) : p.mode === 'menu' ? (
            <>
              <span className="mode menu">BOARD</span>
              <b>T</b> brings the tab back
            </>
          ) : (
            <>
              <span className="mode">TERMINAL</span>
              <b>ctrl+q</b> board <span>·</span>
              <b>alt+shift+arrows</b> switch
            </>
          )}
        </div>
        <PluginBar open={p.card ? 'files' : null} hot={p.filesHot ? 'files' : undefined} counts={{ changes: 2, docker: 3 }} />
      </div>
    </div>
  );
}

// ── the agents at work ───────────────────────────────────────────────

const WORK_TIMES = [1500, 1300, 1300, 1800, 1200, 4000] as const;
const WORK: Omit<WorkspaceProps, 'frame'>[] = [
  { claude: 'working', codex: 'working', site: 'working', claudeLines: 1, codexLines: 1, bell: 0 },
  { claude: 'working', codex: 'working', site: 'working', claudeLines: 3, codexLines: 2, bell: 0 },
  { claude: 'working', codex: 'working', site: 'working', claudeLines: 5, codexLines: 4, bell: 0 },
  { claude: 'working', codex: 'waiting', site: 'done', claudeLines: 5, codexLines: 6, bell: 1 },
  { claude: 'working', codex: 'waiting', site: 'done', claudeLines: 6, codexLines: 6, bell: 1 },
  { claude: 'done', codex: 'waiting', site: 'done', claudeLines: 7, codexLines: 6, bell: 1 },
];

export function WorkingShot() {
  const ref = useRef<HTMLDivElement>(null);
  const { step, frame } = useScene(ref, WORK_TIMES, WORK.length - 1);
  return (
    <Screen
      shot={ref}
      acc={AGENT_COLORS.claude}
      label="Two projects in the sidebar, claude and codex side by side in the first, and the three running agents listed by project, with what each is doing"
    >
      <Workspace {...WORK[step]} frame={frame} />
    </Screen>
  );
}

// ── closing asks first ───────────────────────────────────────────────

// at work · mouse on × · the question · cancel chosen · tab × · gone · T · back
const CLOSE_TIMES = [1600, 900, 3200, 500, 1100, 1700, 900, 2200] as const;

export function ClosingShot() {
  const ref = useRef<HTMLDivElement>(null);
  const { step, frame } = useScene(ref, CLOSE_TIMES, 2);
  const asking = step === 2 || step === 3;
  return (
    <Screen
      shot={ref}
      acc={AGENT_COLORS.claude}
      label="The question asked before removing a project: how many terminals end, and that files are not touched. Then a closed tab is brought back with T"
    >
      <Workspace
        frame={frame}
        claude="working"
        codex="waiting"
        site="done"
        claudeLines={5}
        codexLines={6}
        bell={1}
        shellTab={step !== 5 && step !== 6}
        hot={step === 1 ? 'project' : step === 4 ? 'tab' : undefined}
        mode={asking ? 'confirm' : step === 6 ? 'menu' : 'term'}
      />
      {asking ? (
        <div className="ask">
          <b>Remove project online-store from ouija?</b>
          <p>
            Ends 3 terminals and what runs there.
            <br />
            Your files are not touched.
          </p>
          <span className="no">Remove project (y)</span>
          <span className={`yes${step === 3 ? ' press' : ''}`}>Cancel (esc)</span>
        </div>
      ) : null}
    </Screen>
  );
}

// ── looking at a file ────────────────────────────────────────────────

const ASK = 'free from $50 or only above it?';
// at work · mouse on files · the card · a line marked · mouse on send · typed · asked
const FILES_TIMES = [1500, 900, 1800, 1500, 900, 900, 3800] as const;
const MARKED: CardState = { sel: 0, mark: 7 };

export function FilesShot() {
  const ref = useRef<HTMLDivElement>(null);
  const { step, frame } = useScene(ref, FILES_TIMES, 3);
  const [typed, setTyped] = useState(0);

  useEffect(() => {
    if (step !== 6) return;
    let n = 0;
    const id = setInterval(() => {
      setTyped(++n);
      if (n >= ASK.length) clearInterval(id);
    }, 45);
    return () => clearInterval(id);
  }, [step]);

  const card = step === 2 ? { sel: 0, mark: 0 } : step === 3 || step === 4 ? { ...MARKED, hot: step === 4 } : undefined;
  const prompt = step < 5 ? '' : sendText(MARKED) + (step === 6 ? ASK.slice(0, typed) : '');

  return (
    <Screen
      shot={ref}
      acc={AGENT_COLORS.claude}
      label="A card over the terminals lists the files and shows one in colors. A line is marked, and its place is typed into claude, ready for the question"
    >
      <Workspace
        frame={frame}
        claude="idle"
        codex="working"
        site="done"
        claudeLines={7}
        codexLines={3}
        bell={0}
        shellTab={false}
        filesHot={step === 1}
        card={card}
        prompt={prompt}
      />
    </Screen>
  );
}

// ── ouija's own chat ─────────────────────────────────────────────────

const QUESTION = 'can a long reply overspend the budget?';
// typing · sent · tools · the failure · the answer · the diff
const CHAT_TIMES = [2200, 900, 1100, 1300, 1500, 5000] as const;

const DIFF: [number, '' | '+' | '-', string][] = [
  [38, '', '// Add charges a call’s usage to the budget.'],
  [39, '', 'func (b *Budget) Add(u Usage) error {'],
  [40, '-', '    b.tokens += u.InputTokens'],
  [40, '+', '    b.tokens += u.InputTokens + u.OutputTokens'],
  [41, '+', '    b.calls++'],
  [42, '', '    if b.max > 0 && b.tokens > b.max {'],
  [43, '', '        return ErrBudgetExceeded'],
  [44, '', '    }'],
  [45, '', '    return nil'],
  [46, '', '}'],
];

export function ChatShot() {
  const version = (useGitHubMeta().tag || FALLBACK_TAG).replace(/^v/, '');
  const ref = useRef<HTMLDivElement>(null);
  const { step } = useScene(ref, CHAT_TIMES, CHAT_TIMES.length - 1);
  const [typed, setTyped] = useState(0);

  useEffect(() => {
    if (step !== 0) return;
    let n = 0;
    const id = setInterval(() => {
      setTyped(++n);
      if (n >= QUESTION.length) clearInterval(id);
    }, 40);
    return () => clearInterval(id);
  }, [step]);

  return (
    <Screen
      shot={ref}
      acc="#875fff"
      label="A reply of ouija's chat with its tools, a failed test's output and the diff it applied"
    >
      <div className="chat">
        <div className="chead">
          <span className="c-violet">●</span> <b>ouija</b> <span className="c-dim">{version}</span> <i>│</i>
          <span className="c-pink">⎇ main</span> <i>│</i>
          <span>~/code/ouija</span>
          <span className="model">
            <b>claude-sonnet-5-5</b> <span className="c-dim">· anthropic</span>
          </span>
          <i>│</i>
          <span className="c-dim">ctx ▱▱▱▱▱▱ {step > 1 ? '4' : '0'}%</span>
        </div>

        <div className="clog">
          {step > 0 ? (
            <div className="you">
              <div className="c-dim">
                <b className="c-pink">You</b> · 14:02
              </div>
              <div className="bubble">{QUESTION}</div>
            </div>
          ) : null}
          {step > 1 ? (
            <div className="reply">
              <div>
                14:02 <b className="c-purple">ouija</b>
                <span className="c-dim"> · 6.1s · 9.8k→412 tok · $0.04</span>
              </div>
              <div className="c-dim">
                ◇ 3 tools <span className="t-ok">read_file</span>, <span className="t-ok">grep</span>,{' '}
                <span className="t-err">bash × 1 failed</span> &nbsp; Ctrl+T details
              </div>
              {step > 2 ? (
                <>
                  <div className="c-dim">
                    <span className="t-err">× bash</span> go test ./engine/ -run Budget <span className="t-err">exit status 1</span>
                  </div>
                  <pre className="fail">
                    {'--- FAIL: TestBudgetCountsOutput (0.00s)\n    budget_test.go:41: tokens = 1200, want 1500'}
                  </pre>
                </>
              ) : null}
              {step > 3 ? (
                <div className="say">
                  <code>Add</code> charges only <b>input</b> tokens, so a long reply can overspend. I&apos;ll count both
                  and cover it with a test.
                </div>
              ) : null}
            </div>
          ) : null}
          {step > 4 ? (
            <div className="diff">
              <div className="dh">
                <b>✎ engine/budget.go</b>
                <span>
                  <span className="t-ok">+2</span> <span className="t-err">-1</span>
                </span>
              </div>
              {DIFF.map(([n, sign, code], i) => (
                <div className={`dl${sign === '+' ? ' add' : sign === '-' ? ' del' : ''}`} key={i}>
                  <span className="c-dim">{n}</span>
                  <b>{sign}</b>
                  <span>{code}</span>
                </div>
              ))}
            </div>
          ) : null}
        </div>

        <div className="cin">
          <span className="c-pink">❯</span>{' '}
          {step === 0 && typed ? (
            <>
              {QUESTION.slice(0, typed)}
              <span className="caret" />
            </>
          ) : (
            <span className="ph">Ask about the project… (/ for commands)</span>
          )}
        </div>
        <div className="cfoot c-dim">
          <span>{step > 1 ? '2 msg   6 steps   token budget ▰▱▱▱▱▱ 4%' : '0 msg   token budget ▱▱▱▱▱▱ 0%'}</span>
          <span className="c-lav">{step > 1 ? '$0.04   10.2k tok' : '$0.00   0 tok'}</span>
        </div>
      </div>
    </Screen>
  );
}
