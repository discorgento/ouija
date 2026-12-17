// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo } from 'react';
import { useMessages } from '@/lib/i18n';

export const DocsHubSearchButton = memo(function DocsHubSearchButton() {
  const { docs } = useMessages();

  return (
    <button
      type="button"
      className="docs-hub-search-btn"
      onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-search-open'))}
    >
      <svg className="ic" aria-hidden="true">
        <use href="#i-search" />
      </svg>
      <span>{docs.search.hubButton}</span>
      <kbd className="docs-kbd">/</kbd>
    </button>
  );
});
