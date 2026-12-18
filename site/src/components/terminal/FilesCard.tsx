// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The card of ouija that looks at files, as the demo and the screen further
// down draw it: a list, the file beside it, and what Enter types into the agent.

import { useMessages } from '@/lib/i18n';
import { Code, Keys } from './Code';
import { Icon } from './Icons';

export interface CardState {
  sel: number;
  mark: number; // the line marked, from 1; 0 is none
  hot?: boolean; // the send button is under the mouse
  said?: string;
}

interface FileShown {
  path: string;
  name: string;
  at?: string; // the folder it is in
  dir?: boolean;
  head?: string;
  plain?: boolean;
  lines: readonly string[];
}

const FILES: readonly FileShown[] = [
  {
    head: 'IN THE TERMINAL',
    path: 'src/cart/total.ts',
    name: 'total.ts',
    at: 'src/cart',
    lines: [
      "import { Item } from './item'",
      '',
      'const FREE_SHIPPING = 50',
      '',
      'export function total(items: Item[]) {',
      '  const sum = items.reduce(add, 0)',
      '  const fee = sum > FREE_SHIPPING ? 0 : 5',
      '  return sum + fee',
      '}',
      '',
      'function add(sum: number, item: Item) {',
      '  return sum + item.price',
      '}',
    ],
  },
  {
    path: 'tests/total.test.ts',
    name: 'total.test.ts',
    at: 'tests',
    lines: ["test('adds the shipping', () => {", '  expect(total([item(10)])).toBe(15)', '})'],
  },
  { head: 'PROJECT', path: 'src/', name: 'src', dir: true, lines: ['cart', 'checkout'] },
  { path: 'tests/', name: 'tests', dir: true, lines: ['total.test.ts'] },
  {
    path: 'package.json',
    name: 'package.json',
    lines: ['{', '  "name": "online-store",', '  "private": true', '}'],
  },
  {
    path: 'README.md',
    name: 'README.md',
    plain: true,
    lines: ['# online-store', '', 'A small shop. Run `npm test` before a push.'],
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
  const ctl = useMessages().demo.controls;
  const file = FILES[card.sel];
  const what = file.dir ? 'folder' : card.mark ? `line ${card.mark}` : 'file';
  const folder = file.path.slice(0, file.path.length - file.name.length - (file.dir ? 1 : 0));

  return (
    <div className="peekcard">
      <div className="ph">
        <span className="c-lav">
          <Icon name="find" />
        </span>
        <span>
          <span className="caret" />
          <span className="c-mut">file name, or folder/ to browse</span>
        </span>
        <button type="button" className="pclose" aria-label={ctl.closeFiles} onClick={onClose}>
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
                className={`prowb${i === card.sel ? ' on' : ''}`}
                onClick={() => onChange?.({ sel: i, mark: 0 })}
              >
                <span className={f.dir ? 'c-lav' : 'c-pink'}>
                  <Icon name={f.dir ? 'folder' : 'doc'} />
                </span>
                <span>{f.dir ? `${f.name}/` : f.name}</span>
                <span className="c-mut pdir">{f.at}</span>
              </button>
            </div>
          ))}
        </div>
        <div className="pview">
          <div className="ptitle">
            <span className="pname">
              <span className="c-mut">{folder}</span>
              <b>{file.dir ? `${file.name}/` : file.name}</b>
            </span>
            <button type="button" className={`pbtn main${card.hot ? ' hot' : ''}`} onClick={onSend}>
              ↵ send {what}
            </button>
            <span className="pbtn">↗ open with…</span>
            <span className="pbtn">
              <Icon name="folder" /> show folder
            </span>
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
                {file.dir ? (
                  line
                ) : (
                  <>
                    <i>{i + 1}</i>
                    <Code text={line} plain={file.plain} />
                  </>
                )}
              </button>
            ))}
          </div>
        </div>
      </div>
      <div className="pfoot">
        {card.said ? (
          <span className="c-warn">{card.said}</span>
        ) : (
          <Keys
            keys={[
              ['↑↓', 'choose'],
              ['enter', 'send to agent'],
              ['→←', 'folders'],
              ['click a number', 'mark its line'],
              ['esc', 'close'],
            ]}
          />
        )}
      </div>
    </div>
  );
}
