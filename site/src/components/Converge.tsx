// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT
'use client';

import { type CSSProperties, useEffect, useState } from 'react';
import { ASSET_BASE } from '@/lib/constants';
import { AGENT_ICONS, type BrandIcon, TERMINAL_ICONS } from './brand-icons';

type Pos = { x: number; y: number };
type Layout = {
  w: number;
  h: number;
  hub: Pos;
  pos: (i: number, n: number, side: 1 | -1) => Pos;
  thread: (p: Pos, side: 1 | -1) => string;
  arc: (a: Pos, b: Pos, side: 1 | -1) => string;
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
  arc: (a, b, side) => `M${a.x} ${a.y} Q${(a.x + b.x) / 2} ${side === -1 ? 4 : 296} ${b.x} ${b.y}`,
};

const pct = (v: number, of: number) => `${(v / of) * 100}%`;

function Threads({
  layout,
  cls,
  icons,
  sel,
  hov,
  side,
}: {
  layout: Layout;
  cls: string;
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
          className={i === sel ? 'cv-thread on' : i === hov ? 'cv-thread hov' : 'cv-thread'}
          d={layout.thread(p, side)}
        />
      ))}
      <circle key={`${cls}${sel}`} className="cv-spark" r="4">
        <animateMotion dur="1.1s" repeatCount="indefinite" path={layout.thread(pos[sel], side)} />
      </circle>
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

  useEffect(() => {
    if (!auto || paused || hold || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    let k = 0;
    const id = setInterval(() => {
      k++;
      setPulse((n) => n + 1);
      if (k % 2) setT((v) => (v + 3) % TERMINAL_ICONS.length);
      else setA((v) => (v + 3) % AGENT_ICONS.length);
    }, 1800);
    return () => clearInterval(id);
  }, [auto, paused, hold]);

  const pick = (set: (i: number) => void) => (i: number) => {
    setAuto(false);
    setPulse((n) => n + 1);
    set(i);
  };

  return (
    <div className="converge">
      <div
        className="cv-board"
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
            <Threads layout={layout} cls={cls} icons={TERMINAL_ICONS} sel={t} hov={hovT} side={-1} />
            <Threads layout={layout} cls={cls} icons={AGENT_ICONS} sel={a} hov={hovA} side={1} />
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
        <span key={`p${pulse}`} className="cv-planchette">
          <i className="cv-ring" aria-hidden="true" />
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={26} height={26} />
          <b>ouija</b>
        </span>
        {auto ? (
          <button type="button" className="cv-pause" aria-pressed={paused} onClick={() => setPaused((v) => !v)}>
            {paused ? 'play' : 'pause'}
            <span className="sr-only"> the automatic picks</span>
          </button>
        ) : null}
        <span className="cv-pick" aria-live={auto ? 'off' : 'polite'}>
          <Mark icon={TERMINAL_ICONS[t]} /> {TERMINAL_ICONS[t].name} <i>→</i> ouija <i>→</i>{' '}
          <Mark icon={AGENT_ICONS[a]} /> {AGENT_ICONS[a].name}
        </span>
      </div>
    </div>
  );
}
