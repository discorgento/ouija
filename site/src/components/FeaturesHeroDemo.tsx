// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useState } from 'react';

type DemoId = 'workspace' | 'alerts' | 'safety' | 'files' | 'settings' | 'chat';

const TABS: { id: DemoId; label: string; hint: string }[] = [
  { id: 'workspace', label: 'Workspace', hint: 'Split the board' },
  { id: 'alerts', label: 'Alerts', hint: 'See who needs you' },
  { id: 'safety', label: 'Safety', hint: 'Rest a tab, free memory' },
  { id: 'files', label: 'Files', hint: 'Send the exact line' },
  { id: 'settings', label: 'Plugins', hint: 'Turn plugins on/off' },
  { id: 'chat', label: 'Chat', hint: 'Review before apply' },
];

export function FeaturesHeroDemo() {
  const [active, setActive] = useState<DemoId>('workspace');
  const [auto, setAuto] = useState(true);

  useEffect(() => {
    if (!auto) return;
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduce) return;
    const id = window.setInterval(() => {
      setActive((cur) => {
        const i = TABS.findIndex((t) => t.id === cur);
        return TABS[(i + 1) % TABS.length].id;
      });
    }, 2600);
    return () => window.clearInterval(id);
  }, [auto]);

  const pick = (id: DemoId) => {
    setAuto(false);
    setActive(id);
  };

  return (
    <div className="fdemo rv" style={{ '--d': '260ms' } as React.CSSProperties} aria-label="Interactive feature preview">
      <div className="fdemo-head">
        <div className="fdemo-tabs" role="tablist" aria-label="Feature preview">
          {TABS.map((tab) => (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={active === tab.id}
              aria-controls={`fdemo-panel-${tab.id}`}
              id={`fdemo-tab-${tab.id}`}
              className={active === tab.id ? 'on' : ''}
              onClick={() => pick(tab.id)}
              onMouseEnter={() => pick(tab.id)}
              onFocus={() => pick(tab.id)}
            >
              {tab.label}
            </button>
          ))}
        </div>
        <button
          type="button"
          className={`fdemo-auto ${auto ? 'on' : ''}`}
          onClick={() => setAuto((v) => !v)}
          aria-pressed={auto}
          aria-label={auto ? 'Pause auto preview' : 'Play auto preview'}
          title={auto ? 'Pause auto preview' : 'Play auto preview'}
        >
          <span className="fdemo-auto-dot" aria-hidden="true" />
          {auto ? 'auto' : 'paused'}
        </button>
      </div>

      <div className="fdemo-screen">
        <div className="fdemo-bar">
          <span className="fdemo-dots" aria-hidden="true">
            <i />
            <i />
            <i />
          </span>
          <span className="fdemo-title">{TABS.find((t) => t.id === active)?.hint}</span>
        </div>

        <div className="fdemo-panels">
          <div className={`fdemo-body${active !== 'workspace' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-workspace" aria-labelledby="fdemo-tab-workspace" inert={active !== 'workspace'}>
            <WorkspaceDemo />
          </div>
          <div className={`fdemo-body${active !== 'alerts' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-alerts" aria-labelledby="fdemo-tab-alerts" inert={active !== 'alerts'}>
            <AlertsDemo />
          </div>
          <div className={`fdemo-body${active !== 'safety' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-safety" aria-labelledby="fdemo-tab-safety" inert={active !== 'safety'}>
            <SafetyDemo />
          </div>
          <div className={`fdemo-body${active !== 'files' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-files" aria-labelledby="fdemo-tab-files" inert={active !== 'files'}>
            <FilesDemo />
          </div>
          <div className={`fdemo-body${active !== 'settings' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-settings" aria-labelledby="fdemo-tab-settings" inert={active !== 'settings'}>
            <SettingsDemo />
          </div>
          <div className={`fdemo-body${active !== 'chat' ? ' off' : ''}`} role="tabpanel" id="fdemo-panel-chat" aria-labelledby="fdemo-tab-chat" inert={active !== 'chat'}>
            <ChatDemo />
          </div>
        </div>
      </div>

      <p className="fdemo-caption">
        <span className="fdemo-caption-key">hover / click</span> a chapter to preview it
      </p>
    </div>
  );
}

function WorkspaceDemo() {
  const [pane, setPane] = useState(0);
  const panes = ['claude', 'codex', 'gemini', 'opencode'];
  return (
    <div className="fdemo-workspace">
      <div className="fdemo-split">
        {panes.map((name, i) => (
          <button
            key={name}
            type="button"
            className={`fdemo-pane ${pane === i ? 'on' : ''}`}
            onClick={() => setPane(i)}
            aria-label={`Select ${name} pane`}
            aria-pressed={pane === i}
          >
            <span className="fdemo-pane-name">{name}</span>
            <span className="fdemo-pane-state">{pane === i ? 'focused' : 'running'}</span>
            {pane === i && <span className="fdemo-caret" aria-hidden="true" />}
          </button>
        ))}
      </div>
      <div className="fdemo-note">4 agents, one tab. Click a pane.</div>
    </div>
  );
}

function AlertsDemo() {
  const [selected, setSelected] = useState('codex');
  const agents = [
    { name: 'claude', state: 'working', tone: 'ok' },
    { name: 'codex', state: 'needs you', tone: 'warn' },
    { name: 'gemini', state: 'idle', tone: 'muted' },
  ] as const;
  return (
    <div className="fdemo-alerts">
      <div className="fdemo-agent-list">
        {agents.map((a) => (
          <button
            key={a.name}
            type="button"
            className={`fdemo-agent ${selected === a.name ? 'sel' : ''}`}
            onClick={() => setSelected(a.name)}
            aria-pressed={selected === a.name}
          >
            <span className={`fdemo-dot ${a.tone}`} aria-hidden="true" />
            <span className="fdemo-agent-name">{a.name}</span>
            <span className={`fdemo-agent-state ${a.tone}`}>{a.state}</span>
          </button>
        ))}
      </div>
      <div className="fdemo-jump">
        <span className="fdemo-kbd">a</span>
        <span>jump to {selected}</span>
      </div>
    </div>
  );
}

function SafetyDemo() {
  const [rested, setRested] = useState(false);
  return (
    <div className="fdemo-safety">
      <div className="fdemo-safety-grid">
        <div className={`fdemo-limbo ${rested ? 'rested' : ''}`}>
          <div className="fdemo-limbo-ring" aria-hidden="true" />
          <div className="fdemo-limbo-core">
            <b>{rested ? 'resting in Limbo' : 'tab active'}</b>
            <span>{rested ? 'agents ended · memory freed' : '2 agents running'}</span>
          </div>
        </div>

        <ul className="fdemo-safety-points">
          <li>
            <span className={`fdemo-pill ${rested ? 'ok' : ''}`}>{rested ? 'rested' : 'running'}</span>
            <span>{rested ? 'tab is paused safely' : 'work is live in this tab'}</span>
          </li>
          <li>
            <span className="fdemo-pill">memory</span>
            <span>{rested ? 'freed until you come back' : 'used by the running agents'}</span>
          </li>
          <li>
            <span className="fdemo-pill">restore</span>
            <span>{rested ? 'press O to invoke back' : 'press o to rest when idle'}</span>
          </li>
        </ul>
      </div>

      <button type="button" className="fdemo-action" onClick={() => setRested((v) => !v)}>
        <span className="fdemo-kbd">{rested ? 'O' : 'o'}</span>
        {rested ? 'invoke tab back' : 'rest tab in Limbo'}
      </button>
      <p className="fdemo-note fdemo-note-tight">Resting ends the agents and frees memory. Invoking brings them back to their conversations.</p>
    </div>
  );
}

function FilesDemo() {
  const initial: Record<string, string[]> = {
    'src/main.go': ['func main() {', '  board := ouija.New()', '  board.Run()', '}'],
    'src/terminal.go': ['func (t *Terminal) Run() {', '  t.Start()', '  t.Wait()', '}'],
    'src/agent.go': ['func (a *Agent) Run() {', '  a.Start()', '  a.Wait()', '}'],
    'README.md': ['# ouija', 'Agent summoning board.', 'One small binary.', ''],
  };
  const [picked, setPicked] = useState('src/terminal.go');
  const [lines, setLines] = useState(initial);
  const [editing, setEditing] = useState(1);
  const current = lines[picked];

  const edit = (i: number, value: string) => {
    setLines((all) => ({ ...all, [picked]: all[picked].map((l, j) => (j === i ? value : l)) }));
  };

  return (
    <div className="fdemo-files">
      <div className="fdemo-file-row">
        <div className="fdemo-file-list">
          {Object.keys(initial).map((f) => (
            <button
              key={f}
              type="button"
              className={`fdemo-file ${picked === f ? 'on' : ''}`}
              onClick={() => { setPicked(f); setEditing(0); }}
              aria-pressed={picked === f}
            >
              <span className="fdemo-file-name">{f}</span>
              {JSON.stringify(lines[f]) !== JSON.stringify(initial[f]) && <span className="fdemo-edited" aria-label="edited" title="edited">•</span>}
            </button>
          ))}
        </div>

        <div className="fdemo-editor">
          <div className="fdemo-editor-head">
            <span>{picked}</span>
            <button type="button" className="fdemo-editor-mode" onClick={() => setEditing((v) => (v === -1 ? 0 : -1))} aria-pressed={editing !== -1}>
              {editing === -1 ? 'view' : 'editing'}
            </button>
          </div>
          <div className="fdemo-code">
            {current.map((line, i) => (
              <div className={`fdemo-code-line ${editing === i ? 'on' : ''}`} key={`${picked}-${i}`}>
                <span className="fdemo-ln" aria-hidden="true">{i + 1}</span>
                <input
                  value={line}
                  onChange={(e) => edit(i, e.target.value)}
                  onFocus={() => setEditing(i)}
                  aria-label={`Line ${i + 1} of ${picked}`}
                  spellCheck={false}
                />
              </div>
            ))}
          </div>
          <p className="fdemo-note fdemo-note-tight">Click a line to edit it. Changes stay in this preview.</p>
        </div>
      </div>

      <div className="fdemo-send">
        <span className="fdemo-kbd">Enter</span>
        <span className="fdemo-send-text">
          send <code>{picked}:{editing < 0 ? 1 : editing + 1}</code> to prompt
        </span>
      </div>
    </div>
  );
}

function SettingsDemo() {
  const initial = { files: true, changes: true, docker: false, liber: true };
  const [plugins, setPlugins] = useState(initial);
  const keys = Object.keys(initial) as (keyof typeof initial)[];
  return (
    <div className="fdemo-settings">
      <div className="fdemo-plugin-list">
        {keys.map((name) => (
          <button
            key={name}
            type="button"
            className={`fdemo-plugin ${plugins[name] ? 'on' : ''}`}
            onClick={() => setPlugins((p) => ({ ...p, [name]: !p[name] }))}
            aria-pressed={plugins[name]}
          >
            <span className="fdemo-plugin-name">{name}</span>
            <span className="fdemo-switch" aria-hidden="true">
              <span className="fdemo-switch-thumb" />
            </span>
          </button>
        ))}
      </div>
      <div className="fdemo-note">Plugins stay on between runs.</div>
    </div>
  );
}

function ChatDemo() {
  const [approved, setApproved] = useState(false);
  return (
    <div className="fdemo-chat">
      <div className="fdemo-chat-prompt">
        <span className="fdemo-send-text"><span className="fdemo-p">$ </span>make run accept a context</span>
      </div>
      <div className="fdemo-diff">
        <div className="fdemo-diff-head">src/agent.go <span>proposed diff</span></div>
        <div className="fdemo-diff-line ctx">  func (a *Agent) Run() {'{'}</div>
        <div className="fdemo-diff-line del">-   a.run(cmd string)</div>
        <div className="fdemo-diff-line add">+   a.run(ctx context.Context, cmd string)</div>
        <div className="fdemo-diff-line ctx">  {'}'}</div>
      </div>
      <div className="fdemo-chat-foot">
        <span className="fdemo-note fdemo-note-tight">
          {approved ? 'Applied after your OK. Nothing else was touched.' : 'Every edit waits for your OK.'}
        </span>
        <button type="button" className={`fdemo-action ${approved ? 'ok' : ''}`} onClick={() => setApproved((v) => !v)}>
          {approved ? 'applied' : 'review & apply'}
        </button>
      </div>
    </div>
  );
}
