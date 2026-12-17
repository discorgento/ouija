// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { AppBar } from '@/components/AppBar';
import { FeatureChaptersNav } from '@/components/FeatureChaptersNav';
import { FeatureChapters, FeaturesHero } from '@/components/FeaturesSections';
import { Header } from '@/components/Header';
import { InstallSection } from '@/components/InstallSection';
import { PageEffects } from '@/components/PageEffects';
import { SkipLink } from '@/components/SkipLink';
import { Footer } from '@/components/StaticSections';
import { SITE_URL } from '@/lib/constants';
import { pageAlternates } from '@/lib/markdown';
import { socialMetadata } from '@/lib/metadata';

const TITLE = 'Features — ouija';
const DESCRIPTION =
  'Every feature of ouija: projects, tabs, splits, agent states, alerts, Limbo, notes, files, changes, updates, and the optional chat harness with totems and MCP.';

export const metadata: Metadata = {
  title: TITLE,
  description: DESCRIPTION,
  alternates: pageAlternates('/features'),
  ...socialMetadata({ title: TITLE, description: DESCRIPTION, url: `${SITE_URL}/features` }),
};

export default function FeaturesPage() {
  return (
    <>
      <div className="progress" id="progress" aria-hidden="true" />
      <Header />
      <SkipLink href="#features-content" />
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
