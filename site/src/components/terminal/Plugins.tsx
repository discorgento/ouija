// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The last line of the workspace and what its buttons open, as ouija draws them:
// changes, docker, the notes of liber and the box that turns plugins on or off.
// The card of files has its own file.

import { type ReactNode, useState } from 'react';
import { Code, Keys } from './Code';
import { Icon, type IconName } from './Icons';

export type PluginKey = 'plugins' | 'files' | 'changes' | 'docker' | 'liber';

interface PluginInfo {
  key: PluginKey;
  icon: IconName;
  hint: string;
  help?: string; // in the box of plugins
  chord: string;
}

const PLUGINS: readonly PluginInfo[] = [
  { key: 'plugins', icon: 'gear', hint: 'Turn plugins on or off', chord: 'alt+shift+w' },
  { key: 'files', icon: 'folder', hint: 'Peek at a file', chord: 'alt+shift+e' },
  { key: 'changes', icon: 'git', hint: 'Review and commit', help: 'Review and commit changes', chord: 'alt+shift+g' },
  { key: 'docker', icon: 'box', hint: 'Containers and their logs', help: 'Containers of Docker', chord: 'alt+shift+d' },
  { key: 'liber', icon: 'book', hint: 'Notes of this tab', help: 'Notes of this tab, only for you; kept when turned off', chord: 'alt+shift+l' },
];

interface BarProps {
  lead?: ReactNode; // the button of a folded sidebar
  open?: PluginKey | null;
  hot?: PluginKey;
  off?: readonly PluginKey[];
  counts?: Partial<Record<PluginKey, number>>;
  empty?: boolean; // no project: the line is not there, as in the app
  onPick?: (key: PluginKey) => void;
}

export function PluginBar({ lead, open, hot, off = [], counts = {}, empty, onPick }: BarProps) {
  if (empty) return null;
  return (
    <div className="plugbar">
      {lead}
      {PLUGINS.filter((p) => !off.includes(p.key)).map((p) => (
        <button
          type="button"
          key={p.key}
          className={hot === p.key ? 'hot' : undefined}
          aria-expanded={open === p.key}
          onClick={() => onPick?.(p.key)}
        >
          <span className="hint">
            {p.hint} <i>· {p.chord}</i>
          </span>
          <Icon name={p.icon} /> {p.key} {counts[p.key] || null}
        </button>
      ))}
      <span className="credit">
        <Icon name="heart" /> by discorgento<span className="cur">_</span>
      </span>
    </div>
  );
}

// ── changes ──────────────────────────────────────────────────────────

type DiffLine = readonly [sign: '' | '+' | '-', code: string];

interface Changed {
  name: string;
  dir: string;
  kind: 'M' | 'A';
  plain?: boolean;
  diff: readonly DiffLine[];
}

const CHANGED: readonly Changed[] = [
  {
    name: 'total.ts',
    dir: 'src/cart',
    kind: 'M',
    diff: [
      ['', "import { Item } from './item'"],
      ['', ''],
      ['+', 'const FREE_SHIPPING = 50'],
      ['+', ''],
      ['', 'export function total(items: Item[]) {'],
      ['', '  const sum = items.reduce(add, 0)'],
      ['-', '  return sum + 5'],
      ['+', '  const fee = sum > FREE_SHIPPING ? 0 : 5'],
      ['+', '  return sum + fee'],
      ['', '}'],
    ],
  },
  {
    name: 'total.test.ts',
    dir: 'tests',
    kind: 'M',
    diff: [
      ['', "test('adds the shipping', () => {"],
      ['', '  expect(total([item(10)])).toBe(15)'],
      ['', '})'],
      ['+', ''],
      ['+', "test('ships for free over $50', () => {"],
      ['+', '  expect(total([item(60)])).toBe(60)'],
      ['+', '})'],
    ],
  },
  {
    name: 'shipping.md',
    dir: 'docs',
    kind: 'A',
    plain: true,
    diff: [
      ['+', '# Shipping'],
      ['+', ''],
      ['+', 'Orders over $50 ship for free.'],
    ],
  },
];

const MESSAGE = 'feat: free shipping over $50';

/** A commit: where its dot is, the lines that pass beside it, and its badge. */
interface Commit {
  graph: 'one' | 'fork' | 'side' | 'both' | 'join';
  badge?: string;
  text: string;
  age: string;
}

const HISTORY: readonly Commit[] = [
  { graph: 'one', text: 'docs: describe the cart', age: '3h' },
  { graph: 'fork', badge: 'main', text: 'merge feat/checkout', age: '2d' },
  { graph: 'side', text: 'feat: checkout page', age: '4d' },
  { graph: 'both', text: 'test: cover the cart total', age: '3d' },
  { graph: 'join', text: 'feat: cart total', age: '6d' },
  { graph: 'one', text: 'chore: first commit', age: '9d' },
];

const LINES: Record<Commit['graph'], string> = {
  one: '',
  fork: 'M5 10h5a4 4 0 0 1 4 4v6',
  side: 'M14 0v20',
  both: 'M14 0v20',
  join: 'M14 0v6a4 4 0 0 1-4 4H5',
};

function Graph({ graph, unsent }: { graph: Commit['graph']; unsent?: boolean }) {
  return (
    <svg className="ggraph" viewBox="0 0 20 20" aria-hidden="true">
      {graph === 'side' ? <path d="M5 0v20" stroke="#5fafff" /> : null}
      <path d={LINES[graph]} stroke="#d787ff" />
      <circle
        cx={graph === 'side' ? 14 : 5}
        cy="10"
        r="3.5"
        fill={unsent ? 'none' : graph === 'side' ? '#d787ff' : '#5fafff'}
        stroke={graph === 'side' ? '#d787ff' : '#5fafff'}
      />
    </svg>
  );
}

function Box({ on }: { on: boolean }) {
  return <span className={`tick${on ? ' on' : ''}`}>{on ? '✓' : ''}</span>;
}

export interface GitState {
  sel: string; // the file whose diff shows
  marked: string[];
  done: string[]; // the files committed
  commits: number; // not sent yet
  hot?: boolean; // the button is under the mouse
}

export const FRESH_GIT: GitState = { sel: CHANGED[0].name, marked: [], done: [], commits: 0 };

/** What the button counts. */
export const changedCount = (git: GitState) => CHANGED.length - git.done.length;

export function commit(git: GitState): GitState {
  if (!git.marked.length) return git;
  const done = [...git.done, ...git.marked];
  const next = CHANGED.find((f) => !done.includes(f.name));
  return { sel: next?.name ?? '', marked: [], done, commits: git.commits + 1 };
}

interface CardProps<T> {
  onChange: (next: T) => void;
  onClose: () => void;
}

export function ChangesCard({ git, onChange, onClose }: CardProps<GitState> & { git: GitState }) {
  const files = CHANGED.filter((f) => !git.done.includes(f.name));
  const shown = files.find((f) => f.name === git.sel);
  const n = git.marked.length;
  const log: Commit[] = [
    ...Array.from({ length: git.commits }, (): Commit => ({ graph: 'one', text: MESSAGE, age: 'now' })),
    ...HISTORY,
  ];
  const toggle = (name: string) =>
    onChange({
      ...git,
      sel: name,
      marked: git.marked.includes(name) ? git.marked.filter((m) => m !== name) : [...git.marked, name],
    });
  // the numbers are those of the file as it is now; what left it has its old one
  const numbers = shown?.diff.reduce<number[]>((all, [sign], i) => {
    const before = shown.diff.slice(0, i).filter(([s]) => s !== '-').length;
    return [...all, sign === '-' ? before - 1 : before + 1];
  }, []);

  return (
    <div className="peekcard gitcard">
      <div className="ph">
        <b className="c-lav">
          <Icon name="git" /> Changes
        </b>
        <span className="pbranch">
          <span className="c-mut">
            <Icon name="branch" />
          </span>{' '}
          <b>feat/free-shipping</b> <span className="c-mut">▾</span>
        </span>
        <span className="sp" />
        <span className="pbtn">↓ pull</span>
        <button type="button" className="pbtn main" onClick={() => onChange({ ...git, commits: 0 })}>
          ↑ {git.commits ? `push ${git.commits}` : 'publish'}
        </button>
        <button type="button" className="pclose" aria-label="Close the changes" onClick={onClose}>
          <Icon name="close" />
        </button>
      </div>
      <div className="pcols">
        <div className="plist">
          <div className="phead rule2">CHANGES&nbsp; {files.length}</div>
          {files.map((f) => (
            <div className={`prowb${f.name === git.sel ? ' on' : ''}`} key={f.name}>
              <button type="button" aria-label={`Mark ${f.name}`} aria-pressed={git.marked.includes(f.name)} onClick={() => toggle(f.name)}>
                <Box on={git.marked.includes(f.name)} />
              </button>
              <button type="button" className="pfile" onClick={() => onChange({ ...git, sel: f.name })}>
                <span>{f.name}</span>
                <span className="c-mut pdir">{f.dir}</span>
                <b className={f.kind === 'A' ? 'c-grn' : 'c-warn'}>{f.kind}</b>
              </button>
            </div>
          ))}
          {files.length ? null : <div className="c-mut gnone">Nothing to commit.</div>}
          <div className="phead rule2">HISTORY&nbsp; {log.length}</div>
          {log.map((c, i) => (
            <div className="glog" key={`${log.length}-${i}`}>
              <Graph graph={c.graph} unsent={i < git.commits} />
              {c.badge ? <span className="gbadge">{c.badge}</span> : null}
              <span className="gtext">{c.text}</span>
              <span className="c-mut">{c.age}</span>
            </div>
          ))}
          <div className="gfoot">
            <div className="gmsg">{n ? MESSAGE : <span className="c-mut">commit message</span>}</div>
            <button type="button" className={`pbtn gcommit${n ? ' main' : ''}${git.hot ? ' hot' : ''}`} onClick={() => onChange(commit(git))}>
              {n ? `✓ Commit ${n} ${n === 1 ? 'file' : 'files'}` : 'Mark something to commit'}
            </button>
          </div>
        </div>
        <div className="pview">
          {shown ? (
            <>
              <div className="ptitle">
                <span className="pname">
                  <span className="c-mut">{shown.dir}/</span>
                  <b>{shown.name}</b>
                </span>
                <span className="pbtn main">→ send to agent</span>
                <span className="pbtn">discard</span>
              </div>
              <div className="ghunk rule2">
                <Box on={git.marked.includes(shown.name)} /> lines 1-{shown.diff.filter(([s]) => s !== '-').length}
              </div>
              <div className="gdiff">
                {shown.diff.map(([sign, code], i) => (
                  <div className={sign === '+' ? 'add' : sign === '-' ? 'del' : undefined} key={i}>
                    <i>{numbers?.[i]}</i>
                    <b>{sign === '-' ? '−' : sign}</b>
                    <Code text={code} plain={shown.plain} />
                  </div>
                ))}
              </div>
            </>
          ) : (
            <div className="c-mut gnone">All committed.</div>
          )}
        </div>
      </div>
      <div className="pfoot">
        <Keys
          keys={[
            ['↑↓', 'choose'],
            ['→', 'diff'],
            ['space', 'mark'],
            ['a', 'all'],
            ['c', 'message'],
            ['d', 'discard'],
            ['esc', 'close'],
          ]}
        />
      </div>
    </div>
  );
}

// ── docker ───────────────────────────────────────────────────────────

interface Container {
  name: string;
  group: string;
  image: string;
  port?: string;
  healthy?: boolean;
  logs: readonly string[];
}

const CONTAINERS: readonly Container[] = [
  {
    name: 'api',
    group: 'online-store',
    image: 'online-store-api',
    port: ':8080',
    healthy: true,
    logs: [
      'listening on :8080',
      'GET /cart 200 12ms',
      'POST /checkout 201 48ms',
      'warn: slow query on orders 310ms',
      'GET /cart 200 9ms',
      'GET /products 200 14ms',
      'error: card declined for order 1042',
      'POST /checkout 402 51ms',
      'GET /cart 200 8ms',
    ],
  },
  {
    name: 'db',
    group: 'online-store',
    image: 'postgres:18',
    port: ':5432',
    logs: [
      'database system was shut down at 09:12',
      'database system is ready to accept connections',
      'checkpoint starting: time',
      'checkpoint complete: wrote 42 buffers',
    ],
  },
  {
    name: 'web',
    group: 'online-store',
    image: 'online-store-web',
    port: ':3000',
    logs: ['ready on http://localhost:3000', 'compiled /cart in 214ms', 'GET /cart 200 in 31ms'],
  },
  { name: 'mailpit', group: 'others', image: 'axllent/mailpit', logs: ['accessible via http://localhost:8025'] },
];

export interface DockerState {
  sel: string;
  down: string[]; // those stopped
  open: string[]; // the groups unfolded
  ask?: boolean; // stopping asks first
  said?: string;
}

export const FRESH_DOCKER: DockerState = { sel: 'api', down: ['mailpit'], open: ['online-store'] };

/** What the button counts. */
export const runningCount = (d: DockerState) => CONTAINERS.length - d.down.length;

const tone = (line: string) => (line.startsWith('warn') ? 'c-warn' : line.startsWith('error') ? 'c-red' : undefined);

export function DockerCard({ docker, onChange, onClose }: CardProps<DockerState> & { docker: DockerState }) {
  const one = CONTAINERS.find((c) => c.name === docker.sel) ?? CONTAINERS[0];
  const down = docker.down.includes(one.name);
  const rest = { sel: one.name, open: docker.open };
  const without = docker.down.filter((d) => d !== one.name);
  return (
    <div className="peekcard dockcard">
      <div className="ph">
        <b className="c-lav">
          <Icon name="box" /> Docker
        </b>
        <span className="c-grn">● {runningCount(docker)} running</span>
        {docker.down.length ? <span className="c-mut">○ {docker.down.length} stopped</span> : null}
        <button type="button" className="pclose" aria-label="Close docker" onClick={onClose}>
          <Icon name="close" />
        </button>
      </div>
      <div className="pcols">
        <div className="plist">
          {['online-store', 'others'].map((g) => {
            const all = CONTAINERS.filter((c) => c.group === g);
            const up = all.filter((c) => !docker.down.includes(c.name)).length;
            const open = docker.open.includes(g);
            return (
              <div key={g}>
                <button
                  type="button"
                  className="prowb"
                  aria-expanded={open}
                  onClick={() => onChange({ ...docker, open: open ? docker.open.filter((o) => o !== g) : [...docker.open, g] })}
                >
                  <span className="c-lav">{open ? '▾' : '▸'}</span>
                  <b className={up ? undefined : 'c-mut'}>{g}</b>
                  <span className={`pend ${up ? 'c-grn' : 'c-mut'}`}>
                    {up}/{all.length}
                  </span>
                </button>
                {open
                  ? all.map((c) => {
                      const off = docker.down.includes(c.name);
                      return (
                        <button
                          type="button"
                          key={c.name}
                          className={`prowb dcont${c.name === one.name ? ' on' : ''}`}
                          onClick={() => onChange({ sel: c.name, down: docker.down, open: docker.open })}
                        >
                          <span className={off ? 'c-mut' : 'c-grn'}>{off ? '○' : '●'}</span>
                          <span>{c.name}</span>
                          <span className="pend c-lav">{off ? null : c.port}</span>
                          <span className="c-mut dage">{off ? '3d' : '2h'}</span>
                        </button>
                      );
                    })
                  : null}
              </div>
            );
          })}
        </div>
        <div className="pview">
          <div className="ptitle">
            <b className="pname">{one.name}</b>
            <span className="pbtn main">↵ logs</span>
            <span className="pbtn">&gt;_ shell</span>
            <button type="button" className="pbtn" onClick={() => onChange({ ...rest, down: without, said: `Restarted ${one.name}.` })}>
              ↻ restart
            </button>
            <button
              type="button"
              className="pbtn"
              onClick={() => onChange(down ? { ...rest, down: without, said: `Started ${one.name}.` } : { ...rest, down: docker.down, ask: true })}
            >
              {down ? '▶ start' : '■ stop'}
            </button>
          </div>
          <div className="dlogs">
            <div>
              <span className={down ? 'c-mut' : 'c-grn'}>{down ? '○ stopped' : one.healthy ? '● healthy · up 2h' : '● up 2h'}</span>
              {down ? null : <span className="c-lav"> &nbsp;{one.port}</span>}
              <span className="c-mut"> &nbsp;{one.image}</span>
            </div>
            <div className="phead rule2">LOGS</div>
            {one.logs.map((l) => (
              <div className={tone(l)} key={l}>
                {l}
              </div>
            ))}
          </div>
        </div>
      </div>
      <div className="pfoot">
        {docker.ask ? (
          <>
            <b className="c-warn">Stop {one.name}?</b>
            <button type="button" onClick={() => onChange({ ...rest, down: [...docker.down, one.name], said: `Stopped ${one.name}.` })}>
              <b>y</b> yes
            </button>
            <button type="button" onClick={() => onChange({ ...rest, down: docker.down })}>
              <b>esc</b> no
            </button>
          </>
        ) : docker.said ? (
          <span className="c-grn">{docker.said}</span>
        ) : (
          <Keys
            keys={[
              ['↑↓', 'choose'],
              ['enter', 'logs'],
              ['s', 'shell'],
              ['r', 'restart'],
              ['space', 'start/stop'],
              ['esc', 'close'],
            ]}
          />
        )}
      </div>
    </div>
  );
}

// ── liber ────────────────────────────────────────────────────────────

export function LiberCard({ tab, note, onChange, onClose }: CardProps<string> & { tab: string; note: string }) {
  return (
    <div
      className="libercard"
      onKeyDown={(e) => {
        if (e.key === 'Escape') onClose();
      }}
    >
      <b className="c-lav">liber · {tab}</b>
      <textarea
        autoFocus
        value={note}
        aria-label="Notes of this tab"
        spellCheck={false}
        onChange={(e) => onChange(e.target.value)}
      />
      <div className="c-mut">
        drag to copy ·{' '}
        <button type="button" onClick={onClose}>
          esc close
        </button>{' '}
        · kept with tab
      </div>
    </div>
  );
}

// ── plugins on or off ────────────────────────────────────────────────

interface PluginsProps {
  off: readonly PluginKey[];
  onToggle: (key: PluginKey) => void;
  onClose: () => void;
}

export function PluginsCard({ off, onToggle, onClose }: PluginsProps) {
  const [sel, setSel] = useState<PluginKey>('files');
  const all = PLUGINS.filter((p) => p.key !== 'plugins');
  return (
    <div className="peekcard plugcard">
      <div className="ph">
        <b>
          <span className="c-lav">
            <Icon name="gear" />
          </span>{' '}
          Plugins
        </b>
        <button type="button" className="pclose" aria-label="Close plugins" onClick={onClose}>
          <Icon name="close" />
        </button>
      </div>
      <p>Turn off the ones you do not use. A plugin that is off has no button and no keys, and runs nothing.</p>
      {all.map((p) => {
        const on = !off.includes(p.key);
        return (
          <button
            type="button"
            className={`plugrow${sel === p.key ? ' on' : ''}`}
            role="switch"
            aria-checked={on}
            key={p.key}
            onClick={() => {
              setSel(p.key);
              onToggle(p.key);
            }}
          >
            <Box on={on} />
            <span>
              <Icon name={p.icon} /> <b>{p.key}</b>
              <small>{p.help ?? p.hint}</small>
            </span>
            <span className="c-mut pend">{p.chord.replace(/(^|\+)[a-z]/g, (c) => c.toUpperCase())}</span>
            <b className={on ? 'c-grn' : 'c-mut'}>{on ? 'on' : 'off'}</b>
          </button>
        );
      })}
      <div className="pfoot">
        <Keys
          keys={[
            ['↑↓', 'choose'],
            ['space', 'turn on or off'],
            ['a', 'all'],
            ['esc', 'close'],
          ]}
        />
        <span className="pend c-mut">
          {all.length - off.length} of {all.length} on
        </span>
      </div>
    </div>
  );
}
