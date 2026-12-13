// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT
'use client';

import { type CSSProperties, type ReactNode, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ASSET_BASE, TOUR_EVENT } from '@/lib/constants';
import { AGENT_ICONS, type BrandIcon, TERMINAL_ICONS } from './brand-icons';

type Pos = { x: number; y: number };
type Layout = {
  w: number;
  h: number;
  hub: Pos;
  pos: (i: number, n: number, side: 1 | -1) => Pos;
  thread: (p: Pos, side: 1 | -1) => string;
  flow: (p: Pos, side: 1 | -1) => string; // same thread, drawn planchette → icon
  arc: (a: Pos, b: Pos, side: 1 | -1) => string;
};

// The spark always travels at the same speed (svg units per second), whatever the pair
// picked; it rests a moment at the end of the lap before starting over.
const SPEED = { d: 430, m: 175 };
const REST = 0.6;

// How long a pick by hand holds before the board picks again by itself, in ms.
const RESUME = 10_000;

// Length of a "M x y Q ..." / "M x y C ..." path, sampled; pure so server and client agree.
function pathLen(d: string): number {
  const n = d.match(/-?\d+(?:\.\d+)?/g)?.map(Number) ?? [];
  const cubic = d.includes('C');
  const pts = cubic ? 4 : 3;
  if (n.length < pts * 2) return 0;
  const at = (t: number): Pos => {
    const k = 1 - t;
    const P = (i: number): Pos => ({ x: n[i * 2], y: n[i * 2 + 1] });
    const [a, b, c, e] = [P(0), P(1), P(2), P(3)];
    if (!cubic)
      return {
        x: k * k * a.x + 2 * k * t * b.x + t * t * c.x,
        y: k * k * a.y + 2 * k * t * b.y + t * t * c.y,
      };
    const w = [k * k * k, 3 * k * k * t, 3 * k * t * t, t * t * t];
    return {
      x: w[0] * a.x + w[1] * b.x + w[2] * c.x + w[3] * e.x,
      y: w[0] * a.y + w[1] * b.y + w[2] * c.y + w[3] * e.y,
    };
  };
  let len = 0;
  let prev = at(0);
  for (let i = 1; i <= 32; i++) {
    const cur = at(i / 32);
    len += Math.hypot(cur.x - prev.x, cur.y - prev.y);
    prev = cur;
  }
  return len;
}

const endOf = (d: string): Pos => {
  const n = d.match(/-?\d+(?:\.\d+)?/g)!.map(Number);
  return { x: n[n.length - 2], y: n[n.length - 1] };
};
const startOf = (d: string): Pos => {
  const n = d.match(/-?\d+(?:\.\d+)?/g)!.map(Number);
  return { x: n[0], y: n[1] };
};

// Geometry and clock of one lap: terminal → through the planchette → agent.
function lap(layout: Layout, cls: 'd' | 'm', t: number, a: number) {
  const up = layout.thread(layout.pos(t, TERMINAL_ICONS.length, -1), -1);
  const down = layout.flow(layout.pos(a, AGENT_ICONS.length, 1), 1);
  const a0 = endOf(up);
  const b0 = startOf(down);
  const gap = Math.hypot(b0.x - a0.x, b0.y - a0.y);
  const l1 = pathLen(up);
  const l2 = pathLen(down);
  const total = l1 + gap + l2;
  const move = total / SPEED[cls];
  return {
    path: `${up} L${b0.x} ${b0.y} ${down.replace(/^M[^QC]*/, '')}`,
    move,
    lap: move + REST,
    arrive: (l1 + gap / 2) / SPEED[cls],
  };
}

const u = (i: number, n: number) => (i - (n - 1) / 2) / ((n - 1) / 2);

// Wide: two arches side by side, like the letters of a ouija board, planchette between them.
const WIDE: Layout = {
  w: 1000,
  h: 220,
  hub: { x: 500, y: 150 },
  pos: (i, n, side) => ({
    x: (side === -1 ? 40 : 582) + i * 54,
    y: 36 + 52 * u(i, n) ** 2,
  }),
  thread: (p, side) => `M${p.x} ${p.y + 26} Q${p.x} 150 ${500 + side * 62} 150`,
  flow: (p, side) => `M${500 + side * 62} 150 Q${p.x} 150 ${p.x} ${p.y + 26}`,
  arc: (a, b) => `M${a.x} ${a.y} Q${(a.x + b.x) / 2} -16 ${b.x} ${b.y}`,
};

// Narrow: terminals arch over the planchette, agents arch under it.
const NARROW: Layout = {
  w: 400,
  h: 330,
  hub: { x: 200, y: 150 },
  pos: (i, n, side) => ({
    x: 28 + i * 49.1,
    y: side === -1 ? 38 + 26 * u(i, n) ** 2 : 262 - 26 * u(i, n) ** 2,
  }),
  thread: (p, side) => {
    const y0 = side === -1 ? p.y + 24 : p.y - 24;
    const y1 = side === -1 ? 122 : 178;
    const mid = (y0 + y1) / 2;
    return `M${p.x} ${y0} C${p.x} ${mid}, 200 ${mid}, 200 ${y1}`;
  },
  flow: (p, side) => {
    const y0 = side === -1 ? p.y + 24 : p.y - 24;
    const y1 = side === -1 ? 122 : 178;
    const mid = (y0 + y1) / 2;
    return `M200 ${y1} C200 ${mid}, ${p.x} ${mid}, ${p.x} ${y0}`;
  },
  arc: (a, b, side) => `M${a.x} ${a.y} Q${(a.x + b.x) / 2} ${side === -1 ? 4 : 296} ${b.x} ${b.y}`,
};

// The next of n in a shuffled order: each comes once before any comes again, and
// never the one there is now, so the picks look random without repeating.
function draw(bag: number[], n: number, now: number): number {
  if (bag.length === 0) {
    bag.push(...Array.from({ length: n }, (_, i) => i));
    for (let i = n - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [bag[i], bag[j]] = [bag[j], bag[i]];
    }
  }
  const i = bag.findIndex((v) => v !== now);
  return i < 0 ? bag.shift()! : bag.splice(i, 1)[0];
}

const pct = (v: number, of: number) => `${(v / of) * 100}%`;

function Threads({
  layout,
  icons,
  sel,
  hov,
  side,
}: {
  layout: Layout;
  icons: BrandIcon[];
  sel: number;
  hov: number | null;
  side: 1 | -1;
}) {
  const pos = icons.map((_, i) => layout.pos(i, icons.length, side));
  return (
    <>
      <path className="cv-arc" d={layout.arc(pos[0], pos[pos.length - 1], side)} />
      {pos.map((p, i) => (
        <path
          key={i}
          className={`${i === sel ? 'cv-thread on' : i === hov ? 'cv-thread hov' : 'cv-thread'}${side === 1 ? ' out' : ''}`}
          d={layout.thread(p, side)}
        />
      ))}
    </>
  );
}

// One mote of the comet: it follows the shared route, `delay` seconds behind the head.
function Mote({
  path,
  dur,
  end,
  delay,
  peak,
  children,
  className,
}: {
  path: string;
  dur: number;
  end: string;
  delay: number;
  peak: number;
  children: ReactNode;
  className: string;
}) {
  return (
    <g className={className} opacity={0}>
      <animateMotion
        begin={`${delay}s`}
        dur={`${dur}s`}
        repeatCount="indefinite"
        path={path}
        calcMode="linear"
        keyPoints="0;1;1"
        keyTimes={`0;${end};1`}
      />
      <animate
        attributeName="opacity"
        begin={`${delay}s`}
        dur={`${dur}s`}
        repeatCount="indefinite"
        calcMode="discrete"
        values={`${peak};0`}
        keyTimes={`0;${end}`}
      />
      {children}
    </g>
  );
}

// The message makes the whole trip at constant speed, as a small comet: a spinning
// four-point star followed by fading embers. It leaves the chosen terminal, crosses the
// planchette and reaches the chosen agent.
const EMBERS = [
  { r: 4, peak: 0.55 },
  { r: 3.3, peak: 0.42 },
  { r: 2.6, peak: 0.3 },
  { r: 2, peak: 0.2 },
  { r: 1.4, peak: 0.12 },
];

function Spark({ layout, cls, t, a }: { layout: Layout; cls: 'd' | 'm'; t: number; a: number }) {
  const { path, move, lap: dur } = lap(layout, cls, t, a);
  const end = (move / dur).toFixed(4);
  return (
    <>
      {EMBERS.map((e, i) => (
        <Mote
          key={e.r}
          className="cv-ember"
          path={path}
          dur={dur}
          end={end}
          delay={(EMBERS.length - i) * 0.055}
          peak={e.peak}
        >
          <circle r={e.r} />
        </Mote>
      ))}
      <Mote className="cv-spark" path={path} dur={dur} end={end} delay={0} peak={1}>
        <path d="M0 -10 L2.7 -2.7 L10 0 L2.7 2.7 L0 10 L-2.7 2.7 L-10 0 L-2.7 -2.7Z">
          <animateTransform
            attributeName="transform"
            type="rotate"
            from="0"
            to="360"
            dur="1.4s"
            repeatCount="indefinite"
          />
        </path>
      </Mote>
    </>
  );
}

function BrandSvg({ icon, className }: { icon: BrandIcon; className?: string }) {
  return (
    <svg className={className} viewBox={icon.viewBox ?? '0 0 24 24'} aria-hidden="true">
      {icon.stroke ? (
        <path
          d={icon.path}
          fill="none"
          stroke="currentColor"
          strokeWidth="1.7"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      ) : (
        <path d={icon.path} fill="currentColor" />
      )}
    </svg>
  );
}

function Mark({ icon }: { icon: BrandIcon }) {
  return <BrandSvg icon={icon} className="cv-mark" />;
}

function Tiles({
  icons,
  sel,
  onPick,
  onHover,
  side,
  pulse,
  label,
}: {
  label: string;
  icons: BrandIcon[];
  sel: number;
  onPick: (i: number) => void;
  onHover: (i: number | null) => void;
  side: 1 | -1;
  pulse: number;
}) {
  return (
    <div role="group" aria-label={label} className="cv-set">
      {icons.map((icon, i) => {
        const w = WIDE.pos(i, icons.length, side);
        const n = NARROW.pos(i, icons.length, side);
        const style = {
          '--x': pct(w.x, WIDE.w),
          '--y': pct(w.y, WIDE.h),
          '--mx': pct(n.x, NARROW.w),
          '--my': pct(n.y, NARROW.h),
        } as CSSProperties;
        return (
          <button
            type="button"
            key={icon.name}
            className={i === sel ? 'cv-tile on' : 'cv-tile'}
            style={style}
            onClick={() => onPick(i)}
            onMouseEnter={() => onHover(i)}
            onMouseLeave={() => onHover(null)}
            onFocus={() => onHover(i)}
            onBlur={() => onHover(null)}
            aria-pressed={i === sel}
            aria-label={icon.name}
            data-name={icon.name}
          >
            {i === sel ? <i key={pulse} className="cv-ring" aria-hidden="true" /> : null}
            <BrandSvg icon={icon} />
          </button>
        );
      })}
    </div>
  );
}

export function Converge() {
  const [t, setT] = useState(0);
  const [a, setA] = useState(0);
  const [auto, setAuto] = useState(true);
  const [pulse, setPulse] = useState(0);
  const [hovT, setHovT] = useState<number | null>(null);
  const [hovA, setHovA] = useState<number | null>(null);
  const [paused, setPaused] = useState(false);
  const [hold, setHold] = useState(false); // pointer or focus is on the board
  const [away, setAway] = useState(false); // the board is out of sight
  const [epoch, setEpoch] = useState(0); // bumped on play, so the comet starts a fresh lap
  const board = useRef<HTMLDivElement>(null);
  const bagT = useRef<number[]>([]);
  const bagA = useRef<number[]>([]);

  // Each new pair starts its comet at the terminal: the clock of an SVG counts from
  // when the page opened, and a comet drawn later would appear halfway along. It is
  // set before the paint, or the comet shows there for a frame.
  useLayoutEffect(() => {
    board.current?.querySelectorAll<SVGSVGElement>('svg.cv-threads').forEach((svg) => svg.setCurrentTime(0));
  }, [t, a, epoch]);

  // Out of sight, nothing moves: the comet would only spend the battery.
  useEffect(() => {
    const el = board.current;
    if (!el || typeof IntersectionObserver === 'undefined') return;
    const seen = new IntersectionObserver(([e]) => setAway(!e.isIntersecting));
    seen.observe(el);
    return () => seen.disconnect();
  }, []);

  // pausing freezes the comet itself, not only the automatic picks
  useEffect(() => {
    board.current?.querySelectorAll('svg').forEach((svg) => {
      if (paused || away) svg.pauseAnimations();
      else svg.unpauseAnimations();
    });
  }, [paused, away, epoch]);

  const toggle = () => {
    if (paused) {
      setEpoch((n) => n + 1);
      setPulse((n) => n + 1);
    }
    setPaused((v) => !v);
  };

  useEffect(() => {
    if (!auto || paused || hold || away || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const narrow = window.matchMedia('(max-width: 760px)').matches;
    const ms = (narrow ? lap(NARROW, 'm', t, a) : lap(WIDE, 'd', t, a)).lap * 1000;
    // The comet keeps looping while held, so wait for the end of its current lap, by
    // the clock of the SVG it flies in: another clock drifts, and cuts a trip short.
    const svg = board.current?.querySelector<SVGSVGElement>(`svg.cv-threads.${narrow ? 'm' : 'd'}`);
    // The pair changes halfway through the rest, while no comet shows: a timer a few
    // ms late would otherwise let the old one start its lap again.
    const at = ms - (REST * 1000) / 2;
    const wait = (at - (((svg?.getCurrentTime() ?? 0) * 1000) % ms) + ms) % ms;
    const id = setTimeout(() => {
      setPulse((n) => n + 1);
      setT(draw(bagT.current, TERMINAL_ICONS.length, t));
      setA(draw(bagA.current, AGENT_ICONS.length, a));
    }, wait);
    return () => clearTimeout(id);
  }, [auto, paused, hold, away, t, a]);

  // The first pair is drawn once the page is here: the server's is always the same.
  useEffect(() => {
    const id = setTimeout(() => {
      setT((v) => draw(bagT.current, TERMINAL_ICONS.length, v));
      setA((v) => draw(bagA.current, AGENT_ICONS.length, v));
    }, 0);
    return () => clearTimeout(id);
  }, []);

  // A pick by hand holds its pair, and the board goes on by itself a while after
  // the pointer leaves it.
  useEffect(() => {
    if (auto || hold) return;
    const id = setTimeout(() => setAuto(true), RESUME);
    return () => clearTimeout(id);
  }, [auto, hold]);

  const pick = (set: (i: number) => void) => (i: number) => {
    setAuto(false);
    setPulse((n) => n + 1);
    set(i);
  };

  const wide = lap(WIDE, 'd', t, a);
  const narrow = lap(NARROW, 'm', t, a);
  const clock = {
    '--lap-d': `${wide.lap}s`,
    '--at-d': `${wide.arrive}s`,
    '--lap-m': `${narrow.lap}s`,
    '--at-m': `${narrow.arrive}s`,
  } as CSSProperties;

  return (
    <div className="converge">
      <div
        ref={board}
        className={paused ? 'cv-board is-paused' : 'cv-board'}
        style={clock}
        onMouseEnter={() => setHold(true)}
        onMouseLeave={() => setHold(false)}
        onFocus={() => setHold(true)}
        onBlur={() => setHold(false)}
      >
        {(
          [
            ['d', WIDE],
            ['m', NARROW],
          ] as const
        ).map(([cls, layout]) => (
          <svg
            key={cls}
            className={`cv-threads ${cls}`}
            viewBox={`0 0 ${layout.w} ${layout.h}`}
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <Threads layout={layout} icons={TERMINAL_ICONS} sel={t} hov={hovT} side={-1} />
            <Threads layout={layout} icons={AGENT_ICONS} sel={a} hov={hovA} side={1} />
            <Spark key={`${cls}${t}-${a}-${epoch}`} layout={layout} cls={cls} t={t} a={a} />
          </svg>
        ))}
        <Tiles
          label="Terminals"
          icons={TERMINAL_ICONS}
          sel={t}
          onPick={pick(setT)}
          onHover={setHovT}
          side={-1}
          pulse={pulse}
        />
        <Tiles
          label="Agents"
          icons={AGENT_ICONS}
          sel={a}
          onPick={pick(setA)}
          onHover={setHovA}
          side={1}
          pulse={pulse}
        />
        <span className="cv-label cv-label-t" aria-hidden="true">
          any terminal
        </span>
        <span className="cv-label cv-label-a" aria-hidden="true">
          any agent
        </span>
        <a
          key={`p${pulse}`}
          className="cv-planchette"
          href="#demo"
          aria-label="ouija: see it in a terminal"
          onClick={() => window.dispatchEvent(new Event(TOUR_EVENT))}
        >
          <i className="cv-ring" aria-hidden="true" />
          <i className="cv-ring cv-arrive" aria-hidden="true" />
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={26} height={26} />
          <b>ouija</b>
        </a>
        <div className="cv-foot">
          <span className="cv-pick" aria-live={auto ? 'off' : 'polite'}>
            <Mark icon={TERMINAL_ICONS[t]} /> {TERMINAL_ICONS[t].name} <i>→</i> ouija <i>→</i>{' '}
            <Mark icon={AGENT_ICONS[a]} /> {AGENT_ICONS[a].name}
          </span>
          <button
            type="button"
            className="cv-pause"
            aria-pressed={paused}
            aria-label={paused ? 'Play the animation' : 'Pause the animation'}
            onClick={toggle}
          >
            <svg viewBox="0 0 12 12" aria-hidden="true">
              {paused ? <path d="M3 1.8v8.4L10 6z" /> : <path d="M3 2h2v8H3zM7 2h2v8H7z" />}
            </svg>
          </button>
        </div>
      </div>
    </div>
  );
}
