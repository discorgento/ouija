// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, type CSSProperties } from 'react';
import { Link } from '@/components/Link';
import { DOCS_URL } from '@/lib/constants';
import { FEATURE_GROUPS, FEATURES } from '@/lib/features';
import { RichText, useMessages } from '@/lib/i18n';
import { FeaturesHeroDemo } from './FeaturesHeroDemo';

const GROUPS = FEATURE_GROUPS.map((group) => ({
  ...group,
  items: FEATURES.filter((feature) => feature.group === group.id),
}));

// Keep `value: '...', label: '...'` exact for internal/doccheck TestFeaturesPageStatsMatchTheCode.
const STATS = [
  { key: 'agentStates', value: '5', label: 'agent states' },
  { key: 'splitsPerTab', value: '4', label: 'splits per tab' },
  { key: 'plugins', value: '4', label: 'plugins' },
  { key: 'smallBinary', value: '1', label: 'small binary' },
] as const;

// The delay of the reveal animation, as the home page sets it.
const delay = (ms: number) => ({ '--d': `${ms}ms` }) as CSSProperties;

export const FeaturesHero = memo(function FeaturesHero() {
  const { featuresPage } = useMessages();

  return (
    <section className="features-hero" aria-labelledby="features-title">
      <div className="features-hero-bg" aria-hidden="true">
        <div className="hero-nodes" />
      </div>
      <div className="wrap">
        <div className="features-hero-grid">
          <div className="features-hero-copy">
            <p className="eyebrow rv" style={delay(0)}>
              {featuresPage.eyebrow}
            </p>
            <h1 id="features-title" className="rv" style={delay(100)}>
              {featuresPage.title}
            </h1>
            <p className="sub rv" style={delay(200)}>
              {featuresPage.intro}
            </p>
            <ul className="feature-stats rv" style={delay(300)} aria-label={featuresPage.statsAria}>
              {STATS.map((stat, i) => (
                <li key={stat.key} className="stat-item rv" style={delay(400 + i * 80)}>
                  <b className="stat-value">{stat.value}</b>
                  <span className="stat-label">{featuresPage.stats[stat.key]}</span>
                </li>
              ))}
            </ul>
            <div className="feature-actions rv" style={delay(700)}>
              <a className="feature-cta" href="#install">
                {featuresPage.installCta}
              </a>
              <Link className="feature-cta secondary" href={DOCS_URL}>
                {featuresPage.docsCta}
              </Link>
            </div>
          </div>
          <FeaturesHeroDemo />
        </div>
      </div>
    </section>
  );
});

export const FeatureChapters = memo(function FeatureChapters() {
  const { featuresPage } = useMessages();

  return (
    <>
      {GROUPS.map((group) => {
        const groupCopy = featuresPage.groups[group.id];
        return (
          <section
            key={group.id}
            id={group.id}
            className="feature-chapter"
            aria-labelledby={`${group.id}-title`}
          >
            <div className="wrap">
              <div className="feature-chapter-head">
                <p className="eyebrow">{groupCopy.eyebrow}</p>
                <h2 id={`${group.id}-title`}>{groupCopy.title}</h2>
                <p className="sub">{groupCopy.description}</p>
              </div>
              <ul className="feature-list">
                {group.items.map((feature) => {
                  const itemCopy = featuresPage.items[feature.id as keyof typeof featuresPage.items];
                  return (
                    <li className="feature-item" key={feature.id}>
                      <span className="feature-item-icon">
                        <svg className="ic" aria-hidden="true">
                          <use href={feature.icon} />
                        </svg>
                      </span>
                      <div className="feature-item-copy">
                        <h3>{itemCopy?.title ?? feature.title}</h3>
                        <p>{itemCopy ? <RichText text={itemCopy.text} /> : feature.text}</p>
                      </div>
                    </li>
                  );
                })}
              </ul>
            </div>
          </section>
        );
      })}
    </>
  );
});
