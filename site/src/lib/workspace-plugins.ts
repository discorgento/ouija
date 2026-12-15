// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

/**
 * The plugins of the last line of the workspace, for the docs. internal/doccheck
 * checks the letters and chords against the code, and the links against the page.
 */
export const WORKSPACE_PLUGINS = [
  {
    name: 'files',
    icon: '#i-folder',
    letter: 'e',
    chord: 'Alt+Shift+E',
    text: 'Find and read a file, and send it, a line or a folder to your agent.',
    href: '/docs/workspace#look-at-files',
  },
  {
    name: 'changes',
    icon: '#i-code',
    letter: 'g',
    chord: 'Alt+Shift+G',
    text: 'Review the diff, commit, pull and push, switch or merge branches.',
    href: '/docs/workspace#review-and-commit-changes',
  },
  {
    name: 'docker',
    icon: '#i-layers',
    letter: 'D',
    chord: 'Alt+Shift+D',
    text: 'See your containers, their logs and what they take; start, stop, limit or open a shell in one.',
    href: '/docs/workspace#look-at-your-containers',
  },
  {
    name: 'liber',
    icon: '#i-book',
    letter: 'B',
    chord: 'Alt+Shift+L',
    text: 'Keep a page of notes for each tab. Agents never see it.',
    href: '/docs/workspace#keep-notes-in-liber',
  },
  {
    name: 'plugins',
    icon: '#i-plug',
    letter: 'w',
    chord: 'Alt+Shift+W',
    text: 'Turn the others on or off. One that is off runs nothing.',
    href: '/docs/workspace#turn-plugins-on-or-off',
  },
] as const;
