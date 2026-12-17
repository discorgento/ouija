// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import path from 'node:path';
import { REPO_URL } from './constants';

export type DocQuadrant = 'Tutorial' | 'How-to' | 'Reference' | 'Explanation';
export type DocAudience = 'user' | 'developer' | 'reference' | 'explanation';
export type DocGroup =
  | 'Start'
  | 'Workspace'
  | 'Own agent (Harness)'
  | 'Reference & Trust'
  | 'Extending & Contributing';

export interface DocEntry {
  slug: string;
  sourcePath: string; // relative to repo root, e.g. "docs/tutorial/getting-started.md"
  title: string;
  navLabel: string;
  quadrant: DocQuadrant;
  audience: DocAudience;
  group: DocGroup;
  summary: string;
}

export const DOCS_ENTRIES: readonly DocEntry[] = [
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
    summary: 'One command or your agent, then updates, uninstall, pre-built archives and build provenance.',
  },
  {
    slug: 'icons',
    sourcePath: 'docs/how-to/icons.md',
    title: 'Icons',
    navLabel: 'Icons',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Start',
    summary: 'Sharper icons with a Nerd Font: which terminals show them, what is installed and how to undo it.',
  },
  {
    slug: 'workspace',
    sourcePath: 'docs/how-to/workspace.md',
    title: 'Use the workspace',
    navLabel: 'Use the workspace',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Workspace',
    summary:
      'Projects, tabs, splits, pins, Limbo, agent states, notifications, session restore, and the plugins: files, changes, docker and liber.',
  },
  {
    slug: 'files',
    sourcePath: 'docs/how-to/files.md',
    title: 'Look at and edit files',
    navLabel: 'Files & editor',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Workspace',
    summary: 'Find, copy, search, edit and save files without leaving the workspace.',
  },
  {
    slug: 'troubleshooting',
    sourcePath: 'docs/how-to/troubleshooting.md',
    title: 'Fix common problems',
    navLabel: 'Fix common problems',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Workspace',
    summary: 'Keys that do nothing, wrong agent states, icons, agents that do not come back, and copying.',
  },
  {
    slug: 'configure',
    sourcePath: 'docs/how-to/configure.md',
    title: 'Setup & config',
    navLabel: 'Configure',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Own agent (Harness)',
    summary: 'ouija setup, ouija init, config layers, and provider API keys.',
  },
  {
    slug: 'chat',
    sourcePath: 'docs/how-to/chat.md',
    title: 'Use the chat TUI',
    navLabel: 'Chat TUI',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Own agent (Harness)',
    summary: 'Approvals, permissions, queueing, and interactive chat sessions.',
  },
  {
    slug: 'run-totems',
    sourcePath: 'docs/how-to/run-totems.md',
    title: 'Run a totem',
    navLabel: 'Run a totem',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Own agent (Harness)',
    summary: 'Built-in Go totems (task, review, doc, sticker) and per-run stats.',
  },
  {
    slug: 'integrate-mcp',
    sourcePath: 'docs/how-to/integrate-mcp.md',
    title: 'MCP integration',
    navLabel: 'MCP integration',
    quadrant: 'How-to',
    audience: 'user',
    group: 'Own agent (Harness)',
    summary: 'Expose ouija totems in Claude Code, Cursor, or OpenCode.',
  },
  {
    slug: 'totems',
    sourcePath: 'docs/explanation/totems.md',
    title: 'Totems',
    navLabel: 'Totems explained',
    quadrant: 'Explanation',
    audience: 'explanation',
    group: 'Own agent (Harness)',
    summary: 'Why a totem is compiled Go, what the engine gives you, and when to use it.',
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
    slug: 'trace-schema',
    sourcePath: 'docs/reference/trace-schema.md',
    title: 'Trace schema',
    navLabel: 'Trace schema',
    quadrant: 'Reference',
    audience: 'reference',
    group: 'Reference & Trust',
    summary: 'Perfetto JSON trace format for --trace-file.',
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
  {
    slug: 'architecture',
    sourcePath: 'docs/explanation/architecture.md',
    title: 'Architecture',
    navLabel: 'Architecture',
    quadrant: 'Explanation',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'Packages, data flow, workspace internals, and engine pipeline.',
  },
  {
    slug: 'file-editor',
    sourcePath: 'docs/explanation/file-editor.md',
    title: 'The file editor',
    navLabel: 'File editor',
    quadrant: 'Explanation',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'How the files card reads, edits and saves, and why it is built this way.',
  },
  {
    slug: 'engine',
    sourcePath: 'docs/explanation/engine.md',
    title: 'Engine',
    navLabel: 'Engine',
    quadrant: 'Explanation',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'ReAct loop, streaming, budget tracking, providers, and context limits.',
  },
  {
    slug: 'add-totem',
    sourcePath: 'docs/how-to/add-totem.md',
    title: 'Adding a totem',
    navLabel: 'Add a totem',
    quadrant: 'How-to',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'Author a new compiled Go totem inside or outside the repository.',
  },
  {
    slug: 'add-provider',
    sourcePath: 'docs/how-to/add-provider.md',
    title: 'Adding a provider',
    navLabel: 'Add a provider',
    quadrant: 'How-to',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'Implement a new LLM backend adapter.',
  },
  {
    slug: 'contribute',
    sourcePath: 'docs/how-to/contribute.md',
    title: 'Contribute',
    navLabel: 'Contribute',
    quadrant: 'How-to',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary: 'Development workflow, code conventions, commits, and CI test suites.',
  },
  {
    slug: 'writing-docs',
    sourcePath: 'docs/_style-guide.md',
    title: 'Writing docs',
    navLabel: 'Writing docs',
    quadrant: 'How-to',
    audience: 'developer',
    group: 'Extending & Contributing',
    summary:
      'Style guide, Diátaxis structure, local preview, link checks, and i18n-ready authoring.',
  },
] as const;

export const DOCS_NAV_GROUPS: ReadonlyArray<{
  title: DocGroup;
  items: ReadonlyArray<{ href: string; label: string; slug?: string }>;
}> = [
  {
    title: 'Start',
    items: [
      { href: '/docs', label: 'Overview' },
      { href: '/docs/getting-started', label: 'Getting started', slug: 'getting-started' },
      { href: '/docs/install', label: 'Install', slug: 'install' },
      { href: '/docs/icons', label: 'Icons', slug: 'icons' },
    ],
  },
  {
    title: 'Workspace',
    items: [
      { href: '/docs/workspace', label: 'Use the workspace', slug: 'workspace' },
      { href: '/docs/files', label: 'Files & editor', slug: 'files' },
      { href: '/docs/troubleshooting', label: 'Fix common problems', slug: 'troubleshooting' },
    ],
  },
  {
    title: 'Own agent (Harness)',
    items: [
      { href: '/docs/configure', label: 'Configure', slug: 'configure' },
      { href: '/docs/chat', label: 'Chat TUI', slug: 'chat' },
      { href: '/docs/run-totems', label: 'Run a totem', slug: 'run-totems' },
      { href: '/docs/integrate-mcp', label: 'MCP integration', slug: 'integrate-mcp' },
      { href: '/docs/totems', label: 'Totems explained', slug: 'totems' },
    ],
  },
  {
    title: 'Reference & Trust',
    items: [
      { href: '/docs/cli', label: 'CLI & keys', slug: 'cli' },
      { href: '/docs/config-schema', label: 'Config schema', slug: 'config-schema' },
      { href: '/docs/environment', label: 'Environment', slug: 'environment' },
      { href: '/docs/trace-schema', label: 'Trace schema', slug: 'trace-schema' },
      { href: '/docs/security', label: 'Security model', slug: 'security' },
    ],
  },
  {
    title: 'Extending & Contributing',
    items: [
      { href: '/docs/architecture', label: 'Architecture', slug: 'architecture' },
      { href: '/docs/file-editor', label: 'File editor', slug: 'file-editor' },
      { href: '/docs/engine', label: 'Engine', slug: 'engine' },
      { href: '/docs/add-totem', label: 'Add a totem', slug: 'add-totem' },
      { href: '/docs/add-provider', label: 'Add a provider', slug: 'add-provider' },
      { href: '/docs/contribute', label: 'Contribute', slug: 'contribute' },
      { href: '/docs/writing-docs', label: 'Writing docs', slug: 'writing-docs' },
    ],
  },
];

const SOURCE_TO_ENTRY = new Map<string, DocEntry>(
  DOCS_ENTRIES.map((entry) => [entry.sourcePath, entry]),
);

const SLUG_TO_ENTRY = new Map<string, DocEntry>(
  DOCS_ENTRIES.map((entry) => [entry.slug, entry]),
);

export function getDocBySlug(slug: string): DocEntry | undefined {
  return SLUG_TO_ENTRY.get(slug);
}

export function getAdjacentDocs(slug: string): {
  prev: { href: string; title: string; slug?: string } | null;
  next: { href: string; title: string; slug?: string } | null;
} {
  const index = DOCS_ENTRIES.findIndex((d) => d.slug === slug);
  if (index === -1) return { prev: null, next: null };
  const prevEntry =
    index === 0
      ? { href: '/docs', title: 'Overview' }
      : {
          href: `/docs/${DOCS_ENTRIES[index - 1].slug}`,
          title: DOCS_ENTRIES[index - 1].title,
          slug: DOCS_ENTRIES[index - 1].slug,
        };
  const nextEntry =
    index + 1 < DOCS_ENTRIES.length
      ? {
          href: `/docs/${DOCS_ENTRIES[index + 1].slug}`,
          title: DOCS_ENTRIES[index + 1].title,
          slug: DOCS_ENTRIES[index + 1].slug,
        }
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
