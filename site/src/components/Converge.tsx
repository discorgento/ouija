// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT
'use client';

import {
  type CSSProperties,
  type ReactNode,
  memo,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from 'react';
import { ASSET_BASE, TOUR_EVENT } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';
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

type LapData = {
  path: string;
  move: number;
  lap: number;
  arrive: number;
};

type PrecomputedGeom = {
  w: number;
  h: number;
  speed: number;
  termArc: string;
  agentArc: string;
  termThreads: readonly { d: string; len: number; end: Pos }[];
  agentThreads: readonly { d: string }[];
  agentFlows: readonly { d: string; len: number; start: Pos; suffix: string }[];
};

// The spark always travels at the same speed (svg units per second), whatever the pair
// picked; it rests a moment at the end of the lap before starting over.
const SPEED = { d: 430, m: 175 } as const;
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

function buildGeom(layout: Layout, speed: number): PrecomputedGeom {
  const termPos = TERMINAL_ICONS.map((_, i) => layout.pos(i, TERMINAL_ICONS.length, -1));
  const agentPos = AGENT_ICONS.map((_, i) => layout.pos(i, AGENT_ICONS.length, 1));
  return {
    w: layout.w,
    h: layout.h,
    speed,
    termArc: layout.arc(termPos[0], termPos[termPos.length - 1], -1),
    agentArc: layout.arc(agentPos[0], agentPos[agentPos.length - 1], 1),
    termThreads: termPos.map((p) => {
      const d = layout.thread(p, -1);
      return { d, len: pathLen(d), end: endOf(d) };
    }),
    agentThreads: agentPos.map((p) => ({ d: layout.thread(p, 1) })),
    agentFlows: agentPos.map((p) => {
      const d = layout.flow(p, 1);
      return { d, len: pathLen(d), start: startOf(d), suffix: d.replace(/^M[^QC]*/, '') };
    }),
  };
}

const GEOM: Record<'d' | 'm', PrecomputedGeom> = {
  d: buildGeom(WIDE, SPEED.d),
  m: buildGeom(NARROW, SPEED.m),
};

const pct = (v: number, of: number) => `${(v / of) * 100}%`;

function buildTileStyles(icons: BrandIcon[], side: 1 | -1): readonly CSSProperties[] {
  return icons.map((_, i) => {
    const w = WIDE.pos(i, icons.length, side);
    const n = NARROW.pos(i, icons.length, side);
    return {
      '--x': pct(w.x, WIDE.w),
      '--y': pct(w.y, WIDE.h),
      '--mx': pct(n.x, NARROW.w),
      '--my': pct(n.y, NARROW.h),
    } as CSSProperties;
  });
}

const TILE_STYLES_T = buildTileStyles(TERMINAL_ICONS, -1);
const TILE_STYLES_A = buildTileStyles(AGENT_ICONS, 1);

// Geometry and clock of one lap: terminal → through the planchette → agent.
function getLap(cls: 'd' | 'm', t: number, a: number): LapData {
  const g = GEOM[cls];
  const up = g.termThreads[t];
  const down = g.agentFlows[a];
  const gap = Math.hypot(down.start.x - up.end.x, down.start.y - up.end.y);
  const total = up.len + gap + down.len;
  const move = total / g.speed;
  return {
    path: `${up.d} L${down.start.x} ${down.start.y} ${down.suffix}`,
    move,
    lap: move + REST,
    arrive: (up.len + gap / 2) / g.speed,
  };
}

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

function useMediaQuery(query: string, serverSnapshot: boolean): boolean {
  return useSyncExternalStore(
    useCallback(
      (onStoreChange) => {
        const mq = window.matchMedia(query);
        mq.addEventListener('change', onStoreChange);
        return () => mq.removeEventListener('change', onStoreChange);
      },
      [query],
    ),
    () => window.matchMedia(query).matches,
    () => serverSnapshot,
  );
}

const subscribeVisibility = (onStoreChange: () => void) => {
  document.addEventListener('visibilitychange', onStoreChange);
  return () => document.removeEventListener('visibilitychange', onStoreChange);
};

function usePageHidden(): boolean {
  return useSyncExternalStore(
    subscribeVisibility,
    () => document.visibilityState === 'hidden',
    () => false,
  );
}

const StaticLayer = memo(function StaticLayer({
  cls,
  geom,
  selT,
  selA,
}: {
  cls: 'd' | 'm';
  geom: PrecomputedGeom;
  selT: number;
  selA: number;
}) {
  return (
    <svg
      className={`cv-threads cv-layer-base ${cls}`}
      viewBox={`0 0 ${geom.w} ${geom.h}`}
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <path className="cv-arc" d={geom.termArc} />
      <path className="cv-arc" d={geom.agentArc} />
      {geom.termThreads.map((item, i) => (
        <path key={`t${i}`} data-cv-t={i} className={i === selT ? 'cv-thread on' : 'cv-thread'} d={item.d} />
      ))}
      {geom.agentThreads.map((item, i) => (
        <path key={`a${i}`} data-cv-a={i} className={i === selA ? 'cv-thread on out' : 'cv-thread out'} d={item.d} />
      ))}
      <path className="cv-thread-glow-outer" d={geom.termThreads[selT].d} />
      <path className="cv-thread-glow" d={geom.termThreads[selT].d} />
      <path className="cv-thread-glow-outer" d={geom.agentFlows[selA].d} />
      <path className="cv-thread-glow" d={geom.agentFlows[selA].d} />
    </svg>
  );
});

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
] as const;

const Spark = memo(function Spark({
  lapData,
  emberGradId,
  sparkGradId,
}: {
  lapData: LapData;
  emberGradId: string;
  sparkGradId: string;
}) {
  const { path, move, lap: dur } = lapData;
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
          <circle r={e.r * 2.4} fill={`url(#${emberGradId})`} />
        </Mote>
      ))}
      <Mote className="cv-spark" path={path} dur={dur} end={end} delay={0} peak={1}>
        <circle className="cv-spark-halo" r={22} fill={`url(#${sparkGradId})`} />
        <path
          className="cv-spark-star"
          d="M0 -10 L2.7 -2.7 L10 0 L2.7 2.7 L0 10 L-2.7 2.7 L-10 0 L-2.7 -2.7Z"
        >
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
});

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

const Tiles = memo(function Tiles({
  icons,
  styles,
  sel,
  onPick,
  onHover,
  pulse,
  reducedMotion,
  label,
}: {
  label: string;
  icons: BrandIcon[];
  styles: readonly CSSProperties[];
  sel: number;
  onPick: (i: number) => void;
  onHover: (i: number | null) => void;
  pulse: number;
  reducedMotion: boolean;
}) {
  return (
    <div role="group" aria-label={label} className="cv-set">
      {icons.map((icon, i) => (
        <button
          type="button"
          key={icon.name}
          className={i === sel ? 'cv-tile on' : 'cv-tile'}
          style={styles[i]}
          onClick={() => onPick(i)}
          onMouseEnter={() => onHover(i)}
          onMouseLeave={() => onHover(null)}
          onFocus={() => onHover(i)}
          onBlur={() => onHover(null)}
          aria-pressed={i === sel}
          aria-label={icon.name}
          data-name={icon.name}
        >
          {!reducedMotion && i === sel && pulse > 0 ? <i key={pulse} className="cv-ring" aria-hidden="true" /> : null}
          <BrandSvg icon={icon} />
        </button>
      ))}
    </div>
  );
});

export function Converge() {
  const { converge } = useMessages();
  const [t, setT] = useState(0);
  const [a, setA] = useState(0);
  const [auto, setAuto] = useState(true);
  const [pulse, setPulse] = useState(0);
  const [paused, setPaused] = useState(false);
  const [hold, setHold] = useState(false); // pointer or focus is on the board
  const [away, setAway] = useState(false); // the board is out of sight
  const [epoch, setEpoch] = useState(0); // bumped on play, so the comet starts a fresh lap

  const narrow = useMediaQuery('(max-width: 760px)', false);
  const reducedMotion = useMediaQuery('(prefers-reduced-motion: reduce)', true);
  const hidden = usePageHidden();

  const rawId = useId().replace(/:/g, '');
  const emberGradId = `cv-eg-${rawId}`;
  const sparkGradId = `cv-sg-${rawId}`;

  const board = useRef<HTMLDivElement>(null);
  const fxSvgRef = useRef<SVGSVGElement>(null);
  const bagT = useRef<number[]>([]);
  const bagA = useRef<number[]>([]);
  const hoveredRef = useRef<{ t: number | null; a: number | null }>({ t: null, a: null });

  const dormant = paused || away || hidden;
  const mode: 'd' | 'm' = narrow ? 'm' : 'd';

  // Each new pair starts its comet at the terminal: the clock of an SVG counts from
  // when the page opened, and a comet drawn later would appear halfway along. It is
  // set before the paint, or the comet shows there for a frame.
  useLayoutEffect(() => {
    if (!reducedMotion) {
      fxSvgRef.current?.setCurrentTime(0);
    }
  }, [t, a, epoch, narrow, reducedMotion]);

  // Out of sight, nothing moves: the comet would only spend the battery.
  useEffect(() => {
    const el = board.current;
    if (!el || typeof IntersectionObserver === 'undefined') return;
    const seen = new IntersectionObserver(([e]) => setAway(!e.isIntersecting));
    seen.observe(el);
    return () => seen.disconnect();
  }, []);

  // Pausing, scrolling away, or hiding the tab freezes the comet itself.
  useEffect(() => {
    const svg = fxSvgRef.current;
    if (!svg || reducedMotion) return;
    if (dormant) svg.pauseAnimations();
    else svg.unpauseAnimations();
  }, [dormant, t, a, epoch, narrow, reducedMotion]);

  const toggle = () => {
    if (paused) {
      setEpoch((n) => n + 1);
      setPulse((n) => n + 1);
    }
    setPaused((v) => !v);
  };

  useEffect(() => {
    if (!auto || dormant || hold || reducedMotion) return;
    const ms = getLap(mode, t, a).lap * 1000;
    // The comet keeps looping while held, so wait for the end of its current lap, by
    // the clock of the SVG it flies in: another clock drifts, and cuts a trip short.
    const svg = fxSvgRef.current;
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
  }, [auto, dormant, hold, reducedMotion, mode, t, a]);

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

  const pickT = useCallback((i: number) => {
    setAuto(false);
    setPulse((n) => n + 1);
    setT(i);
  }, []);

  const pickA = useCallback((i: number) => {
    setAuto(false);
    setPulse((n) => n + 1);
    setA(i);
  }, []);

  const setHoveredClass = useCallback((kind: 't' | 'a', next: number | null) => {
    const prev = hoveredRef.current[kind];
    if (prev === next) return;
    hoveredRef.current[kind] = next;
    const root = board.current;
    if (!root) return;
    const attr = kind === 't' ? 'data-cv-t' : 'data-cv-a';
    if (prev !== null) {
      root.querySelectorAll(`[${attr}="${prev}"]`).forEach((el) => el.classList.remove('hov'));
    }
    if (next !== null) {
      root.querySelectorAll(`[${attr}="${next}"]`).forEach((el) => el.classList.add('hov'));
    }
  }, []);

  const onHoverT = useCallback((i: number | null) => setHoveredClass('t', i), [setHoveredClass]);
  const onHoverA = useCallback((i: number | null) => setHoveredClass('a', i), [setHoveredClass]);

  const clock = useMemo(() => {
    const wide = getLap('d', t, a);
    const narrowLap = getLap('m', t, a);
    return {
      '--lap-d': `${wide.lap}s`,
      '--at-d': `${wide.arrive}s`,
      '--lap-m': `${narrowLap.lap}s`,
      '--at-m': `${narrowLap.arrive}s`,
    } as CSSProperties;
  }, [t, a]);

  const activeGeom = GEOM[mode];
  const activeLap = useMemo(() => getLap(mode, t, a), [mode, t, a]);

  const boardClass = ['cv-board', !reducedMotion && 'has-fx', dormant && 'is-paused'].filter(Boolean).join(' ');

  return (
    <div className="converge">
      <div
        ref={board}
        className={boardClass}
        style={clock}
        onMouseEnter={() => setHold(true)}
        onMouseLeave={() => setHold(false)}
        onFocus={() => setHold(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget)) setHold(false);
        }}
      >
        <StaticLayer cls="d" geom={GEOM.d} selT={t} selA={a} />
        <StaticLayer cls="m" geom={GEOM.m} selT={t} selA={a} />
        {!reducedMotion ? (
          <svg
            ref={fxSvgRef}
            className="cv-threads cv-layer-fx"
            viewBox={`0 0 ${activeGeom.w} ${activeGeom.h}`}
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <defs>
              <radialGradient id={emberGradId}>
                <stop className="cv-glow-stop" offset="0%" stopOpacity={1} />
                <stop className="cv-glow-stop" offset="36%" stopOpacity={0.88} />
                <stop className="cv-glow-stop" offset="65%" stopOpacity={0.3} />
                <stop className="cv-glow-stop" offset="100%" stopOpacity={0} />
              </radialGradient>
              <radialGradient id={sparkGradId}>
                <stop className="cv-glow-stop" offset="0%" stopOpacity={0.95} />
                <stop className="cv-glow-stop" offset="30%" stopOpacity={0.55} />
                <stop className="cv-glow-stop" offset="64%" stopOpacity={0.16} />
                <stop className="cv-glow-stop" offset="100%" stopOpacity={0} />
              </radialGradient>
            </defs>
            <path className="cv-thread-flow" d={activeGeom.termThreads[t].d} />
            <path className="cv-thread-flow" d={activeGeom.agentFlows[a].d} />
            <Spark
              key={`${t}-${a}-${epoch}-${mode}`}
              lapData={activeLap}
              emberGradId={emberGradId}
              sparkGradId={sparkGradId}
            />
          </svg>
        ) : null}
        <Tiles
          label={converge.terminalsLabel}
          icons={TERMINAL_ICONS}
          styles={TILE_STYLES_T}
          sel={t}
          onPick={pickT}
          onHover={onHoverT}
          pulse={pulse}
          reducedMotion={reducedMotion}
        />
        <Tiles
          label={converge.agentsLabel}
          icons={AGENT_ICONS}
          styles={TILE_STYLES_A}
          sel={a}
          onPick={pickA}
          onHover={onHoverA}
          pulse={pulse}
          reducedMotion={reducedMotion}
        />
        <span className="cv-label cv-label-t" aria-hidden="true">
          {converge.anyTerminal}
        </span>
        <span className="cv-label cv-label-a" aria-hidden="true">
          {converge.anyAgent}
        </span>
        <a
          className="cv-planchette"
          href="#demo"
          aria-label={converge.planchetteAria}
          onClick={() => window.dispatchEvent(new Event(TOUR_EVENT))}
        >
          {!reducedMotion && pulse > 0 ? <i key={`r${pulse}`} className="cv-ring" aria-hidden="true" /> : null}
          {!reducedMotion ? <i key={`a${t}-${a}-${epoch}`} className="cv-ring cv-arrive" aria-hidden="true" /> : null}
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
            aria-label={paused ? converge.playAnimation : converge.pauseAnimation}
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
