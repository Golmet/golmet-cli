---
name: gm-howto
description: >-
   Task-oriented documentation for support/end user (docs/howto/<feature>.md) when a feature is marked [done]. Error mode continue — post-launch documentation does not block.
requires: [file, write, ask]
---


# gm-howto — Usage Documentation

Generates `docs/howto/<feature>.md` with task-oriented documentation for
the support and end-user audiences. Run when a feature
is marked as `[done]`.

## References

- Front matter: `docs/CONSTITUTION.md §2`

## Path resolution

Module artifacts follow the subfolder structure:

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

- `<module>/<project>/REQUIREMENTS.md` (feature context)
- `<module>/<project>/specs/UI_SPEC.md` (if it exists, for screen flows; fallback: root)
- `<module>/<project>/specs/US<NNN>.md` (if it exists, for user language; fallback: root)

## Generates (downstream)

- `docs/howto/<feature>.md`

## Never edits

- No requirements or specification document

## Capabilities

- `file` (read context documents)
- `write` (write the howto)
- `ask` (confirm the documentation scope — no native ask: ask in chat and STOP)

## Error mode

`continue` — on failure, log a warning. Post-launch documentation is non-blocking.

## Algorithm

1. Confirm the feature marked `[done]` and the documentation scope via `ask`.
2. Read `REQUIREMENTS.md` (feature context) and, if they exist, `specs/UI_SPEC.md` and `specs/US<NNN>.md` (screen flows and user language).
3. Write `docs/howto/<feature>.md` with the template — objective, step by step, tips and common errors — in support/end-user language, non-technical.

## Commit format

```
docs: add howto for <feature>
```

## Template — HOWTO.md

```yaml
---
project: <NAME>
module: howto
audience: [support, end_user]
status: draft
---
```

```markdown
# How-to: [Task Title]

> **Feature:** [feature name]
> **Available since:** [version/date]

---

## Objective

[what this task solves for the user]

## Step by Step

1. [step]
2. [step]
3. [step]

## Tips

- [tip]

## Common Errors

| Problem | Cause | Solution |
|---|---|---|
```

## Edge Cases

- **Feature without UI_SPEC or US<NNN>.md**: derive the step by step from REQUIREMENTS.md only; if the screen flow is ambiguous, ask via `ask`.
- **Technical feature without a user interface** (e.g. integration endpoint): document the task from the perspective of whoever operates/integrates, keeping the [support, end_user] audience.
- **Howto already exists for the feature**: update the existing one instead of creating a duplicate — a single source per task.
- **Partial `[done]` feature** (with pending items): document only what is available and state the limitation in the Objective section.
