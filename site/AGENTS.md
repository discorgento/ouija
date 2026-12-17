<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->

## Internationalization (i18n) — Mandatory Agentic Contribution Rule

All UI text in `site/` is localized via `site/src/lib/i18n/` (`SUPPORTED_LOCALES`: `EN_US`, `PT_BR`, `ES_ES`; default fallback: `EN_US`). Read `site/I18N.md` before adding or editing UI copy.

When modifying `site/`, you **MUST**:

1. **Never hardcode user-visible UI strings in TSX/TS components.** Add keys to `site/src/lib/i18n/locales/en-us.ts` and consume them via `useMessages()` / `useI18n()` (and `<RichText />` for inline `` `code` `` or `[[kbd]]`).
2. **Automatically translate every new or changed key into ALL supported locales in the same change** (`pt-br.ts`, `es-es.ts`, and every locale in `SUPPORTED_LOCALES`), without waiting for the user to ask for translation. Preserve `{placeholder}` names and technical literals (`ouija`, CLI commands, flags, file paths).
3. **Avoid `useEffect` for i18n state and memoize UI components.** Locale state uses `useSyncExternalStore` + memoized `I18nProvider` (`Context API`). Keep new/edited display components wrapped in `React.memo` with stable ID-based `key`s.
4. **Preserve `internal/doccheck` invariants** (`FeaturesSections.tsx` `STATS` `value`/`label` literals, `workspace-plugins.ts` keys, and no bare `href="#..."` in `components/docs/`).
5. **Run all verification checks before finishing:**
   - `cd site && npm run i18n:check && npm run typecheck && npm run lint && npm run build`
   - `go test ./internal/doccheck`
