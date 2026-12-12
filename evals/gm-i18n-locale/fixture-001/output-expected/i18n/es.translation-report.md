# Locale es — translation report (2026-12-06)

- **Scope**: new locale (synthetic fixture catalog — 20 keys)
- **Seed**: en.yaml at scaffold (source_hash fixture-synthetic-seed)
- **Lint**: exit 1 → 3 errors caught BEFORE any commit, all fixed, 0
  warnings advisory
  - placeholder — app.pkg.import_failed: the %s placeholder was dropped by
    the first pass; restored verbatim and in order
  - no-leak — app.ask.continue: pt leak ("Você deseja continuar?");
    rewritten in the target language ("¿Desea continuar?")
  - glossary — es.glossary.yaml missing (mandatory per the contract);
    created with 4 term pairs
- **Glossary**: 4 terms (workspace and pin frozen — kit proper names)
- **Reviewer**: pending — a native reviewer (never the generator) must
  sample values + glossary before reviewed: true; the manifest stays
  reviewed: false until then
- **Decisions**: kit vocabulary kept untranslated (workspace, gm-x, Pack,
  locale, fallback); ICU one/other grammar kept with localized branch text
  (one {# cambio} / other {# cambios}); machine value app.progress.pct
  ("%d%%") byte-identical
