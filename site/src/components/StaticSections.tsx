// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Fragment, memo } from 'react';
import { Link } from '@/components/Link';
import { DOCS_URL, REPO_URL } from '@/lib/constants';
import { HOME_FEATURES } from '@/lib/features';
import { RichText, useMessages } from '@/lib/i18n';
import { FeaturesLink } from './FeaturesLink';
import { FooterWordmark } from './FooterWordmark';
import { ChatShot, FilesShot } from './terminal/LiveShots';

const STATIC_AGENT_CHIPS = ['claude', 'codex', 'opencode', 'agy', 'aider', 'copilot', 'cursor-agent'] as const;

export const AgentsStrip = memo(function AgentsStrip() {
  const { agents } = useMessages();
  return (
    <div className="works">
      <span className="l">{agents.label}</span>
      {STATIC_AGENT_CHIPS.map((chip) => (
        <span className="chip" key={chip}>
          {chip}
        </span>
      ))}
      <span className="chip">{agents.yourShell}</span>
    </div>
  );
});

export const FreedomSection = memo(function FreedomSection() {
  const { freedom } = useMessages();
  return (
    <section id="freedom">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{freedom.eyebrow}</p>
          <h2>
            {freedom.titleLine1}
            <br />
            {freedom.titleLine2}
          </h2>
          <p className="sub">{freedom.sub}</p>
        </div>
        <div className="three">
          <div className="tcard">
            <b>{freedom.cards.terminal.title}</b>
            <p>
              <RichText text={freedom.cards.terminal.text} />
            </p>
          </div>
          <div className="tcard">
            <b>{freedom.cards.agent.title}</b>
            <p>
              <RichText text={freedom.cards.agent.text} />
            </p>
          </div>
          <div className="tcard">
            <b>{freedom.cards.editor.title}</b>
            <p>
              <RichText text={freedom.cards.editor.text} />
            </p>
          </div>
        </div>
      </div>
    </section>
  );
});

export const FeaturesSection = memo(function FeaturesSection() {
  const { homeFeatures, featuresPage } = useMessages();
  return (
    <section id="features">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{homeFeatures.eyebrow}</p>
          <h2>{homeFeatures.title}</h2>
          <p className="sub">{homeFeatures.sub}</p>
        </div>
        <div className="tiles">
          {HOME_FEATURES.map((feature) => {
            const copy = featuresPage.items[feature.id as keyof typeof featuresPage.items];
            return (
              <div className="tile" key={feature.id}>
                <svg className="ic" aria-hidden="true">
                  <use href={feature.icon} />
                </svg>
                <h3>{copy?.title ?? feature.title}</h3>
                <p>{copy ? <RichText text={copy.text} /> : feature.text}</p>
              </div>
            );
          })}
        </div>
        <div className="features-cta">
          <Link href="/features">
            {homeFeatures.cta}
            <svg className="ic" aria-hidden="true">
              <use href="#i-arrow-right" />
            </svg>
          </Link>
        </div>
      </div>
    </section>
  );
});

export const FilesSection = memo(function FilesSection() {
  const { files } = useMessages();
  return (
    <section id="files">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{files.eyebrow}</p>
          <h2>{files.title}</h2>
          <p className="sub">{files.sub}</p>
        </div>
        <FilesShot />
        <div className="three">
          <div className="tcard">
            <span className="tn">1</span>
            <b>{files.steps.find.title}</b>
            <p>
              <RichText text={files.steps.find.text} />
            </p>
          </div>
          <div className="tcard">
            <span className="tn">2</span>
            <b>{files.steps.read.title}</b>
            <p>
              <RichText text={files.steps.read.text} />
            </p>
          </div>
          <div className="tcard">
            <span className="tn">3</span>
            <b>{files.steps.send.title}</b>
            <p>
              <RichText text={files.steps.send.text} />
            </p>
          </div>
        </div>
      </div>
    </section>
  );
});

export const AlertsSection = memo(function AlertsSection() {
  const { alerts } = useMessages();
  return (
    <section id="alerts" className="spot">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{alerts.eyebrow}</p>
          <h2>{alerts.title}</h2>
          <p className="sub">{alerts.sub}</p>
        </div>
        <div className="three">
          <div className="tcard">
            <span className="tn">1</span>
            <b>{alerts.cards.tone.title}</b>
            <p>
              <RichText text={alerts.cards.tone.text} />
            </p>
          </div>
          <div className="tcard">
            <span className="tn">2</span>
            <b>{alerts.cards.balloon.title}</b>
            <p>
              <RichText text={alerts.cards.balloon.text} />
            </p>
          </div>
          <div className="tcard">
            <span className="tn">3</span>
            <b>{alerts.cards.inbox.title}</b>
            <p>
              <RichText text={alerts.cards.inbox.text} />
            </p>
          </div>
        </div>
      </div>
    </section>
  );
});

export const KeysSection = memo(function KeysSection() {
  const { keys } = useMessages();
  return (
    <section id="keys">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{keys.eyebrow}</p>
          <h2>{keys.title}</h2>
          <p className="sub">
            <RichText text={keys.sub} />
          </p>
        </div>
        <div className="keys">
          <div className="key">
            <div className="caps">
              <kbd>Alt+Shift</kbd>
              <kbd>←</kbd>
              <kbd>→</kbd>
            </div>
            <p>{keys.items.switchTab}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>Alt+Shift</kbd>
              <kbd>↑</kbd>
              <kbd>↓</kbd>
            </div>
            <p>{keys.items.switchProject}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>a</kbd>
            </div>
            <p>{keys.items.needAgent}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>n</kbd>
              <kbd>t</kbd>
              <kbd>s</kbd>
            </div>
            <p>{keys.items.newItem}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>p</kbd>
              <kbd>P</kbd>
            </div>
            <p>{keys.items.pin}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>T</kbd>
              <kbd>C</kbd>
            </div>
            <p>{keys.items.reopen}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>o</kbd>
              <kbd>O</kbd>
            </div>
            <p>{keys.items.limbo}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>/</kbd>
            </div>
            <p>{keys.items.goto}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>f</kbd>
            </div>
            <p>{keys.items.find}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>e</kbd>
            </div>
            <p>{keys.items.files}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>g</kbd>
            </div>
            <p>{keys.items.changes}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>D</kbd>
            </div>
            <p>{keys.items.docker}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>B</kbd>
            </div>
            <p>{keys.items.liber}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>w</kbd>
            </div>
            <p>{keys.items.plugins}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>i</kbd>
            </div>
            <p>{keys.items.inbox}</p>
          </div>
          <div className="key">
            <div className="caps">
              <kbd>z</kbd>
            </div>
            <p>{keys.items.zoom}</p>
          </div>
        </div>
        <p className="small head-c">
          {keys.referencePrefix} <Link href="/docs/cli#ouija">{keys.referenceLink}</Link>.
        </p>
      </div>
    </section>
  );
});

const ROADMAP_ITEMS = [
  { id: 'worktrees', icon: '#i-folder' },
  { id: 'race', icon: '#i-split' },
  { id: 'phone', icon: '#i-bell' },
  { id: 'persist', icon: '#i-restore' },
] as const;

export const LimitsSection = memo(function LimitsSection() {
  const { roadmap } = useMessages();

  return (
    <section id="roadmap">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{roadmap.eyebrow}</p>
          <h2>{roadmap.title}</h2>
        </div>
        <div className="limits">
          {ROADMAP_ITEMS.map((item) => {
            const copy = roadmap.items[item.id];
            return (
              <div className="limit" key={item.id}>
                <svg className="ic">
                  <use href={item.icon} />
                </svg>
                <b>{copy.title}</b>
                <p>{copy.text}</p>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
});

export const HarnessSection = memo(function HarnessSection() {
  const { harness } = useMessages();
  return (
    <section id="harness">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{harness.eyebrow}</p>
          <h2>{harness.title}</h2>
          <p className="sub">
            <RichText text={harness.sub} />
          </p>
        </div>
        <div className="two">
          <ChatShot />
          <div className="pts">
            <div className="pt">
              <svg className="ic">
                <use href="#i-chat" />
              </svg>
              <div>
                <b>{harness.points.chat.title}</b>
                <span>
                  <RichText text={harness.points.chat.text} />
                </span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-shield" />
              </svg>
              <div>
                <b>{harness.points.sandboxed.title}</b>
                <span>
                  <RichText text={harness.points.sandboxed.text} />
                </span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-cpu" />
              </svg>
              <div>
                <b>{harness.points.anyModel.title}</b>
                <span>
                  <RichText text={harness.points.anyModel.text} />
                </span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-code" />
              </svg>
              <div>
                <b>{harness.points.totems.title}</b>
                <span>
                  <RichText text={harness.points.totems.text} />
                </span>
              </div>
            </div>
            <div className="pt">
              <svg className="ic">
                <use href="#i-plug" />
              </svg>
              <div>
                <b>{harness.points.inEditor.title}</b>
                <span>
                  <RichText text={harness.points.inEditor.text} />
                </span>
              </div>
            </div>
          </div>
        </div>
        <div className="links head-c" style={{ justifyContent: 'center' }}>
          <Link href="/docs/chat">{harness.links.chat}</Link>
          <Link href="/docs/totems">{harness.links.totems}</Link>
          <Link href="/docs/security">{harness.links.security}</Link>
        </div>
      </div>
    </section>
  );
});

export const Footer = memo(function Footer() {
  const { footer } = useMessages();
  const loveParts = footer.madeWithTemplate.split(/(\{heart\}|\{org\})/g);

  return (
    <footer>
      <div className="wrap">
        <div className="made">
          <a className="brand" href="https://discorgento.com/" aria-label="discorgento">
            <svg className="dglogo" viewBox="0 0 100 100" aria-hidden="true">
              <path
                fill="none"
                stroke="currentColor"
                strokeOpacity=".35"
                strokeWidth="2"
                d="M50 1C87.5 1 99 12.5 99 50S87.5 99 50 99 1 87.5 1 50 12.5 1 50 1Z"
              />
              <circle cx="40" cy="58" r="15.5" fill="none" stroke="currentColor" strokeWidth="11" />
              <path fill="currentColor" d="M50 25.5a5.5 5.5 0 0 1 11 0V79H50Z" />
              <path fill="#ec6737" d="M67 70h10v9H67z" />
            </svg>
            discorgento
            <span className="cursor" aria-hidden="true" />
          </a>
          <span className="love">
            {loveParts.map((part, i) => {
              if (part === '{heart}') {
                return (
                  <b key={i} title={footer.loveLabel} aria-label={footer.loveLabel}>
                    &lt;3
                  </b>
                );
              }
              if (part === '{org}') {
                return (
                  <a key={i} href="https://discorgento.com/">
                    discorgento
                  </a>
                );
              }
              return <Fragment key={i}>{part}</Fragment>;
            })}
          </span>
          <span className="legal">
            {footer.legalTail}
            <a href={`${REPO_URL}/blob/main/LICENSE`}>MIT</a> · © 2026 discorgento
          </span>
        </div>
        <nav>
          <FeaturesLink>{footer.nav.features}</FeaturesLink>
          <a href={REPO_URL}>{footer.nav.github}</a>
          <Link href={DOCS_URL}>{footer.nav.docs}</Link>
          <a href={`${REPO_URL}/blob/main/CHANGELOG.md`}>{footer.nav.changelog}</a>
          <a href={`${REPO_URL}/releases`}>{footer.nav.releases}</a>
          <a href={`${REPO_URL}/blob/main/SECURITY.md`}>{footer.nav.security}</a>
        </nav>
      </div>
      <FooterWordmark />
    </footer>
  );
});
