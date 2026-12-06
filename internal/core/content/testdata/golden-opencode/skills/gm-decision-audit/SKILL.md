---
name: gm-decision-audit
description: >-
   Validates the semantic integrity of DECISIONS.md: checks whether new decisions contradict earlier ones, whether IDs are sequential, whether referenced RNs/PENDs exist, and whether there are orphan decisions. Complements gm-validate (which validates the structural integrity of the DAG) with a focus on decision conflicts. Use when the user asks for "auditar decisões", "verificar conflitos de decisões", "decision audit" or "validar DECISIONS.md". Legacy `DEC-XXX` entries are recognized as immutable (they do not fail the audit).
requires: [file, glob, grep, shell]
---


# gm-decision-audit — Decision Audit

Validates the semantic and structural integrity of `<module>/<project>/DECISIONS.md`.
Unlike `gm-validate` (which validates the RN → downstream DAG), this skill
focuses exclusively on **decision conflicts, inconsistencies and integrity**.

**Differentiation:**

| Skill | Scope |
|-------|--------|
| `gm-validate` | Integrity of the entire DAG (RNs → downstreams, broken IDs, stale CRs) |
| `gm-decision-log` | Creation of new decisions (incremental merge) |
| `gm-decision-audit` | Semantic integrity of DECISIONS.md (conflicts, sequence, references) |

## References

- ADR-NNN IDs: `CONSTITUTION.md §1` (pre-migration `DEC-XXX` entries = immutable legacy — recognized, never renumber)
- DECISIONS.md: module-root artifact (Phase 1 — Requirements)
- Document graph: `CONSTITUTION.md §4`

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
legacy path at the module root (e.g. `DATA_MODEL.md`). When **WRITING/GENERATING**, always
use the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/DECISIONS.md` (main artifact — all decisions)
- `<module>/<project>/REQUIREMENTS.md` (verify that referenced RNs/PENDs exist)
- `<module>/<project>/support/CHANGE_REQUESTS.md` (if it exists — verify CRs linked to decisions)

## Generates (downstream)

- `<module>/<project>/quality/DECISION_AUDIT_<yyyy-MM-dd-hh:mm>.md` (audit report)

## Never edits

- `DECISIONS.md` (read-only — only diagnoses, never alters decisions)
- `REQUIREMENTS.md`
- No other artifact. **Absolutely read-only.**

## Tools

- `read` (read DECISIONS.md, REQUIREMENTS.md, CHANGE_REQUESTS.md)
- `grep` (search cross-references, RN-XXX/PEND-XXX IDs)
- `write` (write DECISION_AUDIT_*.md)
- `glob` (check file existence)
- `bash` (exclusive to the Jev Semantic Second Layer — see its own section)

## Error mode

`warn` — if DECISIONS.md does not exist or is empty, generate a report
indicating "no decisions recorded" and suggest creating one via `gm-decision-log`.
Do not block the pipeline.

## Commit format

```
docs(requirements): add decision audit <timestamp>
```

## Algorithm

### Step 1 — Discover module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No workflow module found. Inform the module path."
- If 1 → use it.
- If multiple → `question` to ask which module to analyze.

### Step 2 — Read DECISIONS.md

Read `<module>/<project>/DECISIONS.md` (with fallback to the root if pre-IMP-011).

If the file does not exist or is empty → generate the "no
decisions recorded" report and stop.

### Step 3 — Extract decisions

For each entry — current ADR (`## ADR-NNN: [title]`) or legacy
(`## [DEC-XXX]`) — extract:

- **ID** (ADR-NNN; DEC-XXX = legacy) and **schema** (`adr` | `legacy`)
- **Title**
- **Date**
- **Status** (ADR: Accepted | Proposed | Rejected | Superseded by
  ADR-YYY; legacy DEC: active / superseded by DEC-YYY)
- **Referenced RNs** ("Affected RNs" field)
- **Referenced PENDs** ("Resolved PENDs" field)
- **Referenced downstream artifacts**
- **Textual content** (for semantic analysis)

### Step 4 — Validations

Run the 7 validation categories below.

### Step 5 — Generate report

Assemble the report from the template and save it to `quality/DECISION_AUDIT_<timestamp>.md`.

## Validation Categories

### 1. ID sequence

Check that ADR-NNN IDs are sequential and unbroken (the ADR
sequence is independent of the legacy DEC-XXX entries).

- **Error:** ADR-003 jumped to ADR-005 (ADR-004 missing)
- **Error:** ADR-002 recorded after ADR-003 (inverted chronological order)
- **Warning:** IDs do not start at ADR-001 (may be intentional for a pre-workflow module)

### 2. Consistent status

Check that the `Status` field is present and valid in every entry.
Valid values — ADR: `Accepted`, `Proposed`, `Rejected`, `Superseded
by ADR-YYY`; legacy DEC: `active`, `superseded by DEC-YYY`.

- **Error:** ADR without a Status field
- **Error:** Status with an invalid value (outside the valid values of its schema)
- **Error:** ADR marked as `Superseded by ADR-YYY` but ADR-YYY does not
  exist (same for the legacy pair: `superseded by DEC-YYY` without DEC-YYY)
- **Error:** entry marked as `Superseded`/`superseded` but still
  referenced as active elsewhere

### 3. Semantic conflicts

Analyze the **textual content** of each active decision (ADR or legacy DEC)
in pairs to detect contradictions.

Detection strategy:
1. For each pair of active decisions, compare the "Decision" and
   "Consequences" fields (legacy: "Justification")
2. Search for opposite terms: "use X" vs "do not use X", "simplify" vs "complicate"
3. Search for references to the same RN/PEND with opposite decisions
4. Search for conflicting downstream artifacts (e.g. ADR-001 says "use PostgreSQL" and ADR-005 says "use MySQL")

- **Error:** Two active decisions explicitly contradict each other
- **Warning:** Two active decisions address the same topic with different approaches (may be intentional — flag for human review)

### 4. Broken references

For each decision, check that the referenced IDs exist in the source documents.

- `RN-XXX` → must exist in `REQUIREMENTS.md` §6 (Business Rules)
- `PEND-XXX` → must exist in `REQUIREMENTS.md` §8 (Pending Items)
- `ADR-YYY` (in "Superseded by") → must exist in `DECISIONS.md`
  (legacy pair: `DEC-YYY` in "superseded by")
- `CR-XXX` → must exist in `CHANGE_REQUESTS.md` (if applicable)

- **Error:** ADR-003 references RN-099 but RN-099 does not exist in REQUIREMENTS.md
- **Warning:** ADR-002 references PEND-007 which is marked as "resolved" — verify the resolution is correct

### 5. Decisions without impact

Check for active decisions (ADR) with no reference to any RN, PEND or downstream artifact.

- **Warning:** ADR-004 references no RN, PEND or artifact — it may be incomplete or outdated

### 6. Orphan decisions (without traceability)

Check for RNs/PENDs that should have a linked DEC but do not.

1. Read REQUIREMENTS.md and extract all active RNs
2. For each RN, check whether at least one decision (ADR or legacy
   DEC) references it
3. Identify RNs without a linked decision

- **Warning:** RN-012 is not referenced by any decision — it may need a formal decision
- **Info:** RNs with only 1 decision referencing them are "well documented"; RNs with multiple decisions may have a conflict

### 7. Stale decisions

Check for active decisions referencing artifacts that no longer exist or were renamed.

- **Error:** ADR-001 references `old_schema.md` which no longer exists
- **Warning:** ADR-003 was created more than 90 days ago and has not been updated — it may be outdated

## Template — DECISION_AUDIT_<timestamp>.md

```yaml
---
project: <MODULE_NAME>
module: decision-audit
audience: [requirements, governance]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
decisions_analyzed: N
---
```

```markdown
# Decision Audit — <module-name>

> **Generated at:** DD/MM/YYYY HH:MM
> **Decisions analyzed:** N (X active, Y superseded, Z legacy DEC-XXX)
> **Overall result:** ✅ No problems | ⚠️ Warnings | ❌ Errors found

---

## Summary

| Category | Errors | Warnings | Info |
|-----------|-------|----------|------|
| 1. ID sequence | N | N | N |
| 2. Consistent status | N | N | — |
| 3. Semantic conflicts | N | N | — |
| 4. Broken references | N | N | — |
| 5. Decisions without impact | — | N | — |
| 6. Orphan decisions | — | N | N |
| 7. Stale decisions | N | N | — |
| 8. Legacy (DEC-XXX) | — | — | N |
| **Total** | **N** | **N** | **N** |

---

## 1. ID Sequence

<list of sequence problems or "✅ Sequence OK">

---

## 2. Consistent Status

<list of entries with inconsistent or missing status>

---

## 3. Semantic Conflicts

### ADR-XXX vs ADR-YYY

**ADR-XXX:** <decision summary>
**ADR-YYY:** <decision summary>
**Conflict:** <description of the conflict>
**Jev Prob.:** <0.00-1.00 — only when the Second Layer ran>
**Recommendation:** <suggested action — review both, keep only one, etc.>

<or "✅ No semantic conflict detected">

---

## 4. Broken References

| ADR | Reference | Type | Status |
|-----|-----------|------|--------|
| ADR-003 | RN-099 | RN | ❌ Does not exist |
| ADR-002 | PEND-007 | PEND | ⚠️ Already resolved |

<or "✅ All references are valid">

---

## 5. Decisions without Impact

| ADR | Title | Note |
|-----|--------|------------|

<or "✅ All decisions have mapped impact">

---

## 6. Orphan Decisions (RNs without a DEC)

| RN | Title | Note |
|----|--------|------------|

<or "✅ All RNs have at least one linked DEC">

---

## 7. Stale Decisions

| ADR | Last updated | Days | Note |
|-----|-------------------|------|------------|

<or "✅ No stale decision detected">

---

## 8. Legacy (DEC-XXX)

Pre-migration entries in the DEC-XXX schema — **immutable**, listed only
for inventory. They raise neither errors nor warnings.

| Legacy ID | Title | Note |
|-----------|--------|------------|
| DEC-001 | <title> | <e.g. referenced by ADR-002> |

<or "✅ No legacy DEC-XXX entry">

---

## Recommendations

| Priority | Action | Affected decision |
|-----------|------|-----------------|
| ❌ High | <action> | ADR-XXX |
| ⚠️ Medium | <action> | ADR-YYY |
| ℹ️ Low | <action> | ADR-ZZZ |
```

## Semantic Second Layer (Jev — optional, non-blocking)

The reading of contradictions (Category 3) is done by the agent. For pairs of
**active** decisions with a common topic, optionally obtain a calibrated
**second opinion** from the Jev model (TypeSafe System One) before drafting the
conflict block. The layer is **additive**: without an API key, without network or
in case of error, proceed with the agent analysis only (record "Jev Layer:
not executed" at the end of the report).

**When to trigger:** only for conflict-candidate pairs identified
in Category 3 — not for all pairs (cost). Executor: delegate to the
subagent `@gm-jev-classifier` (via task) OR run the curl directly
below — the two paths are equivalent.

**Call (PowerShell):**

```powershell
$key = [System.Environment]::GetEnvironmentVariable("TYPESAFE_API_KEY", "User")
$state = "ADR-XXX (status, decider): <summary of decision 1>`nADR-YYY (status, decider): <summary of decision 2>"
$body = @{
  state = $state; model = "jev-latest"
  questions = @{
    contradicao = @{ type = "noul"; instructions = "Do the two decisions above prescribe incompatible behaviors or storages? Answer with the probability of contradiction." }
    impacto = @{ type = "choice"; criteria = @{ bloqueante = "Requires revoking one of the decisions before proceeding"; moderado = "Needs alignment, but does not block the flow"; cosmetico = "Divergence with no real technical impact" } }
  }
} | ConvertTo-Json -Depth 10
$r = Invoke-RestMethod -Uri "https://api.typesafe.ai/v1/systemone" -Method Post -ContentType "application/json" -Headers @{ Authorization = "Bearer $key" } -Body ([System.Text.Encoding]::UTF8.GetBytes($body))
# $r.answers.contradicao.noul (0-1) ; $r.answers.impacto.choice + .confidence
```

**noul interpretation (probability of contradiction):**

| Range | Reading |
|---|---|
| ≥ 0.70 | Likely conflict — record the full block with **Jev Prob.** |
| 0.40 – 0.69 | Gray zone — record as "investigate" with **Jev Prob.** |
| < 0.40 | No material conflict — do not record a block (the decisions coexist) |

**Rules:**

- **NEVER** use the probability as the sole criterion: the agent always reads the
  decisions and forms its own judgment; Jev is calibration, not verdict
- **NEVER** invent a Jev Prob. value without a real call — if the layer did not
  run, omit the "**Jev Prob.**" line from the block
- **If the call fails with 400/422:** do NOT improvise a payload variant —
  use the snippet above verbatim. Valid forms of `noul` (all verified
  against jev-1.13.0 on 27/09/2026): `instructions` alone · `criteria` DICT
  alone · both together. Before retrying, capture the exact payload sent
  — one malformed question poisons the entire call and the API error points
  to the first problematic field, not always the real one; 3 blind retries
  with the same payload diagnose nothing.

- The deterministic eval (`gm-skill-eval`) does not validate probability
  values (they vary per run) — only the presence/absence of the block
## Edge Cases

- **DECISIONS.md does not exist:** generate the "no decisions recorded" report
  and suggest creating one via `gm-decision-log`. Not an error — it may be a new module.
- **Legacy DEC entries without a Status field:** treat them as `active` (old
  pre-standard decisions may lack the field).
- **Ambiguous semantic conflict:** when automatic detection is not
  conclusive, mark it as "⚠️ Human review recommended" instead of
  classifying it as an error.
- **Module with many decisions (>50):** run the audit in batches per
  period to keep the report readable.
- **Legacy DEC-XXX entries:** never renumber or migrate them — report them in the
  "8. Legacy (DEC-XXX)" section of the report; they do not fail the audit.
  Only validate internal references between legacy DECs (e.g. `superseded
  by DEC-YYY` → DEC-YYY must exist).
- **Decisions from other modules referenced:** if ADR-003 from module A
  references ADR-001 from module B, check that ADR-001 exists. If it does
  not exist, mark it as a warning (it may be a legitimate cross-module reference).
