---
name: gm-migration
description: >-
   MIGRATION.md during the real data migration period: scope, field-by-field mapping, UP/DOWN scripts, schedule, post-migration validation and risks. Conditional on an explicit operator trigger.
requires: [file, write, ask]
---


# gm-migration — Migration Strategy

Generates `<module>/<project>/support/MIGRATION.md` with the data migration
strategy from the legacy system to the new one. Conditional — only executed
when there is a real data migration underway.

## References

- Conditional documents: `docs/CONSTITUTION.md §11`
- Primary data source: `docs/CONSTITUTION.md §6`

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

- `<module>/<project>/support/LEGACY_CONTEXT.md` (legacy tables, queries, data; fallback: root)
- `<module>/<project>/specs/DATA_MODEL.md` (new model; fallback: root)
- `<module>/<project>/specs/API_CONTRACTS.md` (if it exists; fallback: root)
- `<module>/<project>/REQUIREMENTS.md` (migration RNs, if any)

## Generates (downstream)

- `<module>/<project>/support/MIGRATION.md`

## Never edits

- `LEGACY_CONTEXT.md`
- `DATA_MODEL.md`

## Capabilities

- `file` (read LEGACY_CONTEXT.md, DATA_MODEL.md, REQUIREMENTS.md)
- `write` (write MIGRATION.md)
- `ask` (for migration strategy decisions — no native ask: ask in the chat and STOP)

## Error mode

`strict` — if the migration fails, the cutover cannot proceed.

## Algorithm

1. Read `support/LEGACY_CONTEXT.md` and `specs/DATA_MODEL.md` to map legacy tables → new tables
2. Define the migration scope: tables, estimated volume and strategy per table
3. Produce the field-by-field mapping with the required transformations
4. Write the UP (migration) and DOWN (rollback) scripts
5. Define the schedule, post-migration validations and risks
6. Write `support/MIGRATION.md`

## Commit format

```
docs: add migration plan for <project>
```

## Template — MIGRATION.md

```yaml
---
project: <NAME>
module: migration
audience: [technical]
status: draft
---
```

```markdown
# Migration Plan — [System Name]

> **Last updated:** DD/MM/YYYY
> **Status:** planning | in_progress | completed | reverted

---

## 1. Migration Scope

| Legacy table | New table | Estimated volume | Strategy |
|---|---|---|---|

## 2. Data Mapping

| Legacy field | New field | Transformation | Note |
|---|---|---|---|

## 3. Scripts

### 3.1 Migration (UP)

```sql
-- migration script
```

### 3.2 Rollback (DOWN)

```sql
-- rollback script
```

## 4. Schedule

| Step | Date | Owner |
|---|---|---|

## 5. Post-Migration Validation

| Check | Validation query | Expected result |
|---|---|---|

## 6. Risks

| Risk | Probability | Impact | Mitigation |
|---|---|---|---|
```

## Edge Cases

- **`support/LEGACY_CONTEXT.md` nonexistent** — run `gm-reverse` first; without the legacy inventory there is no reliable mapping.
- **Partial migration** — document only the agreed tables; list those out of scope.
- **Rollback executed** — update the status to `reverted` and record the reason and restore point.
- **High volume** — prefer batch migration (batches) and document the cutover criterion in the schedule.
- **No explicit user trigger** — do not execute; the skill is conditional on the real migration period.
