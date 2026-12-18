// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useCallback, useEffect, useRef, useState, type CSSProperties, type MouseEvent } from 'react';
import { GhosttyBar, Icon } from './Icons';
import { FilesCard, sendText, type CardState } from './FilesCard';
import { EnvelopeIcon, NotifierOverlay } from './NotifierOverlay';
import {
  ChangesCard,
  changedCount,
  commit,
  DockerCard,
  FRESH_DOCKER,
  FRESH_GIT,
  LiberCard,
  PluginBar,
  PluginsCard,
  runningCount,
  type PluginKey,
} from './Plugins';
import { LIMBO, OTHER_PROJECTS, type ProjectKey } from './projects';
import { Feedback, PaneName, SideFoot, SoundControls } from './SideParts';
import { AGENT_COLORS, AgentDot, renderLines, StatusWord, TerminalPaneBody } from './TerminalScreens';
import type { AgentStatus, DemoMode, DemoTab, NotificationItem, NotifyKind, SceneKey, TabKind, TermLine } from './types';
import { useNotifier } from './useNotifier';
import { Welcome } from './Welcome';
import { TOUR_EVENT } from '@/lib/constants';
import { formatMessage, useMessages } from '@/lib/i18n';

const PRIO: Record<AgentStatus, number> = { waiting: 4, working: 3, done: 2, idle: 1, error: 1 };

// what the other projects' agents say, one at a time, once the projects show:
// [after ms, kind, agent, project, task]. The tour's own alert comes last.
const LATER_NOTES: readonly [number, NotifyKind, string, ProjectKey, string][] = [
  [3000, 'waiting', 'claude', 'shop-api', 'add a test for the checkout'],
  [9000, 'done', 'codex', 'landing-page', 'redo the hero section'],
  [13000, 'done', 'opencode', 'shop-api', 'speed up the product search'],
];

const ANSWERS: Record<string, (q: string) => [number, TermLine[], AgentStatus?][]> = {
  claude: (q) => {
    const f = ((q.match(/[a-z]{3,}/i) || ['main'])[0]).toLowerCase() + '.go';
    return [
      [500, [[{ text: "● I'll look at the code." }], [{ text: '  └ Read 3 files', cls: 'c-dim' }]]],
      [
        1400,
        [
          [{ text: `● Edit src/${f}` }],
          [{ text: '  ' }, { text: '└', cls: 'c-dim' }, { text: ' ' }, { text: '+12', cls: 'c-ok' }, { text: ' ' }, { text: '-2', cls: 'c-dim' }],
        ],
      ],
      [2200, [[{ text: '● Running the tests…' }]]],
      [
        2900,
        [
          [{ text: '  ' }, { text: '└', cls: 'c-dim' }, { text: ' ' }, { text: '✓ 48 passed', cls: 'c-ok' }],
          [{ text: '? Apply the changes? (y/n)', cls: 'c-warn' }],
        ],
        'waiting',
      ],
    ];
  },
  codex: () => [
    [500, [[{ text: '•', cls: 'c-ok' }, { text: ' Exploring the repo' }]]],
    [
      1400,
      [
        [
          { text: '•', cls: 'c-ok' },
          { text: ' Edited internal/workspace/view.go ' },
          { text: '(+8 −1)', cls: 'c-dim' },
        ],
      ],
    ],
    [
      2300,
      [
        [{ text: '✓', cls: 'c-ok' }, { text: ' tests pass' }],
        [{ text: '? Apply the patch? (y/n)', cls: 'c-warn' }],
      ],
      'waiting',
    ],
  ],
  opencode: () => [
    [600, [[{ text: '●', cls: 'c-open' }, { text: ' Reading go.mod and cmd/ouija…' }]]],
    [
      1500,
      [[{ text: 'A Go 1.27 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.' }]],
      'idle',
    ],
  ],
};

const TASKS: Record<string, string> = {
  claude: 'add free shipping over $50',
  codex: 'fix the flaky test',
  opencode: 'What is the tech stack of this project?',
};

const REST = ['ask after 2h', 'ask after 8h', 'ask after 1d', 'off'];

type View = 'welcome' | 'ouija' | ProjectKey | `new-${number}`;

/** A project the visitor opened: its own tabs, starting with one shell. */
interface Fresh {
  id: number;
  tabs: DemoTab[];
  act: number;
  split: boolean;
}

let nextTabId = 1;
function makeTab(kind: TabKind, lines: TermLine[] = [], st: AgentStatus = 'idle'): DemoTab {
  return { id: nextTabId++, kind, name: kind, lines, input: '', st, pin: false };
}

interface SimState {
  tabs: DemoTab[];
  act: number;
  ag: Record<string, AgentStatus>;
  lastp: Record<string, string>;
  inter: boolean;
  mode: DemoMode;
  gotoQ: string;
  flashMsg: string;
}

const INITIAL_SIM: SimState = {
  tabs: [makeTab('zsh')],
  act: 0,
  ag: {},
  lastp: {},
  inter: false,
  mode: 'term',
  gotoQ: '',
  flashMsg: '',
};

/** shop-api once its opencode has finished: no spinner left turning. */
function finishSearch(p: (typeof OTHER_PROJECTS)[number]): (typeof OTHER_PROJECTS)[number] {
  if (p.key !== 'shop-api' || !p.second) return p;
  const done = <T extends { name: string; st: AgentStatus }>(a: T): T =>
    a.name === 'opencode' ? { ...a, st: 'done' } : a;
  const answer: TermLine = [{ text: '✓', cls: 'c-ok' }, { text: ' Search is 3x faster, 12 tests passed' }];
  return {
    ...p,
    agents: p.agents.map(done),
    tabs: p.tabs.map(done),
    second: { ...p.second, st: 'done', lines: [...p.second.lines, answer] },
  };
}

function syncAgentsFromTabs(tabs: DemoTab[]): Record<string, AgentStatus> {
  const next: Record<string, AgentStatus> = {};
  tabs.forEach((t) => {
    if (t.kind !== 'zsh' && (!next[t.kind] || PRIO[t.st] > PRIO[next[t.kind]])) {
      next[t.kind] = t.st;
    }
  });
  return next;
}

export function TerminalDemo() {
  const { demo } = useMessages();
  const [sim, setSim] = useState<SimState>(INITIAL_SIM);
  const [frame, setFrame] = useState(0);
  const [busyScene, setBusyScene] = useState<SceneKey | null>(null);
  const [view, setView] = useState<View>('welcome');
  const [fresh, setFresh] = useState<Fresh[]>([]);
  const [searched, setSearched] = useState(false);
  const freshIdRef = useRef(1);
  const [limboOpen, setLimboOpen] = useState(false);
  const [card, setCard] = useState<CardState | null>(null);
  const [panel, setPanel] = useState<Exclude<PluginKey, 'files'> | null>(null); // the card of a plugin
  const [off, setOff] = useState<PluginKey[]>([]);
  const [git, setGit] = useState(FRESH_GIT);
  const [docker, setDocker] = useState(FRESH_DOCKER);
  const [notes, setNotes] = useState<Record<string, string>>({}); // of liber, by tab
  const [split, setSplit] = useState(false);
  const [hasClosed, setHasClosed] = useState(false);
  const [gone, setGone] = useState<string[]>([]); // out of Limbo, invoked or forgotten
  const [restAfter, setRestAfter] = useState(0);
  const [removed, setRemoved] = useState<string[]>([]); // projects and panes closed
  const [pins, setPins] = useState<string[]>([]);
  const [folded, setFolded] = useState(false);
  const [otherTab, setOtherTab] = useState(0);

  const demoRef = useRef<HTMLDivElement>(null);
  const balloonRef = useRef<HTMLDivElement>(null);
  const lifeBarRef = useRef<HTMLElement>(null);

  const simRef = useRef(sim);
  const autoTimersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
  const sceneTimersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
  const flashTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const closedTabsRef = useRef<DemoTab[]>([]);
  const sceneSeqRef = useRef(0);
  const seededRef = useRef(false);
  const noteTimersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
  const seenStRef = useRef<Record<string, AgentStatus>>({});
  const onGoRef = useRef<(n: NotificationItem) => void>(() => {});

  const notifier = useNotifier(demoRef, lifeBarRef, balloonRef, onGoRef);
  const notifierRef = useRef(notifier);

  useEffect(() => {
    simRef.current = sim;
  }, [sim]);

  useEffect(() => {
    notifierRef.current = notifier;
  }, [notifier]);

  useEffect(() => {
    if (view === 'welcome' || seededRef.current) return;
    seededRef.current = true;
    noteTimersRef.current = LATER_NOTES.map(([ms, kind, name, project, task]) =>
      setTimeout(() => {
        if (project === 'shop-api' && name === 'opencode') setSearched(true);
        notifierRef.current.tell(kind, { key: `${project}:${name}`, name, project, task });
      }, ms),
    );
  }, [view]);

  const clearAutoTimers = useCallback(() => {
    autoTimersRef.current.forEach(clearTimeout);
    autoTimersRef.current = [];
  }, []);

  const clearSceneTimers = useCallback(() => {
    sceneTimersRef.current.forEach(clearTimeout);
    sceneTimersRef.current = [];
  }, []);

  const flash = useCallback((msg: string) => {
    setSim((s) => ({ ...s, flashMsg: msg }));
    if (flashTimerRef.current) clearTimeout(flashTimerRef.current);
    flashTimerRef.current = setTimeout(() => {
      setSim((s) => ({ ...s, flashMsg: '' }));
    }, 2800);
  }, []);

  // watch agent transitions for background-tab notifications
  useEffect(() => {
    const cur: Record<string, AgentStatus> = {};
    const prev = seenStRef.current;
    sim.tabs.forEach((t, i) => {
      const name = t.name;
      if (!AGENT_COLORS[name] || name === 'zsh') return;
      const s = sim.inter ? t.st : sim.ag[name];
      if (!s) return;
      cur[name] = s;
      if (i === sim.act || s === 'working') {
        notifierRef.current.drop(name);
        return;
      }
      if (prev[name] === 'working' && (s === 'done' || s === 'idle' || s === 'waiting' || s === 'error')) {
        let task = (sim.lastp[name] || '').replace(/\s+/g, ' ');
        if (task.length > 28) task = `${task.slice(0, 27)}…`;
        notifierRef.current.tell(s === 'waiting' ? 'waiting' : s === 'error' ? 'failed' : 'done', {
          key: name,
          name,
          project: 'ouija',
          task,
        });
      }
    });
    seenStRef.current = cur;
  }, [sim]);

  const playAutoDemo = useCallback(() => {
    clearAutoTimers();
    seenStRef.current = {};
    const at = (ms: number, fn: () => void) => {
      autoTimersRef.current.push(setTimeout(fn, ms));
    };
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    setSim({
      tabs: [makeTab('zsh')],
      act: 0,
      ag: {},
      lastp: {},
      inter: false,
      mode: 'term',
      gotoQ: '',
      flashMsg: '',
    });

    const typeTabInput = (tabIdx: number, text: string, speed: number, done: () => void) => {
      let i = 0;
      const step = () => {
        if (i < text.length) {
          i++;
          const slice = text.slice(0, i);
          setSim((s) => ({
            ...s,
            tabs: s.tabs.map((t, idx) => (idx === tabIdx ? { ...t, input: slice } : t)),
          }));
          at(still ? 0 : speed, step);
        } else {
          done();
        }
      };
      step();
    };

    setView('ouija');
    setLimboOpen(false);
    setSplit(false);
    setHasClosed(false);
    closedTabsRef.current = [];
    at(0, () => {
      typeTabInput(0, 'claude', 50, () => {
      at(350, () => {
        setSim((s) => ({
          ...s,
          tabs: [{ ...s.tabs[0], kind: 'claude', name: 'claude', input: '' }],
          ag: { ...s.ag, claude: 'idle' },
        }));
        at(900, () => {
          const q = 'add free shipping over $50';
          typeTabInput(0, q, 45, () => {
            at(300, () => {
              setSim((s) => ({
                ...s,
                lastp: { ...s.lastp, claude: q },
                ag: { ...s.ag, claude: 'working' },
                tabs: s.tabs.map((t, idx) =>
                  idx === 0
                    ? { ...t, input: '', lines: [[{ text: `❯ ${q}`, cls: 'c-dim' }]] }
                    : t,
                ),
              }));
              at(500, () => {
                setSim((s) => ({
                  ...s,
                  tabs: s.tabs.map((t, idx) =>
                    idx === 0
                      ? {
                          ...t,
                          lines: [
                            ...t.lines,
                            [{ text: "● I'll check the cart total." }],
                            [{ text: '  └ Read src/cart/total.ts', cls: 'c-dim' }],
                          ],
                        }
                      : t,
                  ),
                }));
              });
              at(1300, () => {
                setSim((s) => ({
                  ...s,
                  tabs: s.tabs.map((t, idx) =>
                    idx === 0
                      ? {
                          ...t,
                          lines: [
                            ...t.lines,
                            [{ text: '● Edit src/cart/total.ts' }],
                            [
                              { text: '  ' },
                              { text: '└', cls: 'c-dim' },
                              { text: ' ' },
                              { text: '+12', cls: 'c-ok' },
                              { text: ' ' },
                              { text: '-2', cls: 'c-dim' },
                            ],
                          ],
                        }
                      : t,
                  ),
                }));
              });
              at(2100, () => {
                setSim((s) => ({
                  ...s,
                  tabs: s.tabs.map((t, idx) =>
                    idx === 0 ? { ...t, lines: [...t.lines, [{ text: '● Running the tests…' }]] } : t,
                  ),
                }));
              });
              at(2800, () => {
                setSim((s) => ({
                  ...s,
                  ag: { ...s.ag, claude: 'idle' },
                  tabs: s.tabs.map((t, idx) =>
                    idx === 0
                      ? {
                          ...t,
                          lines: [
                            ...t.lines,
                            [
                              { text: '  ' },
                              { text: '└', cls: 'c-dim' },
                              { text: ' ' },
                              { text: '✓ 48 passed', cls: 'c-ok' },
                            ],
                          ],
                        }
                      : t,
                  ),
                }));
              });
              at(3800, () => {
                setSim((s) => ({
                  ...s,
                  tabs: [...s.tabs, makeTab('zsh')],
                  act: 1,
                }));
                typeTabInput(1, 'opencode', 50, () => {
                  at(350, () => {
                    setSim((s) => ({
                      ...s,
                      tabs: s.tabs.map((t, idx) =>
                        idx === 1 ? { ...t, kind: 'opencode', name: 'opencode', input: '' } : t,
                      ),
                      ag: { ...s.ag, opencode: 'idle' },
                    }));
                    at(900, () => {
                      const q2 = 'What is the tech stack of this project?';
                      typeTabInput(1, q2, 40, () => {
                        at(300, () => {
                          setSim((s) => ({
                            ...s,
                            lastp: { ...s.lastp, opencode: q2 },
                            ag: { ...s.ag, opencode: 'working' },
                            tabs: s.tabs.map((t, idx) =>
                              idx === 1
                                ? { ...t, input: '', lines: [[{ text: `❯ ${q2}`, cls: 'c-dim' }]] }
                                : t,
                            ),
                          }));
                          at(600, () => {
                            setSim((s) => ({
                              ...s,
                              tabs: s.tabs.map((t, idx) =>
                                idx === 1
                                  ? {
                                      ...t,
                                      lines: [
                                        ...t.lines,
                                        [{ text: '●', cls: 'c-open' }, { text: ' Reading go.mod and cmd/ouija…' }],
                                      ],
                                    }
                                  : t,
                              ),
                            }));
                          });
                          at(1500, () => {
                            setSim((s) => ({
                              ...s,
                              tabs: s.tabs.map((t, idx) =>
                                idx === 1
                                  ? {
                                      ...t,
                                      lines: [
                                        ...t.lines,
                                        [
                                          {
                                            text: 'A Go 1.27 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.',
                                          },
                                        ],
                                      ],
                                    }
                                  : t,
                              ),
                            }));
                          });
                          at(3600, () => {
                            setSim((s) => ({
                              ...s,
                              act: 0,
                              tabs: s.tabs.map((t, idx) =>
                                idx === 0
                                  ? {
                                      ...t,
                                      lines: [
                                        [{ text: `❯ ${q}`, cls: 'c-dim' }],
                                        [{ text: '● Edit src/cart/total.ts' }],
                                        [
                                          { text: '  ' },
                                          { text: '└', cls: 'c-dim' },
                                          { text: ' ' },
                                          { text: '✓ 48 passed', cls: 'c-ok' },
                                        ],
                                      ],
                                    }
                                  : t,
                              ),
                            }));
                          });
                          at(5600, () => {
                            setSim((s) => ({ ...s, ag: { ...s.ag, opencode: 'idle' } }));
                            // the tour ends on the list of everything that happened
                            at(3500, () => notifierRef.current.setOpen(true));
                            at(10500, () => notifierRef.current.setOpen(false));
                          });
                        });
                      });
                    });
                  });
                });
              });
            });
          });
        });
      });
      });
    });
  }, [clearAutoTimers]);

  const ensureInteractive = useCallback(() => {
    if (simRef.current.inter) return;
    clearAutoTimers();
    seenStRef.current = {};
    setFrame(0);

    const now = simRef.current;
    if (Object.keys(now.ag).length > 1) {
      const tabs = now.tabs.map((t) => {
        const st = now.ag[t.name];
        return { ...t, input: '', st: !st || st === 'working' ? ('idle' as AgentStatus) : st };
      });
      const kept: SimState = { ...now, tabs, ag: syncAgentsFromTabs(tabs), inter: true };
      simRef.current = kept;
      setSim(kept);
      return;
    }

    const a = makeTab(
      'claude',
      [
        [{ text: '❯ add free shipping over $50', cls: 'c-dim' }],
        [{ text: '● Edit src/cart/total.ts' }],
        [
          { text: '  ' },
          { text: '└', cls: 'c-dim' },
          { text: ' ' },
          { text: '+12', cls: 'c-ok' },
          { text: ' ' },
          { text: '-2', cls: 'c-dim' },
        ],
        [
          { text: '  ' },
          { text: '└', cls: 'c-dim' },
          { text: ' ' },
          { text: '✓ 48 passed', cls: 'c-ok' },
        ],
        [{ text: '? Apply the changes? (y/n)', cls: 'c-warn' }],
      ],
      'waiting',
    );
    const b = makeTab(
      'opencode',
      [
        [{ text: '❯ What is the tech stack of this project?', cls: 'c-dim' }],
        [
          {
            text: 'A Go 1.27 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.',
          },
        ],
      ],
      'idle',
    );
    const tabs = [a, b];
    const nextState: SimState = {
      tabs,
      act: 1,
      ag: syncAgentsFromTabs(tabs),
      lastp: {},
      inter: true,
      mode: 'term',
      gotoQ: '',
      flashMsg: '',
    };
    simRef.current = nextState;
    setSim(nextState);
  }, [clearAutoTimers]);

  const show = (next: View) => {
    if (next !== 'welcome') ensureInteractive();
    setLimboOpen(false);
    setCard(null);
    setPanel(null);
    setOtherTab(0);
    setView(next);
  };

  /** One handler for the whole agents list: the row says which agent it is. */
  const openAgent = (e: MouseEvent<HTMLDivElement>) => {
    const row = (e.target as Element).closest<HTMLElement>('[data-agent]');
    if (!row) return;
    const { project, agent } = row.dataset;
    show(project as 'ouija' | ProjectKey);
    if (project !== 'ouija') return;
    setSim((s) => ({ ...s, act: Math.max(0, s.tabs.findIndex((t) => t.name === agent)) }));
  };

  const flip = (list: string[], key: string) => (list.includes(key) ? list.filter((k) => k !== key) : [...list, key]);

  const removeProject = (key: string) => {
    ensureInteractive();
    setRemoved((r) => [...r, key]);
    setFresh((all) => all.filter((f) => `new-${f.id}` !== key));
    if (view !== key) return;
    const open: View[] = ['ouija', 'shop-api', 'landing-page', ...fresh.map((f) => `new-${f.id}` as const)];
    const next = open.find((k) => k !== key && !removed.includes(k));
    setView(next ?? 'welcome');
  };

  const startOver = () => {
    clearAutoTimers();
    clearSceneTimers();
    sceneSeqRef.current++;
    seenStRef.current = {};
    closedTabsRef.current = [];
    simRef.current = INITIAL_SIM;
    setSim(INITIAL_SIM);
    setBusyScene(null);
    setLimboOpen(false);
    setCard(null);
    setPanel(null);
    setOff([]);
    setGit(FRESH_GIT);
    setDocker(FRESH_DOCKER);
    setNotes({});
    setSplit(false);
    setHasClosed(false);
    setGone([]);
    setRemoved([]);
    setPins([]);
    setFolded(false);
    setFresh([]);
    setSearched(false);
    notifierRef.current.clearAll();
    noteTimersRef.current.forEach(clearTimeout);
    seededRef.current = false;
    setView('welcome');
  };

  /** The first project plays the tour on a clean board. */
  const startTour = () => {
    startOver();
    playAutoDemo();
  };

  // The planchette of the board above starts the tour, as New project does here.
  const tourRef = useRef(startTour);
  useEffect(() => {
    tourRef.current = startTour;
  });
  useEffect(() => {
    const on = () => tourRef.current();
    window.addEventListener(TOUR_EVENT, on);
    return () => window.removeEventListener(TOUR_EVENT, on);
  }, []);

  /** As in ouija: a new project with one terminal, and you are in it. */
  const newProject = () => {
    ensureInteractive();
    const id = freshIdRef.current++;
    setFresh((all) => [...all, { id, tabs: [makeTab('zsh')], act: 0, split: false }]);
    setLimboOpen(false);
    setView(`new-${id}`);
  };

  const changeFresh = (id: number, change: (f: Fresh) => Fresh) =>
    setFresh((all) => all.map((f) => (f.id === id ? change(f) : f)));

  const closeFreshTab = (f: Fresh, i: number) => {
    if (f.tabs.length === 1) {
      removeProject(`new-${f.id}`);
      return;
    }
    changeFresh(f.id, (x) => ({ ...x, tabs: x.tabs.filter((_, k) => k !== i), act: Math.max(0, Math.min(i, x.tabs.length - 2)) }));
  };

  const setTabs = (change: (tabs: DemoTab[]) => [DemoTab[], number]) => {
    ensureInteractive();
    setView('ouija');
    setSim((s) => {
      const [tabs, act] = change(s.tabs);
      return { ...s, tabs, act, ag: syncAgentsFromTabs(tabs), mode: 'term' };
    });
  };

  const openTab = (kind: TabKind) => {
    const here = fresh.find((f) => `new-${f.id}` === view);
    if (here) {
      changeFresh(here.id, (f) => ({ ...f, tabs: [...f.tabs, makeTab(kind)], act: f.tabs.length }));
      return;
    }
    setTabs((tabs) => [[...tabs, makeTab(kind)], tabs.length]);
  };

  const closeAt = (i: number) =>
    setTabs((tabs) => {
      if (tabs[i]?.pin) {
        flash('pinned: unpin it first');
        return [tabs, i];
      }
      closedTabsRef.current = [...closedTabsRef.current.filter((t) => t !== tabs[i]), tabs[i]];
      setHasClosed(true);
      const rest = tabs.filter((_, k) => k !== i);
      const next = rest.length ? rest : [makeTab('zsh')];
      return [next, Math.max(0, Math.min(i, next.length - 1))];
    });

  const reopen = () => {
    const back = closedTabsRef.current.pop();
    if (!back) return;
    setHasClosed(closedTabsRef.current.length > 0);
    setTabs((tabs) => [[...tabs.filter((t) => t.id !== back.id), back], tabs.filter((t) => t.id !== back.id).length]);
  };

  const pinAt = (i: number) =>
    setTabs((tabs) => [tabs.map((t, k) => (k === i ? { ...t, pin: !t.pin } : t)), i]);

  /** A click in an agent's terminal gives it a task, or answers its question. */
  const poke = () => {
    if (!simRef.current.inter) {
      ensureInteractive();
      return;
    }
    const t = simRef.current.tabs[simRef.current.act];
    if (!t || t.kind === 'zsh' || t.st === 'working') return;
    const update = (st: AgentStatus, lines: TermLine[]) =>
      setSim((s) => {
        const tabs = s.tabs.map((x) => (x.id === t.id ? { ...x, st, lines: [...x.lines, ...lines] } : x));
        return { ...s, tabs, ag: syncAgentsFromTabs(tabs) };
      });
    if (t.st === 'waiting') {
      update('idle', [[{ text: '✓ applied', cls: 'c-ok' }]]);
      return;
    }
    const q = TASKS[t.kind] ?? 'fix the flaky test';
    update('working', [[{ text: `❯ ${q}`, cls: 'c-dim' }]]);
    setSim((s) => ({ ...s, lastp: { ...s.lastp, [t.kind]: q } }));
    ANSWERS[t.kind]?.(q).forEach(([delay, lines, st]) => {
      sceneTimersRef.current.push(setTimeout(() => update(st ?? 'working', lines), delay));
    });
  };

  const summon = (kind: TabKind) => {
    startOver();
    ensureInteractive();
    const tab = makeTab(kind);
    const next: SimState = { ...INITIAL_SIM, tabs: [tab], ag: syncAgentsFromTabs([tab]), inter: true };
    clearAutoTimers();
    simRef.current = next;
    setSim(next);
    setView('ouija');
  };

  useEffect(() => {
    onGoRef.current = (n: NotificationItem) => {
      ensureInteractive();
      const there = OTHER_PROJECTS.find((p) => p.key === n.project);
      if (there) {
        setOtherTab(0);
        setView(there.key);
        return;
      }
      setView('ouija');
      const curTabs = simRef.current.tabs;
      const idx = curTabs.findIndex((t) => t.name === n.key);
      if (idx >= 0) {
        setSim((s) => ({ ...s, act: idx, mode: 'term' }));
        return;
      }
      if (!ANSWERS[n.key]) {
        flash(`${n.key} is not in this demo, but in the real app this takes you to its tab`);
        return;
      }
      const tab = makeTab(n.key as TabKind, [
        [{ text: `❯ ${n.task}`, cls: 'c-dim' }],
        [{ text: '  (back in the session)', cls: 'c-dim' }],
      ]);
      setSim((s) => {
        const tabs = [...s.tabs, tab];
        return {
          ...s,
          tabs,
          act: tabs.length - 1,
          ag: syncAgentsFromTabs(tabs),
          mode: 'term',
        };
      });
    };
  }, [ensureInteractive, flash]);

  // Seed initial 4 notifications once on mount + setup IntersectionObserver & desktop scale-down
  useEffect(() => {
    // responsive 880px scale-down on narrow screens
    const d = demoRef.current;
    const W = 880;
    const fit = () => {
      if (!d || !d.parentElement) return;
      const s = d.parentElement;
      const cs = getComputedStyle(s);
      const avail = s.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      delete d.dataset.fit;
      d.style.width = '';
      d.style.maxWidth = '';
      d.style.transformOrigin = '';
      d.style.transform = '';
      d.style.marginBottom = '';
      if (avail >= W) return;
      d.dataset.fit = '1';
      const k = avail / W;
      const h = d.offsetHeight;
      d.style.width = `${W}px`;
      d.style.maxWidth = 'none';
      d.style.transformOrigin = '0 0';
      d.style.transform = `scale(${k})`;
      d.style.marginBottom = `${-(1 - k) * h}px`;
    };
    fit();
    window.addEventListener('resize', fit);
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(fit);

    return () => {
      noteTimersRef.current.forEach(clearTimeout);
      clearAutoTimers();
      clearSceneTimers();
      if (flashTimerRef.current) clearTimeout(flashTimerRef.current);
      window.removeEventListener('resize', fit);
    };
  }, [clearAutoTimers, clearSceneTimers]);

  useEffect(() => {
    if (view === 'welcome') return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const id = setInterval(() => {
      setFrame((f) => (f + 1) % 10);
    }, 90);
    return () => clearInterval(id);
  }, [view]);

  // As in ouija, Escape closes the card in sight.
  useEffect(() => {
    if (!card && !panel) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      setCard(null);
      setPanel(null);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [card, panel]);

  const runScene = useCallback(
    (name: SceneKey) => {
      ensureInteractive();
      setView('ouija');
      setLimboOpen(false);
      setCard(null);
      setPanel(null);
      clearSceneTimers();
      sceneSeqRef.current++;
      const mySeq = sceneSeqRef.current;
      setBusyScene(name);
      const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      demoRef.current?.scrollIntoView({ block: 'nearest', behavior: still ? 'auto' : 'smooth' });

      setSim((s) => ({
        ...s,
        mode: 'term',
        gotoQ: '',
        tabs: s.tabs.map((t) => (t.st === 'working' ? { ...t, st: 'idle' } : t)),
        ag: syncAgentsFromTabs(s.tabs.map((t) => (t.st === 'working' ? { ...t, st: 'idle' } : t))),
      }));

      const it = (ms: number, fn: () => void) => {
        sceneTimersRef.current.push(
          setTimeout(() => {
            if (sceneSeqRef.current === mySeq) fn();
          }, ms),
        );
      };

      const goTab = (i: number) => {
        setSim((s) => ({
          ...s,
          act: (i + s.tabs.length) % s.tabs.length,
          mode: 'term',
        }));
      };

      const pinTab = (i: number) => {
        const target = simRef.current.tabs[i];
        if (!target) return;
        const nextPinned = !target.pin;
        setSim((s) => {
          const flipped = s.tabs.map((t, idx) => (idx === i ? { ...t, pin: nextPinned } : t));
          const curTab = flipped[s.act];
          const reordered = flipped.filter((x) => x.pin).concat(flipped.filter((x) => !x.pin));
          return {
            ...s,
            tabs: reordered,
            act: reordered.indexOf(curTab),
          };
        });
        flash(nextPinned ? 'pinned: it stays first and asks before it closes' : 'unpinned');
      };

      const closeTab = (i: number) => {
        const cur = simRef.current;
        const t = cur.tabs[i];
        if (!t) return;
        if (t.pin) {
          flash('pinned: press p to unpin it first');
          return;
        }
        closedTabsRef.current.push(t);
        setHasClosed(true);
        if (closedTabsRef.current.length > 10) closedTabsRef.current.shift();
        setSim((s) => {
          const nextTabs = s.tabs.filter((_, idx) => idx !== i);
          if (!nextTabs.length) nextTabs.push(makeTab('zsh'));
          const nextAct = Math.min(i < s.act ? s.act - 1 : s.act, nextTabs.length - 1);
          return {
            ...s,
            tabs: nextTabs,
            act: nextAct,
            ag: syncAgentsFromTabs(nextTabs),
          };
        });
      };

      const reopenTab = () => {
        const t = closedTabsRef.current.pop();
        if (!t) {
          flash('no closed tab to bring back');
          return;
        }
        setHasClosed(closedTabsRef.current.length > 0);
        setSim((s) => {
          const tabs = [...s.tabs, t];
          return {
            ...s,
            tabs,
            act: tabs.length - 1,
            ag: syncAgentsFromTabs(tabs),
            mode: 'term',
          };
        });
        flash(`brought back ${t.name}`);
      };

      const say = (text: string, done: () => void, from = 0) => {
        let n = from;
        const k = () => {
          if (sceneSeqRef.current !== mySeq) return;
          if (n < text.length) {
            n++;
            const slice = text.slice(0, n);
            setSim((s) => ({
              ...s,
              tabs: s.tabs.map((t, idx) => (idx === s.act ? { ...t, input: slice } : t)),
            }));
            it(55, k);
          } else {
            it(250, done);
          }
        };
        k();
      };

      const submitCurrent = () => {
        const s = simRef.current;
        const t = s.tabs[s.act];
        if (!t) return;
        const v = t.input.trim();
        if (t.kind === 'zsh') {
          if (v && ANSWERS[v.split(/\s+/)[0]]) {
            const w = v.split(/\s+/)[0] as TabKind;
            setSim((prev) => {
              const tabs = prev.tabs.map((tab, idx) =>
                idx === prev.act ? { ...tab, kind: w, name: w, lines: [], input: '', st: 'idle' as AgentStatus } : tab,
              );
              return { ...prev, tabs, ag: syncAgentsFromTabs(tabs) };
            });
          }
          return;
        }
        if (!v || t.st === 'working') return;
        setSim((prev) => {
          const tabs = prev.tabs.map((tab, idx) =>
            idx === prev.act
              ? {
                  ...tab,
                  input: '',
                  st: 'working' as AgentStatus,
                  lines: [...tab.lines, [{ text: `❯ ${v}`, cls: 'c-dim' }]],
                }
              : tab,
          );
          return {
            ...prev,
            tabs,
            ag: syncAgentsFromTabs(tabs),
            lastp: { ...prev.lastp, [t.kind]: v },
          };
        });
        const steps = ANSWERS[t.kind]?.(v) || [];
        steps.forEach(([delay, lines, nextSt]) => {
          it(delay, () => {
            setSim((prev) => {
              const tabs = prev.tabs.map((tab) =>
                tab.id === t.id
                  ? { ...tab, lines: [...tab.lines, ...lines], st: nextSt ?? tab.st }
                  : tab,
              );
              return { ...prev, tabs, ag: syncAgentsFromTabs(tabs) };
            });
          });
        });
      };

      if (name === 'files') {
        // The agent that gets the line, with its question already answered.
        setSim((s) => {
          const found = s.tabs.findIndex((t) => t.kind === 'claude');
          const tabs = found < 0 ? [...s.tabs, makeTab('claude')] : [...s.tabs];
          const act = found < 0 ? tabs.length - 1 : found;
          tabs[act] = { ...tabs[act], st: 'idle', input: '', lines: tabs[act].lines.filter((l) => l[0]?.cls !== 'c-warn') };
          return { ...s, tabs, act, ag: syncAgentsFromTabs(tabs), mode: 'menu' };
        });
        it(700, () => {
          setSim((s) => ({ ...s, mode: 'term' }));
          setCard({ sel: 0, mark: 0 });
          it(1600, () => {
            setCard({ sel: 0, mark: 7 });
            it(1500, () => {
              setCard({ sel: 0, mark: 7, hot: true });
              it(700, () => {
                setCard(null);
                const place = sendText({ sel: 0, mark: 7 });
                setSim((s) => ({ ...s, tabs: s.tabs.map((t, i) => (i === s.act ? { ...t, input: place } : t)) }));
                it(900, () => say(`${place}free from $50 or only above it?`, () => {}, place.length));
              });
            });
          });
        });
      } else if (name === 'changes') {
        setOff([]);
        setGit(FRESH_GIT);
        setSim((s) => ({ ...s, mode: 'menu' }));
        it(700, () => {
          setPanel('changes');
          const [code, test] = ['total.ts', 'total.test.ts'];
          it(1500, () => setGit((g) => ({ ...g, marked: [code] })));
          it(2400, () => setGit((g) => ({ ...g, sel: test, marked: [code, test] })));
          it(3900, () => setGit((g) => ({ ...g, hot: true })));
          it(4500, () => setGit((g) => ({ ...commit(g), hot: false })));
        });
      } else if (name === 'docker') {
        setOff([]);
        setDocker(FRESH_DOCKER);
        setSim((s) => ({ ...s, mode: 'menu' }));
        it(700, () => {
          setPanel('docker');
          it(1800, () => setDocker((d) => ({ ...d, sel: 'db' })));
          it(3400, () => setDocker((d) => ({ ...d, sel: 'mailpit', open: ['online-store', 'others'] })));
          it(4800, () => setDocker((d) => ({ ...d, down: [], said: 'Started mailpit.' })));
        });
      } else if (name === 'need') {
        it(300, () => {
          flash('a: jump to the agent that is waiting');
          setSim((s) => ({ ...s, mode: 'menu' }));
          it(900, () => {
            const w = simRef.current.tabs.findIndex((x) => x.st === 'waiting');
            if (w >= 0) goTab(w);
            else setSim((s) => ({ ...s, mode: 'term' }));
          });
        });
      } else if (name === 'pin') {
        setSim((s) => ({ ...s, mode: 'menu' }));
        it(700, () => {
          const cur = simRef.current;
          const t = cur.tabs[cur.act];
          if (t && !t.pin) pinTab(cur.act);
          else flash('already pinned');
          setSim((s) => ({ ...s, mode: 'menu' }));
        });
      } else if (name === 'close') {
        const cur = simRef.current;
        if (cur.tabs[cur.act]?.pin) {
          setSim((s) => ({ ...s, mode: 'menu' }));
          flash('pinned: x asks you to unpin it first');
          it(1800, () => {
            pinTab(simRef.current.act);
            it(700, () => {
              closeTab(simRef.current.act);
              it(1100, reopenTab);
            });
          });
          return;
        }
        setSim((s) => ({ ...s, mode: 'menu' }));
        it(700, () => {
          closeTab(simRef.current.act);
          setSim((s) => ({ ...s, mode: 'menu' }));
          it(1200, reopenTab);
        });
      } else if (name === 'goto') {
        setSim((s) => ({ ...s, mode: 'goto', gotoQ: '' }));
        const q = 'open';
        let n = 0;
        const k = () => {
          if (n < q.length) {
            n++;
            setSim((s) => ({ ...s, gotoQ: q.slice(0, n) }));
            it(220, k);
          } else {
            it(600, () => {
              const hit = simRef.current.tabs.findIndex((x) => x.name.indexOf(q) >= 0);
              setSim((s) => ({ ...s, gotoQ: '' }));
              if (hit >= 0) goTab(hit);
              else setSim((s) => ({ ...s, mode: 'term' }));
            });
          }
        };
        k();
      } else if (name === 'sound') {
        if (notifierRef.current.muted) {
          flash('the sound is off: click ♪ off in the sidebar to hear them');
          return;
        }
        flash('the three sounds: done, failed, needs you');
        (
          [
            ['done', 'aider', 'docs', 'update the changelog'],
            ['failed', 'codex', 'api', 'fix the login test'],
            ['waiting', 'agy', 'web', 'approve the edit?'],
          ] as const
        ).forEach((x, i) => {
          it(i * 1500, () => {
            notifierRef.current.tell(x[0], { key: x[1], name: x[1], project: x[2], task: x[3] });
          });
        });
      } else if (name === 'tab') {
        setSim((s) => ({ ...s, mode: 'menu' }));
        it(600, () => {
          const from = simRef.current.act;
          setSim((s) => {
            const tabs = [...s.tabs, makeTab('zsh')];
            return { ...s, tabs, act: tabs.length - 1, ag: syncAgentsFromTabs(tabs), mode: 'term' };
          });
          say('codex', () => {
            submitCurrent();
            it(500, () => {
              say('fix the flaky test', () => {
                submitCurrent();
                it(900, () => goTab(from));
              });
            });
          });
        });
      }
    },
    [clearSceneTimers, ensureInteractive, flash],
  );

  const activeTab = sim.tabs[sim.act] || sim.tabs[0];
  const activeName = activeTab ? activeTab.name : 'zsh';
  const mine = fresh.find((f) => `new-${f.id}` === view) ?? null;
  const mineTab = mine ? mine.tabs[mine.act] : null;

  /** Enter in the card: its place is typed to the agent of the tab, and no more. */
  const tellAgent = () => {
    if (!card) return;
    if (!activeTab || activeTab.kind === 'zsh') {
      setCard({ ...card, said: 'No agent in this tab: start claude, codex or another.' });
      return;
    }
    const place = sendText(card);
    setSim((s) => ({ ...s, tabs: s.tabs.map((t, i) => (i === s.act ? { ...t, input: t.input + place } : t)) }));
    setCard(null);
  };

  /** A button of the last line opens its card in place of the one open, or closes its own. */
  const pickPlugin = (key: PluginKey) => {
    ensureInteractive();
    setLimboOpen(false);
    if (key === 'files') {
      setPanel(null);
      setView('ouija');
      setCard((c) => (c ? null : { sel: 0, mark: 0 }));
      return;
    }
    setCard(null);
    if (key === 'changes') setView('ouija');
    setPanel((p) => (p === key ? null : key));
  };
  const opened: PluginKey | null = card ? 'files' : panel;
  const noteTab = mine ? mineTab : view === 'ouija' ? activeTab : null;
  const noteKey = noteTab ? `tab-${noteTab.id}` : `${view}-${otherTab}`;

  const activeColor = AGENT_COLORS[activeName] || AGENT_COLORS.zsh;
  const agentNames = Object.keys(sim.ag);
  const empty = view === 'welcome';
  const resting = LIMBO.filter((r) => !gone.includes(r.name));
  const projects = searched ? OTHER_PROJECTS.map(finishSearch) : OTHER_PROJECTS;
  const other = projects.find((p) => p.key === view) ?? null;
  const waitingCount =
    agentNames.filter((n) => sim.ag[n] === 'waiting').length +
    projects.flatMap((p) => p.agents).filter((a) => a.st === 'waiting').length;
  // A click on the rail goes to the project of the line, as the sidebar does.
  const railTo = (e: MouseEvent<HTMLButtonElement>) => show(e.currentTarget.dataset.key as View);
  // Folded, the sidebar leaves a rail of the projects and their agents, with its own », as in ouija.
  const railed = [
    { key: 'ouija' as View, agents: agentNames.map((n) => ({ name: n, st: sim.ag[n] })) },
    ...projects.map((p) => ({ key: p.key as View, agents: p.agents })),
  ].filter((p) => !removed.includes(p.key as ProjectKey));

  // the sidebar lists the agents of ouija's own project and of shop-api
  const groups = [
    {
      key: 'ouija',
      agents: agentNames.map((n) => ({ name: n, st: sim.ag[n], task: sim.lastp[n] })),
    },
    ...projects.slice(0, 1).map((p) => ({
      key: p.key,
      agents: p.agents.map((a) => ({ ...a, task: undefined })),
    })),
  ].filter((g) => g.agents.length && !removed.includes(g.key));

  return (
    <div className="stage">
      <div
        ref={demoRef}
        className="term"
        id="demo"
        role="group"
        // A terminal is not prose: a translator breaks its art and renames its keys.
        translate="no"
        aria-label={demo.ariaLabel}
        style={{ '--acc': other ? other.accent : mineTab ? AGENT_COLORS[mineTab.name] : empty ? AGENT_COLORS.zsh : activeColor } as CSSProperties}
      >
        <GhosttyBar />
        <div className={`tbody${folded ? ' folded' : ''}`}>
          <aside className="side">
            <button type="button" className={`newp${empty ? ' hot' : ''}`} onClick={empty ? startTour : newProject}>
              <Icon name="plus" /> New project
            </button>
            <h5>
              PROJECTS{' '}
              <button type="button" onClick={() => runScene('goto')}>
                <Icon name="find" /> find
              </button>
            </h5>
            {empty ? (
              <div className="none">none yet</div>
            ) : (
              <div className="projs">
                <div
                  className={`proj${view === 'ouija' ? ' on' : ''}`}
                  id="pcard"
                  hidden={removed.includes('ouija')}
                  style={{ order: pins.includes('ouija') ? 0 : 1 }}
                  onClick={() => show('ouija')}
                >
                  <div className="r">
                    <span className="dot">●</span>
                    <span>ouija</span>
                    <span className="ntabs" id="ptabs">
                      {sim.tabs.length > 1 ? `${sim.tabs.length} tabs` : null}
                    </span>
                    <span className="muted marks">
                      <button
                        type="button"
                        className={pins.includes('ouija') ? 'pinned' : undefined}
                        aria-label={demo.controls.pinProject}
                        onClick={(e) => {
                          e.stopPropagation();
                          setPins((v) => flip(v, 'ouija'));
                        }}
                      >
                        <Icon name="pin" />
                      </button>
                      <button
                        type="button"
                        aria-label={demo.controls.closeProject}
                        onClick={(e) => {
                          e.stopPropagation();
                          removeProject('ouija');
                        }}
                      >
                        <Icon name="close" />
                      </button>
                    </span>
                  </div>
                  <div className="br">
                    <span className="muted">
                      <Icon name="branch" />
                    </span>
                    feat/workspace-ag…
                    <span className="mk" id="pmk">
                      {agentNames.map((n) => (
                        <AgentDot key={n} name={n} st={sim.ag[n]} frame={frame} />
                      ))}
                    </span>
                  </div>
                </div>
                {projects.map((p) => (
                  <div
                    className={`proj${view === p.key ? ' on' : ''}`}
                    key={p.key}
                    hidden={removed.includes(p.key)}
                    style={{ order: pins.includes(p.key) ? 0 : 1 }}
                    onClick={() => show(p.key)}
                  >
                    <div className="r">
                      <span className="dot">●</span>
                      <span>{p.key}</span>
                      <span className="ntabs">
                        {p.tabs.length > 1 ? `${p.tabs.length} tabs` : null}
                      </span>
                      <span className="muted marks">
                      <button
                        type="button"
                        className={pins.includes(p.key) ? 'pinned' : undefined}
                        aria-label={demo.controls.pinProject}
                        onClick={(e) => {
                          e.stopPropagation();
                          setPins((v) => flip(v, p.key));
                        }}
                      >
                        <Icon name="pin" />
                      </button>
                      <button
                        type="button"
                        aria-label={demo.controls.closeProject}
                        onClick={(e) => {
                          e.stopPropagation();
                          removeProject(p.key);
                        }}
                      >
                        <Icon name="close" />
                      </button>
                    </span>
                    </div>
                    <div className="br">
                      <span className="muted">
                        <Icon name="branch" />
                      </span>
                      {p.branch}
                      <span className="mk">
                        {p.agents.map((a) => (
                          <AgentDot key={a.name} name={a.name} st={a.st} frame={frame} />
                        ))}
                      </span>
                    </div>
                  </div>
                ))}
                {fresh.map((f) => {
                  const key = `new-${f.id}` as const;
                  return (
                    <div
                      className={`proj${view === key ? ' on' : ''}`}
                      key={key}
                      style={{ order: pins.includes(key) ? 0 : 1 }}
                      onClick={() => show(key)}
                    >
                      <div className="r">
                        <span className="dot">●</span>
                        <span>ouija</span>
                        <span className="ntabs">
                          {f.tabs.length > 1 ? `${f.tabs.length} tabs` : null}
                        </span>
                        <span className="muted marks">
                          <button
                            type="button"
                            className={pins.includes(key) ? 'pinned' : undefined}
                            aria-label={demo.controls.pinProject}
                            onClick={(e) => {
                              e.stopPropagation();
                              setPins((v) => flip(v, key));
                            }}
                          >
                            <Icon name="pin" />
                          </button>
                          <button
                            type="button"
                            aria-label={demo.controls.closeProject}
                            onClick={(e) => {
                              e.stopPropagation();
                              removeProject(key);
                            }}
                          >
                            <Icon name="close" />
                          </button>
                        </span>
                      </div>
                      <div className="br">
                        <span className="muted">
                          <Icon name="branch" />
                        </span>
                        feat/workspace-ag…
                        <span className="mk">
                          {f.tabs
                            .filter((t) => t.kind !== 'zsh')
                            .map((t) => (
                              <AgentDot key={t.id} name={t.name} st={t.st} frame={frame} />
                            ))}
                        </span>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
            <div className="agents">
              <h5 id="aghead">
                <em>
                  AGENTS
                  {waitingCount && !empty ? (
                    <>
                      {' '}
                      <span className="c-dim">·</span>{' '}
                      <span className="c-warn">{waitingCount} waiting</span>
                    </>
                  ) : null}
                </em>
                <SoundControls muted={notifier.muted} volume={notifier.volume} onMute={notifier.toggleMute} onVolume={notifier.setVolume} />
              </h5>
              <div id="aglist" onClick={openAgent}>
                {empty ? (
                  <div className="none">none running</div>
                ) : (
                  groups.map((g) => (
                      <div key={g.key}>
                        <div className="grp">
                          <span className="c-lav">▾</span> <b>{g.key}</b>
                        </div>
                        {g.agents.map((a, i) => (
                          <div key={a.name}>
                            <div
                              className={`ar${view === g.key && activeName === a.name ? ' sel' : ''}`}
                              data-project={g.key}
                              data-agent={a.name}
                            >
                              <span className="tree">{i < g.agents.length - 1 ? '├─' : '└─'}</span>&nbsp;
                              <span className="wd">
                                <AgentDot name={a.name} st={a.st} frame={frame} />
                              </span>
                              <span className="num">#{i + 1}&nbsp;</span>
                              <span className="nm">{a.name}</span>
                              <StatusWord st={a.st} />
                            </div>
                            {a.st === 'working' && a.task ? <div className="lastp">❯ {a.task}</div> : null}
                          </div>
                        ))}
                      </div>
                    ))
                )}
              </div>
            </div>
            <SideFoot onFold={() => setFolded(true)} />
          </aside>
          {folded ? (
            <aside className="rail" aria-label={demo.controls.projectsAndAgents}>
              <button type="button" className="newp" onClick={empty ? startTour : newProject}>
                <Icon name="plus" /> new
                {waitingCount && !empty ? <b className="c-warn"> !{waitingCount}</b> : null}
              </button>
              <h5>PROJ</h5>
              {empty ? (
                <div className="none">none</div>
              ) : (
                railed.map((p) => (
                  <div key={p.key}>
                    <button type="button" className={`rproj${view === p.key ? ' on' : ''}`} data-key={p.key} onClick={railTo}>
                      {p.key}
                    </button>
                    {p.agents.map((a) => (
                      <button type="button" key={a.name} className="rag" data-key={p.key} onClick={railTo}>
                        <span className="tree">└</span> <AgentDot name={a.name} st={a.st} frame={frame} /> {a.name}
                      </button>
                    ))}
                  </div>
                ))
              )}
              <div className="rfoot">
                <Feedback />
                <button type="button" className="unrail" aria-label={demo.controls.showSidebar} onClick={() => setFolded(false)}>
                  <Icon name="hide" />
                </button>
              </div>
            </aside>
          ) : null}

          <div className="main">
            <div className="tabrow" id="tabrow">
              {mine
                ? mine.tabs.map((x, i) => (
                    <span
                      className={`tab${i === mine.act ? ' on' : ''}`}
                      key={x.id}
                      onClick={() => changeFresh(mine.id, (f) => ({ ...f, act: i }))}
                    >
                      <span className="n" style={{ color: AGENT_COLORS[x.name] }}>
                        {i + 1}
                      </span>
                      {x.kind === 'zsh' ? (
                        <span className="c-dim">○ </span>
                      ) : (
                        <>
                          <AgentDot name={x.name} st={x.st} frame={frame} />{' '}
                        </>
                      )}
                      {x.name}
                      {mine.split && i === mine.act ? ' +1' : ''}{' '}
                      <span
                        className="c-dim tx"
                        onClick={(e) => {
                          e.stopPropagation();
                          closeFreshTab(mine, i);
                        }}
                      >
                        <Icon name="close" />
                      </span>
                    </span>
                  ))
                : other
                ? other.tabs.map((x, i) => (
                    <span className={`tab${i === otherTab ? ' on' : ''}`} key={x.name} onClick={() => setOtherTab(i)}>
                      <span className="n" style={{ color: AGENT_COLORS[x.name] }}>
                        {i + 1}
                      </span>
                      <AgentDot name={x.name} st={x.st} frame={frame} /> {x.name}
                      {i === 0 && other.panes.length > 1 ? ` +${other.panes.length - 1}` : ''}{' '}
                      <span className="flag">
                        <Icon name="pin" />
                      </span>{' '}
                      <span className="c-dim tx">
                        <Icon name="close" />
                      </span>
                    </span>
                  ))
                : empty
                  ? null
                  : sim.tabs.map((x, i) => {
                      const c = AGENT_COLORS[x.name] || AGENT_COLORS.zsh;
                      const stt = sim.inter ? (x.kind !== 'zsh' ? x.st : null) : sim.ag[x.name];
                      return (
                        <span
                          className={`tab${i === sim.act ? ' on' : ''}`}
                          data-i={i}
                          key={x.id}
                          onClick={() => {
                            ensureInteractive();
                            setCard(null);
                            setPanel((p) => (p === 'liber' ? p : null));
                            setSim((s) => ({ ...s, act: Math.min(i, s.tabs.length - 1) }));
                          }}
                        >
                          <span className="n" style={{ color: c }}>
                            {i + 1}
                          </span>
                          {stt ? (
                            <>
                              <AgentDot name={x.name} st={stt} frame={frame} />{' '}
                            </>
                          ) : (
                            <span className="c-dim">○ </span>
                          )}
                          {x.name}
                          {split && i === sim.act ? ' +1' : ''}
                          {notes[`tab-${x.id}`] && !off.includes('liber') ? <span className="c-lav"> ✎</span> : null}{' '}
                          <span
                            className={`flag${x.pin ? ' pin' : ''}`}
                            onClick={(e) => {
                              e.stopPropagation();
                              pinAt(i);
                            }}
                          >
                            <Icon name="pin" />
                          </span>{' '}
                          <span
                            className="c-dim tx"
                            onClick={(e) => {
                              e.stopPropagation();
                              closeAt(i);
                            }}
                          >
                            <Icon name="close" />
                          </span>
                        </span>
                      );
                    })}
              {empty ? null : (
                <>
                    <button type="button" className="plus" aria-label={demo.controls.newTab} onClick={() => openTab('zsh')}>
                      <span className="hint">
                        New tab <i>· ctrl+q t</i>
                      </span>
                      <Icon name="plus" />
                    </button>
                    {hasClosed && !mine ? (
                      <button type="button" className="undo" aria-label={demo.controls.bringTabBack} onClick={reopen}>
                        <Icon name="reopen" />
                      </button>
                    ) : null}
                </>
              )}
              <span className="right">
                {empty ? null : (
                  <>
                    <button
                      type="button"
                      className="split"
                      aria-pressed={mine ? mine.split : split}
                      onClick={() => {
                        ensureInteractive();
                        if (mine) {
                          changeFresh(mine.id, (f) => ({ ...f, split: !f.split }));
                          return;
                        }
                        setView('ouija');
                        setSplit((v) => !v);
                      }}
                    >
                      <span className="hint">
                        Split <i>· ctrl+q s</i>
                      </span>
                      <Icon name="split" /> split
                    </button>
                    <button
                      type="button"
                      className={`limbo${limboOpen ? ' open' : ''}${resting.length ? '' : ' none'}`}
                      aria-expanded={limboOpen}
                      onClick={() => {
                        ensureInteractive();
                        setCard(null);
                        setPanel(null);
                        setLimboOpen((v) => !v);
                      }}
                    >
                      <span className="hint">
                        {resting.length ? 'Limbo: invoke resting tabs' : 'Limbo: send a tab away, bring it back later'}{' '}
                        <i>· alt+shift+o</i>
                      </span>
                      <Icon name="moon" /> limbo {resting.length || null}
                    </button>
                  </>
                )}
              </span>
              <button
                className={`bell${notifier.list.length && !empty ? ' has' : ''}${notifier.ringing ? ' ring' : ''}`}
                type="button"
                aria-label={demo.controls.notifications}
                aria-expanded={notifier.inboxOpen}
                onClick={() => notifier.setOpen(!notifier.inboxOpen)}
              >
                <span className="hint">
                  Notifications <i>· alt+shift+i</i>
                </span>
                <EnvelopeIcon />
                {notifier.list.length && !empty ? <b>{notifier.list.length}</b> : null}
              </button>
            </div>

            {empty ? (
              <Welcome onNew={startTour} onSummon={summon} />
            ) : (
              <div className="panes" id="pane">
                {mine && mineTab ? (
                  <>
                    <div
                      className="pane on poke"
                      onClick={() => {
                        if (mineTab.kind !== 'zsh') return;
                        changeFresh(mine.id, (f) => ({
                          ...f,
                          tabs: f.tabs.map((t, i) => (i === f.act ? { ...t, kind: 'claude', name: 'claude' } : t)),
                        }));
                      }}
                    >
                      <header>
                        <span className="c-lav">●</span>
                        <PaneName name={mineTab.name} />
                        <span className="cwd">~/projects/ouija</span>
                        <button
                          type="button"
                          className="x"
                          aria-label={demo.controls.closeTerminal}
                          onClick={(e) => {
                            e.stopPropagation();
                            closeFreshTab(mine, mine.act);
                          }}
                        >
                          <Icon name="close" />
                        </button>
                      </header>
                      <TerminalPaneBody tab={mineTab} showPromptCaret />
                    </div>
                    {mine.split ? (
                      <div className="pane">
                        <header>
                          <span className="c-lav">●</span>
                          <b>zsh</b>
                          <span className="cwd">~/projects/ouija</span>
                          <button
                            type="button"
                            className="x"
                            aria-label={demo.controls.closeSplit}
                            onClick={() => changeFresh(mine.id, (f) => ({ ...f, split: false }))}
                          >
                            <Icon name="close" />
                          </button>
                        </header>
                        <div className="pbody">
                          <div className="out sh">
                            <div className="l">
                              <span className="pg">➜&nbsp;</span>
                              <span className="caret" />
                            </div>
                          </div>
                        </div>
                      </div>
                    ) : null}
                  </>
                ) : other ? (
                  (otherTab && other.second ? [other.second] : other.panes)
                    .filter((pane) => !removed.includes(`${other.key}:${pane.name}`))
                    .map((pane, i) => (
                    <div className={`pane${i === 0 ? ' on' : ''}`} key={pane.name}>
                      <header>
                        <AgentDot name={pane.name} st={pane.st} frame={frame} />
                        <PaneName name={pane.name} />
                        <span className="cwd">~/projects/{other.key}</span>
                        <button
                          type="button"
                          className="x"
                          aria-label={demo.controls.closeTerminal}
                          onClick={() => setRemoved((r) => [...r, `${other.key}:${pane.name}`])}
                        >
                          <Icon name="close" />
                        </button>
                      </header>
                      <div className="pbody">
                        <div className="out">{renderLines(pane.lines)}</div>
                      </div>
                    </div>
                  ))
                ) : (
                  <>
                    <div className="pane on poke" onClick={poke}>
                      <header>
                        <span className="wd" id="ph-m">
                          {sim.ag[activeName] ? (
                            <AgentDot name={activeName} st={sim.ag[activeName]} frame={frame} />
                          ) : (
                            <span className="c-lav">●</span>
                          )}
                        </span>
                        <PaneName name={activeName} />
                        <span className="cwd">~/projects/ouija</span>
                        <button
                          type="button"
                          className="x"
                          aria-label={demo.controls.closeTerminal}
                          onClick={(e) => {
                            e.stopPropagation();
                            closeAt(sim.act);
                          }}
                        >
                          <Icon name="close" />
                        </button>
                      </header>
                      {activeTab ? <TerminalPaneBody tab={activeTab} showPromptCaret={sim.inter} /> : null}
                    </div>
                    {split ? (
                      <div className="pane">
                        <header>
                          <span className="c-lav">●</span>
                          <b>zsh</b>
                          <span className="cwd">~/projects/ouija</span>
                          <button type="button" className="x" aria-label={demo.controls.closeSplit} onClick={() => setSplit(false)}>
                            <Icon name="close" />
                          </button>
                        </header>
                        <div className="pbody">
                          <div className="out sh">
                            <div className="l">
                              <span className="pg">➜&nbsp;</span>
                              <span className="caret" />
                            </div>
                          </div>
                        </div>
                      </div>
                    ) : null}
                  </>
                )}
              </div>
            )}

            {card && !empty && !other && !mine ? (
              <FilesCard card={card} onChange={setCard} onSend={tellAgent} onClose={() => setCard(null)} />
            ) : null}

            {panel === 'changes' && !empty ? <ChangesCard git={git} onChange={setGit} onClose={() => setPanel(null)} /> : null}
            {panel === 'docker' && !empty ? <DockerCard docker={docker} onChange={setDocker} onClose={() => setPanel(null)} /> : null}
            {panel === 'liber' && !empty ? (
              <LiberCard
                tab={noteTab?.name ?? other?.tabs[otherTab]?.name ?? ''}
                note={notes[noteKey] ?? ''}
                onChange={(note) => setNotes((all) => ({ ...all, [noteKey]: note }))}
                onClose={() => setPanel(null)}
              />
            ) : null}
            {panel === 'plugins' && !empty ? (
              <PluginsCard
                off={off}
                onToggle={(key) => setOff((all) => (all.includes(key) ? all.filter((k) => k !== key) : [...all, key]))}
                onClose={() => setPanel(null)}
              />
            ) : null}

            {limboOpen && !empty ? (
              <div className="limbobox">
                <div className="lh">
                  <Icon name="moon" /> <b>Limbo</b> <em>{resting.length}</em>
                  <button type="button" aria-label={demo.controls.closeLimbo} onClick={() => setLimboOpen(false)}>
                    <Icon name="close" />
                  </button>
                </div>
                {resting.map((r) => (
                  <div
                    key={r.name}
                    className="rest"
                    onClick={() => {
                      setGone((g) => [...g, r.name]);
                      setLimboOpen(false);
                      openTab(r.agent as TabKind);
                      flash(`invoked back: ${r.name}`);
                    }}
                  >
                    <div className="muted">{r.project}</div>
                    <div className="le">
                      <span className="c-lav">
                        <Icon name="moon" />
                      </span>
                      <span>{r.name}</span>
                      <span style={{ color: AGENT_COLORS[r.agent] }}>{r.agent}</span>
                      <span className="age muted">{r.age}</span>
                      <button
                        type="button"
                        className="muted forget"
                        aria-label={formatMessage(demo.controls.forget, { name: r.name })}
                        onClick={(e) => {
                          e.stopPropagation();
                          setGone((g) => [...g, r.name]);
                        }}
                      >
                        <Icon name="close" />
                      </button>
                    </div>
                  </div>
                ))}
                {resting.length ? null : <div className="muted">nothing at rest</div>}
                <div className="lf">
                  <span className="muted">auto-rest:</span> {REST[restAfter]}{' '}
                  <button type="button" className="c-lav" aria-label={demo.controls.changeAutoRest} onClick={() => setRestAfter((v) => (v + 1) % REST.length)}>
                    ‹›
                  </button>
                  <div className="muted">enter invoke · x forget</div>
                </div>
              </div>
            ) : null}

            <div className="sbar" id="sbar">
              {empty ? (
                <>
                  <span className="mode menu">BOARD</span>
                  <b>enter</b> type <span>·</span>
                  <b>n</b> project <span>·</span>
                  <b>t</b> tab <span>·</span>
                  <b>s</b> split <span>·</span>
                  <b>?</b> keys
                </>
              ) : !sim.inter || other || mine ? (
                <>
                  <span className="mode">TERMINAL</span>
                  <b>ctrl+q</b> board <span>·</span>
                  <b>alt+shift+arrows</b> switch <span>·</span>
                  <b>wheel</b> scroll
                </>
              ) : sim.mode === 'goto' ? (
                <>
                  <span className="mode menu">GO TO</span>
                  {sim.gotoQ}
                  <span className="caret" /> <span>·</span>
                  <b>enter</b> go <span>·</span>
                  <b>esc</b> cancel
                </>
              ) : sim.mode === 'menu' ? (
                <>
                  <span className="mode menu">BOARD</span>
                  {sim.flashMsg || (
                    <>
                      <b>t</b> tab <span>·</span>
                      <b>x</b> close <span>·</span>
                      <b>p</b> pin <span>·</span>
                      <b>T</b> reopen <span>·</span>
                      <b>a</b> agent <span>·</span>
                      <b>/</b> go to <span>·</span>
                      <b>?</b> keys
                    </>
                  )}
                </>
              ) : (
                <>
                  <span className="mode">TERMINAL</span>
                  {sim.flashMsg || (
                    <>
                      <b>esc</b> board <span>·</span>
                      <b>alt+shift+arrows</b> switch <span>·</span>
                      <b>/exit</b> leave an agent
                    </>
                  )}
                </>
              )}
            </div>
            <PluginBar
              empty={empty}
              open={opened}
              off={off}
              counts={{ changes: changedCount(git), docker: runningCount(docker) }}
              onPick={pickPlugin}
            />
          </div>
        </div>

        <NotifierOverlay
          list={notifier.list}
          shown={notifier.shown}
          inboxOpen={notifier.inboxOpen}
          animSeq={notifier.animSeq}
          balloonRef={balloonRef}
          lifeBarRef={lifeBarRef}
          onGo={notifier.go}
          onHideBalloon={notifier.hideBalloon}
          onOpenInbox={notifier.setOpen}
          onClearAll={notifier.clearAll}
          onRemoveItem={notifier.removeById}
        />
      </div>

      <div className="tries" id="tries">
        <span className="tl">{demo.triesLabel}</span>
        <button
          type="button"
          className={busyScene === 'need' ? 'busy' : undefined}
          data-try="need"
          onClick={() => runScene('need')}
        >
          <kbd>a</kbd> {demo.tries.need}
        </button>
        <button
          type="button"
          className={busyScene === 'pin' ? 'busy' : undefined}
          data-try="pin"
          onClick={() => runScene('pin')}
        >
          <kbd>p</kbd> {demo.tries.pin}
        </button>
        <button
          type="button"
          className={busyScene === 'close' ? 'busy' : undefined}
          data-try="close"
          onClick={() => runScene('close')}
        >
          <kbd>x</kbd> <kbd>T</kbd> {demo.tries.close}
        </button>
        <button
          type="button"
          className={busyScene === 'goto' ? 'busy' : undefined}
          data-try="goto"
          onClick={() => runScene('goto')}
        >
          <kbd>/</kbd> {demo.tries.goto}
        </button>
        <button
          type="button"
          className={busyScene === 'tab' ? 'busy' : undefined}
          data-try="tab"
          onClick={() => runScene('tab')}
        >
          <kbd>t</kbd> {demo.tries.tab}
        </button>
        <button
          type="button"
          className={busyScene === 'sound' ? 'busy' : undefined}
          data-try="sound"
          onClick={() => runScene('sound')}
        >
          <kbd>♪</kbd> {demo.tries.sound}
        </button>
        <button
          type="button"
          className={busyScene === 'files' ? 'busy' : undefined}
          data-try="files"
          onClick={() => runScene('files')}
        >
          <kbd>e</kbd> {demo.tries.files}
        </button>
        <button
          type="button"
          className={busyScene === 'changes' ? 'busy' : undefined}
          data-try="changes"
          onClick={() => runScene('changes')}
        >
          <kbd>g</kbd> {demo.tries.changes}
        </button>
        <button
          type="button"
          className={busyScene === 'docker' ? 'busy' : undefined}
          data-try="docker"
          onClick={() => runScene('docker')}
        >
          <kbd>D</kbd> {demo.tries.docker}
        </button>
        <button type="button" data-try="replay" className="rp" onClick={startOver}>
          {demo.tries.replay}
        </button>
      </div>
    </div>
  );
}
