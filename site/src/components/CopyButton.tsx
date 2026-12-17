// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, useCallback, useEffect, useRef, useState } from 'react';
import { useMessages } from '@/lib/i18n';

export const CopyButton = memo(function CopyButton() {
  const { common } = useMessages();
  const [copied, setCopied] = useState(false);
  const btnRef = useRef<HTMLButtonElement>(null);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  const onCopy = useCallback(() => {
    const parent = btnRef.current?.parentElement;
    if (!parent) return;

    const pre = parent.cloneNode(true) as HTMLElement;
    pre.querySelectorAll('.copy, .cm, .p').forEach((n) => n.remove());
    const text = (pre.textContent || '')
      .split('\n')
      .map((l) => l.replace(/\s+$/, ''))
      .join('\n')
      .replace(/\n{3,}/g, '\n\n')
      .trim();

    navigator.clipboard
      .writeText(text)
      .then(() => {
        setCopied(true);
        if (timerRef.current) clearTimeout(timerRef.current);
        timerRef.current = setTimeout(() => setCopied(false), 1400);
      })
      .catch(() => {});
  }, []);

  return (
    <button ref={btnRef} className="copy" type="button" onClick={onCopy}>
      {copied ? common.copied : common.copy}
    </button>
  );
});
