// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo } from 'react';
import { RichText, useMessages } from '@/lib/i18n';
import { InstallTabs } from './InstallTabs';

export const InstallSection = memo(function InstallSection() {
  const { install } = useMessages();

  return (
    <section id="install">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{install.eyebrow}</p>
          <h2>{install.title}</h2>
        </div>
        <InstallTabs />
        <ol className="steps">
          <li>
            <b>{install.steps.install.title}</b>
            <span>{install.steps.install.text}</span>
          </li>
          <li>
            <b>{install.steps.open.title}</b>
            <code>{'cd path/to/your-project\nouija'}</code>
            <span>{install.steps.open.text}</span>
          </li>
          <li>
            <b>{install.steps.click.title}</b>
            <span>
              <RichText text={install.steps.click.text} />
            </span>
          </li>
        </ol>
      </div>
    </section>
  );
});
