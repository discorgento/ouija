// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

export function DocsHubSearchButton() {
  return (
    <button
      type="button"
      className="docs-hub-search-btn"
      onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-search-open'))}
    >
      <svg className="ic" aria-hidden="true">
        <use href="#i-search" />
      </svg>
      <span>Search commands, shortcuts, or guides</span>
      <kbd className="docs-kbd">/</kbd>
    </button>
  );
}
