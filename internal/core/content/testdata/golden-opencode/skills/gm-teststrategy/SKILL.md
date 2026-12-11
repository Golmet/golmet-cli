---
name: gm-teststrategy
description: >-
   TEST_STRATEGY.md (levels, tools, test data, CI/CD) and DEFINITION_OF_DONE.md (checklist) from the acceptance criteria and the architecture.
requires: [file, write, ask]
---


# gm-teststrategy — Test Strategy

Generates `<Product>/quality/TEST_STRATEGY.md` and `<Product>/quality/DEFINITION_OF_DONE.md`
with the test strategy and the definition of done for the workspace.

## References

- Workspace layout (`quality/` folder): METHODOLOGY §2
- RNs (context source): METHODOLOGY §7.2

## Path resolution (FULL)

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, use always the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<Product>/specs/ACCEPTANCE_CRITERIA.md` (if present; fallback: root)
- `<Product>/specs/ARCHITECTURE.md` (if present, for the test stack; fallback: root)
- `<Product>/specs/SECURITY.md` (if present, for security requirements; fallback: root)
- `<Product>/specs/API_CONTRACTS.md` (if present, for API tests; fallback: root)
- `<Product>/specs/ERROR_CATALOG.md` (if present, for error test cases; fallback: root)
- `<Product>/REQUIREMENTS.md` (for context)
- Feature analyses with declared NFRs — glob `<Product>/analysis/RN-*/RN-* — Analise-Tecnica.md`, section `## NFRs` when present (IMP-016) — measurable targets per feature that the strategy catalog inherits

## Generates (downstream)

- `<Product>/quality/TEST_STRATEGY.md`
- `<Product>/quality/DEFINITION_OF_DONE.md`

## Never edits

- `ACCEPTANCE_CRITERIA.md`
- `ARCHITECTURE.md`
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read upstream documents and write TEST_STRATEGY.md, DEFINITION_OF_DONE.md
- `ask` — for strategy decisions (no native ask: ask in chat and STOP — never guess)

## Error mode

`skip` — full tier, low frequency, does not block.

## Algorithm

1. Read `specs/ACCEPTANCE_CRITERIA.md` (if present) to derive the required test levels
2. Read `specs/ARCHITECTURE.md` and `specs/SECURITY.md` (if present) for stack, tools and testable security requirements
3. Read `specs/API_CONTRACTS.md` and `specs/ERROR_CATALOG.md` (if present) for contract and error tests
4. Fill in the TEST_STRATEGY.md template (levels, tools, test data, CI/CD)
5. Derive the DEFINITION_OF_DONE.md checklist from the acceptance criteria and the strategy
6. Write both to `quality/`
7. Point to the natural next step: with the workspace spec set closed, the next layer is features — propose generating it with `gm-taskspec` (analysis `analysis/RN-NNN — <title>/` + feature `delivery/<group>/RN-NNN — <title> — Feature.md`) or confirm the order with the profile routing (if available).

## Commit format

```
docs: add test strategy and dod for <product>
```

## Template — TEST_STRATEGY.md

```markdown
# Test Strategy — [System Name]

> **Last updated:** DD/MM/YYYY

---

## 1. Test Levels

| Level | Owner | Tool | Expected coverage |
|---|---|---|---|
| Unit | Dev | | > 80% |
| Integration | Dev | | Critical flows |
| API (contract) | Dev | | All endpoints |
| E2E | QA | | Main flows |

## 2. Tools

| Purpose | Tool |
|---|---|

## 3. Test Data

| Source | Strategy |
|---|---|

## 4. CI/CD

| Pipeline | Trigger | Actions |
|---|---|---|

## 5. NFRs per feature (inherited from analyses — IMP-016)

| Feature | Category | Measurable requirement | Test level that covers it |
|---|---|---|---|
```

## Template — DEFINITION_OF_DONE.md

```markdown
# Definition of Done — [System Name]

> **Last updated:** DD/MM/YYYY

---

## Checklist (all must be true to consider it "done")

- [ ] Code reviewed by at least 1 peer
- [ ] Unit tests passing
- [ ] Integration tests passing
- [ ] Documentation updated (REQUIREMENTS, API_CONTRACTS, UI_SPEC)
- [ ] Acceptance criteria validated
- [ ] No critical security alerts
- [ ] CHANGELOG.md updated
- [ ] `golmet validate` green in the workspace (state consistent with the METHODOLOGY)
```

## Edge Cases

- **No ACCEPTANCE_CRITERIA.md** — derive the levels from the RNs in REQUIREMENTS.md and flag that the formal criteria do not exist yet.
- **API-only project (no UI)** — mark interface E2E as not applicable; keep unit, integration and API.
- **Stack not informed** — ask via `ask` before fixing the tools. No native ask: ask in chat and STOP — never guess.
- **Workspace with no CI/CD defined** — record the corresponding section as "to be defined" instead of inventing a pipeline.
- **No analyses with an NFRs section (pre-IMP-016 workspace or features without NFRs)** — section 5 marked as empty (`No NFR declared`) — never invent targets.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.

## Convergence with the minimum twin (FULL)

The minimum twin `gm-teststrategy` published in the kit covers the essential flow (the legacy
path fallback rule preserved inline). This FULL edition adds the
explicit path resolution section (module folder map) and
keeps ALL the minimum content with no removals.
