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
            <b>Summon</b>Run the command for your platform.
          </li>
          <li>
            <b>Open the board</b>Type <code>ouija</code> and choose <i>+ New project</i>.
          </li>
          <li>
            <b>Call an agent</b>
            <code>cd your-project &amp;&amp; claude</code>
          </li>
        </ol>
      </div>
    </section>
  );
}
