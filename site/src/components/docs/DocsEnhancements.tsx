// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo, useMemo, useState } from 'react';
import type { CliShortcutRow, TocHeading } from '@/lib/docs-engine';
import { RichText, useI18n, useMessages } from '@/lib/i18n';
import { PluginsGuide } from './PluginsGuide';

const InlineCopy = memo(function InlineCopy({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  const { common, docs } = useMessages();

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
    <button
      type="button"
      className="docs-copy-btn"
      onClick={onCopy}
      aria-label={docs.enhancements.copyCommandAria}
    >
      <svg className="ic docs-copy-ic" aria-hidden="true">
        <use href={copied ? '#i-check' : '#i-copy'} />
      </svg>
      <span>{copied ? common.copied : common.copy}</span>
    </button>
  );
});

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

export const GettingStartedTrack = memo(function GettingStartedTrack({
  headings,
}: {
  headings: readonly TocHeading[];
}) {
  const { messages, t } = useI18n();
  const { enhancements } = messages.docs;
  const steps = tutorialSteps(headings);
  const core = steps.filter((s) => !s.optional);
  const optional = steps.filter((s) => s.optional);

  const stepRange = (list: readonly TutorialStep[]) => {
    if (list.length === 0) return '';
    if (list.length === 1) return t('docs.enhancements.stepSingle', { num: list[0].num });
    return t('docs.enhancements.stepRange', {
      first: list[0].num,
      last: list[list.length - 1].num,
    });
  };

  return (
    <section className="docs-widget docs-tracks" aria-label={enhancements.guidePathAria}>
      <div className="docs-tracks-grid">
        <div className="docs-track-panel">
          <div className="docs-track-head">
            <span className="docs-badge docs-badge--ok">
              {t('docs.enhancements.coreWorkspaceBadge', { range: stepRange(core) })}
            </span>
            <span className="docs-track-meta">{enhancements.noAccountNoKey}</span>
          </div>
          <TrackSteps steps={core} />
        </div>

        <div className="docs-track-panel">
          <div className="docs-track-head">
            <span className="docs-badge">
              {t('docs.enhancements.optionalHarnessBadge', { range: stepRange(optional) })}
            </span>
            <span className="docs-track-meta">{enhancements.requiresKeyOrOllama}</span>
          </div>
          <TrackSteps steps={optional} />
        </div>
      </div>
    </section>
  );
});

const AGENT_STATES = [
  { glyph: '●', tone: 'muted', label: 'idle' },
  { glyph: '⠿', tone: 'accent', label: 'working' },
  { glyph: '✓', tone: 'ok', label: 'done' },
  { glyph: '✗', tone: 'err', label: 'error' },
  { glyph: '!', tone: 'warn', label: 'waiting' },
] as const;

export const WorkspaceStatesLegend = memo(function WorkspaceStatesLegend() {
  const { docs } = useMessages();
  const { enhancements } = docs;

  return (
    <section className="docs-widget docs-states" aria-label={enhancements.statesAria}>
      <div className="docs-states-head">
        <strong>{enhancements.statesHead}</strong>
        <span>
          {enhancements.statesJumpPrefix} <kbd className="docs-kbd">a</kbd> {enhancements.statesOr}{' '}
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
            <span>{enhancements.statesDesc[s.label]}</span>
          </li>
        ))}
      </ul>
      <div className="docs-jump-pills">
        <Link href="/docs/workspace#add-tabs-and-splits">{enhancements.jumpPills.splits}</Link>
        <Link href="/docs/workspace#pin-projects-and-tabs">{enhancements.jumpPills.pins}</Link>
        <Link href="/docs/workspace#rest-tabs-in-limbo">{enhancements.jumpPills.limbo}</Link>
        <Link href="/docs/workspace#let-the-agent-say-what-it-does">{enhancements.jumpPills.hooks}</Link>
        <Link href="/docs/workspace#copy-text">{enhancements.jumpPills.copy}</Link>
        <Link href="/docs/workspace#come-back-later">{enhancements.jumpPills.restore}</Link>
        <Link href="/docs/workspace#know-the-limits">{enhancements.jumpPills.limits}</Link>
        <Link href="/docs/troubleshooting">{enhancements.jumpPills.troubleshooting}</Link>
      </div>
    </section>
  );
});

export const WorkspacePluginsGuide = memo(function WorkspacePluginsGuide() {
  const { docs } = useMessages();
  const { enhancements } = docs;

  return (
    <section className="docs-widget" aria-label={enhancements.pluginsWidgetAria}>
      <div className="docs-widget-head">
        <strong>{enhancements.pluginsWidgetHead}</strong>
        <span>{enhancements.pluginsWidgetSub}</span>
      </div>
      <PluginsGuide />
    </section>
  );
});

const WHERE_FILTERS = ['All', 'Board', 'Both', 'Terminal', 'Limbo list'] as const;

export const CliShortcutsExplorer = memo(function CliShortcutsExplorer({
  rows,
}: {
  rows: readonly CliShortcutRow[];
}) {
  const { messages, t } = useI18n();
  const { enhancements } = messages.docs;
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
    <section className="docs-widget docs-shortcuts" aria-label={enhancements.shortcutsAria}>
      <div className="docs-shortcuts-bar">
        <div className="docs-shortcuts-title">
          <svg className="ic" aria-hidden="true">
            <use href="#i-keyboard" />
          </svg>
          <strong>{enhancements.shortcutsTitle}</strong>
          <span className="docs-count">{filtered.length}</span>
        </div>
        <input
          type="search"
          className="docs-filter-input"
          placeholder={enhancements.shortcutsPlaceholder}
          aria-label={enhancements.shortcutsFilterInputAria}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
      </div>

      <div className="docs-filter-pills" role="group" aria-label={enhancements.shortcutsFilterModeAria}>
        {WHERE_FILTERS.map((mode) => (
          <button
            key={mode}
            type="button"
            className={whereFilter === mode ? 'docs-pill is-active' : 'docs-pill'}
            aria-pressed={whereFilter === mode}
            onClick={() => setWhereFilter(mode)}
          >
            {enhancements.shortcutsModes[mode]}
          </button>
        ))}
      </div>

      <div
        className="docs-table-wrap docs-shortcuts-table-wrap"
        tabIndex={0}
        role="region"
        aria-label={enhancements.shortcutsTableAria}
      >
        <table>
          <thead>
            <tr>
              <th>{enhancements.shortcutsCols.where}</th>
              <th>{enhancements.shortcutsCols.key}</th>
              <th>{enhancements.shortcutsCols.mouse}</th>
              <th>{enhancements.shortcutsCols.action}</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={4} className="docs-empty-cell">
                  {t('docs.enhancements.shortcutsEmpty', { query: query.trim() })}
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
});

const CONFIG_LAYERS = [
  { rank: '1', key: 'project' },
  { rank: '2', key: 'global' },
  { rank: '3', key: 'defaults' },
] as const;

export const ConfigPrecedenceVisual = memo(function ConfigPrecedenceVisual() {
  const { docs } = useMessages();
  const { enhancements } = docs;

  return (
    <section className="docs-widget docs-precedence" aria-label={enhancements.precedenceAria}>
      <div className="docs-precedence-head">
        <strong>{enhancements.precedenceHead}</strong>
        <Link href="/docs/config-schema#merge-priority">{enhancements.precedenceLink}</Link>
      </div>
      <ol className="docs-precedence-list">
        {CONFIG_LAYERS.map((layer) => {
          const copy = enhancements.precedenceLayers[layer.key];
          return (
            <li key={layer.rank}>
              <span className="docs-rank">{layer.rank}</span>
              <strong>{copy.label}</strong>
              <code>{copy.detail}</code>
            </li>
          );
        })}
      </ol>
      <p className="docs-widget-note">
        <RichText text={enhancements.precedenceNote} />
      </p>
    </section>
  );
});

/** The layers the page explains, read from its headings: "Layer 1: Filesystem sandbox". */
function defenseLayers(headings: readonly TocHeading[]) {
  return headings.flatMap((h) => {
    const m = h.text.match(/^Layer (\d+): (.+)$/);
    return m ? [{ id: h.id, num: m[1], name: m[2] }] : [];
  });
}

export const SecurityOverviewBanner = memo(function SecurityOverviewBanner({
  headings,
}: {
  headings: readonly TocHeading[];
}) {
  const { messages, t } = useI18n();
  const { enhancements } = messages.docs;
  const layers = defenseLayers(headings);

  return (
    <section className="docs-widget docs-security-overview" aria-label={enhancements.securityAria}>
      <div className="docs-boundary-grid">
        <div className="docs-boundary-box is-warn">
          <strong>
            <RichText text={enhancements.securityWorkspaceTitle} />
          </strong>
          <p>
            <RichText text={enhancements.securityWorkspaceBody} />
          </p>
        </div>
        <div className="docs-boundary-box is-ok">
          <strong>
            <RichText
              text={t('docs.enhancements.securityHarnessTitle', { count: layers.length })}
            />
          </strong>
          <p>{enhancements.securityHarnessBody}</p>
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
});

const DOCS_CHECK_CMD =
  'go test ./internal/doccheck && cd site && npm run i18n:check && npm run lint && npm run typecheck && npm run build';

export const WritingDocsGuide = memo(function WritingDocsGuide() {
  const { docs } = useMessages();
  const { enhancements } = docs;

  return (
    <section className="docs-widget docs-writing-guide" aria-label={enhancements.writingAria}>
      <ol className="docs-quick-steps">
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">1</span>
            <div>
              <strong>
                <RichText text={enhancements.writingSteps.edit.title} />
              </strong>
              <span>
                <RichText text={enhancements.writingSteps.edit.text} />
              </span>
            </div>
          </div>
        </li>
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">2</span>
            <div>
              <strong>{enhancements.writingSteps.preview.title}</strong>
              <span>
                <RichText text={enhancements.writingSteps.preview.text} />
              </span>
            </div>
          </div>
        </li>
        <li>
          <div className="docs-step-row">
            <span className="docs-rank">3</span>
            <div>
              <strong>{enhancements.writingSteps.verify.title}</strong>
              <span>
                <RichText text={enhancements.writingSteps.verify.text} />
              </span>
            </div>
          </div>
        </li>
      </ol>

      <div className="docs-code" data-lang="sh">
        <div className="docs-code-bar">
          <span className="docs-code-lang">{enhancements.writingCodeLabel}</span>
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
          <span>{enhancements.writingCalloutTitle}</span>
        </div>
        <div className="docs-callout-body">
          <p>
            <RichText text={enhancements.writingCalloutBody} />
          </p>
        </div>
      </aside>
    </section>
  );
});

export const HarnessQuickFlow = memo(function HarnessQuickFlow() {
  const { docs } = useMessages();
  const { enhancements } = docs;

  return (
    <section className="docs-widget docs-harness-flow" aria-label={enhancements.harnessFlowAria}>
      <div className="docs-jump-pills">
        <Link href="/docs/configure">{enhancements.harnessFlow.configure}</Link>
        <Link href="/docs/chat">{enhancements.harnessFlow.chat}</Link>
        <Link href="/docs/run-totems">{enhancements.harnessFlow.totems}</Link>
        <Link href="/docs/integrate-mcp">{enhancements.harnessFlow.mcp}</Link>
        <Link href="/docs/totems">{enhancements.harnessFlow.whyGo}</Link>
      </div>
    </section>
  );
});
