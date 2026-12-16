// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { ReactNode } from 'react';

/** The title and the line under it at the top of the features page. */
export const FEATURES_TITLE = 'What ouija does.';
export const FEATURES_INTRO =
  'Run agents side by side, see who needs you, keep your work and edit files without leaving the terminal.';

export const FEATURE_GROUPS = [
  {
    id: 'workspace',
    navLabel: 'Workspace',
    icon: '#i-terminal',
    hint: 'Any CLI, mouse and find',
    eyebrow: 'The board',
    title: 'Projects, tabs and splits',
    description:
      'Put each agent in its own project, tab or pane. The terminal behaves like a terminal: mouse, find, resize and the keys you already use.',
  },
  {
    id: 'attention',
    navLabel: 'Alerts',
    icon: '#i-bell',
    hint: 'States, alerts and inbox',
    eyebrow: 'The sidebar',
    title: 'See who needs you',
    description:
      'The sidebar shows what every agent is doing. Jump to the one that is waiting, mute the noise and keep the calls you want.',
  },
  {
    id: 'safety',
    navLabel: 'Safety',
    icon: '#i-restore',
    hint: 'Pins, restore and Limbo',
    eyebrow: 'Nothing lost',
    title: 'Close, rest and come back',
    description:
      'Pin what you keep, confirm before closing running work, rest idle tabs and restore the whole board when you reopen ouija.',
  },
  {
    id: 'plugins',
    navLabel: 'Plugins',
    icon: '#i-plugins',
    hint: 'Files, changes, docker and notes',
    eyebrow: 'The toolbar',
    title: 'Plugins for the work around the agents',
    description:
      'Read files and send the exact line, review and commit changes, watch your containers and keep notes for each tab. Turn each plugin on or off per project.',
  },
  {
    id: 'setup',
    navLabel: 'Install',
    icon: '#i-download',
    hint: 'Updates, icons and the binary',
    eyebrow: 'Setup',
    title: 'Small and always current',
    description:
      'Keep the binary current, sharpen the icons with a Nerd Font and run one small binary on Linux, macOS and Windows.',
  },
  {
    id: 'harness',
    navLabel: 'Chat',
    icon: '#i-chat',
    hint: 'Chat, sandbox and totems',
    eyebrow: 'Optional',
    title: "ouija's own agent",
    description:
      'An optional chat, sandboxed by default, with Go workflows called totems and an MCP server for your editor.',
  },
] as const;

export type FeatureGroupId = (typeof FEATURE_GROUPS)[number]['id'];

export interface Feature {
  id: string;
  group: FeatureGroupId;
  icon: string;
  title: string;
  text: ReactNode;
}

export const FEATURES: readonly Feature[] = [
  {
    id: 'any-agent',
    group: 'workspace',
    icon: '#i-terminal',
    title: 'Any agent',
    text: (
      <>
        <code>claude</code>, <code>codex</code>, <code>opencode</code>, <code>gemini</code>,{' '}
        <code>aider</code>, a dev server or a plain shell. Each runs as the real CLI it already is.
      </>
    ),
  },
  {
    id: 'projects',
    group: 'workspace',
    icon: '#i-folder',
    title: 'Projects as workspaces',
    text: 'Each project keeps its own tabs, named after its folder or as you like, with the git branch beside it.',
  },
  {
    id: 'splits',
    group: 'workspace',
    icon: '#i-split',
    title: 'Up to four, side by side',
    text: 'One writes, another reviews. Split a tab into up to four terminals and give each agent its own.',
  },
  {
    id: 'real-terminal',
    group: 'workspace',
    icon: '#i-code',
    title: 'A real terminal',
    text: (
      <>
        Colors, scrollback with the wheel, paste, <kbd>Shift+Enter</kbd>, and your own terminal
        background.
      </>
    ),
  },
  {
    id: 'mouse',
    group: 'workspace',
    icon: '#i-mouse',
    title: 'Mouse too',
    text: (
      <>
        Click tabs, buttons and <code>×</code>. Drag to reorder, or drag over text to copy, without
        leaving the board.
      </>
    ),
  },
  {
    id: 'find',
    group: 'workspace',
    icon: '#i-search',
    title: 'Find text',
    text: (
      <>
        <kbd>f</kbd> or <kbd>Ctrl+F</kbd> searches the output of the terminal you are in, without
        leaving it.
      </>
    ),
  },
  {
    id: 'go-to',
    group: 'workspace',
    icon: '#i-search',
    title: 'Go to by name',
    text: (
      <>
        Press <kbd>/</kbd> and type the name of a project or tab; ouija takes you there without
        hunting through the bar.
      </>
    ),
  },
  {
    id: 'make-it-fit',
    group: 'workspace',
    icon: '#i-arrows',
    title: 'Make it fit',
    text: (
      <>
        Zoom one terminal with <kbd>z</kbd>, resize a split with <kbd>&lt;</kbd> <kbd>&gt;</kbd>{' '}
        <kbd>-</kbd> <kbd>+</kbd>, and even it out with <kbd>=</kbd>.
      </>
    ),
  },
  {
    id: 'rename-reorder',
    group: 'workspace',
    icon: '#i-layers',
    title: 'Rename and reorder',
    text: (
      <>
        Rename a tab or project in place with <kbd>r</kbd> or <kbd>R</kbd>, drag them into order,
        and hide the sidebar with <kbd>b</kbd>.
      </>
    ),
  },
  {
    id: 'states',
    group: 'attention',
    icon: '#i-agents',
    title: 'Know who is calling',
    text: 'The sidebar lists every agent by project and says whether it is idle, working, done, stuck on an error or waiting for you.',
  },
  {
    id: 'jump',
    group: 'attention',
    icon: '#i-arrow-right',
    title: 'Jump to the one that needs you',
    text: (
      <>
        Press <kbd>a</kbd> and ouija takes you straight to the agent that is waiting, wherever it
        is.
      </>
    ),
  },
  {
    id: 'alerts',
    group: 'attention',
    icon: '#i-bell',
    title: 'Alerts',
    text: 'A soft tone, a balloon and an inbox tell you when an agent is done, fails or needs you. Nothing covers the terminal you work in.',
  },
  {
    id: 'inbox',
    group: 'attention',
    icon: '#i-inbox',
    title: 'An inbox, not a mystery',
    text: (
      <>
        The envelope counts what you have not opened. Press <kbd>Alt+Shift+I</kbd> anywhere to list
        it, newest first.
      </>
    ),
  },
  {
    id: 'mute',
    group: 'attention',
    icon: '#i-volume',
    title: 'Mute and volume',
    text: (
      <>
        <kbd>m</kbd> mutes the bell and the sound; <kbd>[</kbd> and <kbd>]</kbd> change the volume
        of the tones.
      </>
    ),
  },
  {
    id: 'pins',
    group: 'safety',
    icon: '#i-pin',
    title: 'Pin what you keep',
    text: 'A pinned tab or project stays first and will not close by accident: unpin it first.',
  },
  {
    id: 'close-guard',
    group: 'safety',
    icon: '#i-shield',
    title: 'Nothing closes by surprise',
    text: 'Closing a terminal, tab or project that still runs asks first, and your files are never touched.',
  },
  {
    id: 'closed-tabs',
    group: 'safety',
    icon: '#i-history',
    title: 'Closed tabs come back',
    text: (
      <>
        <kbd>T</kbd> brings back the tab you closed last, and <kbd>C</kbd> lets you choose which
        one.
      </>
    ),
  },
  {
    id: 'restore',
    group: 'safety',
    icon: '#i-restore',
    title: 'Comes back as you left it',
    text: 'Reopen ouija and your projects, tabs and folders are restored. Your agents start again in the conversations they were in.',
  },
  {
    id: 'limbo',
    group: 'safety',
    icon: '#i-moon',
    title: 'Rest in Limbo',
    text: (
      <>
        <kbd>o</kbd> rests the active tab in Limbo: its agents end and free their memory.{' '}
        <kbd>O</kbd> brings it back, with the agents in their conversations. Only tabs with
        agents can rest, and the old screen does not come back.
      </>
    ),
  },
  {
    id: 'idle-rest',
    group: 'safety',
    icon: '#i-clock',
    title: 'Rest what can wait',
    text: 'When the agents of a tab stay quiet and out of sight for a while (two hours by default), ouija asks whether to rest it, so memory does not pile up.',
  },
  {
    id: 'files',
    group: 'plugins',
    icon: '#i-file',
    title: 'Look at the code',
    text: (
      <>
        <code>files</code> (<kbd>e</kbd> or <kbd>Alt+Shift+E</kbd>) opens a card to find, browse and
        read the project&apos;s files over your terminals, which stay as they were.
      </>
    ),
  },
  {
    id: 'send-line',
    group: 'plugins',
    icon: '#i-arrow-right',
    title: 'Send the exact line',
    text: (
      <>
        <kbd>Enter</kbd> types the file, the line or the folder you picked into the agent&apos;s
        prompt. Nothing is sent until you press Enter there.
      </>
    ),
  },
  {
    id: 'changes',
    group: 'plugins',
    icon: '#i-git',
    title: 'Changes and commits',
    text: (
      <>
        <kbd>g</kbd> or <kbd>Alt+Shift+G</kbd> reviews what changed, shows the history as a graph
        and commits, without leaving ouija.
      </>
    ),
  },
  {
    id: 'plugins',
    group: 'plugins',
    icon: '#i-plugins',
    title: 'Plugins',
    text: (
      <>
        <kbd>w</kbd> turns the plugins of the last line on or off: files, changes, docker and
        liber. The choice is kept between runs.
      </>
    ),
  },
  {
    id: 'docker',
    group: 'plugins',
    icon: '#i-container',
    title: 'Docker',
    text: (
      <>
        The <code>docker</code> plugin lists the containers of the machine, follows their logs,
        opens a shell inside them and starts, stops or restarts them.
      </>
    ),
  },
  {
    id: 'liber',
    group: 'plugins',
    icon: '#i-note',
    title: 'Notes for every tab',
    text: (
      <>
        <code>liber</code> (<kbd>B</kbd> or <kbd>Alt+Shift+L</kbd>) keeps a page of your own notes
        for each tab. It rests in Limbo and comes back with it.
      </>
    ),
  },
  {
    id: 'updates',
    group: 'setup',
    icon: '#i-download',
    title: 'Stays up to date',
    text: (
      <>
        An installed release downloads the next one on its own. Press <kbd>u</kbd> to restart into
        it, or run <code>ouija update</code> to do it by hand.
      </>
    ),
  },
  {
    id: 'nerd-font',
    group: 'setup',
    icon: '#i-keyboard',
    title: 'Sharper icons',
    text: 'With a Nerd Font the buttons are sharper and all of a size. Without one, the same buttons show plain symbols every terminal can draw.',
  },
  {
    id: 'one-binary',
    group: 'setup',
    icon: '#i-cpu',
    title: 'One small binary',
    text: 'Written in Go, for Linux, macOS and Windows. Linux is where it is tested most. The workspace needs no account and no API key: your agents keep their own logins.',
  },
  {
    id: 'chat',
    group: 'harness',
    icon: '#i-chat',
    title: 'Chat',
    text: 'Talk to your project in the terminal. Every edit waits for your OK, and the diff is shown before it is applied.',
  },
  {
    id: 'sandbox',
    group: 'harness',
    icon: '#i-shield',
    title: 'Sandboxed',
    text: 'On Linux and macOS its commands have no network and write only in the project. Secrets are refused to its tools.',
  },
  {
    id: 'any-model',
    group: 'harness',
    icon: '#i-cpu',
    title: 'Any model',
    text: 'Anthropic, OpenAI, OpenRouter, OpenCode, or free local models with Ollama.',
  },
  {
    id: 'totems',
    group: 'harness',
    icon: '#i-code',
    title: 'Totems',
    text: (
      <>
        Ready-made workflows like <code>ouija task</code>, <code>review</code>, <code>doc</code>{' '}
        and <code>sticker</code>. Each step is code, so the model cannot skip it.
      </>
    ),
  },
  {
    id: 'knowledge',
    group: 'harness',
    icon: '#i-book',
    title: 'Project knowledge',
    text: (
      <>
        <code>ouija learn</code> saves a fact the chat and the <code>task</code> totem can use.{' '}
        <code>ouija generate totem</code> scaffolds your own.
      </>
    ),
  },
  {
    id: 'mcp',
    group: 'harness',
    icon: '#i-plug',
    title: 'In your editor',
    text: (
      <>
        <code>ouija mcp install</code> offers the totems to Claude Code, Cursor and OpenCode.
      </>
    ),
  },
  {
    id: 'setup-trust',
    group: 'harness',
    icon: '#i-check',
    title: 'Config you can trust',
    text: (
      <>
        <code>setup</code> and <code>init</code> ask a few questions and write your config;{' '}
        <code>trust</code> approves a project config you did not write; <code>doctor</code>{' '}
        checks that everything is wired.
      </>
    ),
  },
];

const FEATURE_BY_ID = new Map(FEATURES.map((feature) => [feature.id, feature]));

export const HOME_FEATURE_IDS = ['splits', 'projects', 'alerts', 'restore'] as const;

export const HOME_FEATURES: readonly Feature[] = HOME_FEATURE_IDS.map((id) =>
  FEATURE_BY_ID.get(id),
).filter((feature): feature is Feature => Boolean(feature));
