// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo } from 'react';
import { useMessages } from '@/lib/i18n';
import { HeroAmbient, HeroInstallBox, HeroMeta, PlanchetteDust, StarCta, WordmarkDust } from './HeroParts';

export const Hero = memo(function Hero() {
  const { hero } = useMessages();
  const eqIndex = hero.pun.indexOf(' = ');

  return (
    <div className="hero" id="hero">
      <HeroAmbient />
      <StarCta />
      <div className="hero-grid">
        <div className="board" aria-hidden="true">
          <PlanchetteDust />
        </div>
        <div className="hero-text">
          <h1>
            <WordmarkDust />
            <span className="tag">
              {hero.taglinePrefix}
              <em>{hero.taglineEmphasis}</em>
            </span>
          </h1>
          <p className="pun">
            {eqIndex >= 0 ? (
              <>
                {hero.pun.slice(0, eqIndex)} <s>=</s> {hero.pun.slice(eqIndex + 3)}
              </>
            ) : (
              hero.pun
            )}
          </p>
          <p className="lede">{hero.lede}</p>
        </div>
      </div>
      <HeroInstallBox />
      <HeroMeta />
      <p className="hero-note">{hero.note}</p>
    </div>
  );
});
