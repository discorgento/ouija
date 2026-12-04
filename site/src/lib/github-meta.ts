// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useSyncExternalStore } from 'react';

export interface GitHubMeta {
  stars?: number;
  tag?: string;
}

const KEY = 'ouija-gh';
const TTL = 6 * 3600 * 1000;
const EMPTY: GitHubMeta = {};

let snapshot: GitHubMeta = EMPTY;
let started = false;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

async function fetchJson<T>(url: string): Promise<T | null> {
  try {
    const res = await fetch(url);
    return res.ok ? ((await res.json()) as T) : null;
  } catch {
    return null;
  }
}

function init() {
  if (started || typeof window === 'undefined') return;
  started = true;

  let saved: { t: number; stars?: number; tag?: string } | null = null;
  try {
    saved = JSON.parse(localStorage.getItem(KEY) || 'null');
  } catch {
    saved = null;
  }

  if (saved && (typeof saved.stars === 'number' || saved.tag)) {
    snapshot = { stars: saved.stars, tag: saved.tag };
  }
  if (saved && Date.now() - saved.t < TTL) return;

  Promise.all([
    fetchJson<{ stargazers_count?: number }>('https://api.github.com/repos/discorgento/ouija'),
    fetchJson<{ tag_name?: string }>('https://api.github.com/repos/discorgento/ouija/releases/latest'),
  ]).then(([repo, release]) => {
    const stars =
      repo && typeof repo.stargazers_count === 'number' ? repo.stargazers_count : saved?.stars;
    const tag = release?.tag_name || saved?.tag;
    if (stars === undefined && !tag) return;

    snapshot = { stars, tag };
    emit();

    if (repo || release) {
      try {
        localStorage.setItem(KEY, JSON.stringify({ t: Date.now(), stars, tag }));
      } catch {
        // ignore storage quota / privacy mode errors
      }
    }
  });
}

function subscribe(cb: () => void) {
  init();
  listeners.add(cb);
  return () => {
    listeners.delete(cb);
  };
}

function getSnapshot(): GitHubMeta {
  init();
  return snapshot;
}

function getServerSnapshot(): GitHubMeta {
  return EMPTY;
}

export function useGitHubMeta(): GitHubMeta {
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}
