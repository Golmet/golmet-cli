---
name: gm-glossary
description: >-
   Generates/updates the 3 glossaries (DEV technical, BUSINESS business, USER end user) with incremental merge — never deletes terms; conflicting definition goes to ask.
requires: [file, write, ask]
---


# gm-glossary — Glossaries (3 levels)

Generates 3 glossary files from the same input, each for a different
audience. Performs incremental merge with existing terms.

## References

- Workspace layout (`glossaries/` folder): METHODOLOGY §2

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout:

- **Workspace root:** PROJECT_CHARTER.md, REQUIREMENTS.md, DECISIONS.md, CHANGE_REQUESTS.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md
- **`delivery/`:** Features (`<group>/RN-NNN — <title> — Feature.md`), SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`meetings/`:** checkpoints

**Fallback rule (transition):** when **READING** an artifact, check the
new path first (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the workspace root (e.g. `DATA_MODEL.md`). When **WRITING/GENERATING**, always
use the new path. Workspaces not yet adopted remain readable
during the transition.

## Path resolution (FULL)

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the
new path first; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<Product>/REQUIREMENTS.md` (if it exists)
- `<Product>/glossaries/DEV_GLOSSARY.md` (if it exists, for merge; fallback: root)
- `<Product>/glossaries/BUSINESS_GLOSSARY.md` (if it exists, for merge; fallback: root)
- `<Product>/glossaries/USER_GLOSSARY.md` (if it exists, for merge; fallback: root)
- Meeting transcript or loose terms

## Generates (downstream)

- `<Product>/glossaries/DEV_GLOSSARY.md`
- `<Product>/glossaries/BUSINESS_GLOSSARY.md`
- `<Product>/glossaries/USER_GLOSSARY.md`

## Never edits

- `REQUIREMENTS.md`
- Any other requirements document
- `golmet.index.json` (sole writer is the kit)

## Capabilities

- `file` — read existing files and write the glossaries
- `ask` — for ambiguities (no native ask: ask in chat and STOP — never guess)

## Error mode

`continue` — on failure, log a warning and proceed. Glossaries are enrichment.

## Algorithm

1. Read `REQUIREMENTS.md` (if it exists) and the provided transcript/terms — extract the candidate terms.
2. Read the 3 existing glossaries in `glossaries/` (fallback: root) for the incremental merge.
3. For each new term, classify the audience (DEV/BUSINESS/USER) and apply the format and language rule of the corresponding glossary.
4. Apply the incremental merge rules: add only new terms; on a conflicting definition, use `ask`.
5. Write/update `DEV_GLOSSARY.md`, `BUSINESS_GLOSSARY.md` and `USER_GLOSSARY.md` in `glossaries/`.

## Commit format

```
docs: add/update glossary terms for <product>
```

## Incremental merge rules

1. Read the existing glossaries before generating
2. Add only **new** terms (not present in the existing ones)
3. **Never delete** or overwrite existing terms
4. If an existing term has a conflicting definition, use `ask` to ask

## 1. DEV_GLOSSARY.md — technical audience

**Per-term format:**
```markdown
## [Term Name]

**Definition:** [precise technical definition]
**DDD Classification:** [Aggregate Root, Value Object, Entity, Domain Event]
**Relations:** [related terms]
**Do not confuse with:** [similar terms]
```

**Language rule:** the title is the technical term (domain jargon, often in English — e.g. `## Backfill`). Do not translate the title for DEV; the translation/context goes in the definition.

## 2. BUSINESS_GLOSSARY.md — business audience

**Per-term format:**
```markdown
## [Term in the business language (acronym/expansion)]

[2-4 sentences, clear language, no technical jargon]
```

**Language rule:** glossary 100% in the business audience's language (default PT-BR). **Never use terms in a foreign language to the business** (neither in the title nor in parentheses). Parentheses only for acronyms or expansions in the local language. If the concept only exists in another language, translate the title and explain it in the definition.

## 3. USER_GLOSSARY.md — end-user audience

**Per-term format:**
```markdown
## What is [name]

[2-4 sentences, colloquial language]
```

**Language rule:** `[name]` in the end user's language, colloquial language. E.g. `## What is Initial Load`.

## Edge Cases

- **Existing term with a conflicting definition**: do not overwrite — use `ask` to decide between keeping, updating or recording both senses.
- **Term that only exists in another language**: in the DEV_GLOSSARY keep the original technical title; in BUSINESS and USER translate the title and explain it in the definition (never a foreign language in those two).
- **Same term serves multiple audiences**: generate the entry in all 3 glossaries, each in its audience's format and language — do not reuse the DEV text in BUSINESS.
- **Glossaries do not exist yet**: create the 3 files in `glossaries/` — the incremental merge takes effect on subsequent runs.
- **Term without a clear definition in the input**: ask via `ask` before writing — do not publish a generic definition. No native ask: ask in chat and STOP — never guess.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.

## Convergence with the minimum twin (FULL)

The minimum twin `gm-glossary` published in the kit covers the essential flow (the legacy
path fallback rule preserved inline). This FULL edition adds the
explicit path resolution section (module folder map) and
keeps ALL the minimum content with no removals.
