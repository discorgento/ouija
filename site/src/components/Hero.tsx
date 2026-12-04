// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { HeroAmbient, HeroInstallBox, HeroMeta, PlanchetteDust, StarCta, WordmarkDust } from './HeroParts';
import { WordmarkSvg } from './WordmarkSvg';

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
            <WordmarkDust>
              <WordmarkSvg variant="hero" />
            </WordmarkDust>
            <span className="tag">
              Your coding agents, <em>side by side.</em>
            </span>
          </h1>
          <p className="pun">
            oui + ja <s>=</s> yes, yes. Summon your agents.
          </p>
          <p className="lede">
            Run five agents and watch one. ouija tells you the moment another finishes, fails or needs you. One
            terminal for Claude Code, Codex, OpenCode and any other agent.
          </p>
        </div>
      </div>
      <HeroInstallBox />
      <HeroMeta />
    </div>
  );
}
