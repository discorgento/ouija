// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The parts of the sidebar that the demo and the screens further down share.

import { FALLBACK_TAG, REPO_URL } from '@/lib/constants';
import { useGitHubMeta } from '@/lib/github-meta';
import { formatMessage, useMessages } from '@/lib/i18n';
import { Icon } from './Icons';

/** The foot of the sidebar: the name, the version and the button that folds it. */
/** Where ouija's feedback button leads: a new issue, which the app fills in. */
const NEW_ISSUE = `${REPO_URL}/issues/new`;

/** The feedback button, at the end of the rule over the version. */
export function Feedback() {
  return (
    <a className="feedback" href={NEW_ISSUE} target="_blank" rel="noopener noreferrer">
      feedback
    </a>
  );
}

export function SideFoot({ onFold }: { onFold?: () => void }) {
  const ctl = useMessages().demo.controls;
  const { tag } = useGitHubMeta();
  return (
    <>
      <Feedback />
      <div className="logo">
      <span>🔮</span>
      <b>ouija</b>
      <span className="ver">{tag || FALLBACK_TAG}</span>
      <button type="button" className="fold" aria-label={ctl.foldSidebar} onClick={onFold}>
        <Icon name="hide" />
      </button>
      </div>
    </>
  );
}

// the steps ouija draws, from the lowest to the loudest
const STEPS = ['⣀', '⣤', '⣶', '⣿'];

interface SoundProps {
  muted?: boolean;
  volume?: number; // 0 to 4
  onMute?: () => void;
  onVolume?: (level: number) => void;
}

/** The sound of the agents: its volume as a staircase, and on or off. */
export function SoundControls({ muted, volume = 3, onMute, onVolume }: SoundProps) {
  const ctl = useMessages().demo.controls;
  return (
    <span className={`snd${muted ? ' off' : ''}`}>
      <span className="vol">
        <button type="button" aria-label={ctl.lowerVolume} onClick={() => onVolume?.(volume - 1)}>
          -
        </button>
        <span className="stairs">
          {STEPS.map((step, i) => (
            <button
              type="button"
              key={step}
              className={i < volume ? 'lit' : undefined}
              aria-label={formatMessage(ctl.volumeLevel, { level: i + 1 })}
              onClick={() => onVolume?.(i + 1)}
            >
              {step}
            </button>
          ))}
        </span>
        <button type="button" aria-label={ctl.raiseVolume} onClick={() => onVolume?.(volume + 1)}>
          +
        </button>
      </span>
      <button type="button" className="mute" aria-pressed={Boolean(muted)} onClick={onMute}>
        <Icon name={muted ? 'mute' : 'sound'} /> <span className="word">{muted ? 'off' : 'on'}</span>
      </button>
    </span>
  );
}

/** The header of a terminal names the agent as the real one: claude tells its model. */
export function PaneName({ name }: { name: string }) {
  return <b>{name === 'claude' ? 'claude (opus 5.5 · high)' : name}</b>;
}
