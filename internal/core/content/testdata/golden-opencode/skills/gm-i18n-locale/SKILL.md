---
name: gm-i18n-locale
description: >-
   Contribution and maintenance pipeline for locale packages of the kit's CLI string catalog — `golmet i18n scaffold` creates the rich package FLAT in the pack (`packs/<org>/i18n/cli/`: `<locale>.yaml` + `<locale>.manifest.json` + `<locale>.glossary.yaml` side by side — no per-locale subdir, the discovery contract is the non-recursive glob `packs/*/i18n/cli`; catalog seeded with the EN text, manifest with source_hash, glossary, shared overrides), translation runs key-by-key under the contract (placeholders %s %d %w preserved verbatim and in order, ICU one/other grammar kept with localized branch text, flags/IDs/§ anchors/machine keys and kit vocabulary never translate, glossary mandatory), the `golmet i18n lint` gate must exit 0 (errors block; ambiguous no-leak markers are advisory warnings), a NATIVE reviewer (never the generator) samples values + glossary before `reviewed: true`, recording goes by explicit path in the pack working copy + `golmet pack update`, and the upstream PR (catalog+glossary+manifest only — never overrides) is optional and confirm-gated. Maintenance flow: `golmet i18n diff` → stale keys → re-translate → lint. Error mode continue (partial translation usable — per-key fallback). Use when the user asks for "contribuir locale", "traduzir o catálogo do golmet", "novo locale no pack", "manter locale" or "i18n do kit".
requires: [file, edit, write, glob, grep, shell, ask]
degrades: [webfetch]
---


# gm-i18n-locale — Locale contribution pipeline (CLI string catalog)

Contributes a NEW locale for the kit's CLI string catalog (the `golmet`
binary's conversation strings) or maintains an existing one. The locale
package lives FLAT in the organization's state pack at
`packs/<org>/i18n/cli/` — `<locale>.yaml`, `<locale>.manifest.json` and
`<locale>.glossary.yaml` side by side, plus the shared `overrides.yaml`
(NO per-locale subdirectory: the discovery contract is the non-recursive
glob `packs/*/i18n/cli`, so a `<locale>/` subdir is INVISIBLE to it);
the embedded `en` catalog is the single translation source, and `pt-BR`
never lives in a pack (it is the embedded secondary —
ARCHITECTURE-I18N §5/§6). One locale per run; multiple locales coexist
side by side in the same `i18n/cli/` dir.

## The engine this skill orchestrates (exists — reference, never reimplement)

`golmet i18n` (`scaffold` · `status` · `diff` · `lint`) is the mechanical
layer — every step below drives it, never re-implements it:

- `golmet i18n scaffold <locale> --dir <dir>` — writes the RICH package:
  `<locale>.yaml` seeded with ALL keys of the effective EN catalog (the EN
  text itself is the translation seed), `<locale>.manifest.json` with
  `source_hash` (+ per-key `key_hashes` for fine staleness),
  `core_version`, `coverage` and `reviewed: false`; empty
  `<locale>.glossary.yaml` and empty shared `overrides.yaml` (additive —
  existing glossary/overrides are preserved, never rewritten). Refuses an
  existing catalog/manifest without `--force-confirm`, and refuses the
  embedded locales (`en`, `pt-BR`).
- `golmet i18n status [locale] [--dir <dir>]` — read-only coverage, keys
  in fallback, staleness, lint summary.
- `golmet i18n diff <locale> [--dir <dir>]` — missing / stale
  (`source_hash`) / orphan keys vs the current EN catalog.
- `golmet i18n lint [--locale <lc>] [--dir <dir>]` — THE GATE: coverage,
  placeholder parity, ICU parse, no-leak lexical markers (latin-close
  locales), glossary shape, override orphans, staleness. Exit `0` clean /
  `1` error findings / `2` usage. Warnings are advisory and never block.

The MCP tools `gm_i18n_status` / `gm_i18n_lint` / `gm_i18n_diff` /
`gm_i18n_scaffold` are thin wrappers of the same binary - same results on
both surfaces. The canonical steps use the CLI commands. The workspace
binding also has an MCP surface: `gm_i18n_config` (CLI: `golmet i18n
config`) records the `i18n` block into the nearest `golmet.yaml`,
validating the catalog before writing.

**Routing rule for questions**: status/coverage questions about ANY locale
("do we have a translation for X?", "how stale is es?", "which locales
exist?") go FIRST to `gm_i18n_status` - one call answers every locale
against the canonical reference. Filesystem searches are the fallback, not
the route: they miss the live pack directories (the catalogs live in the
engine's packs overlay and the pack working copy, not always in the repo
checkout).

## Reads (upstream)

- Embedded EN catalog — the seed and source of truth; keys and machine
  values are immutable from this skill's perspective
- Locale package in the pack working copy: `<locale>.yaml`,
  `<locale>.manifest.json`, `<locale>.glossary.yaml`, shared
  `overrides.yaml`
- `golmet i18n status` / `golmet i18n diff` output — what to translate or
  re-translate
- Previous translations of the same locale — style and terminology
  reference for consistency
- `golmet.yaml` `i18n` block (`locale` + `source`) - how the consuming
  workspace binds the package (record it via `golmet i18n config` / MCP
  `gm_i18n_config` - the tool validates the catalog before writing)

## Generates (downstream)

- `<locale>.yaml` — key-by-key translation of the EN seed (keys
  byte-identical, values in the target language)
- `<locale>.glossary.yaml` — domain term → fixed translation (MANDATORY
  before the lint gate passes; frozen kit terms explicit)
- `<locale>.manifest.json` — updated `coverage`; `reviewed: true` ONLY by
  the native reviewer pass (never by the generator)
- `<locale>.translation-report.md` — evidence for the reviewer: findings
  caught by the gate, decisions, glossary rationale
- Pack commit by explicit path + `golmet pack update` to reapply the
  overlay in the engine
- OPTIONAL upstream PR — catalog + glossary + manifest ONLY (never
  `overrides.yaml`), under explicit operator confirmation

## Never edits

- The embedded EN catalog or any kit core content — a translation never
  creates, renames or removes keys (that is core work, a different task)
- Another organization's `overrides.yaml` — org terminology never goes
  upstream (the PR diff is mechanically checked for it)
- `reviewed: true` as generator — the generator never self-approves; a
  second native reviewer sets it (org norm `t1-foundation-review`
  applied to translations)
- The machine key family — values that are format tokens (`format: 1`,
  `format %d` and siblings) never translate
- Workflow components (registry, skills, agents), pack stores T1–T3 and
  long kit docs — human locale views are GENERATED artifacts, never
  translated sources (invariants §12)

## Translation contract (non-negotiables)

1. **Placeholders preserved verbatim and in order** — `%s`, `%d`, `%w`,
   `%%`: a dropped or reordered placeholder is a lint error, not a style
   choice.
2. **ICU plural blocks keep the grammar** — branch names (`one`, `other`,
   …) stay; branch TEXT is localized. A missing required branch is a lint
   error.
3. **Never translate** — yaml keys (byte-identical), flags and command
   names (`golmet validate`, `--dry-run`), IDs (`RN-NNN`, `CR-XXX`), §
   anchors, MCP tool names, machine keys and the `format` family.
4. **Kit vocabulary stays untranslated** — METHODOLOGY, minimum, FULL,
   `gm-*`, golmet: proper names of the kit, not prose.
5. **Glossary mandatory** — domain terms get a fixed translation in
   `<locale>.glossary.yaml` before the gate passes; consistency across
   keys and across future contributions.
6. **No pt leak** — values carry only the target language; the lint's
   lexical markers guard the latin-close locales (`es`, `it`, `fr`, `ro`,
   `ca`).

## Tools

- `file`/`glob`/`grep`: **allow** — locale package, pack structure, EN
  seed inspection, glossary consistency sweeps
- `edit`/`write`: **only** the locale package inside the pack working
  copy (`<locale>.yaml`, glossary, manifest `coverage`, translation
  report)
- `shell`: **ask** — `golmet i18n scaffold/lint/status/diff`,
  `golmet pack update`, explicit-path `git commit`
- `ask`: **allow** — scaffold overwrite, upstream PR, glossary conflicts

## Error mode

- **continue** — a partial translation is usable: the runtime falls back
  per key to the embedded locale with a marker (honest degradation,
  never a crash). Deliver with the REAL coverage declared; a lint
  warning never blocks the operator's flow.
- **Never fabricate a tool** — `gm_i18n_*` MCP wrappers absent from the
  session catalog → use the CLI (same binary, same results); CLI absent
  → stop the mechanical steps and report what is pending.
- **Never translate the machine family** — in doubt whether a value is
  machine text: leave it untouched and record the doubt in the
  translation report.
- **Lint errors block** — no commit, no PR, no `reviewed: true` while
  `golmet i18n lint` exits non-zero. Errors are fixed and the gate is
  re-run; warnings are recorded as advisory.

## Algorithm

### Step 1 — Scope the request

1. NEW locale or MAINTENANCE of an existing one — never assume.
2. Resolve the locales dir: the pack working copy's `i18n/cli/` (an explicit
   `--dir` beats the CLI's env/pack discovery).
3. NEW → Step 2. MAINTENANCE → `golmet i18n status <locale>` +
   `golmet i18n diff <locale>` first, then jump to Step 3 restricted to
   the reported missing/stale keys (staleness is per key via
   `key_hashes`).

### Step 2 — Scaffold (new locale)

Run `golmet i18n scaffold <locale> --dir <dir>`. Refusal (locale already
exists) without explicit operator confirmation is a stop — never pass
`--force-confirm` silently (it overwrites the catalog and the manifest;
glossary/overrides are preserved anyway).

### Step 3 — Translate key-by-key

Walk the catalog key by key under the translation contract: EN seed →
target language. Preserve every placeholder, ICU branch and machine
token. Fill `<locale>.glossary.yaml` as domain terms appear (term → fixed
translation; frozen terms explicit, e.g. `DAG: DAG`). Do not paraphrase
kit vocabulary.

### Step 4 — Lint gate

Run `golmet i18n lint --locale <lc> --dir <dir>` — **exit 0 required**
before any progression. Errors: fix and re-run. Warnings: advisory — an
ambiguous no-leak marker (`o`, `a`, `as`) on a legit target-language word
is expected noise; record it in the translation report instead of
corrupting correct text.

### Step 5 — Native review

Write `<locale>.translation-report.md` (template below) and hand the
package to a SECOND reviewer — never the generator (org norm
`t1-foundation-review` applied to translations). The reviewer samples
values + glossary; ONLY the reviewer sets `reviewed: true` in the
manifest when the sample passes. Unreviewed packages stay
`reviewed: false` (= `community`) and that is a legitimate shipping
state.

### Step 6 — Record in the pack

Commit in the pack working copy by explicit path (catalog, glossary,
manifest, report) - never `git add -A`. Then `golmet pack update <repo>
--engine <id>` (or MCP `gm_pack_update` with confirm) to reapply the
overlay; the consuming workspace binds the locale via `golmet.yaml`
(`i18n.locale` + `i18n.source`). Record the binding via `golmet i18n
config` / MCP `gm_i18n_config` - the tool validates the catalog and
writes the section surgically (never hand-edit the yaml).

### Step 7 — Optional upstream PR

Only with explicit operator confirmation, and ONLY catalog + glossary +
manifest (never `overrides.yaml`). Lint green is a precondition. Without
confirmation the package stays local to the org pack — say so in the
report and move on.

### Step 8 — Report

Coverage (translated / total), findings caught and fixed, warnings left
advisory, review status (`community` → `reviewed`), commit SHA, overlay
state, pending items.

## Output template — translation report (`<locale>.translation-report.md`)

```markdown
# Locale <lc> — translation report (<YYYY-MM-DD>)

- **Scope**: new locale | maintenance (<N> keys re-translated, <M> stale)
- **Seed**: EN catalog at scaffold (source_hash <hash>)
- **Lint**: exit <code> — <E> errors fixed, <W> warnings advisory (listed)
- **Glossary**: <N> terms (<F> frozen)
- **Reviewer**: <identity> — sample of <n> keys + glossary → reviewed:
  true|false
- **Decisions**: <terminology choices, kept-untranslated kit vocabulary,
  doubts left open>
```

## Commit format

```
feat(i18n): locale <lc> translation (<N> keys)
```

## Edge cases

- **Scaffold refuses an existing locale** (exit 2) — legitimate guard:
  re-run only with the operator's explicit confirmation
  (`--force-confirm` overwrites catalog + manifest; glossary/overrides
  are preserved regardless).
- **Embedded locales are refused** — `en` is the canonical source and
  `pt-BR` is the embedded secondary (never in a pack): propose a pack
  locale that COMPLEMENTS them instead (per-key terminology overlay) —
  never a second canonical body.
- **Legacy-flat locale maintenance** — a `<locale>.yaml` without a
  manifest (published format) keeps loading: the lint covers it, and
  staleness is UNKNOWN (advisory). Migration to rich (rename + scaffold +
  re-attach glossary) happens only under explicit confirmation; never
  migrate silently.
- **Ambiguous no-leak warnings** — `o`/`a`/`as` are legit words in es/it:
  advisory only; "fixing" them corrupts correct translations.
- **Distant locales** (`de`, `ja`…) are outside the no-leak check by
  design (linguistic distance does not produce the failure mode) — never
  chase phantom leaks there.
- **ICU grammar errors** (missing `one`/`other`, unbalanced braces) are
  lint errors: fix the branch grammar, never drop the plural block.
- **Manifest locale ≠ filename** — lint error: align the manifest's
  `locale` field with the catalog file name.
- **Stale keys after a core catalog change** — `source_hash` divergence
  is advisory: re-translate the reported keys (maintenance path) and
  re-run the gate; `key_hashes` pinpoints them per key.
- **Multiple locales coexist** in one `i18n/cli/` dir — operate on ONE locale
  per run (`--locale` selects); never batch-commit across locales.
- **Loader refuses a pack locale without `source`** - a locale that only
  exists in a pack requires `i18n.source` in `golmet.yaml`; guide the
  operator to record it via `gm_i18n_config` / `golmet i18n config` (the
  tool validates the catalog before writing; the loader refuses to load
  the locale otherwise).
