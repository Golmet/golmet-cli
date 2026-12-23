---
name: gm-traceability
description: >-
   Generates quality/TRACEABILITY.md — traceability matrix between RNs and downstream documents (DATA_MODEL, API_CONTRACTS, UI_SPEC). Updated after each technical translation skill runs. Consumes the deterministic pre-scan of the golmet validate kit when available; error mode skip (does not block the flow).
requires: [file, grep, write, glob]
degrades: [edit, webfetch]
---


# gm-traceability — Traceability

Generates `<module>/<project>/quality/TRACEABILITY.md` — the traceability matrix
that maps each RN-XXX to the downstream documents that implement it.

## References

- IDs RN-XXX, CR-XXX, DEC-XXX: `docs/CONSTITUTION.md §1`
- Primary data source: `docs/CONSTITUTION.md §6`

## Path resolution

Module artifacts follow the structure with subfolders:

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md — technical aggregates may also be **split by micro-context** (METHODOLOGY §7.7.1): `specs/data_model/` with `INDEX.md` + scopes (same for `api_contracts/`, `ui_spec/`)
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** feature/tasks files, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** the 3 glossaries (DEV, BUSINESS, USER) and variants
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the legacy path
at the module root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/REQUIREMENTS.md` (for the RN list)
- `<module>/<project>/specs/DATA_MODEL.md` (if present; fallback: module root) — if the aggregate is **split** (`specs/data_model/`), start from the `INDEX.md` and read only the scopes that cite RNs
- `<module>/<project>/specs/API_CONTRACTS.md` (if present; fallback: module root)
- `<module>/<project>/specs/ERROR_CATALOG.md` (if present; fallback: module root)
- `<module>/<project>/specs/UI_SPEC.md` (if present; fallback: module root)
- `<module>/<project>/specs/ARCHITECTURE.md` (if present; fallback: module root)
- `<module>/<project>/specs/SECURITY.md` (if present; fallback: module root)
- `<module>/<project>/support/CHANGE_REQUESTS.md` (if present, for implemented CRs; fallback: module root)
- `<module>/<project>/quality/TRACEABILITY.md` (if present, for incremental merge; fallback: module root)

## Generates (downstream)

- `<module>/<project>/quality/TRACEABILITY.md`

## Never edits

- No source document (it is a sink — it only consumes, never produces)

## Tools

- `file` (read all the project documents)
- `grep` (search for RN-XXX references in the documents)
- `write` (write TRACEABILITY.md)

## Error mode

`skip` — if it fails, logs a warning. Traceability does not block the flow.

## Commit format

```
docs: update traceability matrix for <project>
```

## Workflow

0. **Deterministic pre-scan (deterministic > agentic):** run `golmet validate <module-root> --json` (or the MCP `gm_validate`) and consume the findings — the grammar/staleness evidence (H/S rules) comes ready. The RN × downstream presence matrix of steps 2–3 remains yours: locate each RN in DATA_MODEL/API_CONTRACTS/UI_SPEC via `grep` (with range expansion). Judgment remains yours in the merge (step 6) and in narrating the gaps.
1. Read `REQUIREMENTS.md` — extract all the RN-XXX
2. Read each downstream document — identify which RNs each one implements; if the DATA_MODEL is **split by micro-context** (METHODOLOGY §7.7.1), the `<scope>.md` scope citing the RN is the mapping path
3. For each RN, mark whether it is covered in each document — with the split aggregate, record the **specific scope path** (e.g., `specs/data_model/agendamento.md`), not the whole aggregate: whoever implements the RN reads only the scope, not the whole file (finer matrix granularity)
4. Identify RNs without coverage (gap) — record them in the gaps section
5. Identify approved CRs and check whether they have already been reflected in the downstreams
6. Do an incremental merge with the existing TRACEABILITY.md (if any)
7. Write `quality/TRACEABILITY.md`
8. Point to the natural next step: with the module spec set closed, the next DAG layer is features — propose generating it with `gm-taskspec` (analysis `analysis/RN-NNN — <title>/` + `delivery/<group>/RN-NNN — <title> — Feature.md`) or confirm the order with the golmet kit (`next`).

## Template — TRACEABILITY.md

```yaml
---
project: <NAME>
module: traceability
audience: [technical]
status: draft
---
```

```markdown
# Traceability Matrix — [System Name]

> **Last updated:** DD/MM/YYYY

---

## 1. RN vs Downstreams Matrix

| RN | Description | DATA_MODEL | API_CONTRACTS | ERROR_CATALOG | UI_SPEC | Status |
|---|---|---|---|---|---|---|
| RN-001 | Example rule | ✅ | ✅ | ✅ | ❌ | partial |
| RN-002 | Another rule | ✅ | ✅ | ✅ | ✅ | complete |
| RN-003 | Pending | ❌ | ❌ | ❌ | ❌ | gap |

**Legend:**
- ✅ = covered, ❌ = gap, — = not applicable

**Split aggregate (METHODOLOGY §7.7.1):** in the split aggregate cell, record the specific scope path — e.g., `✅ data_model/agendamento.md` — instead of just `✅`; the matrix gains reading granularity (the RN points to the micro-context that implements it).

---

## 2. Detected Gaps

| RN | Missing downstream | Impact |
|---|---|---|
| RN-001 | UI_SPEC | Frontend has no specification |

---

## 3. Approved vs Implemented CRs

| CR | Affected RN | Approved on | Reflected in downstreams |
|---|---|---|---|
| CR-001 | RN-001 | 10/07/2026 | ✅ DATA_MODEL, ❌ API_CONTRACTS |
```

If there are no downstream documents, the matrix stays empty — this is expected for new projects.

## Edge Cases

- **No downstream documents** — an empty matrix is expected in a new project; record the fact, do not invent coverage.
- **RN without coverage (gap)** — record it with the missing downstream and impact; never mark ✅ without evidence in the document.
- **Incremental merge** — never remove existing rows from the matrix; only update status and add new RNs.
- **Implemented CR** — check the reflection in the downstreams and update the status per artifact.
- **Downstream document exists but does not mention the RN** — consider it a gap, even with the file present.
- **Split aggregate without INDEX** (`specs/data_model/` without `INDEX.md`) — invalid structure (error L7); record the gap and point to the gm-datamodel Split — do not guess the scope of each RN.
