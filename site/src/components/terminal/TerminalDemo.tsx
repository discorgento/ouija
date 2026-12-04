// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import { ASSET_BASE } from '@/lib/constants';
import { useGitHubMeta } from '@/lib/github-meta';
import { EnvelopeIcon, NotifierOverlay } from './NotifierOverlay';
import { AGENT_COLORS, AgentDot, StatusWord, TerminalPaneBody } from './TerminalScreens';
import type { AgentStatus, DemoMode, DemoTab, NotificationItem, NotifyKind, SceneKey, TabKind, TermLine } from './types';
import { useNotifier } from './useNotifier';

const PRIO: Record<AgentStatus, number> = { waiting: 4, working: 3, done: 2, idle: 1, error: 1 };

const SEED_NOTES: readonly [NotifyKind, string, string, string, number][] = [
  ['failed', 'codex', 'api', 'fix the login test', 9],
  ['waiting', 'gemini', 'web', 'approve the edit?', 4],
  ['done', 'aider', 'docs', 'update the changelog', 2],
  ['done', 'copilot', 'site', 'rename the helpers', 0],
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
      [[{ text: 'A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.' }]],
      'idle',
    ],
  ],
};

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
  const { tag } = useGitHubMeta();
  const [sim, setSim] = useState<SimState>(INITIAL_SIM);
  const [frame, setFrame] = useState(0);
  const [busyScene, setBusyScene] = useState<SceneKey | null>(null);

  const demoRef = useRef<HTMLDivElement>(null);
  const balloonRef = useRef<HTMLDivElement>(null);
  const lifeBarRef = useRef<HTMLElement>(null);

  const simRef = useRef(sim);
  const autoTimersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
  const sceneTimersRef = useRef<ReturnType<typeof setTimeout>[]>([]);
  const flashTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const closedTabsRef = useRef<DemoTab[]>([]);
  const runningRef = useRef(false);
  const manualRef = useRef(false);
  const sceneSeqRef = useRef(0);
  const seenStRef = useRef<Record<string, AgentStatus>>({});
  const onGoRef = useRef<(n: NotificationItem) => void>(() => {});
  const playAutoDemoRef = useRef<() => void>(() => {});

  const notifier = useNotifier(demoRef, lifeBarRef, balloonRef, onGoRef);
  const notifierRef = useRef(notifier);

  useEffect(() => {
    simRef.current = sim;
  }, [sim]);

  useEffect(() => {
    notifierRef.current = notifier;
  }, [notifier]);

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

  const setStaticStillState = useCallback(() => {
    clearAutoTimers();
    seenStRef.current = {};
    setSim({
      tabs: [makeTab('claude'), makeTab('opencode')],
      act: 1,
      ag: { claude: 'idle', opencode: 'idle' },
      lastp: {},
      inter: false,
      mode: 'term',
      gotoQ: '',
      flashMsg: '',
    });
  }, [clearAutoTimers]);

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
                                            text: 'A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.',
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
                          });
                          at(13000, () => {
                            if (!manualRef.current && runningRef.current) playAutoDemoRef.current();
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
    manualRef.current = true;
    runningRef.current = false;
    clearAutoTimers();
    seenStRef.current = {};
    closedTabsRef.current = [];
    setFrame(0);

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
            text: 'A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.',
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

  useEffect(() => {
    playAutoDemoRef.current = playAutoDemo;
  }, [playAutoDemo]);

  useEffect(() => {
    onGoRef.current = (n: NotificationItem) => {
      ensureInteractive();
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
    SEED_NOTES.forEach(([kind, key, project, task, mins]) => {
      notifierRef.current.tell(
        kind,
        { key, name: key, project, task },
        { quiet: true, at: Date.now() - mins * 60000 },
      );
    });

    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    let io: IntersectionObserver | null = null;
    if (still) {
      autoTimersRef.current.push(setTimeout(setStaticStillState, 0));
    } else if ('IntersectionObserver' in window && demoRef.current) {
      io = new IntersectionObserver(
        (es) => {
          if (manualRef.current) return;
          if (es[0].isIntersecting && !runningRef.current) {
            runningRef.current = true;
            playAutoDemo();
          } else if (!es[0].isIntersecting && runningRef.current) {
            runningRef.current = false;
            clearAutoTimers();
          }
        },
        { threshold: 0.25 },
      );
      io.observe(demoRef.current);
    } else {
      runningRef.current = true;
      playAutoDemo();
    }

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
      io?.disconnect();
      clearAutoTimers();
      clearSceneTimers();
      if (flashTimerRef.current) clearTimeout(flashTimerRef.current);
      window.removeEventListener('resize', fit);
    };
  }, [clearAutoTimers, clearSceneTimers, playAutoDemo, setStaticStillState]);

  const anyWorking = useMemo(
    () => Object.values(sim.ag).some((st) => st === 'working'),
    [sim.ag],
  );

  useEffect(() => {
    if (!anyWorking) return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const id = setInterval(() => {
      setFrame((f) => (f + 1) % 10);
    }, 90);
    return () => clearInterval(id);
  }, [anyWorking]);

  const runScene = useCallback(
    (name: SceneKey) => {
      if (name === 'replay') {
        if (!simRef.current.inter) return;
        clearSceneTimers();
        sceneSeqRef.current++;
        manualRef.current = false;
        setBusyScene(null);
        const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        if (still) {
          setStaticStillState();
        } else {
          runningRef.current = true;
          playAutoDemo();
        }
        return;
      }

      ensureInteractive();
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

      const say = (text: string, done: () => void) => {
        let n = 0;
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

      if (name === 'need') {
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
            ['waiting', 'gemini', 'web', 'approve the edit?'],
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
    [clearSceneTimers, ensureInteractive, flash, playAutoDemo, setStaticStillState],
  );

  const activeTab = sim.tabs[sim.act] || sim.tabs[0];
  const activeName = activeTab ? activeTab.name : 'zsh';
  const activeColor = AGENT_COLORS[activeName] || AGENT_COLORS.zsh;
  const agentNames = Object.keys(sim.ag);
  const waitingCount = agentNames.filter((n) => sim.ag[n] === 'waiting').length;

  return (
    <div className="stage">
      <div
        ref={demoRef}
        className="term"
        id="demo"
        role="img"
        aria-label="Demo of the ouija workspace: claude works in one tab, opencode in another, and the sidebar lists both with what each is doing. The buttons below run short examples: pin a tab, close and bring it back, go to the agent that needs you, go to a tab by name."
        style={{ '--acc': activeColor } as CSSProperties}
      >
        <div className="tbody">
          <aside className="side">
            <div className="logo">
              <img src={`${ASSET_BASE}/logo.svg`} alt="" />
              <b>ouija</b>
              <span className="dim" id="ver2">
                {tag || 'v0.13.0'}
              </span>
              <span className="fold">«</span>
            </div>
            <div className="newp">+ New project</div>
            <h5>
              PROJECTS <span>⌕ find</span>
            </h5>
            <div className="proj">
              <div className="r">
                <span className="dot">●</span>
                <span>gearcrew</span>
                <span className="ntabs flag">⚑</span>
                <span className="x">×</span>
              </div>
              <div className="br">
                <span className="dim">⎇</span>magento/magento-2…
                <span className="mk">
                  <span className="c-claude">●</span>
                </span>
              </div>
            </div>
            <div className="proj on" id="pcard">
              <div className="r">
                <span className="dot">●</span>
                <span>ouija</span>
                <span className="ntabs" id="ptabs">
                  {sim.tabs.length} {sim.tabs.length === 1 ? 'tab' : 'tabs'}
                </span>
                <span className="flag">⚑</span>
                <span className="x">×</span>
              </div>
              <div className="br">
                <span className="dim">⎇</span>feat/workspace-ag…
                <span className="mk" id="pmk">
                  {agentNames.map((n) => (
                    <AgentDot key={n} name={n} st={sim.ag[n]} frame={frame} />
                  ))}
                </span>
              </div>
            </div>
            <div className="agents">
              <h5 id="aghead">
                <em>
                  AGENTS
                  {waitingCount ? (
                    <>
                      {' '}
                      <span className="c-dim">·</span>{' '}
                      <span className="c-warn">{waitingCount} waiting</span>
                    </>
                  ) : null}
                </em>
                <span
                  className={`mute${notifier.muted ? ' off' : ''}`}
                  onClick={notifier.toggleMute}
                >
                  ♪ {notifier.muted ? 'off' : 'on'}
                </span>
              </h5>
              <div id="aglist">
                {agentNames.length ? (
                  <>
                    <div className="grp">
                      <span className="c-lav">▾</span> ouija
                    </div>
                    {agentNames.map((n, i) => {
                      const st = sim.ag[n];
                      const tree = i < agentNames.length - 1 ? '├─' : '└─';
                      return (
                        <div key={n}>
                          <div className={`ar${activeName === n ? ' sel' : ''}`}>
                            <span className="tree">{tree}</span>&nbsp;
                            <span className="wd">
                              <AgentDot name={n} st={st} frame={frame} />
                            </span>
                            <span className="nm">{n}</span>
                            <StatusWord st={st} />
                          </div>
                          {st === 'working' && sim.lastp[n] ? (
                            <div className="lastp">❯ {sim.lastp[n]}</div>
                          ) : null}
                        </div>
                      );
                    })}
                  </>
                ) : (
                  <div className="c-dim" style={{ padding: '0 4px' }}>
                    none running
                  </div>
                )}
              </div>
            </div>
          </aside>

          <div className="main">
            <div className="tabrow" id="tabrow">
              {sim.tabs.map((x, i) => {
                const c = AGENT_COLORS[x.name] || AGENT_COLORS.zsh;
                const stt = sim.inter ? (x.kind !== 'zsh' ? x.st : null) : sim.ag[x.name];
                return (
                  <span className={`tab${i === sim.act ? ' on' : ''}`} data-i={i} key={x.id}>
                    <span className="n" style={{ color: c }}>
                      {i + 1}
                    </span>
                    {stt ? (
                      <>
                        <AgentDot name={x.name} st={stt} frame={frame} />{' '}
                      </>
                    ) : null}
                    {x.name} <span className={`flag${x.pin ? ' pin' : ''}`}>⚑</span>{' '}
                    <span className="c-dim tx">×</span>
                  </span>
                );
              })}
              <span className="plus">+</span>
              <span className="undo">↶</span>
              <span className="split">◫ split</span>
              <button
                className={`bell${notifier.list.length ? ' has' : ''}${notifier.ringing ? ' ring' : ''}`}
                type="button"
                aria-label="Notifications"
                aria-expanded={notifier.inboxOpen}
                onClick={() => notifier.setOpen(!notifier.inboxOpen)}
              >
                <EnvelopeIcon />
                {notifier.list.length ? <b>{notifier.list.length}</b> : null}
              </button>
            </div>

            <div className="pane" id="pane">
              <header>
                <span className="wd" id="ph-m">
                  {sim.ag[activeName] ? <AgentDot name={activeName} st={sim.ag[activeName]} frame={frame} /> : null}
                </span>
                <b id="ph-t">{activeName}</b>
                <span className="cwd">~/projects/ouija</span>
                <span className="x">×</span>
              </header>
              {activeTab ? <TerminalPaneBody tab={activeTab} showPromptCaret={sim.inter} /> : null}
            </div>

            <div className="sbar" id="sbar">
              {!sim.inter ? (
                <>
                  <span className="mode">TERMINAL</span>
                  <b>ctrl+q</b> menu <span>·</span>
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
                  <span className="mode menu">MENU</span>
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
                      <b>esc</b> menu <span>·</span>
                      <b>alt+shift+←→</b> switch <span>·</span>
                      <b>/exit</b> leave an agent
                    </>
                  )}
                </>
              )}
            </div>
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
        <span className="tl">See it work:</span>
        <button
          type="button"
          className={busyScene === 'need' ? 'busy' : undefined}
          data-try="need"
          onClick={() => runScene('need')}
        >
          <kbd>a</kbd> the agent that needs you
        </button>
        <button
          type="button"
          className={busyScene === 'pin' ? 'busy' : undefined}
          data-try="pin"
          onClick={() => runScene('pin')}
        >
          <kbd>p</kbd> pin a tab
        </button>
        <button
          type="button"
          className={busyScene === 'close' ? 'busy' : undefined}
          data-try="close"
          onClick={() => runScene('close')}
        >
          <kbd>x</kbd> <kbd>T</kbd> close it, bring it back
        </button>
        <button
          type="button"
          className={busyScene === 'goto' ? 'busy' : undefined}
          data-try="goto"
          onClick={() => runScene('goto')}
        >
          <kbd>/</kbd> go to a tab by name
        </button>
        <button
          type="button"
          className={busyScene === 'tab' ? 'busy' : undefined}
          data-try="tab"
          onClick={() => runScene('tab')}
        >
          <kbd>t</kbd> a new tab
        </button>
        <button
          type="button"
          className={busyScene === 'sound' ? 'busy' : undefined}
          data-try="sound"
          onClick={() => runScene('sound')}
        >
          <kbd>♪</kbd> hear the alerts
        </button>
        <button type="button" data-try="replay" className="rp" onClick={() => runScene('replay')}>
          ↺ replay
        </button>
      </div>
    </div>
  );
}
