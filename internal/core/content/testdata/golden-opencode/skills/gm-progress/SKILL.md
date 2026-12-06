---
name: gm-progress
description: >-
   Pipeline progress dashboard. Consolidates data from TRACEABILITY.md, PROPAGATION_STATUS.md, PEND-XXX and DAG artifacts into 5 blocks: requirements coverage, drift, client pendings, outcome and the current phase. Read-only — edits nothing. Use when the user asks for "dashboard de progresso", "status do projeto", "onde estamos" or "relatório para reunião".
requires: [file, glob, grep, shell]
---


# gm-progress — workflow Progress Dashboard

Consolidated view of project health. Answers "where are we" —
unlike `gm-next`, which answers "what to do now".

## References

- Document DAG: `CONSTITUTION.md §4`
- Pipeline phases: `CONSTITUTION.md §2`
- RN-XXX, PEND-XXX IDs: `CONSTITUTION.md §1`
- `gm-traceability` (TRACEABILITY.md): RN → artifacts coverage
- `gm-cr-propagation-guard` (PROPAGATION_STATUS.md): stale drift
- `gm-clarify` (meetings/ checkpoints): PENDs with attempts
- `gm-next`: next-action recommendation (complementary)

## Path resolution (IMP-011)

Module artifacts follow the subfolder structure (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`analysis/`:** `RN-NNN — <title>/` — folder per feature with 2 analyses (`RN-NNN — Analise-Funcional.md` + `RN-NNN — Analise-Tecnica.md` — IMP-092)
- **`delivery/<style-group>/`:** feature file `RN-NNN — <title> — Feature.md` per feature (IMP-093; legacy read fallbacks: `— Tasks.md` IMP-092, IMP-040 folder with 2 files, pre-IMP-040 flat, `RN-*.md` IMP-034, `TASKS*.md`)
- **`delivery/` (root):** TASKS.md, TASKS_*.md, TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the module root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
the new path always. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- `<module-root>/PROJECT_CHARTER.md` (project phase, legacy)
- `<module-root>/quality/TRACEABILITY.md` (RN → artifacts matrix, gaps; fallback: root)
- `<module-root>/quality/PROPAGATION_STATUS.md` (pending stale entries; fallback: root)
- `<module-root>/REQUIREMENTS.md` (open/resolved PEND-XXX)
- <module-root>/meetings/ (clarify checkpoints with scores)
- <module-root>/support/CHANGE_REQUESTS.md (Origin field of each CR — IMP-099)
- <module-root>/delivery/**/RN-NNN — <title> — Feature.md (entregue_em front matter — recursive glob, IMP-099)
- `<module-root>/CONSTITUTION.md`
- All DAG artifacts (for the current phase) — with IMP-011 fallback (subfolder first, root second)

## Generates (downstream)

- Text output in the session only, unless `--save` is used.
- If `--save`: writes `<module-root>/quality/PROGRESS_REPORT.md` with
  timestamp, allowing diffs between runs.

## Never edits

- No technical artifact. Read-only.

## Tools

- `glob` (discover modules, list existing artifacts)
- `read` (read TRACEABILITY.md, PROPAGATION_STATUS.md, REQUIREMENTS.md,
  meetings/ checkpoints)
- `grep` (count RNs, detect PEND-XXX, parse status in the matrix)
- `question` (if multiple modules, ask which one; confirm --save)
- `write` (only if `--save` is used, for PROGRESS_REPORT.md)

## Error mode

`warn` — if a data source does not exist (e.g., TRACEABILITY.md never
generated), the corresponding block shows "data not available" instead
of failing or showing zero without context.

## Algorithm

### Step 1 — Discover the module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No workflow project found. Run gm-charter."
- If 1 → use it.
- If multiple → `question` to ask which one. Without an answer, analyze
  all and show separate reports.

### Step 2 — Collect data per block

#### Block A — Requirements Coverage

Source: `TRACEABILITY.md` (if it exists).

1. Read the section "## 1. RN vs Downstreams Matrix".
2. Parse the markdown table. Each row has:
   `| RN-NNN | description | status_DM | status_API | status_UI | status_ERR | overall_status |`
   where status can be ✅, ❌, — or N/A.
3. Count for each RN:
   - If the `Status` column = `completo` → complete
   - If the `Status` column = `parcial` → partial
   - If the `Status` column = `gap` → gap
4. Read the section "## 4. Summary" (if it exists) to get the
   already-computed consolidated totals: total RNs, complete, partial, gaps,
   critical gaps, ERROR_CATALOG status.

**If TRACEABILITY.md does not exist:** Block A shows "data not available.
Run gm-traceability first."

**If TRACEABILITY.md exists but has no matrix (empty):** "No RN
mapped yet. Run gm-requirements to populate RNs."

**Block output:**
```
📋 Requirements Coverage
   Total RNs: 51
   ✅ Complete: 2 (RN-025, RN-035)
   🟡 Partial: 21
   ❌ Gaps:      26
   🔥 Critical gaps: RN-013/014/016, RN-020/021, RN-044, RN-046

   Incomplete RNs (show up to 10):
   - RN-005: gap in DATA_MODEL (overdue start)
   - RN-008: gap in DATA_MODEL (age restriction)
   ...
```

To list incomplete RNs, extract from the matrix which columns (DATA_MODEL,
API_CONTRACTS, UI_SPEC) are ❌ for each RN with status `parcial` or
`gap`. Limit the display to 10, with a "+ N more" note if it exceeds that.

#### Block B — Drift (CR Staleness)

Source: `PROPAGATION_STATUS.md` (if it exists).

1. Read the section "## Pending".
2. For each row of the table `| RN | CR | Stale Artifacts | Detected on |`:
   - Extract the list of stale artifacts (e.g., `DATA_MODEL, API_CONTRACTS`)
3. Group by affected artifact:
   ```
   DATA_MODEL: 2 entries (RN-020 via CR-002, RN-021 via CR-002)
   API_CONTRACTS: 1 entry (RN-020 via CR-002)
   UI_SPEC: 1 entry
   ```
4. Count the total of pending entries and unique affected artifacts.

**If PROPAGATION_STATUS.md does not exist:** "data not available. Run
gm-cr-propagation-guard to detect possible drifts."

**If it exists but is empty (nothing pending):** "No drift detected. All
artifacts are up to date with respect to approved CRs."

**Block output:**
```
🔄 Drift (Staleness)
   Total pending stale entries: 3
   Affected artifacts: 3

   DATA_MODEL:      2 stale (RN-020, RN-021 via CR-002, since 28/07/2026)
   API_CONTRACTS:   1 stale (RN-020 via CR-002, since 28/07/2026)
   UI_SPEC:         1 stale (RN-049 via CR-004, since 29/07/2026)
```

#### Block C — Client Pending Items

Sources: `REQUIREMENTS.md` §11, `meetings/*.md` checkpoints.

1. Read `REQUIREMENTS.md` §11 (section "## 11. Open Pendencies").
2. Extract every `**PEND-XXX**` that has neither `[resolved]` nor
   `[blocked]` (or legacy pt `[resolvido]`/`[bloqueado]`).
3. For each open PEND-XXX, extract:
   - ID (PEND-XXX)
   - Creation date: `(DD/MM/YYYY)` after the ID
   - Description: text after the `—`
4. To estimate clarify attempts, read the checkpoints in
   `meetings/*.md`. For each checkpoint, use `grep` for `PEND-XXX`.
   Count how many distinct checkpoints the PEND appears in.
   - If 0 checkpoints → attempts: 0 (never asked)
   - If 1 checkpoint → attempts: 1
   - If 2+ checkpoints → attempts: N
   - If checkpoints have an explicit `[Nª tentativa]`, use that value.
5. Compute the approximate age: current date − creation date.

**If REQUIREMENTS.md does not exist:** "No pending items — REQUIREMENTS.md
has not been generated yet."

**If §11 does not exist or is empty:** "No open PEND."

**Block output:**
```
⏳ Client Pending Items
   Total open PENDs: 11

   PEND-001 (22/04/2026 — 99 days) — naming contradiction... — attempts: 0
   PEND-002 (22/04/2026 — 99 days) — milestone not defined... — attempts: 0
   PEND-004 (22/04/2026 — 99 days) — self-registration... — attempts: 0
   PEND-005 (22/04/2026 — 99 days) — numeroCadastro... — attempts: 0
   PEND-006 (28/07/2026 — 2 days)  — 404 error... — attempts: 1
   ...

   → Resolve pending items before advancing to new translations.
   Run gm-clarify to address the oldest pending items.
```

#### Block D — Current Phase

Source: filesystem inspection (artifact existence).

For each phase, check which artifacts exist:

**Phase 0 — Intake (4 artifacts):**
| Artifact | Presence |
|----------|-----------|
| PROJECT_CHARTER.md | required |
| CONSTITUTION.md | |
| support/LEGACY_CONTEXT.md | only if `legado: true` |
| meetings/ (any checkpoint) | |

**Phase 1 — Requirements (3 artifacts):**
| Artifact | Presence |
|----------|-----------|
| REQUIREMENTS.md | |
| support/CHANGE_REQUESTS.md | |
| delivery/SCOPE_AGREEMENT.md | |

**Phase 2 — Translation (7 artifacts):**
| Artifact | File |
|----------|---------|
| DATA_MODEL | `specs/DATA_MODEL.md` |
| API_CONTRACTS | `specs/API_CONTRACTS.md` |
| UI_SPEC | `specs/UI_SPEC.md` |
| ARCHITECTURE | `specs/ARCHITECTURE.md` |
| GLOSSARY | `glossaries/*_GLOSSARY.md` or `glossaries/GLOSSARY.md` |
| ACCEPTANCE_CRITERIA | `specs/ACCEPTANCE_CRITERIA.md` |

**Phase 3 — Quality (5 artifacts):**
| Artifact | File |
|----------|---------|
| TEST_STRATEGY | `quality/TEST_STRATEGY.md` |
| TRACEABILITY | `quality/TRACEABILITY.md` |
| VALIDATION_REPORT | `quality/VALIDATION_REPORT.md` |
| HOWTO guides | `docs/howto/*.md` |
| Features (analysis + delivery) | `analysis/RN-NNN — <title>/` + `delivery/<group>/RN-NNN — <title> — Feature.md` |

> **Fallback (IMP-011 transition):** for each artifact, check first
> the subfolder path; if it does not exist, the legacy path at the root.

**Predominant phase determination:**

Use the most advanced phase with at least 1 artifact present:
- No artifacts (only PROJECT_CHARTER.md) → "Intake (0/4)"
- Only Phase 0 → "Intake (N/4)"
- Phase 0 + 1 → "Requirements (N/3)"
- Phase 0 + 1 + some T1-T7 → "Translation (N/7)"
- Phase 0 + 1 + 2 + some Quality → "Quality (N/5)"

For each phase, show ✓ for existing artifacts, ❌ for missing ones,
— for not applicable (e.g., LEGACY_CONTEXT if `legado: false`).

**Block output:**
```
📊 Current Phase: Quality (4/4)
   Phase 0 — Intake:      4/4 complete
     ✓ PROJECT_CHARTER.md
     ✓ CONSTITUTION.md
     ✓ LEGACY_CONTEXT.md
     ✓ meetings/ (checkpoints)

   Phase 1 — Requirements: 3/3 complete
     ✓ REQUIREMENTS.md
     ✓ CHANGE_REQUESTS.md
     ✓ SCOPE_AGREEMENT.md

   Phase 2 — Translation:  7/7 complete
     ✓ DATA_MODEL.md  ✓ UI_SPEC.md  ✓ GLOSSARY
     ✓ API_CONTRACTS  ✓ ACCEPTANCE_CRITERIA
     — ARCHITECTURE.md (not applicable)

   Phase 3 — Quality:     4/5
     ✓ TEST_STRATEGY.md
     ✓ TRACEABILITY.md
     ❌ VALIDATION_REPORT.md (run gm-validate)
     ✓ docs/howto/
     ✓ Features (analysis/ + delivery/)

   → Use gm-next to see the recommended next action.
```

#### Block E — Outcome (IMP-099)

Sources: `REQUIREMENTS.md` §11, `support/CHANGE_REQUESTS.md` (the `Origin` field),
the `entregue_em` front matter of the feature files `delivery/**/RN-NNN — <title> — Feature.md` (recursive glob).

1. **Open vs. resolved PENDs** — grouped by feature/anchor RN:
   total open, total resolved (`[resolved]` or legacy pt `[resolvido]`, promoted to RN or
   turned into CR/decision) and resolution rate = resolved / (open + resolved).
2. **CRs by origin** (IMP-099) — the `**Origin:**` field (legacy pt `**Origem:**`) of each CR:
   `requisito-mal-capturado | evolucao | bug | decisao-cliente`. The fraction
   `requisito-mal-capturado` is the proxy for requirements rework.
3. **Post-delivery drift-check** — features with `entregue_em` older than
   14 days and no registered drift-check (PROPAGATION_STATUS.md without
   a recent entry for the anchor RN).

**Invariant (IMP-099):** missing data → declared `N/A (no data)` line
— never an estimated number, never a faked zero. A CR without the `Origin` field
is counted as `N/A (no data)` — never invent an origin.

**Block output:**
```
🎯 Outcome
   PENDs: 11 open / 4 resolved (resolution rate: 27%)
     by feature: RN-010 (2 open), RN-021 (1 resolved), ...
   CRs by origin: 2 requisito-mal-capturado / 3 evolucao / 0 bug / 1 decisao-cliente
     → requirements rework: 2/6 (33%)
   Features delivered >14 days ago without drift-check: 1
     - RN-012 — Blocks screen (delivered 01/09/2026)
```

### Step 3 — Assemble the dashboard

Combine the 5 blocks in the order A → B → C → D → E (E = Outcome, IMP-099).

**Header:** `═══ gm-progress — <module-name> ═══  <timestamp>`

**Footer (if --save):** `Report saved at <module-root>/PROGRESS_REPORT.md`

### Step 4 — Optional persistence (--save)

If the user requests `--save`:

1. Write the full report to `<module-root>/quality/PROGRESS_REPORT.md`.
2. Use the template below, with an ISO 8601 timestamp in the front matter.
3. The file can be versioned in Git to allow diffs between
   runs (e.g., comparing coverage across weeks).

## Commit format

By default it generates no commit (read-only). If `--save` is used:

```
docs: save progress report for <module>
```

## Edge Cases

### Project with no artifacts (pre-intake)

```
═══ gm-progress — <name> ═══

📋 Requirements Coverage: N/A — project in the Intake phase.
   No RN raised yet. Next step: gm-charter.

🔄 Drift: N/A — no technical artifacts to check for drift.

⏳ Client Pending Items: None — REQUIREMENTS.md not generated.

📊 Current Phase: Intake (1/4)
   ✓ PROJECT_CHARTER.md
   ❌ CONSTITUTION.md
   ❌ LEGACY_CONTEXT.md (legado: true)
   ❌ meetings/

   → Use gm-next to see the next step.
```

### TRACEABILITY.md does not exist

Block A shows: "data not available. Run gm-traceability first."
Without inventing coverage percentages.

### PROPAGATION_STATUS.md does not exist

Block B shows: "data not available. Run gm-cr-propagation-guard
to check drifts."

### Mature project without pending items

Block B: "No drift detected."
Block C: "No open PEND."
Block D: most advanced phase with green indicators.

Never invent artificial improvement recommendations just to
fill space. If everything is ready, the dashboard reflects that.

### Multiple modules

If the user does not choose a specific module, analyze all and show
sequential reports separated by `---`.

### Artifact expected but missing in the DAG

For ARCHITECTURE.md or GLOSSARY: if missing, mark as ❌ in the
Translation phase, unless the module has a documented justification
(e.g., "no UI" to skip UI_SPEC). In that case, use — (not applicable).

## Template — PROGRESS_REPORT.md (for --save)

```yaml
---
project: <NOME>
module: progress-report
audience: [tecnica]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
---
```

```markdown
# workflow Progress Report — <module-name>

> **Generated at:** DD/MM/YYYY HH:MM

---

## 📋 Requirements Coverage

**Total RNs:** 51
| Status | Count | RNs |
|--------|----------|-----|
| ✅ Complete | 2 | RN-025, RN-035 |
| 🟡 Partial | 21 | ... |
| ❌ Gaps | 26 | ... |

**Critical gaps:** RN-013/014/016, RN-020/021, RN-044, RN-046

---

## 🔄 Drift (Staleness)

| Artifact | Stale Entries | CRs |
|----------|---------------|-----|
| DATA_MODEL | 2 | CR-002 |
| API_CONTRACTS | 1 | CR-002 |

---

## ⏳ Client Pending Items

| PEND | Created | Age | Attempts | Description |
|------|-----------|-------|------------|-----------|
| PEND-001 | 22/04/2026 | 99d | 0 | naming contradiction... |
| PEND-002 | 22/04/2026 | 99d | 0 | milestone not defined... |

---

## 📊 Current Phase: Quality (4/4)

### Phase 0 — Intake (4/4)
- [x] PROJECT_CHARTER.md
- [x] CONSTITUTION.md
- [x] LEGACY_CONTEXT.md
- [x] meetings/

### Phase 1 — Requirements (3/3)
- [x] REQUIREMENTS.md (51 RNs, 11 PENDs)
- [x] CHANGE_REQUESTS.md
- [x] SCOPE_AGREEMENT.md

### Phase 2 — Translation (6/7)
- [x] DATA_MODEL.md
- [x] API_CONTRACTS.md
- [x] UI_SPEC.md
- [ ] ARCHITECTURE.md
- [x] GLOSSARY (DEV, BUSINESS, USER)

- [x] ACCEPTANCE_CRITERIA.md

### Phase 3 — Quality (3/5)
- [x] TEST_STRATEGY.md
- [x] TRACEABILITY.md
- [ ] VALIDATION_REPORT.md
- [x] docs/howto/
- [ ] Features (analysis/ + delivery/)

---

## 🎯 Outcome (IMP-099)

| Metric | Value |
|----------|-------|
| Open / resolved PENDs (rate) | 11 / 4 (27%) |
| CRs by origin (rmc/evo/bug/dec) | 2/3/0/1 |
| Requirements rework (rmc fraction) | 33% |
| Features >14d without drift-check | 1 (RN-012) |
| Metric without data | N/A (no data) |
```

## Workflow

1. Discover module(s) (Step 1).
2. For the selected module, collect data from the 5 blocks (Step 2):
   A. Requirements Coverage → TRACEABILITY.md
   B. Drift → PROPAGATION_STATUS.md
   C. Client Pending Items → REQUIREMENTS.md + meetings/
   D. Current Phase → filesystem inspection`n   E. Outcome (IMP-099) → CHANGE_REQUESTS.md + delivery Feature.md (`entregue_em`) + REQUIREMENTS.md
3. Assemble the dashboard (Step 3).
4. If `--save`, persist as quality/PROGRESS_REPORT.md (Step 4).
5. Show the report to the user.

## Differentiation from gm-next

| Aspect | gm-progress | gm-next |
|---------|-------------|----------|
| Question | "Where are we?" | "What to do now?" |
| Output | 4 blocks of KPIs | 3-5 prioritized actions |
| Sources | TRACEABILITY, PROPAGATION, PENDs, DAG | same inspection + PROPAGATION |
| Recommendation | ❌ Never recommends an action | ✅ Recommends the next skill |
| Persistence | Optional via --save | Never persists |
| Typical use | Status meeting, weekly diff | Start of a work session |

### Block E without data (IMP-099)

If `CHANGE_REQUESTS.md` does not exist, no CR has the `Origin` field or
no Feature.md has `entregue_em` in the front matter, Block E shows
`N/A (no data)` on the corresponding line — never an estimated number, never
a faked zero. CR without the origin field = N/A (never invent an origin).

## Deterministic complement — MCP `gm_status`

This skill is the **usage contract** of the deterministic MCP tool `gm_status`
(served by `golmet mcp`): the tool covers the structural dashboard
(RNs, PENDs, CRs, features, specs and state, read-only); this skill
guides the agent in the contextual reading of progress and complements the
cases that require cross-referencing meeting reports and drift. Prefer the
tool for the quick dashboard; use this skill for the status narrative.
