---
name: gm-known-error
description: >-
   Records real support incidents in KNOWN_ERRORS.md — reactive, NEVER proactive. Each entry documents symptom, cause, workaround and status. An error already covered by contract is referenced, not duplicated.
requires: [file, write, ask]
---


# gm-known-error — Known Errors

Records real support incidents in `<module>/<project>/support/KNOWN_ERRORS.md`.
Reactive — never proactive. Only executed when there is a real incident.

## References

- ERROR_CATALOG vs KNOWN_ERRORS boundary: `docs/CONSTITUTION.md §7`

## Path resolution

Module artifacts follow the structure with subfolders:

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the new
path first; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/support/KNOWN_ERRORS.md` (if it exists, for merging; fallback: root)
- `<module>/<project>/specs/ERROR_CATALOG.md` (if it exists, to avoid duplication; fallback: root)

## Generates (downstream)

- `<module>/<project>/support/KNOWN_ERRORS.md`

## Never edits

- `ERROR_CATALOG.md`

## Capabilities

- `file` (read existing KNOWN_ERRORS.md, ERROR_CATALOG.md)
- `write` (write/update KNOWN_ERRORS.md)
- `ask` (collect incident details — no native ask: ask in the chat and STOP)

## Error mode

`continue` — if it fails, logs a warning. Does not block support.

## Algorithm

1. Collect the incident details from the user via `ask` (symptom, date, context, who reported it)
2. Check whether the error already exists in `specs/ERROR_CATALOG.md` — if so, reference it instead of duplicating
3. Read the existing `support/KNOWN_ERRORS.md` and determine the next sequential `KE-XXX` ID
4. Draft the entry with symptom, cause, workaround and status (template)
5. Merge incrementally into KNOWN_ERRORS.md — never remove or renumber existing entries

## Commit format

```
docs: add known error for <symptom>
```

## Rules

1. NEVER generate entries proactively — only when there is a real incident
2. If the error already exists in ERROR_CATALOG.md, reference it instead of duplicating
3. Merge incrementally with the existing KNOWN_ERRORS.md
4. Include a workaround whenever possible

## Template — KNOWN_ERRORS.md

```yaml
---
project: <NAME>
audience: [support, end_user]
status: draft
---
```

```markdown
# Known Errors

> Real support incidents. API errors covered by contract go in
> ERROR_CATALOG.md (see CONSTITUTION.md §7).

---

## [KE-XXX] — [Short symptom]

**Incident date:** DD/MM/YYYY
**Status:** open | in_progress | resolved | workaround

**Symptom:**
[description of what the user reported]

**Cause:**
[root cause, if known]

**Workaround:**
[step-by-step to work around until definitive resolution]

**Definitive resolution:**
[if resolved, how it was fixed]
```

## Edge Cases

- **Error already cataloged in ERROR_CATALOG.md** — do not duplicate it; create a KE only if it is a real incident distinct from the contract-covered error.
- **Incident with unknown cause** — record it with cause "under investigation" and status `open`; workaround optional.
- **Incident already resolved** — status `resolved` with "Definitive resolution" filled in; record it anyway (support history).
- **KNOWN_ERRORS.md nonexistent** — create the file with the template front matter and header before the first entry.
