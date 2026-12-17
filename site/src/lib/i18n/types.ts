// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { EN_US } from './locales/en-us';

type DeepString<T> = T extends string
  ? string
  : T extends readonly (infer U)[]
    ? readonly DeepString<U>[]
    : T extends object
      ? { readonly [K in keyof T]: DeepString<T[K]> }
      : T;

export type Messages = DeepString<typeof EN_US>;

export type TranslateFn = (key: string, vars?: Readonly<Record<string, string | number>>) => string;
