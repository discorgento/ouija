// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useSyncExternalStore } from 'react';
import type { InstallTab, OsKey } from './constants';

interface OsState {
  heroOs: OsKey;
  installTab: InstallTab;
  detectedOs: OsKey | null;
  heroAnimateSeq: number;
}

let state: OsState = {
  heroOs: 'linux',
  installTab: 'linux',
  detectedOs: null,
  heroAnimateSeq: 0,
};

let initialized = false;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

export function detectClientOs(): OsKey {
  if (typeof navigator === 'undefined') return 'linux';
  const nav = navigator as Navigator & { userAgentData?: { platform?: string } };
  const plat = nav.userAgentData?.platform || navigator.platform || navigator.userAgent || '';
  if (/Win/i.test(plat)) return 'win';
  if (/Mac|iPhone|iPad/i.test(plat)) return 'mac';
  return 'linux';
}

function ensureInit() {
  if (initialized || typeof window === 'undefined') return;
  initialized = true;
  const mine = detectClientOs();
  state = {
    heroOs: mine,
    installTab: mine,
    detectedOs: mine,
    heroAnimateSeq: 0,
  };
}

export function setHeroOs(os: OsKey) {
  state = {
    ...state,
    heroOs: os,
    installTab: os,
    heroAnimateSeq: state.heroAnimateSeq + 1,
  };
  emit();
}

export function setInstallTab(tab: InstallTab) {
  state = {
    ...state,
    installTab: tab,
  };
  emit();
}

const SERVER_SNAPSHOT: OsState = {
  heroOs: 'linux',
  installTab: 'linux',
  detectedOs: null,
  heroAnimateSeq: 0,
};

function subscribe(cb: () => void) {
  ensureInit();
  listeners.add(cb);
  return () => {
    listeners.delete(cb);
  };
}

function getSnapshot(): OsState {
  ensureInit();
  return state;
}

function getServerSnapshot(): OsState {
  return SERVER_SNAPSHOT;
}

export function useOsStore(): OsState {
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}
