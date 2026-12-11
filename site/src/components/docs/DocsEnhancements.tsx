// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { useMemo, useState } from 'react';
import { INSTALL_PS1_URL, INSTALL_SH_URL, REPO_URL } from '@/lib/constants';
import type { CliShortcutRow, TocHeading } from '@/lib/docs-engine';
import { setInstallTab, useOsStore } from '@/lib/os-store';
import { PluginsGuide } from './PluginsGuide';

function InlineCopy({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);

  const onCopy = () => {
    navigator.clipboard
      .writeText(text)
      .then(() => {
        setCopied(true);
        window.setTimeout(() => setCopied(false), 1500);
      })
      .catch(() => {});
  };

  return (
    <button type="button" className="docs-copy-btn" onClick={onCopy} aria-label="Copy command">
      <svg className="ic docs-copy-ic" aria-hidden="true">
        <use href={copied ? '#i-check' : '#i-copy'} />
      </svg>
      <span>{copied ? 'Copied' : 'Copy'}</span>
    </button>
  );
}

const OPTIONAL = /^\(Optional\)\s*/;

interface TutorialStep {
  id: string;
  num: string;
  title: string;
  optional: boolean;
}

/** The numbered headings of the tutorial, so that this list is always the page's own. */
function tutorialSteps(headings: readonly TocHeading[]): TutorialStep[] {
  return headings.flatMap((h) => {
    const m = h.level === 2 ? h.text.match(/^(\d+)\.\s+(.+)$/) : null;
    if (!m) return [];
    return [{ id: h.id, num: m[1], title: m[2].replace(OPTIONAL, ''), optional: OPTIONAL.test(m[2]) }];
  });
}

function stepRange(steps: readonly TutorialStep[]): string {
  return steps.length ? `Steps ${steps[0].num}–${steps[steps.length - 1].num}` : '';
}

function TrackSteps({ steps }: { steps: readonly TutorialStep[] }) {
  return (
    <ol className="docs-track-steps">
      {steps.map((s) => (
        <li key={s.id}>
          <a href={`#${s.id}`}>
            {s.num}. {s.title}
          </a>
        </li>
      ))}
    </ol>
  );
}

export function GettingStartedTrack({ headings }: { headings: readonly TocHeading[] }) {
  const { heroOs } = useOsStore();
  const isWin = heroOs === 'win';
  const cmd = isWin
    ? `irm ${INSTALL_PS1_URL} | iex`
    : `curl -fsSL ${INSTALL_SH_URL} | sh`;
  const steps = tutorialSteps(headings);
  const core = steps.filter((s) => !s.optional);
  const optional = steps.filter((s) => s.optional);

  return (
    <section className="docs-widget docs-tracks" aria-label="Guide path">
      <div className="docs-tracks-grid">
        <div className="docs-track-panel">
          <div className="docs-track-head">
            <span className="docs-badge docs-badge--ok">Core workspace · {stepRange(core)}</span>
            <span className="docs-track-meta">No account, no API key</span>
          </div>
          <TrackSteps steps={core} />
        </div>

        <div className="docs-track-panel">
          <div className="docs-track-head">
            <span className="docs-badge">Optional harness · {stepRange(optional)}</span>
            <span className="docs-track-meta">Requires provider key or Ollama</span>
          </div>
          <TrackSteps steps={optional} />
        </div>
      </div>

      <div className="docs-code" data-lang={isWin ? 'powershell' : 'sh'}>
        <div className="docs-code-bar">
          <span className="docs-code-lang">
            quick install · {isWin ? 'PowerShell (Windows)' : 'sh (Linux & macOS)'}
          </span>
          <InlineCopy text={cmd} />
        </div>
        <pre tabIndex={0}>
          <code>{cmd}</code>
        </pre>
      </div>
    </section>
  );
}

const INSTALL_OPTIONS = [
  {
    id: 'linux' as const,
    label: 'Linux & macOS',
    lang: 'sh',
    cmd: `curl -fsSL ${INSTALL_SH_URL} | sh`,
    note: 'Installs to ~/.local/bin after checking SHA256SUMS, then asks about your PATH, the icon font and the optional chat.',
  },
  {
    id: 'win' as const,
    label: 'Windows (PowerShell)',
    lang: 'powershell',
    cmd: `irm ${INSTALL_PS1_URL} | iex`,
    note: 'Installs to %LocalAppData%\\Programs\\ouija after checking SHA256SUMS, then asks about your PATH, the icon font and the optional chat.',
  },
  {
    id: 'go' as const,
    label: 'From source (Go 1.26+)',
    lang: 'sh',
    cmd: `git clone ${REPO_URL}.git\ncd ouija\nmake install`,
    note: 'Builds both ouija and ouija-mcp into $GOBIN (or run go install ./cmd/ouija).',
  },
] as const;

export function InstallQuickSwitcher() {
  const { installTab } = useOsStore();
  const activeId = installTab === 'mac' ? 'linux' : installTab;
  const current = INSTALL_OPTIONS.find((o) => o.id === activeId) ?? INSTALL_OPTIONS[0];

  const handleKeyDown = (e: React.KeyboardEvent, idx: number) => {
    if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft') return;
    e.preventDefault();
    const nextIdx =
      e.key === 'ArrowRight'
        ? (idx + 1) % INSTALL_OPTIONS.length
        : (idx - 1 + INSTALL_OPTIONS.length) % INSTALL_OPTIONS.length;
    setInstallTab(INSTALL_OPTIONS[nextIdx].id);
  };

  return (
    <section className="docs-widget docs-install-switcher" aria-label="Quick install selector">
      <div className="docs-tabs" role="tablist" aria-label="Install method">
        {INSTALL_OPTIONS.map((opt, idx) => {
          const selected = opt.id === current.id;
          return (
            <button
              key={opt.id}
              type="button"
              role="tab"
              aria-selected={selected}
              tabIndex={selected ? 0 : -1}
              className={selected ? 'docs-tab is-active' : 'docs-tab'}
              onClick={() => setInstallTab(opt.id)}
              onKeyDown={(e) => handleKeyDown(e, idx)}
            >
              {opt.label}
            </button>
          );
        })}
      </div>

      <div className="docs-code" data-lang={current.lang}>
        <div className="docs-code-bar">
          <span className="docs-code-lang">{current.lang}</span>
          <InlineCopy text={current.cmd} />
        </div>
        <pre tabIndex={0}>
          <code>{current.cmd}</code>
        </pre>
      </div>
      <p className="docs-widget-note">{current.note}</p>
      <div className="docs-jump-pills">
        <Link href="/docs/install#updates">Updates</Link>
        <Link href="/docs/install#sharper-icons-optional">Sharper icons</Link>
        <Link href="/docs/install#build-provenance">Build provenance</Link>
        <Link href="/docs/install#uninstall">Uninstall</Link>
      </div>
    </section>
  );
}

const AGENT_STATES = [
  { glyph: '●', tone: 'muted', label: 'idle', desc: 'Quiet at prompt' },
  { glyph: '⠿', tone: 'accent', label: 'working', desc: 'Generating or running tools' },
  { glyph: '✓', tone: 'ok', label: 'done', desc: 'Finished, unread (3 rising notes)' },
  { glyph: '✗', tone: 'err', label: 'error', desc: 'Ended on error (2 falling notes)' },
  { glyph: '!', tone: 'warn', label: 'waiting', desc: 'Needs approval/input (double knock)' },
] as const;

export function WorkspaceStatesLegend() {
  return (
    <section className="docs-widget docs-states" aria-label="Agent states and navigation">
      <div className="docs-states-head">
        <strong>Sidebar &amp; notification states</strong>
        <span>
          Jump to next needing you: <kbd className="docs-kbd">a</kbd> or{' '}
          <kbd className="docs-kbd">Alt+Shift+A</kbd>
        </span>
      </div>
      <ul className="docs-states-list">
        {AGENT_STATES.map((s) => (
          <li key={s.label} className={`docs-state-row tone-${s.tone}`}>
            <span className="docs-state-glyph" aria-hidden="true">
              {s.glyph}
            </span>
            <code>{s.label}</code>
            <span>{s.desc}</span>
          </li>
        ))}
      </ul>
      <div className="docs-jump-pills">
        <Link href="/docs/workspace#add-tabs-and-splits">Splits &amp; resize</Link>
        <Link href="/docs/workspace#pin-projects-and-tabs">Pins</Link>
        <Link href="/docs/workspace#rest-tabs-in-limbo">Limbo</Link>
        <Link href="/docs/workspace#let-the-agent-say-what-it-does">Agent hooks</Link>
        <Link href="/docs/workspace#copy-text">Copy text</Link>
        <Link href="/docs/workspace#come-back-later">Session restore</Link>
        <Link href="/docs/workspace#know-the-limits">Limits</Link>
        <Link href="/docs/troubleshooting">Fix common problems</Link>
      </div>
    </section>
  );
}

export function WorkspacePluginsGuide() {
  return (
    <section className="docs-widget" aria-label="Plugins of the workspace">
      <div className="docs-widget-head">
        <strong>Plugins on the last line</strong>
        <span>Click one, or use its key</span>
      </div>
      <PluginsGuide />
    </section>
  );
}

const WHERE_FILTERS = ['All', 'Board', 'Both', 'Terminal', 'Limbo list'] as const;

export function CliShortcutsExplorer({ rows }: { rows: readonly CliShortcutRow[] }) {
  const [whereFilter, setWhereFilter] = useState<(typeof WHERE_FILTERS)[number]>('All');
  const [query, setQuery] = useState('');

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows.filter((r) => {
      if (whereFilter !== 'All' && r.where.toLowerCase() !== whereFilter.toLowerCase()) {
        return false;
      }
      if (!q) return true;
      return (
        r.where.toLowerCase().includes(q) ||
        r.key.toLowerCase().includes(q) ||
        r.mouse.toLowerCase().includes(q) ||
        r.action.toLowerCase().includes(q)
      );
    });
  }, [rows, whereFilter, query]);

  return (
    <section className="docs-widget docs-shortcuts" aria-label="Interactive shortcut filter">
      <div className="docs-shortcuts-bar">
        <div className="docs-shortcuts-title">
          <svg className="ic" aria-hidden="true">
            <use href="#i-keyboard" />
          </svg>
          <strong>Workspace key &amp; mouse cheat sheet</strong>
          <span className="docs-count">{filtered.length}</span>
        </div>
        <input
          type="search"
          className="docs-filter-input"
          placeholder="Filter keys or actions (limbo, split…)"
          aria-label="Filter shortcuts"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>

      <div className="docs-filter-pills" role="group" aria-label="Filter by mode">
        {WHERE_FILTERS.map((mode) => (
          <button
            key={mode}
            type="button"
            className={whereFilter === mode ? 'docs-pill is-active' : 'docs-pill'}
            aria-pressed={whereFilter === mode}
            onClick={() => setWhereFilter(mode)}
          >
            {mode}
          </button>
        ))}
      </div>

      <div className="docs-table-wrap docs-shortcuts-table-wrap" tabIndex={0} role="region" aria-label="Filtered shortcuts">
        <table>
          <thead>
            <tr>
              <th>Where</th>
              <th>Key</th>
              <th>Mouse</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={4} className="docs-empty-cell">
                  No shortcuts match &ldquo;{query.trim()}&rdquo;.
                </td>
              </tr>
            ) : (
              filtered.map((row, i) => (
                <tr key={`${row.where}-${row.key}-${i}`}>
                  <td>
                    <span className="docs-where-tag">{row.where}</span>
                  </td>
                  <td>{row.key ? <kbd className="docs-kbd">{row.key}</kbd> : '—'}</td>
                  <td>{row.mouse || '—'}</td>
                  <td>{row.action}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </section>
  );
}

const CONFIG_LAYERS = [
  { rank: '1', label: 'Project config', detail: '.ouija/config.json, or the file given with --config' },
  { rank: '2', label: 'Global config', detail: '~/.config/ouija/config.json, written by ouija setup' },
  { rank: '3', label: 'Built-in defaults', detail: 'what applies when neither sets it' },
] as const;

export function ConfigPrecedenceVisual() {
  return (
    <section className="docs-widget docs-precedence" aria-label="Configuration merge order">
      <div className="docs-precedence-head">
        <strong>Merge priority (highest to lowest)</strong>
        <Link href="/docs/config-schema#merge-priority">See rules ↓</Link>
      </div>
      <ol className="docs-precedence-list">
        {CONFIG_LAYERS.map((layer) => (
          <li key={layer.rank}>
            <span className="docs-rank">{layer.rank}</span>
            <strong>{layer.label}</strong>
            <code>{layer.detail}</code>
          </li>
        ))}
      </ol>
      <p className="docs-widget-note">
        Some of a project&apos;s keys apply only after <code>ouija trust</code>. For one run,{' '}
        <code>OUIJA_THEME</code> and <code>OUIJA_UPDATE</code> replace <code>theme</code> and{' '}
        <code>update</code>.
      </p>
    </section>
  );
}

/** The layers the page explains, read from its headings: "Layer 1: Filesystem sandbox". */
function defenseLayers(headings: readonly TocHeading[]) {
  return headings.flatMap((h) => {
    const m = h.text.match(/^Layer (\d+): (.+)$/);
    return m ? [{ id: h.id, num: m[1], name: m[2] }] : [];
  });
}

export function SecurityOverviewBanner({ headings }: { headings: readonly TocHeading[] }) {
  const layers = defenseLayers(headings);
  return (
    <section className="docs-widget docs-security-overview" aria-label="Security boundary summary">
      <div className="docs-boundary-grid">
        <div className="docs-boundary-box is-warn">
          <strong>
            Workspace (<code>ouija</code>) — Not sandboxed
          </strong>
          <p>
            External agents (<code>claude</code>, <code>codex</code>, <code>opencode</code>) run
            with your normal terminal permissions for files and network.
          </p>
        </div>
        <div className="docs-boundary-box is-ok">
          <strong>
            Optional harness (<code>ouija chat</code> / totems) — {layers.length} layers
          </strong>
          <p>
            Tool calls pass through filesystem confinement, protected paths, approvals, OS bash
            sandbox, and loop detection.
          </p>
        </div>
      </div>

      <ol className="docs-layers-strip">
        {layers.map((layer) => (
          <li key={layer.id}>
            <a href={`#${layer.id}`}>
              <span className="docs-rank">{layer.num}</span>
              <span>{layer.name}</span>
            </a>
          </li>
        ))}
      </ol>
    </section>
  );
}

const DOCS_CHECK_CMD =
  'go test ./internal/doccheck && cd site && npm run lint && npm run typecheck && npm run build';

export function WritingDocsGuide() {
  return (
    <section className="docs-widget docs-writing-guide" aria-label="Documentation contribution workflow">
      <ol className="docs-quick-steps">
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">1</span>
            <div>
              <strong>Edit the single source in <code>docs/*.md</code></strong>
              <span>
                Every page on this site compiles directly from <code>docs/</code> at build time.
                Add or update Markdown there and register new pages in{' '}
                <code>site/src/lib/docs-manifest.ts</code>.
              </span>
            </div>
          </div>
        </li>
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">2</span>
            <div>
              <strong>Preview locally in the web docs</strong>
              <span>
                Run <code>cd site &amp;&amp; npm run dev</code> to check typography, callouts,
                tables, code highlighting, and dark/light themes.
              </span>
            </div>
          </div>
        </li>
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">3</span>
            <div>
              <strong>Verify relative links &amp; static build</strong>
              <span>
                CI runs <code>internal/doccheck</code> on the links and anchors of the docs and of this
                site, and on CLI/config coverage, plus Next.js lint, typecheck, and export build.
              </span>
            </div>
          </div>
        </li>
      </ol>

      <div className="docs-code" data-lang="sh">
        <div className="docs-code-bar">
          <span className="docs-code-lang">verify docs &amp; site</span>
          <InlineCopy text={DOCS_CHECK_CMD} />
        </div>
        <pre tabIndex={0}>
          <code>{DOCS_CHECK_CMD}</code>
        </pre>
      </div>

      <aside className="docs-callout" data-tone="info">
        <div className="docs-callout-head">
          <svg className="ic docs-callout-ic" aria-hidden="true">
            <use href="#i-info" />
          </svg>
          <span>Authoring for upcoming i18n</span>
        </div>
        <div className="docs-callout-body">
          <p>
            Multi-language support is planned next. Keep long prose inside <code>docs/</code>{' '}
            Markdown files rather than TSX components, stick to relative <code>.md</code> links,
            and keep one reader intent per page so future translations map cleanly 1:1.
          </p>
        </div>
      </aside>
    </section>
  );
}

export function HarnessQuickFlow() {
  return (
    <section className="docs-widget docs-harness-flow" aria-label="Harness workflow">
      <div className="docs-jump-pills">
        <Link href="/docs/configure">1. Configure provider</Link>
        <Link href="/docs/chat">2. Chat TUI</Link>
        <Link href="/docs/run-totems">3. Run totems</Link>
        <Link href="/docs/integrate-mcp">4. Connect via MCP</Link>
        <Link href="/docs/totems">Why totems are Go</Link>
      </div>
    </section>
  );
}
