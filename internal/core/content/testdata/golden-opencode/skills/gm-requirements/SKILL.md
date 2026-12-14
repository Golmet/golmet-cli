---
name: gm-requirements
description: >-
   Generates or updates REQUIREMENTS.md from the business meeting transcript: initial creation and incremental merge, promotion of PEND to RN (the RN anchors the feature; PEND never), decisions in DECISIONS.md and CHANGELOG.md as a side effect.
requires: [file, edit, ask, tracker]
---


# gm-requirements — REQUIREMENTS.md Management

Generates or updates `<module>/<project>/REQUIREMENTS.md` from a business meeting
transcript. Does merge incremental, never rewrites from scratch.
Promotes PEND to RN (new sequential RN with provenance of the source PEND) —
the RN anchors the feature; a PEND never anchors a feature.

## References

- EARS: `docs/CONSTITUTION.md §3`
- Front matter: `docs/CONSTITUTION.md §2`
- IDs RN-XXX, PEND-XXX: `docs/CONSTITUTION.md §1`
- 11-section template: `docs/CONSTITUTION.md` (embedded here for convenience)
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

**Fallback rule (transition):** when **READING** an artifact, check the
new path first (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the module root (e.g. `DATA_MODEL.md`). When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated via
`gm-restructure` remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/PROJECT_CHARTER.md` (for scope, stakeholders)
- `<module>/<project>/REQUIREMENTS.md` (if it exists)
- `<module>/<project>/DECISIONS.md` (if it exists)
- `<module>/<project>/meetings/` (checkpoints from gm-clarify and previous meetings)
- `<module>/<project>/LINGUAGEM_UBIQUA.md` (optional — if it exists, use its canonical terms; a divergent term in the transcript becomes a footnote)

## Generates (downstream)

- `<module>/<project>/REQUIREMENTS.md`
- `<module>/<project>/DECISIONS.md` (if there are new decisions)
- `<module>/<project>/CHANGELOG.md` (automatic side effect)
- `<module>/<project>/meetings/YYYY-MM-DD-NN.md` (meeting summary + questions/answers, NN = next sequential in the folder)

## Never edits

- `support/CHANGE_REQUESTS.md` (change to an existing RN only via CR; fallback: root)
- `PROJECT_CHARTER.md`

## Capabilities

- `file` (read existing files)
- `write`/`edit` (write/update REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md)
- `ask` (for ambiguities not covered by CLARIFY — without native ask, ask in the chat and STOP — never guess)

## Error mode

`strict` — if REQUIREMENTS.md is not generated/updated, the flow stops.

## Algorithm

1. Read the most recent checkpoint in `meetings/` (output of `gm-clarify`) and the existing REQUIREMENTS.md, if any
2. Extract from the transcript: candidate RNs, PENDs, decisions (with decision-maker), fields, actors and scope
3. If the file exists, do merge incremental (new RNs/PENDs sequential from the last existing one; resolved PENDs move to the resolved section; PENDs promoted to RN follow the "PEND to RN Promotion" section); if not, generate from the template
4. Record new decisions in DECISIONS.md and update the CHANGELOG.md as a side effect
5. Write the meeting checkpoint in `meetings/YYYY-MM-DD-NN.md` (NN = next sequential)
6. If there is ambiguity not covered by clarify, use `ask` before recording
7. **Downstream coverage gate:** when closing a batch of new RNs (≥ 3 RNs), before ending check whether each new RN has expected downstream — run `gm-traceability` (or check the gaps in the matrix) and report explicitly: `RN without downstream in DATA_MODEL/API_CONTRACTS/UI_SPEC = pending item of the batch`. A batch is NOT closed while a new RN has no declared downstream destination (or an explicit justification of why it does not apply). This avoids repeating real gaps already seen in retrospectives (batch of RNs of a feature without a dedicated section in the DATA_MODEL — see product retrospectives).
8. **Confidence of induced RNs (legacy):** when the source is a reverse-engineering report from `gm-reverse-orchestrator` (module with `sistema_existente: true`), each induced RN carries in the body the confidence tag of the reverse analysis: `**Confidence:** High` | `Medium` | `Low` (scale: High→CONFIRMED, Medium→INFERRED, Low→GAP; when in doubt, record the lowest level). An RN with **Low** confidence that does not go through human validation follows the promotion rule (becomes a PEND — never anchors a feature).

### Second calibrated classification layer (Jev, optional) — step 8

- **Conservative rule:** if the Jev returns `confirmed` with probability < 0.7 (or returns `inferred`/`gap`), **downgrade** one level (High→Medium→Low) and note in the RN body: `Jev: inferred (p=0.55)` — the Jev **only downgrades, never upgrades** the degree.
- Group the calls in a batch (one subagent session for all the RNs of the batch), never 1 session per RN.
- The Jev is **optional** — never a blocking gate; if unavailable/failed, record the original tag and proceed without it (warn in the meeting checkpoint).

### Semantic contradiction in the merge (Jev, optional) — step 3

- `contradictory` with p >= 0.7 → **DO NOT silently overwrite**: record as a Change Request (CR) candidate in `support/CHANGE_REQUESTS.md` and flag in the CHANGELOG.md, following the existing CR flow.
- The Jev is **optional** — if unavailable/failed, proceed with the normal merge (general rule 2) and record the warning; never block.

## Commit format

```
docs: add/update requirements from meeting YYYY-MM-DD
```

## General Rules

1. **Do not invent** — definitions, deadlines, rules or values that are not in the transcript. If something is not clear, use `ask`.

2. **If the file already exists**, read it first and do merge incremental:
   - Never rewrite from scratch
   - New RNs follow sequential numbering from the last existing one
   - New PENDs follow sequential numbering from the last existing one
   - PENDs resolved in the current meeting → move to section 10 (Decisions) with the mark `[confirmed] (meeting date)`
   - Contradictions with the existing content → use `ask` instead of fixing

3. **If the file does not exist**, generate from scratch following the template.

4. **Every new RN must be recorded in the CHANGELOG.md** as a side effect.

5. **Markdown tables: the number of `|---|` segments in the separator must be identical to the number of columns in the header.** Count manually. Example: 4 columns → `|---|---|---|` (4 segments). 3 columns → `|---|---|` (3 segments). One segment more or less breaks rendering.

6. **Design/scope decisions** mentioned in the meeting must be recorded in DECISIONS.md in the MADR format:
   - Extract from the transcript **who decided** (author/decision-maker of the decision). It can be a person, a role ('Tech Lead', 'Client') or multiple names separated by comma.
   - If the decision-maker is not explicit in the transcript, use `ask` to ask the user.
   - Persist the decision-maker in the `Decider:` field of each new ADR (see template below).
   - New ADRs follow sequential numbering from the last existing one; never renumber old ADRs.
   - Existing ADRs without the `Decider:` field must be preserved unchanged (merge incremental; do not add `Decider:` retroactively).

7. **LINGUAGEM_UBIQUA.md** — if it exists in the module, use exactly the terms defined in it. Divergent term in the transcript: use the canonical term and record the variant in a footnote.

8. **Document split trigger** — if the resulting REQUIREMENTS.md exceeds ~600-700 lines, or the transcript covers more than one independent feature/module, warn the user that it may make sense to split into multiple files (e.g. `REQUIREMENTS_VACCINATION.md`) and ask before deciding. Never split automatically without confirmation.

9. **Rule removed with external relevance** — if an RN no longer applies but has external relevance (e.g. referenced in an Azure DevOps task — `tracker` capability), mark it as `[removed]` with a brief sentence of the reason instead of deleting silently. If it was purely internal and never referenced outside the document, the line can be removed — when in doubt, mark as removed.

10. **Promotion of PEND to RN (IMP-094)** — a PEND leaves the open state by promotion to RN, by becoming a CR (changes a confirmed RN — `gm-change-request`) or by being closed as a decision; a PEND NEVER anchors a feature. When promoting, follow the "PEND to RN Promotion" section.

## PEND to RN Promotion (IMP-094)

A PEND leaves the open state ONLY by promotion to RN (the resolution defines a
new/complementary requirement), by becoming a CR (the resolution reveals a
change to an already confirmed RN — via `gm-change-request`) or by being closed
as a decision. A PEND NEVER anchors a feature — the feature is born from the
RN.

When promoting a PEND-NNN to an RN:

1. **NEW sequential numbering** — the RN receives the next sequential
   number of RNs in REQUIREMENTS.md; NEVER reuse the PEND number.
2. **Content derived from the PEND** — text of the clarified resolution
   (answers from the clarify checkpoint / client decision), in the EARS
   pattern of the other RNs, with tag `[confirmed]` and date.
3. **Mandatory provenance** — right below the new RN line, include:
   `> Promoted from PEND-NNN on DD/MM/YYYY.`
4. **Mark the source PEND in §11** — keep the PEND line with the
   mark `**Promoted to RN-XXX on DD/MM/YYYY**` (never delete the line
   silently — traceability).
5. **Record in the CHANGELOG.md** — standard side effect (RN added).
6. **The promoted RN is a regular RN** — any later change goes
   through a CR (`gm-change-request`); never edit the promoted RN directly.

The created RN is the legitimate anchor of the feature: `gm-taskspec` generates the
analysis and the Feature.md with the RN as anchor.

## Template — REQUIREMENTS.md (11 sections)

```yaml
---
project: <NAME>
module: requirements
audience: [technical, business]
status: draft
---
```

```markdown
# [System Name] — [Descriptive Subtitle]

> **Last updated:** DD/MM/YYYY
> **Objective:** [concise description]

---

## 1. Scope

- [item inside the scope]

> Out of scope:
> - [excluded item]

---

## 2. Actors and Permissions

| Role | Can do | Cannot do |
|---|---|---|

---

## 3. Application Structure

[textual description]

---

## 4. Domain Concepts

| Term | API | Description |
|---|---|---|

---

## 5. Business Rules

### [Topic]

- **RN-XXX** `[confirmed]` (DD/MM/YYYY) — `[EARS type]` [sentence]

---

## 6. Data and Fields

### [Entity]

| Field | Required | Format | Behavior |
|---|---|---|---|

---

## 7. Use Cases / Flows

1. [step]

---

## 8. Outputs and Integrations

---

## 9. Persistence and Auditing

| Entity | Table | Purpose | Traceability |
|---|---|---|---|

---

## 10. Decisions and Out of Scope

| Item | Decision | Reason |
|---|---|---|

---

> **Language rule:** Requirements in Brazilian Portuguese (PT-BR). Section titles, RN descriptions, UCs and fields in PT-BR. Only EARS notation (shall, must, should), identifiers (RN-001, UC-001) and technical domain terms remain in the original.

## 11. Open Issues and Questions

- **PEND-XXX** (DD/MM/YYYY) — [description]
- **PEND-YYY** (DD/MM/YYYY) — [description] `**Promoted to RN-ZZZ on DD/MM/YYYY**`
```

## Template — Meeting (Checkpoint)

File: `<module>/<project>/meetings/YYYY-MM-DD-NN.md` (NN = next sequential)

```markdown
---
project: <NAME>
module: meeting
audience: [technical]
status: draft
---

# Requirements — DD/MM/YYYY

**Summary:** [concise description of what was discussed and incorporated]

## Questions and Answers

### [question]

**Answer:** [answer]
```

## Template — CHANGELOG.md

```markdown
# Change History

## [date] — [short description]

### Added
- RN-XXX: [description]

### Changed
- RN-YYY: [description of the change]

### Removed
- RN-ZZZ: [description]
```

## Template — DECISIONS.md

```markdown
# Architecture Decision Records — [Module Name]

## ADR-NNN: [short title]

**Status:** Accepted | Proposed | Rejected | Superseded
**Date:** DD/MM/YYYY
**Decider:** [name of the decision-maker/author of the decision] | Not informed
**Context:** [survey that led to the decision]
**Decision:** [what was decided — use direct language]
**Consequences:** [positive impacts, negative impacts, risks, technical debt]
```

## Commit Example

```bash
git add <module>/<project>/REQUIREMENTS.md <module>/<project>/DECISIONS.md <module>/<project>/CHANGELOG.md <module>/<project>/meetings/
git commit -m "docs: update requirements from meeting 2026-07-21

- Add RN-027 `[event]` and RN-028 `[undesired]` for batch validation
- Move PEND-001 to Decisions (confirmed)
- Record decision on signup workflow (Decider: [name])"
```

## Edge Cases

- **Transcript without new RNs** — update only what changed (scope, decisions); do not generate empty sections.
- **Contradiction with an existing RN** — do not fix silently; use `ask` and, if confirmed, record a CR in `support/CHANGE_REQUESTS.md` (never edit the RN directly).
- **Document exceeding ~600-700 lines** — warn about splitting into multiple files and ask first.
- **Ubiquitous language diverging from the transcript** — use the canonical term and record the variant in a note (general rule).
- **RN with external relevance no longer applying** — mark `[removed]` with the reason instead of deleting.
- **Promotion of PEND to RN** — a PEND resolution defines a requirement: create a NEW sequential RN with provenance `> Promoted from PEND-NNN on <date>` and mark the PEND in §11 (never reuse the PEND number; never edit the promoted RN without a CR). If the resolution changes an already confirmed RN, the destination is a CR (`gm-change-request`), not a new RN.

## Convergence with the minimum twin

The minimum twin `gm-requirements` (published in the kit) covers the essential
flow (generation and merge). This FULL edition adds: promotion of PEND to RN with
provenance, downstream coverage gate, second layer of
calibrated classification (optional Jev), complete templates and edge
cases. When converging, the FULL overrides the minimum without losing the minimum steps.
