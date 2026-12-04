// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// the page, in the order its scripts always ran
import './app.js';
import './notifications.js';
import './appbar.js';
import './dust.js';
// the easter egg needs a keyboard and a mouse, so phones and tablets never download it
if (matchMedia('(hover: hover) and (pointer: fine)').matches) import('./egg.js');
