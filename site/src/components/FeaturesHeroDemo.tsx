// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The hero of the features page: the screens of the home page, one at a time,
// behind tabs. They are the same ones, drawn the same way, so it shows what
// ouija looks like and never a second picture of it.

import { memo, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react';
import { useMessages } from '@/lib/i18n';
import { ChatShot, ClosingShot, FilesShot, WorkingShot } from './terminal/LiveShots';

type DemoId = 'agents' | 'safety' | 'files' | 'chat';

const TABS: { id: DemoId; shot: ReactNode }[] = [
  { id: 'agents', shot: <WorkingShot /> },
  { id: 'safety', shot: <ClosingShot /> },
  { id: 'files', shot: <FilesShot /> },
  { id: 'chat', shot: <ChatShot /> },
];

export const FeaturesHeroDemo = memo(function FeaturesHeroDemo() {
  const { featuresPage } = useMessages();
  const [active, setActive] = useState<DemoId>('agents');
  const tabRefs = useRef<Record<DemoId, HTMLButtonElement | null>>({
    agents: null,
    safety: null,
    files: null,
    chat: null,
  });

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
    const nextId = TABS[next].id;
    setActive(nextId);
    tabRefs.current[nextId]?.focus();
  };

  return (
    <div className="features-hero-illustration rv" style={{ '--d': '260ms' } as CSSProperties}>
      <div className="tabs" role="tablist" aria-label={featuresPage.demoTabsAria}>
        {TABS.map((tab, index) => (
          <button
            key={tab.id}
            ref={(el) => {
              tabRefs.current[tab.id] = el;
            }}
            type="button"
            role="tab"
            id={`features-tab-${tab.id}`}
            aria-selected={active === tab.id}
            aria-controls={`features-panel-${tab.id}`}
            tabIndex={active === tab.id ? 0 : -1}
            onClick={() => setActive(tab.id)}
            onKeyDown={(event) => onKey(event, index)}
          >
            {featuresPage.demoTabs[tab.id]}
          </button>
        ))}
      </div>
      {TABS.map((tab) => {
        const selected = active === tab.id;
        return (
          <div
            key={tab.id}
            role="tabpanel"
            id={`features-panel-${tab.id}`}
            aria-labelledby={`features-tab-${tab.id}`}
            hidden={!selected}
          >
            {tab.shot}
          </div>
        );
      })}
    </div>
  );
});
