// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useCallback, useEffect, useMemo, useRef, useState, type RefObject } from 'react';
import { ASSET_BASE } from '@/lib/constants';
import type { NotificationItem, NotifyKind } from './types';

const STAY = 8000;

const SOUNDS: Record<NotifyKind, string> = {
  done: `${ASSET_BASE}/sounds/done.mp3`,
  failed: `${ASSET_BASE}/sounds/failed.mp3`,
  waiting: `${ASSET_BASE}/sounds/waiting.mp3`,
};

/** How loud each level is, from silent to the loudest. */
const LOUDNESS = [0, 0.2, 0.4, 0.7, 1];

export interface NotifierWho {
  key: string;
  name: string;
  project: string;
  task: string;
}

export function useNotifier(
  rootRef: RefObject<HTMLDivElement | null>,
  lifeBarRef: RefObject<HTMLElement | null>,
  balloonRef: RefObject<HTMLDivElement | null>,
  onGoRef: RefObject<(n: NotificationItem) => void>,
) {
  const [list, setList] = useState<NotificationItem[]>([]);
  const [shown, setShown] = useState<NotificationItem | null>(null);
  const [inboxOpen, setInboxOpen] = useState(false);
  const [muted, setMuted] = useState(false);
  const [volume, setVolumeState] = useState(3);
  const [ringing, setRinging] = useState(false);
  const [animSeq, setAnimSeq] = useState(0);

  const listRef = useRef<NotificationItem[]>(list);
  const shownRef = useRef<NotificationItem | null>(shown);
  const inboxOpenRef = useRef(inboxOpen);
  const mutedRef = useRef(muted);
  const volumeRef = useRef(volume);
  const sndRef = useRef<Partial<Record<NotifyKind, HTMLAudioElement>>>({});
  const leftRef = useRef(0);
  const lastRef = useRef(0);
  const tickTimerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const ringTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    listRef.current = list;
    shownRef.current = shown;
    inboxOpenRef.current = inboxOpen;
    mutedRef.current = muted;
  }, [list, shown, inboxOpen, muted]);

  const stopCountdown = useCallback(() => {
    if (tickTimerRef.current) {
      clearInterval(tickTimerRef.current);
      tickTimerRef.current = null;
    }
  }, []);

  const updateLifeBar = useCallback(() => {
    if (lifeBarRef.current) {
      lifeBarRef.current.style.transform = `scaleX(${Math.max(leftRef.current / STAY, 0)})`;
    }
  }, [lifeBarRef]);

  const startCountdown = useCallback(() => {
    stopCountdown();
    lastRef.current = Date.now();
    tickTimerRef.current = setInterval(() => {
      const now = Date.now();
      const d = now - lastRef.current;
      lastRef.current = now;
      if (balloonRef.current?.matches(':hover')) return;
      leftRef.current -= d;
      updateLifeBar();
      if (leftRef.current <= 0) {
        stopCountdown();
        shownRef.current = null;
        setShown(null);
      }
    }, 60);
  }, [balloonRef, stopCountdown, updateLifeBar]);

  const playSound = useCallback((k: NotifyKind) => {
    if (mutedRef.current || document.documentElement.dataset.arcade) return;
    try {
      let audio = sndRef.current[k];
      if (!audio) {
        audio = new Audio(SOUNDS[k]);
        sndRef.current[k] = audio;
      }
      audio.volume = LOUDNESS[volumeRef.current];
      audio.currentTime = 0;
      const p = audio.play();
      if (p && typeof p.catch === 'function') p.catch(() => {});
    } catch {
      // ignore autoplay blocks
    }
  }, []);

  const removeWhere = useCallback(
    (pred: (n: NotificationItem) => boolean) => {
      const prev = listRef.current;
      const next = prev.filter((n) => !pred(n));
      if (next.length === prev.length) return;
      listRef.current = next;
      setList(next);
      if (shownRef.current && !next.some((n) => n.id === shownRef.current?.id)) {
        stopCountdown();
        shownRef.current = null;
        setShown(null);
      }
    },
    [stopCountdown],
  );

  const tell = useCallback(
    (kind: NotifyKind, who: NotifierWho, opts?: { quiet?: boolean; at?: number }) => {
      const n: NotificationItem = {
        id: Date.now() + Math.random(),
        k: kind,
        key: who.key,
        name: who.name,
        project: who.project,
        task: who.task,
        at: opts?.at ?? Date.now(),
      };
      const next = listRef.current.filter((item) => item.key !== who.key).concat(n);
      listRef.current = next;
      setList(next);
      if (opts?.quiet) return; // it only waits in the inbox
      playSound(kind);

      setRinging(true);
      if (ringTimerRef.current) clearTimeout(ringTimerRef.current);
      ringTimerRef.current = setTimeout(() => setRinging(false), 420);

      if (inboxOpenRef.current) return;

      leftRef.current = STAY;
      shownRef.current = n;
      setShown(n);
      setAnimSeq((s) => s + 1);
      requestAnimationFrame(() => updateLifeBar());
      startCountdown();
    },
    [playSound, startCountdown, updateLifeBar],
  );

  const drop = useCallback(
    (key: string) => {
      removeWhere((n) => n.key === key);
    },
    [removeWhere],
  );

  const clearAll = useCallback(() => {
    stopCountdown();
    listRef.current = [];
    shownRef.current = null;
    setList([]);
    setShown(null);
  }, [stopCountdown]);

  const setOpen = useCallback(
    (open: boolean) => {
      inboxOpenRef.current = open;
      setInboxOpen(open);
      if (open) {
        stopCountdown();
        shownRef.current = null;
        setShown(null);
      }
    },
    [stopCountdown],
  );

  const hideBalloon = useCallback(() => {
    stopCountdown();
    shownRef.current = null;
    setShown(null);
  }, [stopCountdown]);

  const go = useCallback(
    (n: NotificationItem) => {
      removeWhere((x) => x.id === n.id);
      onGoRef.current?.(n);
    },
    [onGoRef, removeWhere],
  );

  const toggleMute = useCallback(() => {
    setMuted((m) => {
      mutedRef.current = !m;
      return !m;
    });
  }, []);

  /** As in ouija, a change lets a sample be heard, and unmutes. */
  const setVolume = useCallback(
    (level: number) => {
      const next = Math.max(0, Math.min(LOUDNESS.length - 1, level));
      volumeRef.current = next;
      mutedRef.current = false;
      setVolumeState(next);
      setMuted(false);
      if (next) playSound('done');
    },
    [playSound],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && inboxOpenRef.current) {
        setOpen(false);
        rootRef.current?.querySelector<HTMLButtonElement>('.bell')?.focus();
      }
    };
    const onDocClick = (e: MouseEvent) => {
      if (!inboxOpenRef.current) return;
      const target = e.target as Element | null;
      if (!target) return;
      if (target.closest('.inbox') || target.closest('.bell') || target.closest('#tries')) return;
      setOpen(false);
    };
    document.addEventListener('keydown', onKey);
    document.addEventListener('click', onDocClick);
    return () => {
      document.removeEventListener('keydown', onKey);
      document.removeEventListener('click', onDocClick);
      stopCountdown();
      if (ringTimerRef.current) clearTimeout(ringTimerRef.current);
    };
  }, [rootRef, setOpen, stopCountdown]);

  const removeById = useCallback(
    (id: number) => removeWhere((n) => n.id === id),
    [removeWhere],
  );

  return useMemo(
    () => ({
      list,
      shown,
      inboxOpen,
      muted,
      ringing,
      animSeq,
      tell,
      drop,
      clearAll,
      setOpen,
      hideBalloon,
      removeById,
      go,
      toggleMute,
      volume,
      setVolume,
    }),
    [
      list,
      shown,
      inboxOpen,
      muted,
      ringing,
      animSeq,
      tell,
      drop,
      clearAll,
      setOpen,
      hideBalloon,
      removeById,
      go,
      toggleMute,
      volume,
      setVolume,
    ],
  );
}
