// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import path from 'node:path';
import { REPO_URL } from './constants';

export type DocQuadrant = 'Tutorial' | 'How-to' | 'Reference' | 'Explanation';
export type DocAudience = 'user' | 'developer' | 'reference' | 'explanation';

export interface DocEntry {
  slug: string;
  sourcePath: string; // relative to repo root, e.g. "docs/tutorial/getting-started.md"
  title: string;
  navLabel: string;
  quadrant: DocQuadrant;
  audience: DocAudience;
  group: 'Start' | 'Using ouija' | 'Reference & Trust';
  summary: string;
}

export interface Phase2DocLink {
  title: string;
  quadrant: DocQuadrant;
  summary: string;
  sourcePath: string;
}

export const PHASE1_DOCS: readonly DocEntry[] = [
  {
    slug: 'getting-started',
    sourcePath: 'docs/tutorial/getting-started.md',
    title: 'Getting started',
    navLabel: 'Getting started',
    quadrant: 'Tutorial',
    audience: 'user',
    group: 'Start',
    summary: 'From zero to your agents running side by side in a few minutes.',
  },
  {
    slug: 'install',
    sourcePath: 'docs/how-to/install.md',
    title: 'Install',
    navLabel: 'Install',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Start',
    summary: 'Install script, pre-built archives, build provenance, updates, and Nerd Font icons.',
  },
  {
    slug: 'workspace',
    sourcePath: 'docs/how-to/workspace.md',
    title: 'Use the workspace',
    navLabel: 'Use the workspace',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Using ouija',
    summary: 'Projects, tabs, splits, pins, Limbo, file card, agent states, notifications, and session restore.',
  },
  {
    slug: 'cli',
    sourcePath: 'docs/reference/cli.md',
    title: 'CLI reference',
    navLabel: 'CLI & keys',
    quadrant: 'Reference',
    audience: 'reference',
    group: 'Reference & Trust',
    summary: 'Every command, flag, keyboard shortcut, mouse action, and exit code.',
  },
  {
    slug: 'config-schema',
    sourcePath: 'docs/reference/config-schema.md',
    title: 'Config schema',
    navLabel: 'Config schema',
    quadrant: 'Reference',
    audience: 'reference',
    group: 'Reference & Trust',
    summary: 'Global, project, and engine JSON schema plus configuration merge priority.',
  },
  {
    slug: 'environment',
    sourcePath: 'docs/reference/environment.md',
    title: 'Environment variables',
    navLabel: 'Environment',
    quadrant: 'Reference',
    audience: 'reference',
    group: 'Reference & Trust',
    summary: 'Every environment variable ouija reads, with practical examples.',
  },
  {
    slug: 'security',
    sourcePath: 'docs/explanation/security.md',
    title: 'Security model',
    navLabel: 'Security model',
    quadrant: 'Explanation',
    audience: 'explanation',
    group: 'Reference & Trust',
    summary: 'Workspace permissions vs. the optional harness five defense layers and accepted risks.',
  },
] as const;

export const DOCS_NAV_GROUPS: ReadonlyArray<{
  title: DocEntry['group'];
  items: ReadonlyArray<{ href: string; label: string; slug?: string }>;
}> = [
  {
    title: 'Start',
    items: [
      { href: '/docs', label: 'Overview' },
      { href: '/docs/getting-started', label: 'Getting started', slug: 'getting-started' },
      { href: '/docs/install', label: 'Install', slug: 'install' },
    ],
  },
  {
    title: 'Using ouija',
    items: [{ href: '/docs/workspace', label: 'Use the workspace', slug: 'workspace' }],
  },
  {
    title: 'Reference & Trust',
    items: [
      { href: '/docs/cli', label: 'CLI & keys', slug: 'cli' },
      { href: '/docs/config-schema', label: 'Config schema', slug: 'config-schema' },
      { href: '/docs/environment', label: 'Environment', slug: 'environment' },
      { href: '/docs/security', label: 'Security model', slug: 'security' },
    ],
  },
];

export const PHASE2_GITHUB_DOCS: readonly Phase2DocLink[] = [
  {
    title: 'Configure',
    quadrant: 'How-to',
    summary: 'ouija setup, ouija init, config layers, and provider API keys.',
    sourcePath: 'docs/how-to/configure.md',
  },
  {
    title: 'Use the chat TUI',
    quadrant: 'How-to',
    summary: 'Approvals, permissions, queueing, and interactive chat sessions.',
    sourcePath: 'docs/how-to/chat.md',
  },
  {
    title: 'Run a totem',
    quadrant: 'How-to',
    summary: 'Built-in Go totems (task, review, doc, sticker) and per-run stats.',
    sourcePath: 'docs/how-to/run-totems.md',
  },
  {
    title: 'MCP integration',
    quadrant: 'How-to',
    summary: 'Expose ouija totems in Claude Code, Cursor, or OpenCode.',
    sourcePath: 'docs/how-to/integrate-mcp.md',
  },
  {
    title: 'Totems explained',
    quadrant: 'Explanation',
    summary: 'Why totems are compiled Go rather than prompt files.',
    sourcePath: 'docs/explanation/totems.md',
  },
  {
    title: 'Architecture',
    quadrant: 'Explanation',
    summary: 'Packages, data flow, workspace internals, and engine pipeline.',
    sourcePath: 'docs/explanation/architecture.md',
  },
  {
    title: 'Engine',
    quadrant: 'Explanation',
    summary: 'ReAct loop, streaming, budget tracking, providers, and context limits.',
    sourcePath: 'docs/explanation/engine.md',
  },
  {
    title: 'Trace schema',
    quadrant: 'Reference',
    summary: 'Perfetto JSON trace format for --trace-file.',
    sourcePath: 'docs/reference/trace-schema.md',
  },
  {
    title: 'Add a totem',
    quadrant: 'How-to',
    summary: 'Author a new compiled Go totem inside or outside the repo.',
    sourcePath: 'docs/how-to/add-totem.md',
  },
  {
    title: 'Add a provider',
    quadrant: 'How-to',
    summary: 'Implement a new LLM backend adapter.',
    sourcePath: 'docs/how-to/add-provider.md',
  },
  {
    title: 'Contribute',
    quadrant: 'How-to',
    summary: 'Development workflow, conventions, commits, and test suites.',
    sourcePath: 'docs/how-to/contribute.md',
  },
];

const SOURCE_TO_ENTRY = new Map<string, DocEntry>(
  PHASE1_DOCS.map((entry) => [entry.sourcePath, entry]),
);

const SLUG_TO_ENTRY = new Map<string, DocEntry>(
  PHASE1_DOCS.map((entry) => [entry.slug, entry]),
);

export function getDocBySlug(slug: string): DocEntry | undefined {
  return SLUG_TO_ENTRY.get(slug);
}

export function getAdjacentDocs(slug: string): {
  prev: { href: string; title: string } | null;
  next: { href: string; title: string } | null;
} {
  const index = PHASE1_DOCS.findIndex((d) => d.slug === slug);
  if (index === -1) return { prev: null, next: null };
  const prevEntry = index === 0 ? { href: '/docs', title: 'Overview' } : {
    href: `/docs/${PHASE1_DOCS[index - 1].slug}`,
    title: PHASE1_DOCS[index - 1].title,
  };
  const nextEntry =
    index + 1 < PHASE1_DOCS.length
      ? { href: `/docs/${PHASE1_DOCS[index + 1].slug}`, title: PHASE1_DOCS[index + 1].title }
      : null;
  return { prev: prevEntry, next: nextEntry };
}

export function resolveDocHref(
  fromSourcePath: string,
  rawHref: string,
): { href: string; external: boolean } {
  if (!rawHref) return { href: '#', external: false };
  if (rawHref.startsWith('#')) return { href: rawHref, external: false };
  if (/^(https?:|mailto:|tel:)/i.test(rawHref)) {
    return { href: rawHref, external: true };
  }

  const hashIdx = rawHref.indexOf('#');
  const rawPath = hashIdx === -1 ? rawHref : rawHref.slice(0, hashIdx);
  const hash = hashIdx === -1 ? '' : rawHref.slice(hashIdx);

  if (!rawPath) return { href: hash || '#', external: false };

  const fromDir = path.posix.dirname(fromSourcePath);
  const normalized = path.posix.normalize(path.posix.join(fromDir, rawPath));

  if (normalized === 'docs/index.md') {
    return { href: `/docs${hash}`, external: false };
  }

  const target = SOURCE_TO_ENTRY.get(normalized);
  if (target) {
    return { href: `/docs/${target.slug}${hash}`, external: false };
  }

  return {
    href: `${REPO_URL}/blob/main/${normalized}${hash}`,
    external: true,
  };
}
