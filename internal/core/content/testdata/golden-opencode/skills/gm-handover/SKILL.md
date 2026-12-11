---
name: gm-handover
description: >-
   State summary for module handover: verdict (completed/in progress/blocked/not started) with justification, reading guide, key decisions, stakeholders, pending items. Persists in HANDOVER_LOG.md.
requires: [file, glob, grep, ask]
---


# gm-handover — State Summary for Module Handover

Answers "what does someone new need to know to take over this module?" —
unlike `gm-progress` ("where are we", KPIs) and `gm-next`
("what to do now", next skills).

## Differentiation

| Aspect | gm-progress | gm-next | gm-handover |
|---------|-------------|----------|--------------|
| Question | "Where are we?" | "What to do now?" | "What does someone new need to know?" |
| Output | Cycle KPIs | Prioritized actions | Verdict + context + reading guide |
| Focus | Health in status meetings | DAG self-routing | Module takeover (handover) |
| Persistence | Optional | Never | HANDOVER_LOG.md (append-only) |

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

**Fallback rule (transition):** when **READING** an artifact, check first
the new path; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

All sources are **optional** — absence becomes "not available":

- `<module-root>/PROJECT_CHARTER.md` (scope, stakeholders, legacy)
- `<module-root>/CONSTITUTION.md` (module DAG, ID conventions)
- `<module-root>/REQUIREMENTS.md` (RNs, §11 open PENDs)
- `<module-root>/quality/TRACEABILITY.md` (RN → artifacts matrix, gaps; fallback: root)
- `<module-root>/quality/PROPAGATION_STATUS.md` (stale drift; fallback: root)
- `<module-root>/support/CHANGE_REQUESTS.md` (approved/pending CRs; fallback: root)
- `<module-root>/DECISIONS.md` (ADRs)
- `<module-root>/quality/DEFINITION_OF_DONE.md` (if it exists; fallback: root)
- `<module-root>/support/KNOWN_ERRORS.md` and `<module-root>/support/MIGRATION.md` (if they exist; fallback: root)
- `<module-root>/delivery/SCOPE_AGREEMENT.md` (client alignment; fallback: root)
- DAG artifacts (specs/DATA_MODEL, specs/API_CONTRACTS, specs/UI_SPEC, etc.) for the current phase — with fallback to the root

## Generates (downstream)

- Text output in the session (shown to the user)
- `<module-root>/delivery/HANDOVER_LOG.md` (append-only, with timestamp) — for traceability

## Never edits

- No technical artifact. Absolutely read-only.

## Capabilities

- `glob` (discover modules, list existing artifacts)
- `file` (read charter, requirements, decisions, DoD, etc.)
- `grep` (count RNs, detect PEND-XXX, parse status in the matrix)
- `ask` (if multiple modules, ask which — no native ask: ask in chat and STOP)

## Error mode

`warn` — if a source does not exist, the corresponding block shows
"not available" instead of failing or showing zero without context.

## Algorithm

### Step 1 — Discover the module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No project found. Run gm-charter."
- If 1 → use it.
- If multiple → `ask` to ask which one. Without an answer, analyze
  all and show separate summaries.

### Step 2 — Collect data

1. **PROJECT_CHARTER.md**: name, status, legacy, stakeholders.
2. **DAG phase**: check the existence of each artifact per phase
   (same table as the `gm-progress` Block D).
3. **TRACEABILITY.md**: totals of complete/partial/gap RNs (section
   "## 4. Summary" or count in the matrix).
4. **PROPAGATION_STATUS.md**: pending stale entries.
5. **REQUIREMENTS.md §11**: open PENDs (without `[resolved]`/`[blocked]`; legacy pt `[resolvido]`/`[bloqueado]` also recognized).
6. **DECISIONS.md**: list of ADRs with status (Accepted/Proposed/Rejected).
7. **DEFINITION_OF_DONE.md**: done checklist (if it exists).
8. **KNOWN_ERRORS.md / MIGRATION.md**: existence and 1-line summary.

### Step 3 — Determine the verdict

Evaluate in order. The first matching condition defines the verdict:

| Verdict | Condition |
|----------|----------|
| **NOT STARTED** | Only PROJECT_CHARTER.md (and maybe CONSTITUTION.md) — no REQUIREMENTS.md |
| **IN PROGRESS** | REQUIREMENTS.md exists, but translation/quality artifacts are missing, or there are open PENDs, or TRACEABILITY has gaps |
| **BLOCKED** | PENDs with `[blocked]` (or legacy pt `[bloqueado]`; 3+ attempts), or PROPAGATION_STATUS with old stale and no recent action |
| **COMPLETED** | Intake 4/4 + Requirements 3/3 + Translation 7/7 + Quality 4/4, no open PENDs, no stale drift, TRACEABILITY without gaps |

**Justification:** 2-4 bullets with evidence (e.g., "missing
VALIDATION_REPORT.md and HOWTO; 11 open PENDs").

### Step 4 — Assemble the output

Assemble the summary in the order of the blocks below. Each block whose source does
not exist shows "not available" — never invent data.

## Output format

```text
═══ gm-handover — <module> ═══  <timestamp>

🎯 Verdict: COMPLETED
   Justification: Intake 4/4, Requirements 3/3, Translation 7/7,
   Quality 4/4; no open PENDs; no stale drift.

📚 Reading guide (suggested order):
   1. PROJECT_CHARTER.md — scope, stakeholders
   2. CONSTITUTION.md — DAG and ID conventions
   3. REQUIREMENTS.md — 51 RNs, sections 5 (RNs) and 11 (PENDs)
   4. DATA_MODEL.md / API_CONTRACTS.md — technical structure
   5. SCOPE_AGREEMENT.md — client alignment

📊 Current phase: Quality (4/4)
   Phase 0 — Intake:       4/4 ✓ | Phase 1 — Requirements: 3/3 ✓
   Phase 2 — Translation:  7/7 ✓ | Phase 3 — Quality:      4/4 ✓

📋 Coverage: 51 RNs — 2 ✅ complete, 21 🟡 partial, 26 ❌ gaps
   🔥 Critical gaps: RN-013/014/016, RN-020/021, RN-044, RN-046

🗂️ Key decisions (DECISIONS.md): 4 ADRs
   - ADR-001: batch migration external vet. → accredited (Accepted)
   - ADR-004: dedicated REST resource for vaccination (Proposed)

👥 Stakeholders: Sponsor <name> | PO <project> | Lead Pipeline operator
   Legacy: yes (LEGACY_CONTEXT.md exists)

⏳ Pending items: 11 open PENDs (PEND-001 99d ago, 0 attempts)
   → prioritize gm-clarify (does not block handover)

📌 DoD: checklist in DEFINITION_OF_DONE.md (5/8 items ✓)
   KNOWN_ERRORS: not available | Migration: MIGRATION.md exists (1 phase remaining)
```

## Reading guide (P4)

The order follows the DAG: start with the charter, then requirements, then
technical, then quality. If a document does not exist, skip to the
next existing one. Maximum 6 items.

## Commit format

```
docs: add handover log for <module>
```

## Edge Cases

### Pre-intake module (only PROJECT_CHARTER.md)

```
🎯 Verdict: NOT STARTED
   Justification: only the charter exists; CONSTITUTION.md still
   needs to be generated, plus REQUIREMENTS.md.

📚 Reading guide: PROJECT_CHARTER.md — initial scope of the module
📊 Current phase: Intake (1/4)
```

### TRACEABILITY.md does not exist

The Coverage block shows "data not available. Run gm-traceability
first." Without inventing percentages.

### Without DECISIONS.md

Key decisions block: "not available".

### Completed module without pending items

COMPLETED verdict with a clean justification. Do not artificially invent
improvement suggestions.

### Multiple modules

If the user does not choose, show sequential summaries separated by `---`.

### Ambiguous verdict (in progress with blockages)

If there are open PENDs AND missing artifacts, prioritize the stronger signal:
`[blocked]` (or legacy pt `[bloqueado]`) in PENDs → BLOCKED; only PENDs without blockage + gaps →
IN PROGRESS with a note about the pending items.

## Workflow

1. Discover module(s) (Step 1).
2. For the selected module, collect data (Step 2).
3. Determine the verdict with justification (Step 3).
4. Assemble the summary in the order of the blocks (Step 4).
5. Show it to the user.
6. **Persist** the verdict to `<module-root>/delivery/HANDOVER_LOG.md` in the append-only format:

```markdown
## Handover — DD/MM/YYYY HH:MM

**Module:** <name>
**Verdict:** <completed/in progress/blocked/not started>
**Justification:** <2-4 bullets>

---
```

If the file does not exist, create it with front matter:
```yaml
---
project: <NOME>
module: handover-log
audience: [gestao]
status: draft
---
```
If it exists, append to the end (append).
