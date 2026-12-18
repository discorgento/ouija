// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo } from 'react';
import { INSTALL_PROMPT, INSTALL_PS1_URL, INSTALL_SH_URL, type InstallTab, REPO_URL } from '@/lib/constants';
import { RichText, useMessages } from '@/lib/i18n';
import { setInstallTab, useOsStore } from '@/lib/os-store';
import { CopyButton } from './CopyButton';

function ShieldNoteIcon() {
  return (
    <svg className="ic ni" viewBox="0 0 24 24">
      <path d="M12 3 5 6v5c0 4.500 3 8 7 10 4-2 7-5.500 7-10V6z" />
      <path d="m9 12 2 2 4-4" />
    </svg>
  );
}

export const InstallTabs = memo(function InstallTabs() {
  const { installTab } = useOsStore();
  const { install } = useMessages();

  const select = (tab: InstallTab) => () => setInstallTab(tab);

  return (
    <div style={{ maxWidth: 860, margin: '0 auto' }}>
      <div className="tabs ostabs" role="tablist" aria-label={install.tabsAria}>
        <button
          className="os"
          role="tab"
          type="button"
          aria-selected={installTab === 'linux'}
          data-tab="linux"
          onClick={select('linux')}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <ellipse cx="12" cy="6.6" rx="3.6" ry="4" />
            <path d="M8.6 9.2C6.6 12.2 5.2 15.6 6.4 18.4c.5 1.2 1.6 2.1 3.3 2.1h4.6c1.7 0 2.8-.9 3.3-2.1 1.200-2.800-.2-6.200-2.200-9.200" />
            <path d="M10.400 6.400h.01M13.600 6.400h.01" strokeWidth="2.600" />
            <path d="M10.600 8.300 12 9.300l1.400-1" />
            <path d="M6.600 19.600c-1.300.5-2.600.9-2.600 1.900h5M17.400 19.600c1.300.5 2.600.9 2.600 1.900h-5" />
          </svg>
          Linux
        </button>
        <button
          className="os"
          role="tab"
          type="button"
          aria-selected={installTab === 'mac'}
          data-tab="mac"
          onClick={select('mac')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M15.700 12.600c0-2.100 1.700-3.100 1.800-3.200-1-1.400-2.500-1.700-3.100-1.700-1.300-.1-2.500.8-3.200.8s-1.700-.8-2.800-.7C6.900 7.800 5.500 8.700 4.800 10c-1.500 2.600-.4 6.500 1.100 8.600.7 1 1.600 2.200 2.700 2.200 1.100 0 1.500-.7 2.800-.7s1.700.7 2.800.7c1.200 0 1.900-1 2.600-2 .8-1.200 1.200-2.300 1.200-2.400 0 0-2.300-.9-2.300-3.600zM13.600 6.300c.6-.7 1-1.700.9-2.700-.9 0-1.900.6-2.500 1.300-.6.600-1 1.600-.9 2.600 1 .1 1.900-.5 2.500-1.200z" />
          </svg>
          macOS
        </button>
        <button
          className="os"
          role="tab"
          type="button"
          aria-selected={installTab === 'win'}
          data-tab="win"
          onClick={select('win')}
        >
          <svg className="ic" viewBox="0 0 24 24" style={{ fill: 'currentColor', stroke: 'none' }}>
            <path d="M3 5.400 10.400 4.400v7.100H3zM11.500 4.200 21 3v8.500h-9.500zM3 12.500h7.400v7.100L3 18.600zM11.500 12.500H21V21l-9.500-1.300z" />
          </svg>
          Windows
        </button>
        <button
          className="os"
          role="tab"
          type="button"
          aria-selected={installTab === 'ai'}
          data-tab="ai"
          onClick={select('ai')}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <path d="M12 3c.8 4.6 2.9 6.9 7.500 8-4.600 1.1-6.700 3.4-7.500 8-.8-4.6-2.900-6.900-7.500-8 4.6-1.1 6.700-3.4 7.500-8z" />
          </svg>
          {install.tabs.askAgent}
        </button>
        <button
          className="os"
          role="tab"
          type="button"
          aria-selected={installTab === 'go'}
          data-tab="go"
          onClick={select('go')}
        >
          <svg className="ic" viewBox="0 0 24 24">
            <circle cx="6" cy="5.500" r="2.200" />
            <circle cx="6" cy="18.500" r="2.200" />
            <circle cx="17" cy="9.500" r="2.200" />
            <path d="M6 7.700v8.600M17 11.700c0 3.300-4 3-9 5.200" />
          </svg>
          {install.tabs.fromSource}
        </button>
      </div>

      <div className="panel" data-panel="linux" hidden={installTab !== 'linux'}>
        <pre className="cmd" data-title="bash">
          <CopyButton />
          <span className="cm">{install.comments.noSudo}</span>
          {'\n'}
          <span className="p">$ </span>
          {`curl -fsSL ${INSTALL_SH_URL} | sh`}
          {'\n'}
          <span className="p">$ </span>ouija
        </pre>
        <p className="note">
          <ShieldNoteIcon />
          <RichText text={install.notes.unixPrefix} />{' '}
          <a href={`${REPO_URL}/releases/latest`}>{install.notes.downloadByHand}</a>.
        </p>
      </div>

      <div className="panel" data-panel="mac" hidden={installTab !== 'mac'}>
        <pre className="cmd" data-title="zsh">
          <CopyButton />
          <span className="cm">{install.comments.noSudo}</span>
          {'\n'}
          <span className="p">$ </span>
          {`curl -fsSL ${INSTALL_SH_URL} | sh`}
          {'\n'}
          <span className="p">$ </span>ouija
        </pre>
        <p className="note">
          <ShieldNoteIcon />
          <RichText text={install.notes.unixPrefix} />{' '}
          <a href={`${REPO_URL}/releases/latest`}>{install.notes.downloadByHand}</a>.
        </p>
      </div>

      <div className="panel" data-panel="win" hidden={installTab !== 'win'}>
        <pre className="cmd" data-title="PowerShell">
          <CopyButton />
          <span className="cm">{install.comments.powershell}</span>
          {'\n'}
          <span className="p">PS&gt; </span>
          {`irm ${INSTALL_PS1_URL} | iex`}
          {'\n'}
          <span className="p">PS&gt; </span>ouija
        </pre>
        <p className="note">
          <ShieldNoteIcon />
          {install.notes.winPrefix} <a href="https://gitforwindows.org">{install.notes.winLink}</a>.
        </p>
      </div>

      <div className="panel" data-panel="ai" hidden={installTab !== 'ai'}>
        <pre className="cmd" data-title={install.pasteTitle} style={{ whiteSpace: 'pre-wrap' }}>
          <CopyButton />
          <span className="cm">{install.comments.agentsList}</span>
          {'\n'}
          {INSTALL_PROMPT}
        </pre>
        <p className="note">
          <ShieldNoteIcon />
          <RichText text={install.notes.aiPrefix} />{' '}
          <Link href="/docs/install#let-your-agent-install-it">{install.notes.aiLink}</Link>.
        </p>
      </div>

      <div className="panel" data-panel="go" hidden={installTab !== 'go'}>
        <pre className="cmd" data-title="bash · Go 1.27+">
          <CopyButton />
          <span className="p">$ </span>
          {`git clone ${REPO_URL}.git`}
          {'\n'}
          <span className="p">$ </span>cd ouija
          {'\n'}
          <span className="p">$ </span>make install
        </pre>
        <p className="note">
          <ShieldNoteIcon />
          <RichText text={install.notes.goPrefix} />{' '}
          <Link href="/docs/install">{install.notes.goLink}</Link>.
        </p>
      </div>
    </div>
  );
});
