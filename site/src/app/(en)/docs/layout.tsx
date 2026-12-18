// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { ReactNode } from 'react';
import { DocsShell } from '@/views/DocsShell';

export default function DocsLayout({ children }: { children: ReactNode }) {
  return <DocsShell locale="EN_US">{children}</DocsShell>;
}
