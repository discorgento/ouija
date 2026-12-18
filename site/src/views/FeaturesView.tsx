// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { AppBar } from '@/components/AppBar';
import { FeatureChaptersNav } from '@/components/FeatureChaptersNav';
import { FeatureChapters, FeaturesHero } from '@/components/FeaturesSections';
import { Header } from '@/components/Header';
import { InstallSection } from '@/components/InstallSection';
import { PageEffects } from '@/components/PageEffects';
import { SkipLink } from '@/components/SkipLink';
import { Footer } from '@/components/StaticSections';
import type { Locale } from '@/lib/i18n';
import { MESSAGES } from '@/lib/i18n/messages';

export function featuresPage(locale: Locale) {
  const m = MESSAGES[locale];
  return { locale, path: '/features', title: m.pageTitle.features, description: m.pageDescription.features };
}

/** The features page in the language of its address. */
export function FeaturesView() {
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
