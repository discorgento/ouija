// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The hero of the features page: the screens of the home page, one at a time,
// behind tabs. They are the same ones, drawn the same way, so it shows what
// ouija looks like and never a second picture of it.

import { useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react';
import { ChatShot, ClosingShot, FilesShot, WorkingShot } from './terminal/LiveShots';

type DemoId = 'agents' | 'safety' | 'files' | 'chat';

const TABS: { id: DemoId; label: string; shot: ReactNode }[] = [
  { id: 'agents', label: 'Agents', shot: <WorkingShot /> },
  { id: 'safety', label: 'Safety', shot: <ClosingShot /> },
  { id: 'files', label: 'Files', shot: <FilesShot /> },
  { id: 'chat', label: 'Chat', shot: <ChatShot /> },
];

export function FeaturesHeroDemo() {
  const [active, setActive] = useState<DemoId>('agents');

  // Arrow keys, Home and End move between the tabs, as a tablist does.
  const onKey = (event: KeyboardEvent<HTMLButtonElement>, index: number) => {
    const last = TABS.length - 1;
    const next =
      event.key === 'ArrowRight' ? (index + 1) % TABS.length
      : event.key === 'ArrowLeft' ? (index + last) % TABS.length
      : event.key === 'Home' ? 0
      : event.key === 'End' ? last
      : -1;
    if (next < 0) return;
    event.preventDefault();
    setActive(TABS[next].id);
    document.getElementById(`features-tab-${TABS[next].id}`)?.focus();
  };

  return (
    <div className="features-hero-illustration rv" style={{ '--d': '260ms' } as CSSProperties}>
      <div className="tabs" role="tablist" aria-label="Screens of ouija">
        {TABS.map((tab, index) => (
          <button
            key={tab.id}
            type="button"
            role="tab"
            id={`features-tab-${tab.id}`}
            aria-selected={active === tab.id}
            aria-controls={`features-panel-${tab.id}`}
            tabIndex={active === tab.id ? 0 : -1}
            onClick={() => setActive(tab.id)}
            onKeyDown={(event) => onKey(event, index)}
          >
            {tab.label}
          </button>
        ))}
      </div>
      {TABS.map((tab) =>
        active === tab.id ? (
          <div key={tab.id} role="tabpanel" id={`features-panel-${tab.id}`} aria-labelledby={`features-tab-${tab.id}`}>
            {tab.shot}
          </div>
        ) : null,
      )}
    </div>
  );
}
