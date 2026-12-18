// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export const EN_US = {
  common: {
    skipToContent: 'Skip to content',
    copy: 'Copy',
    copied: 'Copied',
    close: 'Close',
    theme: 'Theme',
    switchTheme: 'Switch theme',
    switchToLight: 'Switch to light theme',
    switchToDark: 'Switch to dark theme',
    language: 'Language',
    languageSwitcherLabel: 'Switch language',
    languageMenuLabel: 'Available languages',
  },
  pageTitle: {
    home: 'ouija: the agent summoning board',
    features: 'Features — ouija',
    docs: 'Documentation — ouija',
    doc: '{title} — ouija docs',
  },
  pageDescription: {
    home: 'The agent summoning board for your terminal: run Claude Code, Codex or any coding agent side by side in projects, tabs and splits, and see which one needs you. One small binary, no account and no setup.',
    features:
      'Every feature of ouija: projects, tabs, splits, agent states, alerts, Limbo, notes, files, changes, updates, and the optional chat harness with totems and MCP.',
    docs: 'Complete documentation for ouija: workspace guides, own agent harness, CLI & config reference, architecture, and contributing.',
  },
  appSchema: {
    subCategory: 'Terminal workspace for AI coding agents',
    featureList: {
      anyAgent: 'Run Claude Code, Codex, OpenCode, Antigravity, aider or any terminal agent side by side',
      projects: 'Projects with tabs and up to four splits per tab',
      sidebar: 'Sidebar listing every running agent with its state: idle, working, done, error, waiting',
      alerts: 'Notifications: a soft tone, a balloon and an inbox when an agent is done, fails or needs you',
      tabs: 'Pinned tabs and projects, closed tabs that come back, tabs that rest in Limbo and come back with their agents, go-to by name',
      plugins:
        'Plugins for the work around the agents: find and read files, review and commit git changes, see Docker containers and their logs, keep notes for each tab',
      restore: 'Restores the workspace when reopened',
      updates: 'Updates itself from the latest release',
      binary: 'Single Go binary for Linux, macOS and Windows, no account and no API key',
    },
  },
  markdownCopy: {
    features: 'Features',
    everyFeature: 'Every feature',
    install: 'Install',
    linuxMac: 'Linux and macOS',
    windows: 'Windows (PowerShell)',
    installMore: 'Everything else about installing',
    faq: 'FAQ',
    more: 'More',
    documentation: 'Documentation',
    sourceCode: 'Source code',
    forAssistants: 'Summary for assistants',
  },
  analytics: {
    dialogAria: 'Analytics',
    prompt: 'Can we count visits with Google Analytics? It sets cookies. If you say no, nothing is loaded.',
    no: 'No',
    yes: 'Yes',
  },
  nav: {
    sectionsAria: 'Sections',
    home: 'Home',
    features: 'Features',
    files: 'Files',
    alerts: 'Alerts',
    install: 'Install',
    keys: 'Keys',
    docs: 'Docs',
    github: 'GitHub',
  },
  boot: {
    opening: 'opening the workspace…',
    ready: 'ready',
    agentsLine: '3 agents, side by side',
    skip: 'click or press any key to skip',
  },
  hero: {
    starPromptLead: 'Enjoying ouija?',
    starPromptAction: 'Give it a star on GitHub',
    taglinePrefix: 'The agent ',
    taglineEmphasis: 'summoning board.',
    pun: 'oui + ja = yes, yes. Summon your agents.',
    lede: 'Run Claude Code, Codex or any agent side by side in projects, tabs and splits, and see which one needs you.',
    note: 'Tested on Linux, macOS and Windows with real agents.',
    systemTablistAria: 'Your system',
    yourSystem: 'your system',
    askYourAgent: 'Ask your agent',
    agentPasteHint: 'Paste this into Claude Code, Codex or any agent, and it installs ouija for you.',
    latestRelease: 'Latest release',
    starSingular: 'star',
    starPlural: 'stars',
    noAccountNoKey: 'No account, no API key',
    gettingStartedCta: 'Getting started →',
  },
  converge: {
    terminalsLabel: 'Terminals',
    agentsLabel: 'Agents',
    anyTerminal: 'any terminal',
    anyAgent: 'any agent',
    planchetteAria: 'ouija: see it in a terminal',
    playAnimation: 'Play the animation',
    pauseAnimation: 'Pause the animation',
  },
  demo: {
    ariaLabel:
      'Interactive demo of the ouija workspace in Ghostty: three projects with their tabs, the agents of each and what they are doing, Limbo, splits, the plugins for files, changes, containers and notes, and the welcome screen with its fire. The buttons below run short examples.',
    triesLabel: 'See it work:',
    tries: {
      need: 'the agent that needs you',
      pin: 'pin a tab',
      close: 'close it, bring it back',
      goto: 'go to a tab by name',
      tab: 'a new tab',
      sound: 'hear the alerts',
      files: 'send a line to the agent',
      changes: 'review and commit',
      docker: 'look at the containers',
      replay: '↺ start over',
    },
    shotsAria: {
      working:
        'Two projects in the sidebar, claude and codex side by side in the first, and the three running agents listed by project, with what each is doing',
      closing:
        'The question asked before removing a project: how many terminals end, and that files are not touched. Then a closed tab is brought back with T',
      files:
        'A card over the terminals lists the files and shows one in colors. A line is marked, and its place is typed into claude, ready for the question',
      chat: "A reply of ouija's chat with its tools, a failed test's output and the diff it applied",
    },
    // The buttons inside the demo, for screen readers; what the demo shows stays in English.
    controls: {
      foldSidebar: 'Fold the sidebar',
      showSidebar: 'Show the sidebar',
      projectsAndAgents: 'Projects and agents',
      pinProject: 'Pin the project',
      closeProject: 'Close the project',
      newTab: 'New tab',
      bringTabBack: 'Bring the tab back',
      closeTerminal: 'Close the terminal',
      closeSplit: 'Close the split',
      notifications: 'Notifications',
      closeLimbo: 'Close Limbo',
      forget: 'Forget {name}',
      changeAutoRest: 'Change auto-rest',
      lowerVolume: 'Lower the volume',
      raiseVolume: 'Raise the volume',
      volumeLevel: 'Volume {level}',
      closeFiles: 'Close the files',
      closeChanges: 'Close the changes',
      mark: 'Mark {name}',
      closeDocker: 'Close docker',
      copyAddress: 'Copy the address',
      cpu: 'CPU',
      memory: 'Memory',
      closeLiber: 'Close liber',
      tabNotes: 'Notes of this tab',
      closePlugins: 'Close plugins',
      close: 'Close',
      clear: 'Clear',
      hide: 'Hide',
    },
  },
  agents: {
    label: 'Any agent you can summon in a terminal:',
    yourShell: 'your shell',
  },
  freedom: {
    eyebrow: 'Nothing locked in',
    titleLine1: 'Any terminal. Any agent.',
    titleLine2: 'No IDE required.',
    sub: 'Run your agents, read the code and send them the exact line, all in ouija. Keep the tools you already like.',
    cards: {
      terminal: {
        title: 'Any terminal',
        text: 'Ghostty, GNOME, Terminator or the one you already use, with your font and background.',
      },
      agent: {
        title: 'Any agent',
        text: 'claude, codex, agy, aider or any other that runs in a terminal. Several at once, side by side.',
      },
      editor: {
        title: 'Your editor',
        text: 'Open a file in vim, helix or whatever `$EDITOR` says, in a tab of ouija. Or in an app of your system.',
      },
    },
  },
  homeFeatures: {
    eyebrow: 'Workspace',
    title: 'A home for restless agents.',
    sub: 'Projects, splits, alerts and restore: the board keeps every agent in reach.',
    cta: 'See every feature',
  },
  files: {
    eyebrow: 'Files',
    title: 'Read the code. Tell the agent.',
    sub: 'Find a file, read it and send the exact line to your agent, without leaving the terminal. To edit it, open it in your own editor.',
    steps: {
      find: {
        title: 'Find it',
        text: 'Click `files` or press [[Alt+Shift+E]]. The files your terminal just named come first.',
      },
      read: {
        title: 'Read it',
        text: 'In colors, over your terminals, which stay as they were. Click a line to mark it.',
      },
      send: {
        title: 'Send it',
        text: '[[Enter]] types the file, the line or the folder into the agent. Nothing is sent until you press it there.',
      },
    },
  },
  alerts: {
    eyebrow: 'Notifications',
    title: 'Hear who is calling.',
    sub: 'Run five agents and watch one. ouija tells you when another is done, fails or needs you, with a tone, a balloon and an inbox. Nothing covers the terminal you work in.',
    cards: {
      tone: {
        title: 'A tone',
        text: 'Three notes rising when it is done, two falling when it fails, a double knock when it needs you. Soft, and made by ouija itself, so it is the same on every system.',
      },
      balloon: {
        title: 'A balloon',
        text: 'It slides in under the bell, so it covers no terminal, waits while the mouse is over it and leaves by itself. Click it to go to the agent.',
      },
      inbox: {
        title: 'An inbox',
        text: 'The bell counts what you have not opened. Press [[Alt+Shift+I]] anywhere to list it, newest first, and go to any agent with a click or [[Enter]].',
      },
    },
  },
  install: {
    eyebrow: 'Install',
    title: 'Summon it in one command.',
    tabsAria: 'Your system',
    tabs: {
      askAgent: 'Ask your agent',
      fromSource: 'From source',
    },
    comments: {
      noSudo: '# no sudo: it goes to ~/.local/bin',
      powershell: '# PowerShell, no administrator rights',
      agentsList: '# Claude Code, Codex, OpenCode, Antigravity, aider…',
    },
    pasteTitle: 'paste into your agent',
    notes: {
      unixPrefix: 'Verified against `SHA256SUMS`. amd64 and arm64.',
      downloadByHand: 'Download by hand',
      winPrefix: "Open a new terminal afterwards. The agent's bash tool needs",
      winLink: 'Git for Windows',
      aiPrefix: 'Your agent runs the installer with no questions, checks it and asks before changing your `PATH`.',
      aiLink: 'What it does',
      goPrefix: 'Without `make`: `go install ./cmd/ouija ./cmd/ouija-mcp`.',
      goLink: 'Install guide',
    },
    steps: {
      install: {
        title: 'Install',
        text: 'Copy the command above into your terminal, or hand the text to your agent.',
      },
      open: {
        title: 'Open ouija in your project',
        text: 'Run these two lines in your terminal.',
      },
      click: {
        title: 'Click an agent',
        text: "Use any agent you like: click *claude*, *codex*, *opencode* or any other one ouija finds on your machine. It starts inside your project. That's it.",
      },
    },
  },
  keys: {
    eyebrow: 'Keys',
    title: 'Spell it out.',
    sub: '[[Ctrl+Q]] leaves a terminal for the board. [[?]] there lists every key.',
    referencePrefix: 'Every key and mouse action:',
    referenceLink: 'CLI reference',
    items: {
      switchTab: 'Previous or next tab',
      switchProject: 'Previous or next project',
      needAgent: 'Go to the agent that needs you',
      newItem: 'New project, tab or split',
      pin: 'Pin the tab, or the project',
      reopen: 'Bring back a closed tab, or choose one',
      limbo: 'Rest a tab in Limbo, then invoke it back',
      goto: 'Go to a project or tab by name',
      find: "Find text in the terminal's output",
      files: 'Look at a file and send it to the agent',
      changes: 'See what changed, and commit',
      docker: 'See your containers and their logs',
      liber: 'Write notes for the tab',
      plugins: 'Turn plugins on or off',
      inbox: 'Open what the agents told you',
      zoom: 'Zoom one terminal of a split',
    },
  },
  roadmap: {
    eyebrow: 'Roadmap',
    title: 'What comes next.',
    items: {
      worktrees: {
        title: 'One branch per agent',
        text: 'Each agent works in its own git worktree, so none steps on another. See every diff and keep the one you like.',
      },
      race: {
        title: 'Agents race',
        text: 'Send the same task to claude, codex and agy side by side, then compare what each one did.',
      },
      phone: {
        title: 'Answer from your phone',
        text: 'When an agent needs you, the alert reaches your phone and you approve or reply from there.',
      },
      persist: {
        title: 'Agents that keep going',
        text: 'Close ouija and your agents keep working, so a long task survives.',
      },
    },
  },
  harness: {
    eyebrow: 'Also included',
    title: 'ouija has an agent of its own.',
    sub: 'Run `ouija setup` once, then `ouija chat` in any terminal of the workspace, like you would `claude` or `codex`.',
    points: {
      chat: {
        title: 'Chat',
        text: 'Talk to your project in the terminal. Every edit waits for your OK.',
      },
      sandboxed: {
        title: 'Sandboxed',
        text: 'On Linux and macOS, by default its commands have no network and write only in the project.',
      },
      anyModel: {
        title: 'Any model',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode, or free local models with Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Ready-made commands, like `ouija review` and `ouija task`. Each step is code, so the model cannot skip it.',
      },
      inEditor: {
        title: 'In your editor',
        text: 'Use the totems from Claude Code, Cursor or OpenCode (via MCP).',
      },
    },
    links: {
      chat: 'Chat →',
      totems: 'Totems →',
      security: 'Security →',
    },
  },
  faq: {
    eyebrow: 'Questions',
    title: 'Ask the board.',
    categoryAria: 'FAQ category',
    filters: {
      workspace: 'Workspace',
      harness: 'Harness',
      all: 'All',
    },
    tags: {
      workspace: 'Workspace',
      harness: 'Harness',
      general: 'General',
    },
    items: {
      'what-is-ouija': {
        q: 'What is ouija?',
        aText:
          'The agent workspace for your terminal. Run Claude Code, Codex, OpenCode, Antigravity, aider or any other coding agent side by side in projects, tabs and splits, and see which one needs you. It also ships an optional agent of its own (ouija chat).',
      },
      'replaces-agents': {
        q: 'Does it replace Claude Code or Codex?',
        aText:
          'No. Each agent runs as its own real CLI in its own terminal, with the same commands and login you already use. ouija only gives them a shared home.',
      },
      'which-agents': {
        q: 'Which agents work with it?',
        aText:
          'Any command that runs in a terminal: claude, codex, opencode, agy, aider, a dev server or a plain shell. ouija detects agents found on your PATH, and you can add a custom command with "ouija agents add <name>".',
      },
      plugins: {
        q: 'Can I review the changes of my agents in it?',
        aText:
          'Yes. The last line of the workspace has plugins: changes reviews the diff and commits, files finds and reads your code, docker shows your containers and their logs, and liber keeps notes for each tab. Press w on the board to turn off the ones you do not use.',
      },
      'account-key': {
        q: 'Do I need an account or an API key?',
        aText:
          'The workspace needs neither. Your agents keep using whatever sign-in they already have. Only the optional ouija chat/totems need a provider key, or a local Ollama (no key).',
      },
      'needs-me': {
        q: 'How do I know when an agent needs me?',
        aText:
          'A soft tone, a balloon in the tab bar, and an inbox show what needs you; click any of them to jump to the agent. States are read from the terminal unless the agent reports them with "ouija status", so they can be wrong. Press m to mute the sound and bell.',
      },
      close: {
        q: 'What happens when I close ouija?',
        aText:
          'Agents restart on the next run and resume their conversation when supported, but a task in progress is not preserved. A closed tab can be brought back with T. A tab rested in Limbo ends its agents to free memory and comes back when you invoke it.',
      },
      updates: {
        q: 'Does ouija update by itself?',
        aText:
          'Yes. A release install checks for updates and downloads the new version in the background, then shows "Update ready" (press u to apply, or restart; on Windows, reopen). You can also run "ouija update" (--check/--rollback) or set "update" to "notify" or "off" in config.',
      },
      uninstall: {
        q: 'How do I uninstall it?',
        aText:
          'Run `ouija uninstall`. It asks first, then removes the programs, the PATH line and the icon font that ouija installed. Your settings and projects stay, and it says where they are.',
      },
      safe: {
        q: 'Is it safe? Does the workspace touch my files?',
        aText:
          'Workspace agents run with your normal terminal permissions (files and network), like in any terminal; the workspace adds no sandbox. Only ouija chat, the optional harness agent, runs sandboxed. Removing a project never touches your files.',
      },
      saved: {
        q: 'What does the workspace save?',
        aText:
          'It saves your projects, tabs, names, terminal folders, and which agent/flags ran so they can be restored. It does not save terminal output or what you typed into agents.',
      },
      cost: {
        q: 'Is it free? Do I pay for API usage?',
        aText:
          'ouija is free and open source (MIT). Your coding agents use the accounts/logins you already have. The optional ouija chat uses the provider or local Ollama you configure.',
      },
      systems: {
        q: 'Which systems does it run on?',
        aText:
          'Linux, macOS and Windows, as a single small Go binary: amd64 and arm64 on Linux and macOS, amd64 on Windows. It is tested with real agents on Linux; macOS and Windows are still untried.',
      },
      harness: {
        q: 'What is ouija chat / the harness?',
        aText:
          'An optional agent that ships with ouija: a chat TUI, Go totems (task, review, doc, sticker), and MCP integration for editors. It runs in your project and is the only part sandboxed by ouija.',
      },
      totems: {
        q: 'What are totems?',
        aText:
          'Built-in workflows written as Go code, not prompt files: `task`, `review`, `doc`, and `sticker`. Their steps run in code, so they are testable and do not depend on the model remembering every step. You can also create your own.',
      },
      'harness-setup': {
        q: 'Do I need setup to use chat or totems?',
        aText:
          'Yes. Run `ouija setup` once to pick a provider/model and API key (or use local Ollama with no key). Then use `ouija chat` or run a totem like `ouija review` inside your project (`ouija init` is optional for per-project config).',
      },
      mcp: {
        q: 'Can I use totems in my editor?',
        aText:
          'Yes. `ouija mcp install` registers ouija with Claude Code, Cursor, or OpenCode, so you can call totems as MCP tools from your editor.',
      },
    },
  },
  footer: {
    madeWithTemplate: 'made with {heart} by the {org} community',
    loveLabel: 'love',
    legalTail: 'ouija · oui + ja = yes, yes · ',
    nav: {
      features: 'Features',
      github: 'GitHub',
      docs: 'Docs',
      changelog: 'Changelog',
      releases: 'Releases',
      security: 'Security',
    },
  },
  featuresPage: {
    eyebrow: 'Features',
    title: 'What ouija does.',
    intro: 'Run agents side by side, see who needs you, keep your work and edit files without leaving the terminal.',
    statsAria: 'At a glance',
    stats: {
      agentStates: 'agent states',
      splitsPerTab: 'splits per tab',
      plugins: 'plugins',
      smallBinary: 'small binary',
    },
    installCta: 'Install ouija',
    docsCta: 'Read the docs',
    chaptersNavAria: 'Feature chapters',
    demoTabsAria: 'Screens of ouija',
    demoTabs: {
      agents: 'Agents',
      safety: 'Safety',
      files: 'Files',
      chat: 'Chat',
    },
    groups: {
      workspace: {
        navLabel: 'Workspace',
        hint: 'Any CLI, mouse and find',
        eyebrow: 'The board',
        title: 'Projects, tabs and splits',
        description:
          'Put each agent in its own project, tab or pane. The terminal behaves like a terminal: mouse, find, resize and the keys you already use.',
      },
      attention: {
        navLabel: 'Alerts',
        hint: 'States, alerts and inbox',
        eyebrow: 'The sidebar',
        title: 'See who needs you',
        description:
          'The sidebar shows what every agent is doing. Jump to the one that is waiting, mute the noise and keep the calls you want.',
      },
      safety: {
        navLabel: 'Safety',
        hint: 'Pins, restore and Limbo',
        eyebrow: 'Nothing lost',
        title: 'Close, rest and come back',
        description:
          'Pin what you keep, confirm before closing running work, rest idle tabs and restore the whole board when you reopen ouija.',
      },
      plugins: {
        navLabel: 'Plugins',
        hint: 'Files, changes, docker and notes',
        eyebrow: 'The toolbar',
        title: 'Plugins for the work around the agents',
        description:
          'Read files and send the exact line, review and commit changes, watch your containers and keep notes for each tab. Turn each plugin on or off per project.',
      },
      setup: {
        navLabel: 'Install',
        hint: 'Updates, icons and the binary',
        eyebrow: 'Setup',
        title: 'Small and always current',
        description:
          'Keep the binary current, sharpen the icons with a Nerd Font and run one small binary on Linux, macOS and Windows.',
      },
      harness: {
        navLabel: 'Chat',
        hint: 'Chat, sandbox and totems',
        eyebrow: 'Optional',
        title: "ouija's own agent",
        description:
          'An optional chat, sandboxed by default, with Go workflows called totems and an MCP server for your editor.',
      },
    },
    items: {
      'any-agent': {
        title: 'Any agent',
        text: '`claude`, `codex`, `opencode`, `agy`, `aider`, a dev server or a plain shell. Each runs as the real CLI it already is.',
      },
      projects: {
        title: 'Projects as workspaces',
        text: 'Each project keeps its own tabs, named after its folder or as you like, with the git branch beside it.',
      },
      splits: {
        title: 'Up to four, side by side',
        text: 'One writes, another reviews. Split a tab into up to four terminals and give each agent its own.',
      },
      'real-terminal': {
        title: 'A real terminal',
        text: 'Colors, scrollback with the wheel, paste, [[Shift+Enter]], and your own terminal background.',
      },
      mouse: {
        title: 'Mouse too',
        text: 'Click tabs, buttons and `×`. Drag to reorder, or drag over text to copy, without leaving the board.',
      },
      find: {
        title: 'Find text',
        text: '[[f]] or [[Ctrl+F]] searches the output of the terminal you are in, without leaving it.',
      },
      'go-to': {
        title: 'Go to by name',
        text: 'Press [[/]] and type the name of a project or tab; ouija takes you there without hunting through the bar.',
      },
      'make-it-fit': {
        title: 'Make it fit',
        text: 'Zoom one terminal with [[z]], resize a split with [[<]] [[>]] [[-]] [[+]], and even it out with [[=]].',
      },
      'rename-reorder': {
        title: 'Rename and reorder',
        text: 'Rename a tab or project in place with [[r]] or [[R]], drag them into order, and hide the sidebar with [[b]].',
      },
      states: {
        title: 'Know who is calling',
        text: 'The sidebar lists every agent by project and says whether it is idle, working, done, stuck on an error or waiting for you.',
      },
      jump: {
        title: 'Jump to the one that needs you',
        text: 'Press [[a]] and ouija takes you straight to the agent that is waiting, wherever it is.',
      },
      alerts: {
        title: 'Alerts',
        text: 'A soft tone, a balloon and an inbox tell you when an agent is done, fails or needs you. Nothing covers the terminal you work in.',
      },
      inbox: {
        title: 'An inbox, not a mystery',
        text: 'The envelope counts what you have not opened. Press [[Alt+Shift+I]] anywhere to list it, newest first.',
      },
      mute: {
        title: 'Mute and volume',
        text: '[[m]] mutes the bell and the sound; [[[]] and [[]]] change the volume of the tones.',
      },
      pins: {
        title: 'Pin what you keep',
        text: 'A pinned tab or project stays first and will not close by accident: unpin it first.',
      },
      'close-guard': {
        title: 'Nothing closes by surprise',
        text: 'Closing a terminal, tab or project that still runs asks first, and your files are never touched.',
      },
      'closed-tabs': {
        title: 'Closed tabs come back',
        text: '[[T]] brings back the tab you closed last, and [[C]] lets you choose which one.',
      },
      restore: {
        title: 'Comes back as you left it',
        text: 'Reopen ouija and your projects, tabs and folders are restored. Your agents start again in the conversations they were in.',
      },
      limbo: {
        title: 'Rest in Limbo',
        text: '[[o]] rests the active tab in Limbo: its agents end and free their memory. [[O]] brings it back, with the agents in their conversations. Only tabs with agents can rest, and the old screen does not come back.',
      },
      'idle-rest': {
        title: 'Rest what can wait',
        text: 'When the agents of a tab stay quiet and out of sight for a while (two hours by default), ouija asks whether to rest it, so memory does not pile up.',
      },
      files: {
        title: 'Look at the code',
        text: '`files` ([[e]] or [[Alt+Shift+E]]) opens a card to find, browse and read the project\'s files over your terminals, which stay as they were.',
      },
      'send-line': {
        title: 'Send the exact line',
        text: "[[Enter]] types the file, the line or the folder you picked into the agent's prompt. Nothing is sent until you press Enter there.",
      },
      changes: {
        title: 'Changes and commits',
        text: '[[g]] or [[Alt+Shift+G]] reviews what changed, shows the history as a graph and commits, without leaving ouija.',
      },
      plugins: {
        title: 'Plugins',
        text: '[[w]] turns the plugins of the last line on or off: files, changes, docker and liber. The choice is kept between runs.',
      },
      docker: {
        title: 'Docker',
        text: 'The `docker` plugin lists the containers of the machine, follows their logs, opens a shell inside them and starts, stops or restarts them.',
      },
      liber: {
        title: 'Notes for every tab',
        text: '`liber` ([[B]] or [[Alt+Shift+L]]) keeps a page of your own notes for each tab. It rests in Limbo and comes back with it.',
      },
      updates: {
        title: 'Stays up to date',
        text: 'An installed release downloads the next one on its own. Press [[u]] to restart into it, or run `ouija update` to do it by hand.',
      },
      'nerd-font': {
        title: 'Sharper icons',
        text: 'With a Nerd Font the buttons are sharper and all of a size. Without one, the same buttons show plain symbols every terminal can draw.',
      },
      'one-binary': {
        title: 'One small binary',
        text: 'Written in Go, for Linux, macOS and Windows. Linux is where it is tested most. The workspace needs no account and no API key: your agents keep their own logins.',
      },
      chat: {
        title: 'Chat',
        text: 'Talk to your project in the terminal. Every edit waits for your OK, and the diff is shown before it is applied.',
      },
      sandbox: {
        title: 'Sandboxed',
        text: 'On Linux and macOS its commands have no network and write only in the project. Secrets are refused to its tools.',
      },
      'any-model': {
        title: 'Any model',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode, or free local models with Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Ready-made workflows like `ouija task`, `review`, `doc` and `sticker`. Each step is code, so the model cannot skip it.',
      },
      knowledge: {
        title: 'Project knowledge',
        text: '`ouija learn` saves a fact the chat and the `task` totem can use. `ouija generate totem` scaffolds your own.',
      },
      mcp: {
        title: 'In your editor',
        text: '`ouija mcp install` offers the totems to Claude Code, Cursor and OpenCode.',
      },
      'setup-trust': {
        title: 'Config you can trust',
        text: '`setup` and `init` ask a few questions and write your config; `trust` approves a project config you did not write; `doctor` checks that everything is wired.',
      },
    },
  },
  docs: {
    shell: {
      sidebarAria: 'Documentation sidebar',
      footerText: 'ouija documentation · MIT licensed · built by discorgento',
      footerAria: 'Documentation footer',
      writingDocs: 'Writing docs',
      issues: 'Issues',
      security: 'Security',
    },
    header: {
      openNavAria: 'Open documentation navigation',
      docs: 'Docs',
      searchAria: 'Search documentation',
      searchPlaceholder: 'Search docs…',
      globalNavAria: 'Global',
      home: 'Home',
      github: 'GitHub',
    },
    appbar: {
      navAria: 'Documentation navigation',
      back: 'Back',
      backAria: 'Back to home',
      menu: 'Menu',
      menuAria: 'Open documentation menu',
      search: 'Search',
      searchAria: 'Search documentation',
      docs: 'Docs',
      github: 'GitHub',
    },
    sidebar: {
      navAria: 'Documentation',
      overview: 'Overview',
      community: 'Community',
      issues: 'Issues',
      pullRequests: 'Pull requests',
      changelog: 'Changelog',
      drawerAria: 'Documentation navigation',
      drawerTitle: 'Documentation',
      closeNavAria: 'Close navigation',
    },
    groups: {
      Start: 'Start',
      Workspace: 'Workspace',
      'Own agent (Harness)': 'Own agent (Harness)',
      'Reference & Trust': 'Reference & Trust',
      'Extending & Contributing': 'Extending & Contributing',
    },
    quadrants: {
      Tutorial: 'Tutorial',
      'How-to': 'How-to',
      Reference: 'Reference',
      Explanation: 'Explanation',
    },
    audiences: {
      user: 'user',
      developer: 'developer',
      reference: 'reference',
      explanation: 'explanation',
    },
    entries: {
      'getting-started': {
        title: 'Getting started',
        navLabel: 'Getting started',
        summary: 'From zero to your agents running side by side in a few minutes.',
      },
      install: {
        title: 'Install',
        navLabel: 'Install',
        summary: 'One command or your agent, then updates, uninstall, pre-built archives and build provenance.',
      },
      icons: {
        title: 'Icons',
        navLabel: 'Icons',
        summary: 'Sharper icons with a Nerd Font: which terminals show them, what is installed and how to undo it.',
      },
      workspace: {
        title: 'Use the workspace',
        navLabel: 'Use the workspace',
        summary:
          'Projects, tabs, splits, pins, Limbo, agent states, notifications, session restore, and the plugins: files, changes, docker and liber.',
      },
      files: {
        title: 'Look at and edit files',
        navLabel: 'Files & editor',
        summary: 'Find, copy, search, edit and save files without leaving the workspace.',
      },
      troubleshooting: {
        title: 'Fix common problems',
        navLabel: 'Fix common problems',
        summary: 'Keys that do nothing, wrong agent states, icons, agents that do not come back, and copying.',
      },
      configure: {
        title: 'Setup & config',
        navLabel: 'Configure',
        summary: 'ouija setup, ouija init, config layers, and provider API keys.',
      },
      chat: {
        title: 'Use the chat TUI',
        navLabel: 'Chat TUI',
        summary: 'Approvals, permissions, queueing, and interactive chat sessions.',
      },
      'run-totems': {
        title: 'Run a totem',
        navLabel: 'Run a totem',
        summary: 'Built-in Go totems (task, review, doc, sticker) and per-run stats.',
      },
      'integrate-mcp': {
        title: 'MCP integration',
        navLabel: 'MCP integration',
        summary: 'Expose ouija totems in Claude Code, Cursor, or OpenCode.',
      },
      totems: {
        title: 'Totems',
        navLabel: 'Totems explained',
        summary: 'Why a totem is compiled Go, what the engine gives you, and when to use it.',
      },
      cli: {
        title: 'CLI reference',
        navLabel: 'CLI & keys',
        summary: 'Every command, flag, keyboard shortcut, mouse action, and exit code.',
      },
      'config-schema': {
        title: 'Config schema',
        navLabel: 'Config schema',
        summary: 'Global, project, and engine JSON schema plus configuration merge priority.',
      },
      environment: {
        title: 'Environment variables',
        navLabel: 'Environment',
        summary: 'Every environment variable ouija reads, with practical examples.',
      },
      'trace-schema': {
        title: 'Trace schema',
        navLabel: 'Trace schema',
        summary: 'Perfetto JSON trace format for --trace-file.',
      },
      security: {
        title: 'Security model',
        navLabel: 'Security model',
        summary: 'Workspace permissions vs. the optional harness five defense layers and accepted risks.',
      },
      architecture: {
        title: 'Architecture',
        navLabel: 'Architecture',
        summary: 'Packages, data flow, workspace internals, and engine pipeline.',
      },
      'file-editor': {
        title: 'The file editor',
        navLabel: 'File editor',
        summary: 'How the files card reads, edits and saves, and why it is built this way.',
      },
      engine: {
        title: 'Engine',
        navLabel: 'Engine',
        summary: 'ReAct loop, streaming, budget tracking, providers, and context limits.',
      },
      'add-totem': {
        title: 'Adding a totem',
        navLabel: 'Add a totem',
        summary: 'Author a new compiled Go totem inside or outside the repository.',
      },
      'add-provider': {
        title: 'Adding a provider',
        navLabel: 'Add a provider',
        summary: 'Implement a new LLM backend adapter.',
      },
      contribute: {
        title: 'Contribute',
        navLabel: 'Contribute',
        summary: 'Development workflow, code conventions, commits, and CI test suites.',
      },
      'writing-docs': {
        title: 'Writing docs',
        navLabel: 'Writing docs',
        summary: 'Style guide, Diátaxis structure, local preview, link checks, and i18n-ready authoring.',
      },
    },
    search: {
      dialogAria: 'Search documentation',
      placeholder: 'Search guides, commands, keys, config…',
      inputAria: 'Search documentation',
      closeAria: 'Close search',
      resultsAria: 'Search results',
      emptyTitle: 'No matches for "{query}".',
      emptyHint: 'Try "limbo", "split", "sandbox", or "Alt+Shift".',
      footerNavigate: 'navigate',
      footerOpen: 'open',
      footerClose: 'close',
      hubButton: 'Search commands, shortcuts, or guides',
    },
    toc: {
      onThisPage: 'On this page',
    },
    prose: {
      screenshotPreview: 'Screenshot preview',
      screenshot: 'Screenshot',
      closePreviewAria: 'Close image preview',
    },
    article: {
      audienceLabel: 'Audience: {audience}',
      readTime: '{minutes} min read',
      editOnGithub: 'Edit / view on GitHub',
      pagerAria: 'Page navigation',
      previous: 'Previous',
      next: 'Next',
      englishNoticeTitle: 'This page is not translated yet',
      englishNoticeBody:
        'The menu, titles and interactive guides are in your language, but the text of this page is still in English. The pages that are translated show in your language.',
    },
    hub: {
      home: 'Home',
      docs: 'Docs',
      title: 'ouija documentation',
      lead: 'Run Claude Code, Codex, OpenCode, or any terminal agent side by side in projects, tabs, and splits—with a live sidebar, notifications, and an optional sandboxed harness.',
      startCta: 'Start in 2 minutes',
      firstStepsTitle: 'First 3 steps',
      firstSteps: {
        install: {
          title: 'Install the binary',
          text: 'One script for Linux/macOS or PowerShell on Windows, verified by SHA256.',
        },
        run: {
          title: 'Run your first agents',
          text: 'Open a project, start an agent, split a second one beside it, and reopen later.',
        },
        master: {
          title: 'Master the workspace',
          text: 'Review and commit changes, rest tabs in Limbo, and use agent hooks for exact states.',
        },
      },
      twoPartsTitle: 'Two parts, one binary',
      coreWorkspaceTitle: 'Core workspace (bare `ouija`)',
      coreWorkspaceBody:
        'Projects, tabs, up to four terminals side by side, agent states, notifications, Limbo, session restore, and plugins for files, git changes, Docker and notes. Requires no account and no API key; agents keep their own logins and run with your normal terminal permissions.',
      optionalHarnessTitle: 'Optional built-in harness (`ouija chat` & totems)',
      optionalHarnessBody:
        'An interactive chat TUI, Go-authored workflows (`task`, `review`, `doc`, `sticker`), and MCP server—protected by five security layers and a provider key (or local Ollama).',
      pluginsTitle: 'Work without leaving the workspace',
      pluginsNote: 'Each button on the last line opens a card over your terminals, which go on running under it.',
      guidesTitle: 'Guides & reference',
      minSuffix: 'min',
      collabTitle: 'Collaborate on ouija & its docs',
      collabNote:
        'All documentation lives in `docs/` as MIT-licensed Markdown and feeds both GitHub and this site. UI and site localization supports EN_US, PT_BR, and ES_ES.',
      collabLinks: {
        writingDocsTitle: 'Writing docs',
        writingDocsDesc: 'Style guide, Diátaxis structure, local preview, and i18n-ready authoring.',
        contributeTitle: 'Contribute to ouija',
        contributeDesc: 'Workflow, Go conventions, Conventional Commits, and CI checks.',
        issuesTitle: 'Open an issue on GitHub',
        issuesDesc: 'Report a bug, unclear doc, or propose a feature or totem.',
        pullsTitle: 'Pull requests & reviews',
        pullsDesc: 'Submit documentation improvements or code changes for review.',
        guideBadge: 'Guide',
      },
    },
    plugins: {
      onBoardPrefix: 'on the board, or',
      items: {
        files: 'Find and read a file, and send it, a line or a folder to your agent.',
        changes: 'Review the diff, commit, pull and push, switch or merge branches.',
        docker: 'See your containers, their logs and what they take; start, stop, limit or open a shell in one.',
        liber: 'Keep a page of notes for each tab. Agents never see it.',
        plugins: 'Turn the others on or off. One that is off runs nothing.',
      },
    },
    enhancements: {
      copyCommandAria: 'Copy command',
      guidePathAria: 'Guide path',
      coreWorkspaceBadge: 'Core workspace · {range}',
      noAccountNoKey: 'No account, no API key',
      optionalHarnessBadge: 'Optional harness · {range}',
      requiresKeyOrOllama: 'Requires provider key or Ollama',
      stepSingle: 'Step {num}',
      stepRange: 'Steps {first}–{last}',
      statesAria: 'Agent states and navigation',
      statesHead: 'Sidebar & notification states',
      statesJumpPrefix: 'Jump to next needing you:',
      statesOr: 'or',
      statesDesc: {
        idle: 'Quiet at prompt',
        working: 'Generating or running tools',
        done: 'Finished, unread (3 rising notes)',
        error: 'Ended on error (2 falling notes)',
        waiting: 'Needs approval/input (double knock)',
      },
      jumpPills: {
        splits: 'Splits & resize',
        pins: 'Pins',
        limbo: 'Limbo',
        hooks: 'Agent hooks',
        copy: 'Copy text',
        restore: 'Session restore',
        limits: 'Limits',
        troubleshooting: 'Fix common problems',
      },
      pluginsWidgetAria: 'Plugins of the workspace',
      pluginsWidgetHead: 'Plugins on the last line',
      pluginsWidgetSub: 'Click one, or use its key',
      shortcutsAria: 'Interactive shortcut filter',
      shortcutsTitle: 'Workspace key & mouse cheat sheet',
      shortcutsPlaceholder: 'Filter keys or actions (limbo, split…)',
      shortcutsFilterInputAria: 'Filter shortcuts',
      shortcutsFilterModeAria: 'Filter by mode',
      shortcutsTableAria: 'Filtered shortcuts',
      shortcutsCols: {
        where: 'Where',
        key: 'Key',
        mouse: 'Mouse',
        action: 'Action',
      },
      shortcutsEmpty: 'No shortcuts match "{query}".',
      shortcutsModes: {
        All: 'All',
        Board: 'Board',
        Both: 'Both',
        Terminal: 'Terminal',
        'Limbo list': 'Limbo list',
      },
      precedenceAria: 'Configuration merge order',
      precedenceHead: 'Merge priority (highest to lowest)',
      precedenceLink: 'See rules ↓',
      precedenceLayers: {
        project: {
          label: 'Project config',
          detail: '.ouija/config.json, or the file given with --config',
        },
        global: {
          label: 'Global config',
          detail: '~/.config/ouija/config.json, written by ouija setup',
        },
        defaults: {
          label: 'Built-in defaults',
          detail: 'what applies when neither sets it',
        },
      },
      precedenceNote:
        "Some of a project's keys apply only after `ouija trust`. For one run, `OUIJA_THEME` and `OUIJA_UPDATE` replace `theme` and `update`.",
      securityAria: 'Security boundary summary',
      securityWorkspaceTitle: 'Workspace (`ouija`) — Not sandboxed',
      securityWorkspaceBody:
        'External agents (`claude`, `codex`, `opencode`) run with your normal terminal permissions for files and network.',
      securityHarnessTitle: 'Optional harness (`ouija chat` / totems) — {count} layers',
      securityHarnessBody:
        'Tool calls pass through filesystem confinement, protected paths, approvals, OS bash sandbox, and loop detection.',
      writingAria: 'Documentation contribution workflow',
      writingSteps: {
        edit: {
          title: 'Edit the single source in `docs/*.md`',
          text: 'Every page on this site compiles directly from `docs/` at build time. Add or update Markdown there and register new pages in `site/src/lib/docs-manifest.ts`.',
        },
        preview: {
          title: 'Preview locally in the web docs',
          text: 'Run `cd site && npm run dev` to check typography, callouts, tables, code highlighting, and dark/light themes.',
        },
        verify: {
          title: 'Verify relative links & static build',
          text: 'CI runs `internal/doccheck` on the links and anchors of the docs and of this site, and on CLI/config coverage, plus Next.js lint, typecheck, and export build.',
        },
      },
      writingCodeLabel: 'verify docs & site',
      writingCalloutTitle: 'Site & docs i18n workflow',
      writingCalloutBody:
        'Site UI and navigation support `EN_US`, `PT_BR`, and `ES_ES` (see `site/I18N.md`). Keep long technical prose inside `docs/` Markdown files rather than TSX components, stick to relative `.md` links, and keep one reader intent per page.',
      harnessFlowAria: 'Harness workflow',
      harnessFlow: {
        configure: '1. Configure provider',
        chat: '2. Chat TUI',
        totems: '3. Run totems',
        mcp: '4. Connect via MCP',
        whyGo: 'Why totems are Go',
      },
    },
  },
} as const;
