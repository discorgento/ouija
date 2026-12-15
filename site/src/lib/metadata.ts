// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { SOCIAL_IMAGE } from './constants';

type Social = {
  title: string;
  description: string;
  url: string;
  type?: 'website' | 'article';
};

/**
 * The openGraph and twitter of a page. A page's openGraph and twitter replace
 * the layout's whole, so the image, site name and locale are given again here.
 */
export function socialMetadata({ title, description, url, type = 'website' }: Social): Pick<Metadata, 'openGraph' | 'twitter'> {
  return {
    openGraph: {
      title,
      description,
      url,
      type,
      siteName: 'ouija',
      locale: 'en_US',
      images: [SOCIAL_IMAGE],
    },
    twitter: {
      card: 'summary_large_image',
      title,
      description,
      images: [SOCIAL_IMAGE.url],
    },
  };
}
