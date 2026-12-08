// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The card of ouija that looks at files, as the demo and the screen further
// down draw it: a list, the file beside it, and what Enter types into the agent.

import { Icon } from './Icons';
import { renderLines } from './TerminalScreens';
import type { TermLine } from './types';

export interface CardState {
  sel: number;
  mark: number; // the line marked, from 1; 0 is none
  hot?: boolean; // the send button is under the mouse
  said?: string;
}

const k = (text: string) => ({ text, cls: 'c-lav' });
const s = (text: string) => ({ text, cls: 'c-ok' });
const d = (text: string) => ({ text, cls: 'c-dim' });
const t = (text: string) => ({ text });

const FILES: { path: string; name: string; dir?: boolean; head?: string; lines: TermLine[] }[] = [
  {
    head: 'IN THE TERMINAL',
    path: 'src/cart/total.ts',
    name: 'total.ts',
    lines: [
      [k('import'), t(' { Item } '), k('from'), s(" './item'")],
      [d(' ')],
      [k('const'), t(' FREE_SHIPPING = '), { text: '50', cls: 'c-warn' }],
      [d(' ')],
      [k('export function'), t(' total(items: Item[]) {')],
      [k('  const'), t(' sum = items.reduce(add, 0)')],
      [k('  const'), t(' fee = sum > FREE_SHIPPING ? 0 : 5')],
      [k('  return'), t(' sum + fee')],
      [t('}')],
    ],
  },
  {
    head: 'PROJECT',
    path: 'src/',
    name: 'src/',
    dir: true,
    lines: [[d('cart/')], [d('checkout/')], [d('index.ts')]],
  },
  { path: 'tests/', name: 'tests/', dir: true, lines: [[d('total.test.ts')]] },
  {
    path: 'package.json',
    name: 'package.json',
    lines: [[t('{')], [k('  "name"'), t(': '), s('"online-store"'), t(',')], [k('  "private"'), t(': true')], [t('}')]],
  },
  {
    path: 'README.md',
    name: 'README.md',
    lines: [[k('# online-store')], [d(' ')], [t('A small shop. Run '), s('`npm test`'), t(' before a push.')]],
  },
];

/** What Enter types into the agent: the file, a line of it or a folder. */
export function sendText({ sel, mark }: CardState) {
  const f = FILES[sel];
  return `${f.path}${mark && !f.dir ? `:${mark}` : ''} `;
}

interface Props {
  card: CardState;
  onChange?: (next: CardState) => void;
  onSend?: () => void;
  onClose?: () => void;
}

export function FilesCard({ card, onChange, onSend, onClose }: Props) {
  const file = FILES[card.sel];
  const what = file.dir ? 'folder' : card.mark ? `line ${card.mark}` : 'file';

  return (
    <div className="peekcard">
      <div className="ph">
        <span className="c-lav">
          <Icon name="find" />
        </span>
        <span className="c-dim">file name, or folder/ to browse</span>
        <button type="button" aria-label="Close the files" onClick={onClose}>
          <Icon name="close" />
        </button>
      </div>
      <div className="pcols">
        <div className="plist">
          {FILES.map((f, i) => (
            <div key={f.path}>
              {f.head ? <div className="phead">{f.head}</div> : null}
              <button
                type="button"
                className={i === card.sel ? 'on' : undefined}
                onClick={() => onChange?.({ sel: i, mark: 0 })}
              >
                <span className={f.dir ? 'c-lav' : 'c-dim'}>{f.dir ? '▸' : '·'}</span> {f.name}
              </button>
            </div>
          ))}
        </div>
        <div className="pview">
          <div className="ptitle">
            <b>{file.path}</b>
            <button type="button" className={`psend${card.hot ? ' hot' : ''}`} onClick={onSend}>
              ↵ send {what}
            </button>
            <span className="c-lav">↗ open</span>
          </div>
          <div className="pcode">
            {file.lines.map((line, i) => (
              <button
                type="button"
                key={`${file.path}:${i}`}
                className={card.mark === i + 1 ? 'on' : undefined}
                tabIndex={file.dir ? -1 : 0}
                onClick={() => {
                  if (!file.dir) onChange?.({ sel: card.sel, mark: card.mark === i + 1 ? 0 : i + 1 });
                }}
              >
                <i>{file.dir ? '' : i + 1}</i>
                {renderLines([line])}
              </button>
            ))}
          </div>
        </div>
      </div>
      <div className="pfoot">
        {card.said ? <span className="c-warn">{card.said}</span> : 'enter send to agent · click mark a line · esc close'}
      </div>
    </div>
  );
}
