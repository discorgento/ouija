// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { InstallTabs } from './InstallTabs';

export function InstallSection() {
  return (
    <section id="install">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Install</p>
          <h2>Summon it in one command.</h2>
        </div>
        <InstallTabs />
        <ol className="steps">
          <li>
            <b>Install</b>
            <span>Copy the command above into your terminal, or hand the text to your agent.</span>
          </li>
          <li>
            <b>Open ouija in your project</b>
            <code>{'cd path/to/your-project\nouija'}</code>
            <span>Run these two lines in your terminal.</span>
          </li>
          <li>
            <b>Click an agent</b>
            <span>
              Use any agent you like: click <i>claude</i>, <i>codex</i>, <i>opencode</i> or any
              other one ouija finds on your machine. It starts inside your project. That&apos;s it.
            </span>
          </li>
        </ol>
      </div>
    </section>
  );
}
