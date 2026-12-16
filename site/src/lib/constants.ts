// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export const SITE_URL = 'https://ouija.discorgento.com';

/** What the docs hub is, for its page and its Markdown copy. */
export const DOCS_DESCRIPTION =
  'Complete documentation for ouija: workspace guides, own agent harness, CLI & config reference, architecture, and contributing.';
export const BASE_PATH = '';
export const ASSET_BASE = `${BASE_PATH}/assets`;

/** The picture a shared link of the site shows. */
export const SOCIAL_IMAGE = {
  url: `${SITE_URL}/assets/social.png`,
  width: 1200,
  height: 630,
  alt: 'The ouija shield logo and the line: the agent summoning board, with claude, codex and opencode in one terminal window.',
};

export const REPO_URL = 'https://github.com/discorgento/ouija';
export const DOCS_URL = '/docs';
/** The version the screens show until GitHub tells the latest. */
export const FALLBACK_TAG = 'v0.25.1';
export const INSTALL_SH_URL = 'https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh';
export const INSTALL_PS1_URL = 'https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1';

/** What the user hands a coding agent, for it to install ouija. */
export const INSTALL_PROMPT =
  'Install ouija on this machine, following the section "Let your agent install it" of https://raw.githubusercontent.com/discorgento/ouija/main/docs/how-to/install.md';

export type OsKey = 'linux' | 'mac' | 'win';
export type InstallTab = OsKey | 'ai' | 'go';

export type FaqTag = 'workspace' | 'harness' | 'general';

export type FaqItem = {
  id: string;
  q: string;
  tag: FaqTag;
  aText: string;
};

export const FAQ_ITEMS: readonly FaqItem[] = [
  {
    id: 'what-is-ouija',
    q: 'What is ouija?',
    tag: 'workspace',
    aText:
      'The agent workspace for your terminal. Run Claude Code, Codex, OpenCode, Gemini CLI, aider or any other coding agent side by side in projects, tabs and splits, and see which one needs you. It also ships an optional agent of its own (ouija chat).',
  },
  {
    id: 'replaces-agents',
    q: 'Does it replace Claude Code or Codex?',
    tag: 'workspace',
    aText:
      'No. Each agent runs as its own real CLI in its own terminal, with the same commands and login you already use. ouija only gives them a shared home.',
  },
  {
    id: 'which-agents',
    q: 'Which agents work with it?',
    tag: 'workspace',
    aText:
      'Any command that runs in a terminal: claude, codex, opencode, gemini, aider, a dev server or a plain shell. ouija detects agents found on your PATH, and you can add a custom command with "ouija agents add <name>".',
  },
  {
    id: 'plugins',
    q: 'Can I review the changes of my agents in it?',
    tag: 'workspace',
    aText:
      'Yes. The last line of the workspace has plugins: changes reviews the diff and commits, files finds and reads your code, docker shows your containers and their logs, and liber keeps notes for each tab. Press w on the board to turn off the ones you do not use.',
  },
  {
    id: 'account-key',
    q: 'Do I need an account or an API key?',
    tag: 'general',
    aText:
      'The workspace needs neither. Your agents keep using whatever sign-in they already have. Only the optional ouija chat/totems need a provider key, or a local Ollama (no key).',
  },
  {
    id: 'needs-me',
    q: 'How do I know when an agent needs me?',
    tag: 'workspace',
    aText:
      'A soft tone, a balloon in the tab bar, and an inbox show what needs you; click any of them to jump to the agent. States are read from the terminal unless the agent reports them with "ouija status", so they can be wrong. Press m to mute the sound and bell.',
  },
  {
    id: 'close',
    q: 'What happens when I close ouija?',
    tag: 'workspace',
    aText:
      'Agents restart on the next run and resume their conversation when supported, but a task in progress is not preserved. A closed tab can be brought back with T. A tab rested in Limbo ends its agents to free memory and comes back when you invoke it.',
  },
  {
    id: 'updates',
    q: 'Does ouija update by itself?',
    tag: 'workspace',
    aText:
      'Yes. A release install checks for updates and downloads the new version in the background, then shows "Update ready" (press u to apply, or restart; on Windows, reopen). You can also run "ouija update" (--check/--rollback) or set "update" to "notify" or "off" in config.',
  },
  {
    id: 'uninstall',
    q: 'How do I uninstall it?',
    tag: 'general',
    aText:
      'Run `ouija uninstall`. It asks first, then removes the programs, the PATH line and the icon font that ouija installed. Your settings and projects stay, and it says where they are.',
  },
  {
    id: 'safe',
    q: 'Is it safe? Does the workspace touch my files?',
    tag: 'general',
    aText:
      'Workspace agents run with your normal terminal permissions (files and network), like in any terminal; the workspace adds no sandbox. Only ouija chat, the optional harness agent, runs sandboxed. Removing a project never touches your files.',
  },
  {
    id: 'saved',
    q: 'What does the workspace save?',
    tag: 'general',
    aText:
      'It saves your projects, tabs, names, terminal folders, and which agent/flags ran so they can be restored. It does not save terminal output or what you typed into agents.',
  },
  {
    id: 'cost',
    q: 'Is it free? Do I pay for API usage?',
    tag: 'general',
    aText:
      'ouija is free and open source (MIT). Your coding agents use the accounts/logins you already have. The optional ouija chat uses the provider or local Ollama you configure.',
  },
  {
    id: 'systems',
    q: 'Which systems does it run on?',
    tag: 'workspace',
    aText:
      'Linux, macOS and Windows, as a single small Go binary: amd64 and arm64 on Linux and macOS, amd64 on Windows. It is tested with real agents on Linux; macOS and Windows are still untried.',
  },
  {
    id: 'harness',
    q: 'What is ouija chat / the harness?',
    tag: 'harness',
    aText:
      'An optional agent that ships with ouija: a chat TUI, Go totems (task, review, doc, sticker), and MCP integration for editors. It runs in your project and is the only part sandboxed by ouija.',
  },
  {
    id: 'totems',
    q: 'What are totems?',
    tag: 'harness',
    aText:
      'Built-in workflows written as Go code, not prompt files: `task`, `review`, `doc`, and `sticker`. Their steps run in code, so they are testable and do not depend on the model remembering every step. You can also create your own.',
  },
  {
    id: 'harness-setup',
    q: 'Do I need setup to use chat or totems?',
    tag: 'harness',
    aText:
      'Yes. Run `ouija setup` once to pick a provider/model and API key (or use local Ollama with no key). Then use `ouija chat` or run a totem like `ouija review` inside your project (`ouija init` is optional for per-project config).',
  },
  {
    id: 'mcp',
    q: 'Can I use totems in my editor?',
    tag: 'harness',
    aText:
      'Yes. `ouija mcp install` registers ouija with Claude Code, Cursor, or OpenCode, so you can call totems as MCP tools from your editor.',
  },
] as const;

/** Sent when the planchette of the converge board is clicked: the terminal of the
 * demo below starts its tour. */
export const TOUR_EVENT = 'ouija:tour';
