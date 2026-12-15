// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { AppBar } from '@/components/AppBar';
import { FeatureChaptersNav } from '@/components/FeatureChaptersNav';
import { FeatureChapters, FeaturesHero } from '@/components/FeaturesSections';
import { Header } from '@/components/Header';
import { InstallSection } from '@/components/InstallSection';
import { PageEffects } from '@/components/PageEffects';
import { Footer } from '@/components/StaticSections';
import { SITE_URL, SOCIAL_IMAGE } from '@/lib/constants';

const TITLE = 'Features — ouija';
const DESCRIPTION =
  'Every feature of ouija: projects, tabs, splits, agent states, alerts, Limbo, notes, files, changes, updates, and the optional chat harness with totems and MCP.';

export const metadata: Metadata = {
  title: TITLE,
  description: DESCRIPTION,
  alternates: {
    canonical: `${SITE_URL}/features`,
  },
  // A page's openGraph and twitter replace the layout's whole, so the image,
  // site name and locale are given again here.
  openGraph: {
    title: TITLE,
    description: DESCRIPTION,
    url: `${SITE_URL}/features`,
    type: 'website',
    siteName: 'ouija',
    locale: 'en_US',
    images: [SOCIAL_IMAGE],
  },
  twitter: {
    card: 'summary_large_image',
    title: TITLE,
    description: DESCRIPTION,
    images: [SOCIAL_IMAGE.url],
  },
};

export default function FeaturesPage() {
  return (
    <>
      <div className="progress" id="progress" aria-hidden="true" />
      <Header />
      <a className="skip-link" href="#features-content">
        Skip to content
      </a>
      <main id="features-content" className="features-page">
        <FeaturesHero />
        <FeatureChaptersNav />
        <FeatureChapters />
        <InstallSection />
      </main>
      <Footer />
      <AppBar />
      <PageEffects />
    </>
  );
}
