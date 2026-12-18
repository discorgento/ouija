// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { SITE_URL, SOCIAL_IMAGE } from './constants';
import { LOCALE_META, SUPPORTED_LOCALES, type Locale } from './i18n/config';
import { localizePath } from './i18n/routing';
import { pageAlternates } from './markdown';

type Social = {
  title: string;
  description: string;
  url: string;
  type?: 'website' | 'article';
  locale?: Locale;
};

const ogLocale = (l: Locale) => LOCALE_META[l].bcp47.replace('-', '_');

/**
 * The openGraph and twitter of a page. A page's openGraph and twitter replace
 * the layout's whole, so the image, site name and locale are given again here.
 */
export function socialMetadata({
  title,
  description,
  url,
  type = 'website',
  locale = 'EN_US',
}: Social): Pick<Metadata, 'openGraph' | 'twitter'> {
  return {
    openGraph: {
      title,
      description,
      url,
      type,
      siteName: 'ouija',
      locale: ogLocale(locale),
      alternateLocale: SUPPORTED_LOCALES.filter((l) => l !== locale).map(ogLocale),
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

/**
 * The metadata of a page in a language: its title and description, its
 * address and the same page in the other languages, its Markdown copy, and
 * how it shows when shared.
 */
export function pageMetadata({
  locale,
  path,
  title,
  description,
  type,
}: {
  locale: Locale;
  path: string;
  title: string;
  description: string;
  type?: 'website' | 'article';
}): Metadata {
  return {
    title,
    description,
    alternates: pageAlternates(path, locale),
    ...socialMetadata({
      title,
      description,
      url: `${SITE_URL}${localizePath(path, locale)}`,
      type,
      locale,
    }),
  };
}
