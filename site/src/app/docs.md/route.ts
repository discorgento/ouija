// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { docsIndexMarkdown, markdownResponse } from '@/lib/markdown';

export const dynamic = 'force-static';

export function GET() {
  return markdownResponse(docsIndexMarkdown());
}
