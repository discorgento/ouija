// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { CSSProperties } from 'react';
import Link from 'next/link';
import { DOCS_URL } from '@/lib/constants';
import { FEATURE_GROUPS, FEATURES } from '@/lib/features';
import { FeaturesHeroDemo } from './FeaturesHeroDemo';

const GROUPS = FEATURE_GROUPS.map((group) => ({
  ...group,
  items: FEATURES.filter((feature) => feature.group === group.id),
}));

const STATS = [
  { value: '5', label: 'agent states' },
  { value: '4', label: 'splits per tab' },
  { value: '4', label: 'plugins' },
  { value: '1', label: 'small binary' },
];

// The delay of the reveal animation, as the home page sets it.
const delay = (ms: number) => ({ '--d': `${ms}ms` }) as CSSProperties;

export function FeaturesHero() {
  return (
    <section className="features-hero" aria-labelledby="features-title">
      <div className="features-hero-bg" aria-hidden="true">
        <div className="hero-nodes" />
      </div>
      <div className="wrap">
        <div className="features-hero-grid">
          <div className="features-hero-copy">
            <p className="eyebrow rv" style={delay(0)}>
              Features
            </p>
            <h1 id="features-title" className="rv" style={delay(100)}>
              What ouija does.
            </h1>
            <p className="sub rv" style={delay(200)}>
              Run agents side by side, see who needs you, keep your work and edit files without
              leaving the terminal.
            </p>
            <ul className="feature-stats rv" style={delay(300)} aria-label="At a glance">
              {STATS.map((stat, i) => (
                <li key={stat.label} className="stat-item rv" style={delay(400 + i * 80)}>
                  <b className="stat-value">{stat.value}</b>
                  <span className="stat-label">{stat.label}</span>
                </li>
              ))}
            </ul>
            <div className="feature-actions rv" style={delay(700)}>
              <Link className="feature-cta" href="/#install">
                Install ouija
              </Link>
              <a className="feature-cta secondary" href={DOCS_URL}>
                Read the docs
              </a>
            </div>
          </div>
          <FeaturesHeroDemo />
        </div>
      </div>
    </section>
  );
}

export function FeatureChaptersNav() {
  return (
    <nav className="feature-chapters" aria-label="Feature chapters">
      <div className="wrap">
        <div className="faq-tabs" style={{ '--n': GROUPS.length } as CSSProperties}>
          <span className="faq-ind" aria-hidden="true" />
          {GROUPS.map((group) => (
            <a key={group.id} href={`#${group.id}`} title={group.hint}>
              <svg className="ic" aria-hidden="true">
                <use href={group.icon} />
              </svg>
              {group.navLabel}
            </a>
          ))}
        </div>
      </div>
    </nav>
  );
}

export function FeatureChapters() {
  return (
    <>
      {GROUPS.map((group) => (
        <section
          key={group.id}
          id={group.id}
          className="feature-chapter"
          aria-labelledby={`${group.id}-title`}
        >
          <div className="wrap">
            <div className="feature-chapter-head">
              <p className="eyebrow">{group.eyebrow}</p>
              <h2 id={`${group.id}-title`}>{group.title}</h2>
              <p className="sub">{group.description}</p>
            </div>
            <ul className="feature-list">
              {group.items.map((feature) => (
                <li className="feature-item" key={feature.id}>
                  <span className="feature-item-icon">
                    <svg className="ic" aria-hidden="true">
                      <use href={feature.icon} />
                    </svg>
                  </span>
                  <div className="feature-item-copy">
                    <h3>{feature.title}</h3>
                    <p>{feature.text}</p>
                  </div>
                </li>
              ))}
            </ul>
          </div>
        </section>
      ))}
    </>
  );
}
