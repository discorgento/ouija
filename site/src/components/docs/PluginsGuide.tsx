// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import Link from 'next/link';
import { WORKSPACE_PLUGINS } from '@/lib/workspace-plugins';

/** What each plugin of the workspace is for, its keys and its section of the guide. */
export function PluginsGuide() {
  return (
    <ul className="docs-plugins">
      {WORKSPACE_PLUGINS.map((p) => (
        <li key={p.name}>
          <Link href={p.href}>
            <span className="docs-plugin-name">
              <svg className="ic" aria-hidden="true">
                <use href={p.icon} />
              </svg>
              <strong>{p.name}</strong>
            </span>
            <span className="docs-plugin-text">{p.text}</span>
            <span className="docs-plugin-keys">
              <kbd className="docs-kbd">{p.letter}</kbd> on the board, or{' '}
              <kbd className="docs-kbd">{p.chord}</kbd>
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
