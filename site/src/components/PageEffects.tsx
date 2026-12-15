// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect } from 'react';
import { isBootDone, onBootDone } from '@/lib/boot-signal';
import { INSTALL_SH_URL, REPO_URL } from '@/lib/constants';

const INTRO_ELS: readonly [string, number][] = [
  ['.starrow', 0],
  ['.ghost', 0],
  ['.wm', 0.1],
  ['.tag', 0.2],
  ['.hero-text .pun', 0.3],
  ['.hero-text .lede', 0.38],
  ['.hero .install-box', 0.48],
  ['.hero .meta', 0.58],
];

const REVEAL_GROUPS = ['.tiles', '.keys', '.limits', '.feature-list'];

export function PageEffects() {
  useEffect(() => {
    try {
      console.log(
        '%c ouija ',
        'background:#8b5cf6;color:#fff;font:700 18px monospace;padding:4px 10px;border-radius:6px',
      );
      console.log(
        `%cYou looked under the hood. Good.\n%ccurl -fsSL ${INSTALL_SH_URL} | sh\n%cPRs welcome: ${REPO_URL}`,
        'color:#a98bf5;font:13px monospace',
        'color:#8fd694;font:13px monospace',
        'color:#8a82a8;font:13px monospace',
      );
    } catch {
      // ignore console errors
    }

    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const cleanups: (() => void)[] = [];

    // scroll progress bar
    const bar = document.getElementById('progress');
    let h = 0;
    const prog = () => {
      if (bar) bar.style.transform = `scaleX(${h > 0 ? Math.min(1, scrollY / h) : 0})`;
    };
    const measure = () => {
      h = document.documentElement.scrollHeight - innerHeight;
      prog();
    };
    window.addEventListener('scroll', prog, { passive: true });
    window.addEventListener('resize', measure);
    window.addEventListener('load', measure);
    let ro: ResizeObserver | null = null;
    if ('ResizeObserver' in window) {
      ro = new ResizeObserver(measure);
      ro.observe(document.body);
    }
    measure();
    cleanups.push(() => {
      window.removeEventListener('scroll', prog);
      window.removeEventListener('resize', measure);
      window.removeEventListener('load', measure);
      ro?.disconnect();
    });

    // spotlight follows cursor inside each card
    document.querySelectorAll<HTMLElement>('.tile, .key').forEach((c) => {
      const onMove = (e: PointerEvent) => {
        const r = c.getBoundingClientRect();
        c.style.setProperty('--mx', `${e.clientX - r.left}px`);
        c.style.setProperty('--my', `${e.clientY - r.top}px`);
      };
      c.addEventListener('pointermove', onMove);
      cleanups.push(() => c.removeEventListener('pointermove', onMove));
    });

    // feature chapters: mark active section
    const chapterLinks = Array.from(document.querySelectorAll<HTMLAnchorElement>('.feature-chapters a[href^="#"]'));
    if (chapterLinks.length) {
      const chapterSections = chapterLinks
        .map((a) => document.querySelector<HTMLElement>(a.getAttribute('href') || ''))
        .filter((el): el is HTMLElement => Boolean(el));
      const pill = chapterLinks[0].parentElement;
      const setActiveChapter = (id: string) => {
        chapterLinks.forEach((a, i) => {
          const on = a.getAttribute('href') === `#${id}`;
          if (on) {
            a.setAttribute('aria-current', 'true');
            pill?.style.setProperty('--i', String(i));
            a.scrollIntoView({ inline: 'center', block: 'nearest', behavior: 'smooth' });
          } else a.removeAttribute('aria-current');
        });
      };
      const chapterIO = new IntersectionObserver(
        (entries) => {
          entries.forEach((en) => {
            if (en.isIntersecting) setActiveChapter((en.target as HTMLElement).id);
          });
        },
        { rootMargin: '-20% 0px -60% 0px', threshold: 0 },
      );
      chapterSections.forEach((s) => chapterIO.observe(s));
      cleanups.push(() => chapterIO.disconnect());
    }

    // press a key on the page -> highlight matching card in Keys section
    const keyCards = Array.from(document.querySelectorAll<HTMLElement>('.key'));
    const keyTimers = new Set<ReturnType<typeof setTimeout>>();
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as Element | null;
      if (target && (/INPUT|TEXTAREA/.test(target.tagName) || target.closest('#demo'))) return;
      const k =
        e.key.length === 1
          ? e.key
          : e.key
              .replace('Arrow', '')
              .replace(/^(Up|Down|Left|Right)$/, (m) => ({ Up: '↑', Down: '↓', Left: '←', Right: '→' })[m] || m);
      keyCards.forEach((c) => {
        const hit = Array.from(c.querySelectorAll('kbd')).some((kb) => kb.textContent === k);
        if (hit) {
          c.classList.add('hit');
          const t = setTimeout(() => {
            c.classList.remove('hit');
            keyTimers.delete(t);
          }, 500);
          keyTimers.add(t);
        }
      });
    };
    window.addEventListener('keydown', onKeyDown);
    cleanups.push(() => {
      window.removeEventListener('keydown', onKeyDown);
      keyTimers.forEach(clearTimeout);
    });

    if (!still) {
      document.documentElement.classList.add('js');

      let introStarted = false;
      const runIntro = () => {
        if (introStarted) return;
        introStarted = true;
        INTRO_ELS.forEach(([sel, delay]) => {
          const el = document.querySelector<HTMLElement>(sel);
          if (el) {
            el.style.opacity = '';
            el.classList.add('intro');
            el.style.setProperty('--d', `${delay}s`);
          }
        });
      };

      if (isBootDone()) {
        runIntro();
      } else {
        INTRO_ELS.forEach(([sel]) => {
          const el = document.querySelector<HTMLElement>(sel);
          if (el) el.style.opacity = '0';
        });

        const cancelBootSub = onBootDone(runIntro);
        const failSafeTimer = setTimeout(runIntro, 2500);
        cleanups.push(() => {
          cancelBootSub();
          clearTimeout(failSafeTimer);
          INTRO_ELS.forEach(([sel]) => {
            const el = document.querySelector<HTMLElement>(sel);
            if (el) el.style.opacity = '';
          });
        });
      }

      // scroll reveal
      const targets = Array.from(
        document.querySelectorAll<HTMLElement>(
          'section h2, section .sub, .tile, .key, .limit, .card, .row, .works, .shot, .feature-chapter-head, .feature-item',
        ),
      );
      targets.forEach((el) => {
        if (el.closest('.hero') || el.closest('.term')) return;
        el.classList.add('rv');
        const par = el.parentElement;
        const idx = par ? Array.prototype.indexOf.call(par.children, el) : 0;
        if (par && REVEAL_GROUPS.some((g) => par.matches(g))) {
          el.style.setProperty('--d', `${Math.min(idx, 10) * 0.05}s`);
        }
      });

      const io = new IntersectionObserver(
        (es) => {
          es.forEach((en) => {
            if (en.isIntersecting) {
              en.target.classList.add('in');
              io.unobserve(en.target);
            }
          });
        },
        { threshold: 0.12, rootMargin: '0px 0px -6% 0px' },
      );
      document.querySelectorAll('.rv').forEach((el) => io.observe(el));
      cleanups.push(() => io.disconnect());

      // screenshots tilt toward cursor; copy/tries/tbtn buttons lean in
      if (matchMedia('(hover: hover)').matches) {
        document.querySelectorAll<HTMLElement>('.shot').forEach((el) => {
          const onMove = (e: PointerEvent) => {
            const r = el.getBoundingClientRect();
            const x = (e.clientX - r.left) / r.width - 0.5;
            const y = (e.clientY - r.top) / r.height - 0.5;
            el.style.transform = `perspective(900px) rotateY(${x * 7}deg) rotateX(${-y * 7}deg) scale(1.015)`;
          };
          const onLeave = () => {
            el.style.transform = '';
          };
          el.addEventListener('pointermove', onMove);
          el.addEventListener('pointerleave', onLeave);
          cleanups.push(() => {
            el.removeEventListener('pointermove', onMove);
            el.removeEventListener('pointerleave', onLeave);
          });
        });

        document.querySelectorAll<HTMLElement>('.copy, .tries button, .tbtn').forEach((b) => {
          const onMove = (e: PointerEvent) => {
            const r = b.getBoundingClientRect();
            b.style.translate = `${(e.clientX - r.left - r.width / 2) * 0.18}px ${(e.clientY - r.top - r.height / 2) * 0.25}px`;
          };
          const onLeave = () => {
            b.style.translate = '';
          };
          b.addEventListener('pointermove', onMove);
          b.addEventListener('pointerleave', onLeave);
          cleanups.push(() => {
            b.removeEventListener('pointermove', onMove);
            b.removeEventListener('pointerleave', onLeave);
          });
        });
      }
    }

    // lazy-load the Doom easter egg only on devices with mouse + keyboard
    let cancelled = false;
    let destroyEgg: (() => void) | null = null;
    if (matchMedia('(hover: hover) and (pointer: fine)').matches) {
      import('@/lib/egg')
        .then(({ initEgg }) => {
          if (!cancelled) destroyEgg = initEgg();
        })
        .catch(() => {});
    }

    return () => {
      cancelled = true;
      destroyEgg?.();
      cleanups.forEach((fn) => fn());
    };
  }, []);

  return null;
}
