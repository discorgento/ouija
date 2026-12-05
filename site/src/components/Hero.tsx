// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { HeroAmbient, HeroInstallBox, HeroMeta, PlanchetteDust, StarCta, WordmarkDust } from './HeroParts';

export function Hero() {
  return (
    <div className="hero" id="hero">
      <HeroAmbient />
      <StarCta />
      <div className="hero-grid">
        <div className="board" aria-hidden="true">
          <PlanchetteDust />
          <div className="yn">
            <span>YES</span>
            <span>NO</span>
          </div>
          <p className="letters">
            A B C D E F G H I J K L M
            <br />N O P Q R S T U V W X Y Z
          </p>
        </div>
        <div className="hero-text">
          <h1>
            <WordmarkDust />
            <span className="tag">
              Your coding agents, <em>side by side.</em>
            </span>
          </h1>
          <p className="pun">
            oui + ja <s>=</s> yes, yes. Summon your agents.
          </p>
          <p className="lede">
            An agent workspace for the terminal. Run Claude Code, Codex or any agent side by side in projects, tabs
            and splits, and see which one needs you.
          </p>
        </div>
      </div>
      <HeroInstallBox />
      <HeroMeta />
      <p className="hero-note">Tested on Linux. macOS and Windows are not yet tried with real agents.</p>
    </div>
  );
}
