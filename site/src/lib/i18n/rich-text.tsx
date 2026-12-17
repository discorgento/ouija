// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Fragment, memo, type ReactNode } from 'react';

const TOKEN_RE = /(\[\[[^\]]+\]\]|`[^`]+`|\*\*[^*]+\*\*|\*[^*]+\*)/g;

export interface RichTextProps {
  text: string;
  kbdClassName?: string;
}

/**
 * Renders inline formatting tokens from i18n message strings without raw HTML:
 * - `code` -> <code>code</code>
 * - [[key]] -> <kbd className={kbdClassName}>key</kbd>
 * - **bold** -> <b>bold</b>
 * - *em* -> <em>em</em>
 */
export const RichText = memo(function RichText({ text, kbdClassName }: RichTextProps) {
  const parts = text.split(TOKEN_RE);
  const nodes: ReactNode[] = [];

  for (let i = 0; i < parts.length; i++) {
    const part = parts[i];
    if (!part) continue;
    if (part.startsWith('[[') && part.endsWith(']]') && part.length > 4) {
      nodes.push(
        <kbd key={i} className={kbdClassName}>
          {part.slice(2, -2)}
        </kbd>,
      );
    } else if (part.startsWith('`') && part.endsWith('`') && part.length > 2) {
      nodes.push(<code key={i}>{part.slice(1, -1)}</code>);
    } else if (part.startsWith('**') && part.endsWith('**') && part.length > 4) {
      nodes.push(<b key={i}>{part.slice(2, -2)}</b>);
    } else if (part.startsWith('*') && part.endsWith('*') && part.length > 2) {
      nodes.push(<em key={i}>{part.slice(1, -1)}</em>);
    } else {
      nodes.push(<Fragment key={i}>{part}</Fragment>);
    }
  }

  return <>{nodes}</>;
});
