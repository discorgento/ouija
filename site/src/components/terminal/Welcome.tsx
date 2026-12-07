// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useRef, useState, type PointerEvent } from 'react';
import { Icon } from './Icons';

// the figlet of internal/art
const LOGO = [
  '   ____  __  ______    _____ ',
  '  / __ \\/ / / /  _/   / /   |',
  ' / / / / / / // /__  / / /| |',
  '/ /_/ / /_/ // // /_/ / ___ |',
  '\\____/\\____/___/\\____/_/  |_|',
];

// the fire of internal/workspace/effects.go, the same numbers
const FIRE = ['#1e1930', '#2c2250', '#5f5f87', '#8700ff', '#875fff', '#af87ff', '#d787ff', '#d7d7ff'];
const HOTTEST = FIRE.length - 1;
const ROWS = 12; // two to a line of the terminal
const FADE = 3;
const CELL = 10;
const STEP_MS = 80;

function Fire() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const stirRef = useRef<(x: number, y: number, click: boolean) => void>(() => {});

  useEffect(() => {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext('2d');
    if (!canvas || !ctx || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    let w = 0;
    let heat = new Uint8Array(0);

    const at = (x: number, y: number) =>
      heat[Math.min(Math.max(y, 0), ROWS - 1) * w + Math.min(Math.max(x, 0), w - 1)];

    const step = () => {
      const width = Math.floor(canvas.clientWidth / CELL);
      if (width < 1) return;
      if (width !== w) {
        w = width;
        heat = new Uint8Array(w * ROWS);
        canvas.width = w * CELL;
        canvas.height = ROWS * CELL;
      }
      for (let x = 0; x < w; x++) {
        const i = (ROWS - 1) * w + x;
        const d = (x - Math.floor(w / 2)) / Math.max(Math.floor(w / 2), 1);
        const full = Math.max(Math.floor(HOTTEST * (1 - d * d * 1.2) + 0.5), 0);
        heat[i] = Math.min(heat[i] + Math.floor(Math.random() * 2), full);
      }
      for (let y = 1; y < ROWS; y++) {
        for (let x = 0; x < w; x++) {
          const r = Math.floor(Math.random() * 4);
          const to = Math.min(Math.max(x - r + 1, 0), w - 1);
          heat[(y - 1) * w + to] = Math.max(heat[y * w + x] - (r & 1), 0);
        }
      }
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      for (let y = 0; y < ROWS; y++) {
        for (let x = 0; x < w; x++) {
          // evened out with the cells around, and cooling towards the top
          const shade = Math.floor((2 * at(x, y) + at(x - 1, y) + at(x + 1, y) + at(x, y - 1) + at(x, y + 1) + 3) / 6);
          const c = shade - Math.max(FADE - y, 0);
          if (c <= 0) continue;
          ctx.fillStyle = FIRE[c];
          ctx.fillRect(x * CELL, y * CELL, CELL, CELL);
        }
      }
    };

    // moving over it raises the flames there, and a click sends one to the top
    stirRef.current = (px, py, click) => {
      const fx = Math.floor(px / CELL);
      const fy = Math.floor(py / (2 * CELL)) * 2;
      const reach = click ? 3 : 2;
      const from = click ? 0 : fy;
      const hot = click ? HOTTEST : HOTTEST - 1;
      for (let y = from; y < ROWS; y++) {
        for (let x = fx - reach; x <= fx + reach; x++) {
          if (x >= 0 && x < w) heat[y * w + x] = Math.max(heat[y * w + x], hot);
        }
        if (!click && y > fy) break;
      }
    };

    let timer: ReturnType<typeof setInterval> | null = null;
    const io = new IntersectionObserver((es) => {
      if (es[0].isIntersecting && !timer) timer = setInterval(step, STEP_MS);
      else if (!es[0].isIntersecting && timer) {
        clearInterval(timer);
        timer = null;
      }
    });
    io.observe(canvas);
    return () => {
      io.disconnect();
      if (timer) clearInterval(timer);
    };
  }, []);

  const stir = (e: PointerEvent<HTMLCanvasElement>, click: boolean) => {
    const r = e.currentTarget.getBoundingClientRect();
    const k = e.currentTarget.offsetWidth / r.width || 1; // the demo is scaled on phones
    stirRef.current((e.clientX - r.left) * k, (e.clientY - r.top) * k, click);
  };

  return <canvas ref={canvasRef} className="fire" onPointerMove={(e) => stir(e, false)} onPointerDown={(e) => stir(e, true)} />;
}

/** The logo, with the lantern that follows the mouse over it. */
function Logo() {
  const [light, setLight] = useState<[number, number] | null>(null);
  const cols = LOGO[0].length;

  const color = (col: number, row: number) => {
    if (!light) return undefined;
    const dx = (col - light[0]) / 2;
    const dy = row - light[1];
    const d = dx * dx + dy * dy;
    return d <= 1 ? '#eeeeee' : d <= 4 ? '#d7d7ff' : d <= 9 ? '#d787ff' : undefined;
  };

  return (
    <div
      className="figlet"
      onPointerMove={(e) => {
        const r = e.currentTarget.getBoundingClientRect();
        setLight([
          Math.floor(((e.clientX - r.left) / r.width) * cols),
          Math.floor(((e.clientY - r.top) / r.height) * LOGO.length),
        ]);
      }}
      onPointerLeave={() => setLight(null)}
    >
      {LOGO.map((line, row) => (
        <div key={row}>
          {[...line].map((ch, col) => (
            <span key={col} style={{ color: color(col, row) }}>
              {ch}
            </span>
          ))}
        </div>
      ))}
      <div className="planchette">
        {light ? <span style={{ left: `${Math.min(Math.max(light[0], 0), cols - 1)}ch` }}>◉</span> : null}
      </div>
    </div>
  );
}

/** What ouija shows with no project: the logo, the ways to start and the violet fire. */
export function Welcome({
  onNew,
  onSummon,
}: {
  onNew: () => void;
  onSummon: (agent: 'claude' | 'opencode' | 'codex') => void;
}) {
  return (
    <div className="welcome">
      <div className="mid">
      <Logo />
      <div className="slogan">
        <span>◇</span> <i>the agent summoning board</i> <span>◇</span>
      </div>
      <div className="pitch">Run your agents side by side, and see which one needs you.</div>
      <button type="button" className="wbtn primary" onClick={onNew}>
        <Icon name="plus" /> New project
      </button>
      <div className="muted">or summon an agent here</div>
      <div className="agentbtns">
        {(['claude', 'opencode', 'codex'] as const).map((name) => (
          <button type="button" className="wbtn" key={name} onClick={() => onSummon(name)}>
            {name}
          </button>
        ))}
      </div>
      <div className="muted">starts in ~/projects/ouija</div>
      </div>
      <Fire />
    </div>
  );
}
