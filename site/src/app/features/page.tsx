// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import Link from 'next/link';
import { AppBar } from '@/components/AppBar';
import { CopyButton } from '@/components/CopyButton';
import { FeaturesHeroDemo } from '@/components/FeaturesHeroDemo';
import { Header } from '@/components/Header';
import { PageEffects } from '@/components/PageEffects';
import { ScrollToTop } from '@/components/ScrollToTop';
import { Footer } from '@/components/StaticSections';
import { DOCS_URL, INSTALL_SH_URL, SITE_URL } from '@/lib/constants';
import { FEATURE_GROUPS, FEATURES } from '@/lib/features';

const TITLE = 'Features — ouija';
const DESCRIPTION =
  'Every feature of ouija: projects, tabs, splits, agent states, alerts, Limbo, notes, files, changes, updates, and the optional chat harness with totems and MCP.';

const GROUPS = FEATURE_GROUPS.map((group) => ({
  ...group,
  items: FEATURES.filter((feature) => feature.group === group.id),
}));

const STATS = [
  { value: '5', label: 'agent states' },
  { value: '4', label: 'splits per tab' },
  { value: '3', label: 'platforms' },
  { value: '1', label: 'small binary' },
];

export const metadata: Metadata = {
  title: TITLE,
  description: DESCRIPTION,
  alternates: {
    canonical: `${SITE_URL}/features`,
  },
  openGraph: {
    title: TITLE,
    description: DESCRIPTION,
    url: `${SITE_URL}/features`,
    type: 'website',
  },
};

export default function FeaturesPage() {
  return (
    <>
      <div className="progress" id="progress" aria-hidden="true" />
      <Header />
      <a className="skip-link" href="#features-content">
        Skip to content
      </a>
      <main id="features-content" className="features-page">
        <section className="features-hero" aria-labelledby="features-title">
          <div className="features-hero-bg" aria-hidden="true">
            <div className="hero-nodes" />
          </div>
          <div className="wrap">
            <div className="features-hero-grid">
              <div className="features-hero-copy">
                <p className="eyebrow rv" style={{ '--d': '0ms' } as React.CSSProperties}>Features</p>
                <h1 id="features-title" className="rv" style={{ '--d': '100ms' } as React.CSSProperties}>What ouija does.</h1>
                <p className="sub rv" style={{ '--d': '200ms' } as React.CSSProperties}>
                  Run agents side by side, see who needs you, keep your work and edit files without
                  leaving the terminal.
                </p>
                <ul className="feature-stats rv" style={{ '--d': '300ms' } as React.CSSProperties} aria-label="At a glance">
                  {STATS.map((stat, i) => (
                    <li key={stat.label} className="stat-item rv" style={{ '--d': `${400 + i * 80}ms` } as React.CSSProperties}>
                      <b className="stat-value">{stat.value}</b>
                      <span className="stat-label">{stat.label}</span>
                    </li>
                  ))}
                </ul>
                <div className="feature-actions rv" style={{ '--d': '700ms' } as React.CSSProperties}>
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

        <nav className="feature-chapters" aria-label="Feature chapters">
          <div className="wrap">
            {GROUPS.map((group) => (
              <a key={group.id} href={`#${group.id}`} title={group.hint}>
                <svg className="ic" aria-hidden="true">
                  <use href={group.icon} />
                </svg>
                {group.navLabel}
              </a>
            ))}
          </div>
        </nav>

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

        <section className="features-install" aria-labelledby="features-install-title">
          <div className="wrap head-c">
            <p className="eyebrow">Install</p>
            <h2 id="features-install-title">One command. Then every agent.</h2>
            <p className="sub">
              Linux, macOS and Windows. No account and no API key: your agents keep their own
              logins.
            </p>
            <div className="install-box">
              <pre className="cmd">
                <CopyButton />
                <span className="p">$ </span>
                {`curl -fsSL ${INSTALL_SH_URL} | sh`}
                {'\n'}
                <span className="p">$ </span>ouija
              </pre>
            </div>
            <p className="feature-actions">
              <a className="feature-cta secondary" href={DOCS_URL}>
                Read the docs
              </a>
            </p>
          </div>
        </section>
      </main>
      <Footer />
      <AppBar />
      <ScrollToTop />
      <PageEffects />
    </>
  );
}
