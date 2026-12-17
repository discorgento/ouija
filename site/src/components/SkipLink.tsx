// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo } from 'react';
import { useMessages } from '@/lib/i18n';

export const SkipLink = memo(function SkipLink({ href }: { href: string }) {
  const messages = useMessages();
  return (
    <a className="skip-link" href={href}>
      {messages.common.skipToContent}
    </a>
  );
});
