// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useRef, type ReactNode } from 'react';
import { ASSET_BASE, INSTALL_PS1_URL, INSTALL_SH_URL, type OsKey, REPO_URL } from '@/lib/constants';
import { createDustEffect } from '@/lib/dust';
import { useGitHubMeta } from '@/lib/github-meta';
import { setHeroOs, useOsStore } from '@/lib/os-store';
import { CopyButton } from './CopyButton';

const HERO_CMD: Record<OsKey, readonly [string, string]> = {
  linux: ['$ ', `curl -fsSL ${INSTALL_SH_URL} | sh`],
  mac: ['$ ', `curl -fsSL ${INSTALL_SH_URL} | sh`],
  win: ['PS> ', `irm ${INSTALL_PS1_URL} | iex`],
};

export function StarCta() {
  const { stars } = useGitHubMeta();
  const linkRef = useRef<HTMLAnchorElement>(null);

  useEffect(() => {
    const el = linkRef.current;
    if (!el || !('IntersectionObserver' in window)) return;
    const io = new IntersectionObserver((es) => {
      el.classList.toggle('off', !es[0].isIntersecting);
    });
    io.observe(el);
    return () => io.disconnect();
  }, []);

  return (
    <div className="starrow">
      <a ref={linkRef} className="starcta" href={REPO_URL} target="_blank" rel="noopener">
        <span className="stxt">
          <b>Enjoying ouija?</b> Give it a star on GitHub
        </span>
        <span className="sn" id="starn" hidden={!(typeof stars === 'number' && stars >= 10)}>
          {typeof stars === 'number' && stars >= 10 ? stars : ''}
        </span>
        <i className="shine" aria-hidden="true" />
      </a>
    </div>
  );
}

export function PlanchetteDust() {
  const ghostRef = useRef<HTMLDivElement>(null);
  const pwRef = useRef<HTMLDivElement>(null);
  const imgRef = useRef<HTMLImageElement>(null);

  useEffect(() => {
    const ghost = ghostRef.current;
    const pw = pwRef.current;
    const img = imgRef.current;
    if (!ghost || !pw || !img) return;

    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    let dustInst: { stale: () => void; destroy: () => void } | null = null;
    let rid: ReturnType<typeof setTimeout> | null = null;
    let mo: MutationObserver | null = null;

    if (!still) {
      dustInst = createDustEffect({
        host: pw,
        trigger: ghost,
        pad: 170,
        cells: 70,
        size: () => (img.complete && img.offsetWidth ? { w: img.offsetWidth, h: img.offsetHeight } : null),
        paint: (c, w, h, done) => {
          c.drawImage(img, 0, 0, w, h);
          done();
        },
      });
      const onResize = () => {
        if (rid) clearTimeout(rid);
        rid = setTimeout(() => dustInst?.stale(), 200);
      };
      window.addEventListener('resize', onResize);
      mo = new MutationObserver(() => dustInst?.stale());
      mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });

      // logo leans toward cursor
      const hero = document.getElementById('hero');
      const fine = matchMedia('(pointer: fine)').matches;
      const onMove = (e: PointerEvent) => {
        if (ghost.querySelector('.pw.dusting')) return;
        const r = ghost.getBoundingClientRect();
        const x = (e.clientX - (r.left + r.width / 2)) / innerWidth;
        const y = (e.clientY - (r.top + r.height / 2)) / innerHeight;
        ghost.style.transform = `translate(${x * 26}px,${y * 20}px)`;
      };
      const onLeave = () => {
        ghost.style.transform = '';
      };
      if (hero && fine) {
        hero.addEventListener('pointermove', onMove);
        hero.addEventListener('pointerleave', onLeave);
      }

      return () => {
        window.removeEventListener('resize', onResize);
        if (rid) clearTimeout(rid);
        mo?.disconnect();
        if (hero && fine) {
          hero.removeEventListener('pointermove', onMove);
          hero.removeEventListener('pointerleave', onLeave);
        }
        dustInst?.destroy();
      };
    }
  }, []);

  return (
    <div className="ghost" ref={ghostRef}>
      <div className="glow" />
      <div className="pw" ref={pwRef}>
        <img
          ref={imgRef}
          className="planchette"
          src={`${ASSET_BASE}/logo.svg`}
          alt=""
          width={220}
          height={220}
          fetchPriority="high"
          decoding="async"
        />
      </div>
      <div className="shade" />
    </div>
  );
}

export function WordmarkDust({ children }: { children: ReactNode }) {
  const wmRef = useRef<HTMLSpanElement>(null);

  useEffect(() => {
    const wm = wmRef.current;
    if (!wm) return;
    const svg = wm.querySelector('svg');
    if (!svg) return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

    const dustInst = createDustEffect({
      host: wm,
      trigger: svg,
      pad: 130,
      cells: 90,
      origin: () => {
        const a = svg.getBoundingClientRect();
        const b = wm.getBoundingClientRect();
        return { x: a.left - b.left, y: a.top - b.top };
      },
      ok: () => wm.classList.contains('drawn'),
      size: () => {
        const r = svg.getBoundingClientRect();
        return r.width ? { w: Math.round(r.width), h: Math.round(r.height) } : null;
      },
      paint: (c, w, h, done) => {
        const k = svg.cloneNode(true) as SVGSVGElement;
        const cs = getComputedStyle(document.documentElement);
        k.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
        k.setAttribute('width', String(w));
        k.setAttribute('height', String(h));
        k.querySelectorAll('stop').forEach((st) => {
          const style = (st.getAttribute('style') || '').replace(/var\((--[a-z0-9]+)\)/g, (_, n) => {
            return cs.getPropertyValue(n).trim() || '#8b5cf6';
          });
          st.setAttribute('style', style);
        });
        const im = new Image();
        im.onload = () => {
          c.drawImage(im, 0, 0, w, h);
          done();
        };
        im.onerror = () => done(new Error('svg'));
        im.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(new XMLSerializer().serializeToString(k))}`;
      },
    });

    let rid: ReturnType<typeof setTimeout> | null = null;
    const onResize = () => {
      if (rid) clearTimeout(rid);
      rid = setTimeout(() => dustInst.stale(), 200);
    };
    window.addEventListener('resize', onResize);
    const mo = new MutationObserver(() => dustInst.stale());
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });

    return () => {
      window.removeEventListener('resize', onResize);
      if (rid) clearTimeout(rid);
      mo.disconnect();
      dustInst.destroy();
    };
  }, []);

  return (
    <span className="wm" ref={wmRef}>
      {children}
    </span>
  );
}

export function HeroInstallBox() {
  const { heroOs, detectedOs, heroAnimateSeq } = useOsStore();
  const cmdRef = useRef<HTMLSpanElement>(null);

  useEffect(() => {
    if (heroAnimateSeq === 0) return;
    const c = cmdRef.current;
    if (!c || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    c.classList.remove('sw');
    void c.offsetWidth;
    c.classList.add('sw');
  }, [heroAnimateSeq]);

  const [prompt, cmd] = HERO_CMD[heroOs];

  return (
    <div className="install-box" id="ibox">
      <div className="os-tabs" role="tablist" aria-label="Your system">
        <button
          className={`os${detectedOs === 'linux' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="linux"
          aria-selected={heroOs === 'linux'}
          onClick={() => setHeroOs('linux')}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <ellipse cx="12" cy="6.6" rx="3.6" ry="4" />
            <path d="M8.6 9.2C6.6 12.2 5.2 15.6 6.4 18.4c.5 1.2 1.6 2.1 3.3 2.1h4.6c1.7 0 2.8-.9 3.3-2.1 1.200-2.800-.2-6.200-2.200-9.200" />
            <path d="M10.400 6.400h.01M13.600 6.400h.01" strokeWidth="2.600" />
            <path d="M10.600 8.300 12 9.300l1.400-1" />
            <path d="M6.600 19.600c-1.300.5-2.600.9-2.600 1.900h5M17.400 19.600c1.300.5 2.600.9 2.600 1.900h-5" />
          </svg>
          Linux
          <i className="det">your system</i>
        </button>
        <button
          className={`os${detectedOs === 'mac' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="mac"
          aria-selected={heroOs === 'mac'}
          onClick={() => setHeroOs('mac')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M15.700 12.600c0-2.100 1.700-3.100 1.800-3.200-1-1.400-2.500-1.700-3.100-1.700-1.300-.1-2.500.8-3.200.8s-1.700-.8-2.800-.7C6.900 7.800 5.500 8.700 4.800 10c-1.500 2.600-.4 6.500 1.100 8.600.7 1 1.600 2.200 2.700 2.200 1.100 0 1.500-.7 2.800-.7s1.700.7 2.800.7c1.200 0 1.900-1 2.600-2 .8-1.200 1.200-2.300 1.200-2.400 0 0-2.300-.9-2.300-3.600zM13.600 6.300c.6-.7 1-1.700.9-2.700-.9 0-1.900.6-2.500 1.300-.6.600-1 1.600-.9 2.600 1 .1 1.900-.5 2.500-1.200z" />
          </svg>
          macOS
          <i className="det">your system</i>
        </button>
        <button
          className={`os${detectedOs === 'win' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="win"
          aria-selected={heroOs === 'win'}
          onClick={() => setHeroOs('win')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M3 5.400 10.400 4.400v7.100H3zM11.500 4.200 21 3v8.500h-9.500zM3 12.500h7.400v7.100L3 18.600zM11.500 12.500H21V21l-9.500-1.300z" />
          </svg>
          Windows
          <i className="det">your system</i>
        </button>
      </div>
      <pre className="cmd">
        <CopyButton />
        <span className="p" id="oscp">
          {prompt}
        </span>
        <span id="oscmd" ref={cmdRef}>
          {cmd}
        </span>
      </pre>
    </div>
  );
}

export function HeroMeta() {
  const { stars, tag } = useGitHubMeta();
  return (
    <div className="meta">
      <span className="live" id="ver">
        {tag || 'Latest release'}
      </span>
      <span id="stars" hidden={typeof stars !== 'number'}>
        {typeof stars === 'number' ? `\u2605 ${stars}${stars === 1 ? ' star' : ' stars'}` : ''}
      </span>
      <span>MIT</span>
      <span>No account, no API key</span>
      <a href={`${REPO_URL}/blob/main/docs/tutorial/getting-started.md`}>Getting started →</a>
    </div>
  );
}

export function HeroAmbient() {
  useEffect(() => {
    const hero = document.getElementById('hero');
    if (!hero) return;
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const motes: HTMLElement[] = [];

    if (!still) {
      for (let m = 0; m < 16; m++) {
        const d = document.createElement('i');
        d.className = 'mote';
        d.style.left = `${3 + Math.random() * 94}%`;
        d.style.setProperty('--dx', `${Math.random() * 70 - 35}px`);
        d.style.animationDuration = `${8 + Math.random() * 8}s`;
        d.style.animationDelay = `${-Math.random() * 14}s`;
        hero.appendChild(d);
        motes.push(d);
      }
    }

    let io: IntersectionObserver | null = null;
    if ('IntersectionObserver' in window) {
      io = new IntersectionObserver((es) => {
        hero.classList.toggle('off', !es[0].isIntersecting);
      });
      io.observe(hero);
    }

    return () => {
      motes.forEach((m) => m.remove());
      io?.disconnect();
    };
  }, []);

  return null;
}
