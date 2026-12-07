// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export const SITE_URL = 'https://ouija.discorgento.com';
export const BASE_PATH = '';
export const ASSET_BASE = `${BASE_PATH}/assets`;

export const REPO_URL = 'https://github.com/discorgento/ouija';
export const DOCS_URL = `${REPO_URL}/blob/main/docs/index.md`;
export const INSTALL_SH_URL = 'https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh';
export const INSTALL_PS1_URL = 'https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1';

export type OsKey = 'linux' | 'mac' | 'win';
export type InstallTab = OsKey | 'go';

export const FAQ_ITEMS = [
  {
    q: 'What is ouija?',
    aText:
      'The agent summoning board for your terminal. Run Claude Code, Codex, OpenCode, Gemini CLI, aider or any other coding agent side by side in projects, tabs and splits, and see which one needs you. It also has an agent of its own, ouija chat.',
  },
  {
    q: 'Does it replace Claude Code or Codex?',
    aText:
      'No. Each agent runs as its own real CLI in its own terminal. ouija only gives them a shared home.',
  },
  {
    q: 'Do I need an account or an API key?',
    aText:
      'No. The workspace needs neither. Your agents keep using whatever sign-in they already have.',
  },
  {
    q: 'Which systems does it run on?',
    aText:
      'Linux, macOS and Windows, as a single small Go binary (amd64 and arm64). It is tested with real agents on Linux; macOS and Windows are still untried.',
  },
  {
    q: 'How do I know when an agent needs me?',
    aText:
      'ouija tells you in three ways: a soft tone, a balloon that slides in under an envelope in the tab bar (covering no terminal), and an inbox that lists what you have not opened. Click any of them to go to the agent. Unless the agent reports them itself (ouija status), the states are read from its terminal, so they can be wrong. The tones can be muted with m.',
  },
  {
    q: 'Is it safe to run agents in it?',
    aText:
      'Agents run with your own permissions, as in any terminal; the workspace adds no sandbox. Only ouija chat, the agent that comes with ouija, runs sandboxed.',
  },
  {
    q: 'What happens when I close ouija?',
    aText:
      'Agents restart on the next run, mid-conversation where the agent supports it, but a task in progress is not kept. Closed tabs can be brought back with T.',
  },
  {
    q: 'Is it free?',
    aText: 'Yes. ouija is open source under the MIT license.',
  },
] as const;
