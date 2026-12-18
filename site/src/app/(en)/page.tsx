// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/metadata';
import { HomeView, homePage } from '@/views/HomeView';

export const metadata: Metadata = pageMetadata(homePage('EN_US'));

export default HomeView;
