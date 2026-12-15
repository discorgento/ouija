// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, type CSSProperties, type ReactNode } from 'react';
import type { AgentStatus, DemoTab, TabKind, TermLine } from './types';

export const AGENT_COLORS: Record<string, string> = {
  claude: '#ee9a6c',
  opencode: '#7c9cff',
  codex: '#8fd694',
  zsh: '#af87ff',
};

const FRAMES = '⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏';

export function AgentDot({ name, st, frame }: { name: string; st?: AgentStatus | null; frame: number }) {
  const color = AGENT_COLORS[name] || AGENT_COLORS.zsh;
  if (st === 'waiting') return <span className="c-warn b">!</span>;
  return <span style={{ color }}>{st === 'working' ? FRAMES[frame % FRAMES.length] : st === 'done' ? '✓' : '●'}</span>;
}

export function StatusWord({ st }: { st: AgentStatus }) {
  if (st === 'working') return <span className="c-claude">working</span>;
  if (st === 'waiting') return <span className="c-warn b">waiting</span>;
  if (st === 'done') return <span className="c-ok">done</span>;
  return <span className="idle">idle</span>;
}

export function renderLines(lines: TermLine[]) {
  return lines.map((parts, idx) => (
    <div className="l" key={idx}>
      {parts.map((part, pIdx) =>
        part.cls ? (
          <span className={part.cls} key={pIdx}>
            {part.text}
          </span>
        ) : (
          <span key={pIdx}>{part.text}</span>
        ),
      )}
    </div>
  ));
}

function ClaudeMascot() {
  return (
    <svg viewBox="0 0 17 10" width={68} height={40} shapeRendering="crispEdges" fill="#d97757">
      <rect x="2" y="0" width="13" height="6" />
      <rect x="0" y="2" width="2" height="2" />
      <rect x="15" y="2" width="2" height="2" />
      <rect x="3" y="6" width="2" height="3" />
      <rect x="6" y="6" width="2" height="3" />
      <rect x="9" y="6" width="2" height="3" />
      <rect x="12" y="6" width="2" height="3" />
      <rect x="4" y="2" width="2" height="2" fill="#2a1a2e" />
      <rect x="11" y="2" width="2" height="2" fill="#2a1a2e" />
    </svg>
  );
}

function ShellHeaderLine() {
  return (
    <div className="l">
      <span className="pk">you@laptop</span> <span className="pb">~/projects/ouija</span>{' '}
      <span className="c-dim">⎇ feat/workspace-agent…</span>
    </div>
  );
}

/** A line of the status of claude: how much of something is used. */
function Meter({ name, used, tone, children }: { name: string; used: number; tone?: string; children: ReactNode }) {
  return (
    <div className="l meter">
      <span>{name}</span>
      <i className={tone} style={{ '--used': `${used}%` } as CSSProperties} />
      <span className={tone === 'lav' ? 'c-lav' : 'c-ok'}>{used}%</span>
      <span>{children}</span>
    </div>
  );
}

function ClaudeSplash() {
  return (
    <div className="splash">
      <ClaudeMascot />
      <div>
        <b>Claude Code</b> <span className="c-dim">v2.1.334</span>
        <br />
        <span className="c-dim">
          Opus 5.5 · Claude Max
          <br />
          ~/projects/ouija
        </span>
      </div>
    </div>
  );
}

function CodexSplash() {
  return (
    <div className="splash">
      <span style={{ font: '700 34px var(--mono)', color: '#8fd694', padding: '0 14px 0 6px' }}>&gt;_</span>
      <div>
        <b>OpenAI Codex</b>
        <br />
        <span className="c-dim">~/projects/ouija</span>
      </div>
    </div>
  );
}

function OpenCodeSplash({ query, showCaret }: { query: string; showCaret: boolean }) {
  return (
    <div className="ocwrap">
      <div className="octabs">
        <span>‹2</span>
        <span>Greeting</span>
        <span>Refactor cart</span>
        <span className="on">• Fix tests</span>
        <span>Release notes</span>
        <span className="new">+ New session</span>
      </div>
      <div className="out" id="out">
        <div className="ocbox">
          <div className="ocw">
            open<b>code</b>
          </div>
          <div className="ocin">
            {query ? (
              <span id="ocq">
                {query}
                {showCaret ? <span className="caret" /> : null}
              </span>
            ) : (
              <span id="ocq" className="c-dim">
                Ask anything… &quot;What is the tech stack of this project?&quot;
              </span>
            )}
            <small>
              <i>Code-Generator</i> · <b>Big Pickle</b> Default / OpenCode
            </small>
          </div>
          <div className="ocpath">
            <span>…/workspace-agent-reopen-and-p…</span>
            <span className="r">
              <b>shift+tab</b> agents &nbsp; <b>ctrl+p</b> commands
            </span>
          </div>
        </div>
      </div>
      <div className="ocfoot">
        <span>
          <span className="c-err">⊙</span> 1 MCP failed /mcps
        </span>
        <span>
          <span className="c-err">⊙</span> 1 plugin failed
        </span>
        <span className="r">2.4.3</span>
      </div>
    </div>
  );
}

interface PaneBodyProps {
  tab: DemoTab;
  showPromptCaret: boolean;
  placeholder?: string;
}

export const TerminalPaneBody = memo(function TerminalPaneBody({
  tab,
  showPromptCaret,
  placeholder = 'Try "write a test for server.go"',
}: PaneBodyProps) {
  const visibleLines = tab.lines.slice(-13);
  const typingOrInteractive = Boolean(tab.input) || showPromptCaret;
  const caret = tab.st === 'working' || !typingOrInteractive ? null : <span className="caret" />;

  if (tab.kind === 'zsh') {
    return (
      <div className="pbody" id="pbody">
        <div className="out sh" id="out">
          <ShellHeaderLine />
          {renderLines(visibleLines)}
          {typingOrInteractive ? (
            <div className="l">
              <span className="pg">➜&nbsp;</span>
              <span>{tab.input}</span>
              {caret}
            </div>
          ) : null}
        </div>
      </div>
    );
  }

  if (tab.kind === 'opencode') {
    if (!tab.lines.length) {
      return (
        <div className="pbody oc" id="pbody">
          <OpenCodeSplash query={tab.input} showCaret={typingOrInteractive && tab.st !== 'working'} />
        </div>
      );
    }
    return (
      <div className="pbody" id="pbody">
        <div className="out" id="out">
          {renderLines(visibleLines)}
          {showPromptCaret ? (
            <div className="l c-dim">
              ❯ {tab.input}
              {caret}
            </div>
          ) : null}
        </div>
      </div>
    );
  }

  const kind: TabKind = tab.kind;
  const pathFooter = (
    <div className="l">
      <span className="pk2">you@laptop</span> <span className="pb2">~/projects/ouija</span>{' '}
      <span className="c-dim">⎇ feat/workspace-agent-reo…</span>
    </div>
  );

  return (
    <div className="pbody" id="pbody">
      <div className="out" id="out">
        {visibleLines.length ? renderLines(visibleLines) : kind === 'codex' ? <CodexSplash /> : <ClaudeSplash />}
      </div>
      <div className="rule" />
      <div className="inp" id="inp">
        <span className="g">❯</span>
        {tab.input ? (
          <span id="inptxt">
            {tab.input}
            {caret}
          </span>
        ) : (
          <span id="inptxt" className="c-dim">
            {placeholder}
          </span>
        )}
      </div>
      <div className="rule" />
      {kind === 'codex' ? (
        <div className="foot">{pathFooter}</div>
      ) : (
        <div className="foot">
          <div className="l">
            <span className="c-lav">◆</span> <span className="c-txt">Opus 5.5</span> high&nbsp; <span className="c-lav">ouija</span>&nbsp; ⎇
            feat/workspace-agent-reo…
          </div>
          <Meter name="context" used={39} tone="lav">
            cache <span className="c-ok">59m</span>
          </Meter>
          <Meter name="5 hours" used={4}>
            renews in 4h55m
          </Meter>
          <Meter name="week" used={45}>
            renews in 4d10h
          </Meter>
          <div className="l">
            <span className="au">⏵⏵ auto mode on</span> (shift+tab to cycle) · ← for agents
          </div>
        </div>
      )}
    </div>
  );
});
