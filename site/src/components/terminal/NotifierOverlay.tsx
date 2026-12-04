// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, type CSSProperties, type RefObject } from 'react';
import type { NotificationItem, NotifyKind } from './types';

const KINDS: Record<NotifyKind, { g: string; c: string; what: string }> = {
  done: { g: '✓', c: '#8fd694', what: 'is done' },
  failed: { g: '✗', c: '#ff5f6d', what: 'failed' },
  waiting: { g: '!', c: '#ffcc33', what: 'needs you' },
};

export function EnvelopeIcon() {
  return (
    <svg className="env-ic" viewBox="0 0 24 24" aria-hidden="true">
      <rect x="3" y="5" width="18" height="14" rx="2.5" />
      <path d="m3.5 7.5 8.5 6 8.5-6" />
    </svg>
  );
}

function formatAgo(at: number): string {
  const s = (Date.now() - at) / 1000;
  return s < 60 ? 'now' : `${Math.floor(s / 60)}m`;
}

interface NotifierOverlayProps {
  list: NotificationItem[];
  shown: NotificationItem | null;
  inboxOpen: boolean;
  animSeq: number;
  balloonRef: RefObject<HTMLDivElement | null>;
  lifeBarRef: RefObject<HTMLElement | null>;
  onGo: (n: NotificationItem) => void;
  onHideBalloon: () => void;
  onOpenInbox: (open: boolean) => void;
  onClearAll: () => void;
  onRemoveItem: (id: number) => void;
}

export const NotifierOverlay = memo(function NotifierOverlay({
  list,
  shown,
  inboxOpen,
  animSeq,
  balloonRef,
  lifeBarRef,
  onGo,
  onHideBalloon,
  onOpenInbox,
  onClearAll,
  onRemoveItem,
}: NotifierOverlayProps) {
  const showBalloon = Boolean(shown && !inboxOpen);
  const shownKind = shown ? KINDS[shown.k] : null;
  const more = list.length - 1;

  return (
    <>
      <div
        key={animSeq}
        ref={balloonRef}
        className="balloon"
        role="status"
        aria-live="polite"
        hidden={!showBalloon}
        style={shownKind ? ({ '--c': shownKind.c } as CSSProperties) : undefined}
        onClick={() => {
          if (shown) onGo(shown);
        }}
      >
        <span className="tail">▲</span>
        <div className="b1">
          <i className="bar" />
          <span className="g bg">{shownKind?.g ?? ''}</span>
          <b className="bh">{shown && shownKind ? `${shown.name} ${shownKind.what}` : ''}</b>
          <span
            className="x bx"
            title="Hide"
            onClick={(e) => {
              e.stopPropagation();
              onHideBalloon();
            }}
          >
            ×
          </span>
        </div>
        <div className="b2">
          <i className="bar" />
          <span className="d bd">{shown ? `${shown.project} — ${shown.task}` : ''}</span>
          <span
            className="more bmore"
            onClick={(e) => {
              e.stopPropagation();
              onOpenInbox(true);
            }}
          >
            {more > 0 ? `+${more} more` : ''}
          </span>
        </div>
        <div className="life">
          <i className="blife" ref={lifeBarRef} />
        </div>
      </div>

      <div className="inbox" hidden={!inboxOpen}>
        <div className="ih">
          <span className="ico">
            <EnvelopeIcon />
          </span>
          <b>Notifications</b>
          <span className="badge ibadge">{list.length ? ` ${list.length} ` : ''}</span>
          <span className="sp" />
          <button type="button" className="wipe iwipe" hidden={!list.length} onClick={onClearAll}>
            clear all
          </button>
          <button
            type="button"
            className="ix iclose"
            aria-label="Close"
            onClick={() => onOpenInbox(false)}
          >
            ×
          </button>
        </div>
        <div className="irule" />
        <div className="ilist">
          {list.length ? (
            list
              .slice()
              .reverse()
              .map((n) => {
                const k = KINDS[n.k];
                return (
                  <div
                    className="ent"
                    key={n.id}
                    style={{ '--c': k.c } as CSSProperties}
                    onClick={() => onGo(n)}
                  >
                    <div className="e1">
                      <i className="bar" />
                      <span className="g">{k.g}</span>
                      <span className="hd">{`${n.name} ${k.what}`}</span>
                      <span className="age">{formatAgo(n.at)}</span>
                      <button
                        type="button"
                        className="x"
                        aria-label="Clear"
                        onClick={(e) => {
                          e.stopPropagation();
                          onRemoveItem(n.id);
                        }}
                      >
                        ×
                      </button>
                    </div>
                    <div className="e2">
                      <i className="bar" />
                      <span className="ed">&nbsp;&nbsp;&nbsp;{`${n.project} — ${n.task}`}</span>
                    </div>
                  </div>
                );
              })
          ) : (
            <div className="ient">
              You are all caught up.
              <br />
              Agents that need you show up here.
            </div>
          )}
        </div>
        <div className="ifoot">{list.length ? 'click an entry to go to its agent' : ''}</div>
      </div>
    </>
  );
});
