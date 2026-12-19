---
name: gm-cr-propagation-guard
description: >-
   Detects stale technical artifacts after Change Request approval or implementation. Scans CHANGE_REQUESTS.md, identifies affected RNs, checks presence in the downstreams and persists state in PROPAGATION_STATUS.md. Non-blocking — flags only. Use when the user asks for "propagação de CR", "verificar artefatos stale", "detectar staleness" or "atualizar PROPAGATION_STATUS".
requires: [file, glob, grep, shell]
---


# gm-cr-propagation-guard — CR Propagation Guard

Monitors whether the technical artifacts derived from `REQUIREMENTS.md` are
up to date after changes recorded in `CHANGE_REQUESTS.md`.

## References

- `CONSTITUTION.md §4` (document DAG)
- `CONSTITUTION.md §5` (Life Cycle)
- `CONSTITUTION.md §8` (Decision Flow — approved CR → skill re-run)
- RN-XXX IDs: `CONSTITUTION.md §1`

## Path resolution (IMP-011)

Module artifacts follow the subfolder structure (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the
new path first (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the module root (e.g. `DATA_MODEL.md`). When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
via `gm-restructure` remain readable during the transition.

## Reads (upstream)

- `<module-root>/support/CHANGE_REQUESTS.md` (CRs with status, RNs, dates; fallback: root)
- `<module-root>/quality/PROPAGATION_STATUS.md` (if it exists, for merge incremental; fallback: root)
- `<module-root>/specs/DATA_MODEL.md` (fallback: root)
- `<module-root>/specs/API_CONTRACTS.md` (fallback: root)
- `<module-root>/specs/UI_SPEC.md` (fallback: root)
- `<module-root>/specs/ARCHITECTURE.md` (fallback: root)
- `<module-root>/glossaries/DEV_GLOSSARY.md`, `<module-root>/glossaries/BUSINESS_GLOSSARY.md`, `<module-root>/glossaries/USER_GLOSSARY.md` (or `<module-root>/glossaries/GLOSSARY.md` if it exists as a single file; fallback: root)
- `<module-root>/specs/ACCEPTANCE_CRITERIA.md` (fallback: root)

## Generates (downstream)

- `<module-root>/quality/PROPAGATION_STATUS.md` (creates or updates)

## Never edits

- `CHANGE_REQUESTS.md` (read-only)
- No technical artifact (only flags staleness, never modifies)

## Tools

- `read` (read CHANGE_REQUESTS.md, PROPAGATION_STATUS.md, technical artifacts)
- `write` (write/update PROPAGATION_STATUS.md)
- `grep` (search RN-XXX inside the artifacts)
- `glob` (discover modules, glossary files)
- `bash` (git log for file timestamps)
- `question` (ask which module to scan, if ambiguous)

## Error mode

`warn` — if the guard finds problems, it reports but does not block.
No pipeline skill fails because of detected staleness.

## Commit format

```
docs: guard - update PROPAGATION_STATUS.md for <module>
```

## Detection Algorithm

### Step 0 — Deterministic evidence (R4)

Run the deterministic validator on the module and consume its findings as
input (the retired gm-scan.mjs prop mode was absorbed by the kit core —
`internal/core/scan`):

```
golmet validate <module-root> --json    # CLI
gm_validate {workspace: <module-root>}  # MCP tool
```

- `S1` findings (CR implemented with a stale Spec) = the
  overdue-propagation candidates ready for Steps 3–5 and the Step 8 merge.
- `S6` finding (PROPAGATION_STATUS.md carries pending entries) = the
  registered pendings — seed the Step 8 merge with them.
- The CR × PROPAGATION_STATUS intersection (Steps 2–4) and the
  per-artifact staleness judgment (Step 5 — "was the change reflected in
  the text?") remain agentic: ID presence ≠ reflection. Read the files
  directly — the engine reports the registered state, not the reflection.

### Step 1 — Discover module

If the module path was not provided, use `glob` to find
directories containing `CHANGE_REQUESTS.md` (or `support/CHANGE_REQUESTS.md`
in the IMP-011 layout). If there are multiple, use `question` to ask the
user which one to scan. If there is exactly one, use it automatically.

A **module** is a directory containing `CHANGE_REQUESTS.md` (root or
`support/`) and `REQUIREMENTS.md`.

### Step 2 — Read current state

Read `<module-root>/quality/PROPAGATION_STATUS.md` if it exists (fallback:
module root). This provides the previous state (pending and
resolved entries) for merge incremental.

If it does not exist, start from scratch.

### Step 3 — Read CHANGE_REQUESTS.md

Parse each CR-XXX entry in the file. For each CR, extract:

| Field | Source | Example |
|-------|-------|---------|
| CR ID | `## CR-NNN:` | `CR-002` |
| Status | `**Status:**` | `approved` |
| Affected RNs | `**RN afetada:**` | `RN-020, RN-021, RN-025` |
| Approval date | `**Aprovação:**` | `Operator workflow, <date>` |
| Creation date | `**Data:**` | `28/07/2026` |
| Declared downstreams | `**Downstreams afetados:**` | `DATA_MODEL, API_CONTRACTS` |

(Source patterns `**Status:**`, `**RN afetada:**`, `**Aprovação:**`, `**Data:**`,
`**Downstreams afetados:**` are kept verbatim — legacy-reader patterns against existing PT-BR CHANGE_REQUESTS.md entries.)

**Format of the `**RN afetada:**` field:** it may contain:
- One or more RNs separated by comma: `RN-020, RN-021, RN-025`
- `N/A` or descriptive text without RNs: `N/A (mudança técnica, não de negócio)`
  (kept verbatim — legacy-reader pattern against existing CRs)
- RNs in free form inside the text

Extract only the IDs matching the pattern `RN-\d{3}`. Ignore entries
without any RN ID.

### Step 4 — Filter relevant CRs

Consider only CRs with status **`approved`** or **`implemented`**.

- CRs with status `draft`, `pending`, `rejected`, `cancelled`:
  - If there are pending entries for this CR in the current PROPAGATION_STATUS.md,
    **remove them** (the CR is no longer active).
  - If there are resolved entries for this CR, keep them in the history.

### Step 5 — For each affected RN, scan artifacts

For each relevant CR and each RN listed in the CR:

1. For each technical artifact in the list below:
   - If the file **does not exist** → silently ignore
   - If the file **exists**:
     a. Use `grep` with regex `RN-\d{3}` (or specifically `RN-XXX`
        for the current RN) to check whether the RN appears in the file.
     b. If the RN **does not appear** in the artifact → classify as
        `"nao_traduzido"` (internal enum kept verbatim — not staleness: the RN was never
        propagated to this artifact). Do not include it in any section.
     c. If the RN **appears** in the artifact → check staleness:
        - Use `bash` with `git log -1 --format=%ci -- <artifact-path>`
          to get the date of the last commit that modified the artifact.
        - Compare with the CR approval date.
        - If the artifact was modified **after** CR approval →
          classify as `"resolved"`.
        - If the artifact was modified **before** or **on the same date** as
          CR approval → classify as `"stale"`.
        - If the file has no commits (never versioned) → use
          `(Get-Item <path>).LastWriteTime.ToString('yyyy-MM-dd')`
          from the filesystem as fallback.

**Artifacts to scan (6 types):**

| # | Artifact name | File(s) — IMP-011 (fallback: root) |
|---|-----------------|------------|
| 1 | DATA_MODEL | `specs/DATA_MODEL.md` |
| 2 | API_CONTRACTS | `specs/API_CONTRACTS.md` |
| 3 | UI_SPEC | `specs/UI_SPEC.md` |
| 4 | ARCHITECTURE | `specs/ARCHITECTURE.md` |
| 5 | GLOSSARY | `glossaries/DEV_GLOSSARY.md`, `glossaries/BUSINESS_GLOSSARY.md`, `glossaries/USER_GLOSSARY.md`, or `glossaries/GLOSSARY.md` (single) |
| 6 | ACCEPTANCE_CRITERIA | `specs/ACCEPTANCE_CRITERIA.md` |

For GLOSSARY: use `glob` to find which files exist. Scan
all that exist, but in the staleness table the artifact name is
simply "GLOSSARY" (regardless of which variant).

### Step 6 — Determine staleness per CR

The reference date for staleness is:

- For CR `approved`: use the most recent date between `**Aprovação:**`
  and `**Data:**` (prioritize approval).
- For CR `implemented`: use the approval date (since the CR had to be
  approved before implementation). The guard re-evaluates the current
  state at this moment to detect whether the implementation actually updated the
  artifacts.

**Date comparison:** both dates (CR and artifact) are converted
to `YYYY-MM-DD` for comparison. If the artifact was modified on a later
date (`artifact_date > cr_date`) → resolved. Otherwise → stale.

### Step 7 — Assemble the data structure

For each relevant (CR, RN) pair, assemble:

```json
{
  "cr": "CR-002",
  "rn": "RN-020",
  "status": "approved",
  "approvalDate": "2026-07-28",
  "staleArtifacts": ["DATA_MODEL", "API_CONTRACTS"],
  "resolvedArtifacts": [
    {"artifact": "UI_SPEC", "resolvedDate": "2026-07-29"}
  ]
}
```

Where:
- `staleArtifacts` = artifacts classified as `"stale"` in step 5c
- `resolvedArtifacts` = artifacts classified as `"resolved"` in
  step 5c, which were stale in the previous run

### Step 8 — Merge with previous state

Read the current `PROPAGATION_STATUS.md` (if it exists):

1. **Existing pending entries** that are still relevant (CR still
   approved/implemented) and whose artifacts are still stale →
   keep with the original detection date (do not overwrite).

2. **Existing pending entries** whose CR changed status to
   rejected/cancelled → remove from the Pendentes (Pending) section.

3. **Artifacts that were stale and are now resolved** → move to
   the Resolvidos (Resolved) section with the resolution date (today's date).

4. **Artifacts that were resolved and remain resolved** → keep
   in the Resolvidos (Resolved) section (do not move back).

5. **New entries** (CR+RN pairs that did not exist before) → add to
   the Pendentes (Pending) section with today's date as detection.

(Section headers: legacy artifacts use the PT headers `## Pendentes`/`## Resolvidos`;
new artifacts may use the EN headers `## Pending`/`## Resolved` — recognize both.)

### Step 9 — Write PROPAGATION_STATUS.md

Use the template below. The Pending section has **one row per (CR, RN)**
with the list of stale artifacts. The Resolved section has **one row per
(CR, RN, artifact)** with the detection and resolution dates.

## Edge Cases

### New RN, never translated

If an approved CR references an RN that does not appear in **any**
technical artifact, this is NOT staleness — it is "translate for the
first time", outside the guard's scope. The RN does not generate an entry in PROPAGATION_STATUS.md.

### CR reverted/cancelled after approved

If a CR changes from `approved` to `rejected` or `cancelled`, remove
all pending entries associated with this CR from the Pending section.
Resolved entries for this CR remain as history.

### Artifact does not exist

If the artifact file does not exist on the filesystem, silently ignore it.
Do not raise an error or add a table entry.

### RN removed from artifact during regeneration

If an RN existed in an artifact and was removed (because the requirement
was discontinued), and the artifact was modified after CR approval,
consider it resolved (not residual stale). The criterion is: if the
artifact was modified after the CR date, it is up to date — it
does not matter whether the RN was added, removed or changed.

### Multiple CRs affecting the same artifact

If CR-002 (RN-020) and CR-004 (RN-049) both make UI_SPEC.md stale,
each generates its own row in the Pending table:
- `RN-020 | CR-002 | UI_SPEC | 28/07/2026`
- `RN-049 | CR-004 | UI_SPEC | 29/07/2026`

They are NOT collapsed into a single row.

### CR without RN (technical change)

If `**RN afetada:**` contains `N/A` or no `RN-\d{3}`, ignore this CR
completely. Purely technical changes do not trigger the guard.

### No git access

If `git log` fails (e.g. repository not initialized), use
`(Get-Item).LastWriteTime` from PowerShell as the timestamp fallback.

## Workflow

1. Discover or receive the module path to scan.
2. Read the current `PROPAGATION_STATUS.md` (if it exists).
3. Read `CHANGE_REQUESTS.md`.
4. For each extracted CR, apply Steps 4-6 of the algorithm.
5. Assemble the data structure per (CR, RN).
6. Merge with the previous state (Step 8).
7. Write the updated `quality/PROPAGATION_STATUS.md`.
8. Display a summary of what was detected:
   - How many active CRs (approved/implemented) were found
   - How many affected RNs
   - How many stale artifacts detected
   - How many artifacts resolved since the last run

## Template — PROPAGATION_STATUS.md

Dual-pattern: the PT form matches existing artifacts (merge incremental reads them);
the EN form is used for fresh writes. The merge logic recognizes both header sets
(`## Pendentes`/`## Pending`, `## Resolvidos`/`## Resolved`).

```yaml
---
project: <NAME>
module: propagation-guard
audience: [tecnica]
status: draft
---
```

PT form (existing artifacts — kept verbatim):

```markdown
# Propagation Status

> **Última verificação:** DD/MM/AAAA HH:MM
> **Módulo:** <module-name>

## Pendentes

| RN | CR | Artefatos Stale | Detectado em |
|---|---|---|---|
| RN-020 | CR-002 | DATA_MODEL, API_CONTRACTS | 28/07/2026 |
| RN-021 | CR-002 | ARCHITECTURE | 28/07/2026 |

## Resolvidos

| RN | CR | Artefato | Detectado em | Resolvido em |
|---|---|---|---|---|
| RN-020 | CR-002 | UI_SPEC | 28/07/2026 | 29/07/2026 |
| RN-002 | CR-003 | UI_SPEC | 28/07/2026 | 28/07/2026 |

### Legenda

| Coluna | Descrição |
|--------|-----------|
| Pendentes — RN | RN afetada pelo CR, presente no artefato mas não atualizada |
| Pendentes — CR | Change Request que aprovou/implementou a mudança |
| Pendentes — Artefatos Stale | Artefatos que contêm a RN mas não foram atualizados desde a aprovação |
| Resolvidos — Artefato | Artefato que estava stale e foi regenerado |
```

EN form (fresh writes):

```markdown
# Propagation Status

> **Last check:** DD/MM/YYYY HH:MM
> **Module:** <module-name>

## Pending

| RN | CR | Stale Artifacts | Detected on |
|---|---|---|---|
| RN-020 | CR-002 | DATA_MODEL, API_CONTRACTS | 28/07/2026 |
| RN-021 | CR-002 | ARCHITECTURE | 28/07/2026 |

## Resolved

| RN | CR | Artifact | Detected on | Resolved on |
|---|---|---|---|---|
| RN-020 | CR-002 | UI_SPEC | 28/07/2026 | 29/07/2026 |
| RN-002 | CR-003 | UI_SPEC | 28/07/2026 | 28/07/2026 |

### Legend

| Column | Description |
|--------|-----------|
| Pending — RN | RN affected by the CR, present in the artifact but not updated |
| Pending — CR | Change Request that approved/implemented the change |
| Pending — Stale Artifacts | Artifacts that contain the RN but were not updated since approval |
| Resolved — Artifact | Artifact that was stale and was regenerated |
```

## Example of use via question

If the module is not identified automatically:

```
Found multiple modules with CHANGE_REQUESTS.md:
1. vaccination/ (CR-001 to CR-004 active)
2. blocks/ (no active CRs)

Which module should I scan?
```

If the answer is `vaccination/`, proceed with it. If there is no answer,
scan all of them.

## Addendum — MCP `gm_validate`

The MCP tool `gm_validate` (served by the `golmet mcp`) covers the structural
reflection of CRs in the workspace (approved CR without reflection in the DAG, broken
ID); this guard complements it with the scan of stale technical
artifacts and the persistence of PROPAGATION_STATUS.md — the
deterministic structural part belongs to the tool; the guided scan and the
re-run plan for phase skills belong to this guard.
