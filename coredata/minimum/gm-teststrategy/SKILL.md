---
name: gm-teststrategy
description: Generates quality/TEST_STRATEGY.md and quality/DEFINITION_OF_DONE.md from the acceptance criteria and architecture — test levels, tools and the workspace definition of done.
requires: [file, ask]
degrades:
  ask: chat-stop
---
# gm-teststrategy — Test Strategy

Generates `<Product>/quality/TEST_STRATEGY.md` and `<Product>/quality/DEFINITION_OF_DONE.md`
with the test strategy and the definition of done for the workspace.

## References

- Workspace layout (`quality/` folder): METHODOLOGY §2
- RNs (context source): METHODOLOGY §7.2

## Reads (upstream)

- `<Product>/specs/ACCEPTANCE_CRITERIA.md` (if present; fallback: root)
- `<Product>/specs/ARCHITECTURE.md` (if present, for the test stack; fallback: root)
- `<Product>/specs/SECURITY.md` (if present, for security requirements; fallback: root)
- `<Product>/specs/API_CONTRACTS.md` (if present, for API tests; fallback: root)
- `<Product>/specs/ERROR_CATALOG.md` (if present, for error test cases; fallback: root)
- `<Product>/REQUIREMENTS.md` (for context)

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

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.
