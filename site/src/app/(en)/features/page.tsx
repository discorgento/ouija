// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/metadata';
import { FeaturesView, featuresPage } from '@/views/FeaturesView';

export const metadata: Metadata = pageMetadata(featuresPage('EN_US'));

export default FeaturesView;
