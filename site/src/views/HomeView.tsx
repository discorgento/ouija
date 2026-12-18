// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { AppBar } from '@/components/AppBar';
import { BootSplash } from '@/components/BootSplash';
import { Converge } from '@/components/Converge';
import { Header } from '@/components/Header';
import { Hero } from '@/components/Hero';
import { InstallSection } from '@/components/InstallSection';
import { PageEffects } from '@/components/PageEffects';
import { SkipLink } from '@/components/SkipLink';
import {
  AgentsStrip,
  AlertsSection,
  FeaturesSection,
  FilesSection,
  FreedomSection,
  Footer,
  HarnessSection,
  KeysSection,
  LimitsSection,
} from '@/components/StaticSections';
import { FaqSection } from '@/components/FaqSection';
import { TerminalDemo } from '@/components/terminal/TerminalDemo';
import type { Locale } from '@/lib/i18n';
import { MESSAGES } from '@/lib/i18n/messages';

export function homePage(locale: Locale) {
  const m = MESSAGES[locale];
  return { locale, path: '/', title: m.pageTitle.home, description: m.pageDescription.home };
}

/** The home in the language of its address. */
export function HomeView() {
  return (
    <>
      <BootSplash />
      <div className="progress" id="progress" aria-hidden="true" />
      <Header home />
      <SkipLink href="#features" />
      <main id="top">
        <Hero />
        <Converge />
        <TerminalDemo />
        <AgentsStrip />
        <FreedomSection />
        <FeaturesSection />
        <FilesSection />
        <AlertsSection />
        <InstallSection />
        <KeysSection />
        <LimitsSection />
        <HarnessSection />
        <FaqSection />
      </main>
      <Footer />
      <AppBar />
      <PageEffects />
    </>
  );
}
