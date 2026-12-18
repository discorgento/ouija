// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo, useEffect, useRef, useState } from 'react';
import { INSTALL_PROMPT, INSTALL_PS1_URL, INSTALL_SH_URL, type OsKey, REPO_URL } from '@/lib/constants';
import { createPlanchetteController, createWordmarkController } from '@/lib/hero-canvas';
import { useGitHubMeta } from '@/lib/github-meta';
import { useMessages } from '@/lib/i18n';
import { setHeroOs, setInstallTab, useOsStore } from '@/lib/os-store';
import { CopyButton } from './CopyButton';

const HERO_CMD: Record<OsKey, readonly [string, string]> = {
  linux: ['$ ', `curl -fsSL ${INSTALL_SH_URL} | sh`],
  mac: ['$ ', `curl -fsSL ${INSTALL_SH_URL} | sh`],
  win: ['PS> ', `irm ${INSTALL_PS1_URL} | iex`],
};

export const StarCta = memo(function StarCta() {
  const { stars } = useGitHubMeta();
  const { hero } = useMessages();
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
          <b>{hero.starPromptLead}</b> {hero.starPromptAction}
        </span>
        <span className="sn" id="starn" hidden={!(typeof stars === 'number' && stars >= 10)}>
          {typeof stars === 'number' && stars >= 10 ? stars : ''}
        </span>
        <i className="shine" aria-hidden="true" />
      </a>
    </div>
  );
});

export function PlanchetteDust() {
  const ghostRef = useRef<HTMLDivElement>(null);
  const pwRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const ghost = ghostRef.current;
    const pw = pwRef.current;
    const canvas = canvasRef.current;
    if (!ghost || !pw || !canvas) return;

    const controller = createPlanchetteController(ghost, pw, canvas);
    return () => controller.destroy();
  }, []);

  return (
    <div className="ghost" ref={ghostRef}>
      <div className="glow" />
      <div className="pw" ref={pwRef}>
        <canvas ref={canvasRef} className="hero-canvas" aria-hidden="true" />
      </div>
    </div>
  );
}

export function WordmarkDust() {
  const wmRef = useRef<HTMLSpanElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const wm = wmRef.current;
    const canvas = canvasRef.current;
    if (!wm || !canvas) return;

    const controller = createWordmarkController(wm, canvas);
    return () => controller.destroy();
  }, []);

  return (
    <span className="wm" ref={wmRef}>
      <span className="sr-only">ouija</span>
      <canvas ref={canvasRef} className="hero-canvas" aria-hidden="true" />
    </span>
  );
}

export const HeroInstallBox = memo(function HeroInstallBox() {
  const { heroOs, detectedOs, heroAnimateSeq } = useOsStore();
  const { hero } = useMessages();
  const cmdRef = useRef<HTMLSpanElement>(null);

  useEffect(() => {
    if (heroAnimateSeq === 0) return;
    const c = cmdRef.current;
    if (!c || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    c.classList.remove('sw');
    void c.offsetWidth;
    c.classList.add('sw');
  }, [heroAnimateSeq]);

  // The other way in: a text for a coding agent, in place of a command.
  const [agent, setAgent] = useState(false);
  const [prompt, cmd] = agent ? ['› ', INSTALL_PROMPT] : HERO_CMD[heroOs];
  const pick = (os: OsKey) => () => {
    setAgent(false);
    setHeroOs(os);
  };

  return (
    <div className="install-box" id="ibox">
      <div className="os-tabs" role="tablist" aria-label={hero.systemTablistAria}>
        <button
          className={`os${detectedOs === 'linux' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="linux"
          aria-selected={!agent && heroOs === 'linux'}
          onClick={pick('linux')}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <ellipse cx="12" cy="6.6" rx="3.6" ry="4" />
            <path d="M8.6 9.2C6.6 12.2 5.2 15.6 6.4 18.4c.5 1.2 1.6 2.1 3.3 2.1h4.6c1.7 0 2.8-.9 3.3-2.1 1.200-2.800-.2-6.200-2.200-9.200" />
            <path d="M10.400 6.400h.01M13.600 6.400h.01" strokeWidth="2.600" />
            <path d="M10.600 8.300 12 9.300l1.400-1" />
            <path d="M6.600 19.600c-1.300.5-2.600.9-2.600 1.900h5M17.400 19.600c1.300.5 2.600.9 2.600 1.900h-5" />
          </svg>
          Linux
          <i className="det">{hero.yourSystem}</i>
        </button>
        <button
          className={`os${detectedOs === 'mac' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="mac"
          aria-selected={!agent && heroOs === 'mac'}
          onClick={pick('mac')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M15.700 12.600c0-2.100 1.700-3.100 1.800-3.200-1-1.400-2.500-1.700-3.100-1.700-1.300-.1-2.500.8-3.200.8s-1.700-.8-2.800-.7C6.900 7.800 5.500 8.700 4.800 10c-1.500 2.600-.4 6.500 1.100 8.600.7 1 1.600 2.200 2.700 2.200 1.100 0 1.500-.7 2.800-.7s1.700.7 2.800.7c1.200 0 1.900-1 2.600-2 .8-1.200 1.200-2.300 1.200-2.400 0 0-2.300-.9-2.300-3.600zM13.600 6.300c.6-.7 1-1.700.9-2.700-.9 0-1.900.6-2.500 1.300-.6.600-1 1.600-.9 2.600 1 .1 1.900-.5 2.500-1.200z" />
          </svg>
          macOS
          <i className="det">{hero.yourSystem}</i>
        </button>
        <button
          className={`os${detectedOs === 'win' ? ' mine' : ''}`}
          role="tab"
          type="button"
          data-os="win"
          aria-selected={!agent && heroOs === 'win'}
          onClick={pick('win')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M3 5.400 10.400 4.400v7.100H3zM11.500 4.200 21 3v8.500h-9.500zM3 12.500h7.400v7.100L3 18.600zM11.500 12.500H21V21l-9.500-1.300z" />
          </svg>
          Windows
          <i className="det">{hero.yourSystem}</i>
        </button>
        <button
          className="os"
          role="tab"
          type="button"
          data-os="ai"
          aria-selected={agent}
          onClick={() => {
            setAgent(true);
            setInstallTab('ai');
          }}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <path d="M12 3c.8 4.6 2.9 6.9 7.500 8-4.600 1.1-6.700 3.4-7.500 8-.8-4.6-2.900-6.900-7.500-8 4.6-1.1 6.700-3.4 7.500-8z" />
          </svg>
          {hero.askYourAgent}
        </button>
      </div>
      <pre className="cmd" style={agent ? { whiteSpace: 'pre-wrap' } : undefined}>
        <CopyButton />
        <span className="p" id="oscp">
          {prompt}
        </span>
        <span id="oscmd" ref={cmdRef}>
          {cmd}
        </span>
      </pre>
      {agent && (
        <p style={{ margin: '12px 0 0', textAlign: 'center', fontSize: 15, color: 'var(--muted)' }}>
          {hero.agentPasteHint}
        </p>
      )}
    </div>
  );
});

export const HeroMeta = memo(function HeroMeta() {
  const { stars, tag } = useGitHubMeta();
  const { hero } = useMessages();
  return (
    <div className="meta">
      <span className="live" id="ver">
        {tag || hero.latestRelease}
      </span>
      <span id="stars" hidden={typeof stars !== 'number'}>
        {typeof stars === 'number' ? `\u2605 ${stars} ${stars === 1 ? hero.starSingular : hero.starPlural}` : ''}
      </span>
      <span>MIT</span>
      <span>{hero.noAccountNoKey}</span>
      <Link href="/docs/getting-started">{hero.gettingStartedCta}</Link>
    </div>
  );
});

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
