// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Locale } from './config';
import { EN_US } from './locales/en-us';
import { ES_ES } from './locales/es-es';
import { PT_BR } from './locales/pt-br';
import type { Messages } from './types';

export const MESSAGES: Readonly<Record<Locale, Messages>> = Object.freeze({
  EN_US,
  PT_BR,
  ES_ES,
});
