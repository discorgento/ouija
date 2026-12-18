// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/metadata';
import { DocsHubView, docsHubPage } from '@/views/DocsHubView';

export const metadata: Metadata = pageMetadata(docsHubPage('EN_US'));

export default DocsHubView;
