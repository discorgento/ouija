// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { AgentStatus, TermLine } from './types';

export type ProjectKey = 'shop-api' | 'landing-page';

interface Named {
  name: string;
  st: AgentStatus;
}

interface DemoProject {
  key: ProjectKey;
  branch: string;
  accent: string;
  agents: Named[];
  tabs: Named[];
  panes: (Named & { lines: TermLine[] })[];
  second?: Named & { lines: TermLine[] }; // what its second tab shows
}

/** The projects beside ouija's own, each stopped at a telling moment. */
export const OTHER_PROJECTS: DemoProject[] = [
  {
    key: 'shop-api',
    branch: 'main',
    accent: '#ee9a6c',
    agents: [
      { name: 'claude', st: 'waiting' },
      { name: 'opencode', st: 'working' },
    ],
    tabs: [
      { name: 'claude', st: 'waiting' },
      { name: 'opencode', st: 'working' },
    ],
    second: {
      name: 'opencode',
      st: 'working',
      lines: [
        [{ text: '❯ speed up the product search', cls: 'c-dim' }],
        [{ text: '●', cls: 'c-open' }, { text: ' Reading src/search/query.ts…' }],
      ],
    },
    panes: [
      {
        name: 'claude',
        st: 'waiting',
        lines: [
          [{ text: '❯ add a test for the checkout', cls: 'c-dim' }],
          [{ text: '● Bash(npm test)' }],
          [{ text: ' ' }],
          [{ text: 'Do you want to proceed?' }],
          [{ text: '❯ 1. Yes', cls: 'c-warn' }],
          [{ text: '  2. No', cls: 'c-dim' }],
        ],
      },
      {
        name: 'codex',
        st: 'idle',
        lines: [
          [{ text: '❯ review the diff', cls: 'c-dim' }],
          [{ text: '•', cls: 'c-ok' }, { text: ' Looks good, 2 nits' }],
        ],
      },
    ],
  },
  {
    key: 'landing-page',
    branch: 'redesign-hero',
    accent: '#8fd694',
    agents: [{ name: 'codex', st: 'done' }],
    tabs: [{ name: 'codex', st: 'done' }],
    panes: [
      {
        name: 'codex',
        st: 'done',
        lines: [
          [{ text: '❯ redo the hero section', cls: 'c-dim' }],
          [{ text: '•', cls: 'c-ok' }, { text: ' Edited src/Hero.tsx ' }, { text: '(+42 −17)', cls: 'c-dim' }],
          [{ text: '✓', cls: 'c-ok' }, { text: ' build passes' }],
        ],
      },
    ],
  },
];

export const LIMBO = [
  { project: 'shop-api', name: 'fix cart', agent: 'codex', age: '1d' },
  { project: 'ouija', name: 'release notes', agent: 'claude', age: '3h' },
];
