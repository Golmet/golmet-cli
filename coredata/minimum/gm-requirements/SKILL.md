---
name: gm-requirements
description: Generates or updates REQUIREMENTS.md from a business meeting transcript — incremental merge, promotes PEND to RN with provenance and records decisions in DECISIONS.md.
requires: [file, ask, kit.jev]
degrades:
  ask: chat-stop
kit:
  checkpoints: post-write validate
  jev: heuristic
---
# gm-requirements — REQUIREMENTS.md Management

Generates or updates the workspace's `REQUIREMENTS.md` from a business meeting
transcript. Performs incremental merge, never rewrites from scratch.

## References

- RN/PEND entities (states, `> state:` directives): METHODOLOGY §7.2/§7.3
- ADR (states, append-only): METHODOLOGY §7.8
- RN-NNN, PEND-NNN, ADR-NNN IDs: METHODOLOGY §4
- 11-section template: embedded below for convenience

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout:

- **Workspace root:** PROJECT_CHARTER.md, REQUIREMENTS.md, DECISIONS.md, CHANGE_REQUESTS.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md
- **`delivery/`:** Features (`<group>/RN-NNN — <title> — Feature.md`), SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md
- **`analysis/`:** per-RN specs
- **`meetings/`:** checkpoints

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the workspace root (e.g. `DATA_MODEL.md`). When **WRITING/GENERATING**, use
the new path always. Workspaces not yet adopted remain readable
during the transition.

## Reads (upstream)

- `<Product>/PROJECT_CHARTER.md` (scope, stakeholders, external demand if any)
- `<Product>/REQUIREMENTS.md` (if it exists)
- `<Product>/DECISIONS.md` (if it exists)
- `<Product>/meetings/` (checkpoints from gm-clarify and previous meetings)
- `<Product>/LINGUAGEM_UBIQUA.md` (optional — if it exists, use its canonical terms; a divergent term in the transcript becomes a footnote)

## Generates (downstream)

- `<Product>/REQUIREMENTS.md`
- `<Product>/DECISIONS.md` (if there are new decisions)
- `<Product>/CHANGELOG.md` (automatic side effect)
- `<Product>/meetings/YYYY-MM-DD-NN.md` (meeting summary + questions/answers, NN = next sequential in the folder)

## Never edits

- `CHANGE_REQUESTS.md` (change to an existing RN only via CR)
- `PROJECT_CHARTER.md`
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read existing files and write/update REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- `ask` — for ambiguities not covered by gm-clarify (no native ask: ask in chat and STOP — never guess)
- `kit.jev` — calibrated classification of the confidence of induced RNs (METHODOLOGY §10); without kit.jev: conservative heuristic judgment (declared degradation)

## Error mode

`strict` — if REQUIREMENTS.md is not generated/updated, the flow stops.

## Algorithm

1. Read the most recent checkpoint in `meetings/` (output of `gm-clarify`) and the existing REQUIREMENTS.md, if any
2. Extract from the transcript: candidate RNs, PENDs, decisions (with decision-maker), fields, actors and scope
3. If the file exists, do incremental merge (new RNs/PENDs sequential from the last existing one; resolved PENDs move to the resolved section; PENDs promoted to RN follow the "PEND to RN Promotion" section); if not, generate from the template
4. Record new decisions in DECISIONS.md and update the CHANGELOG.md as a side effect
5. Write the meeting checkpoint in `meetings/YYYY-MM-DD-NN.md` (NN = next sequential)
6. If there is ambiguity not covered by clarify, use `ask` before recording
7. **Downstream coverage gate:** when closing a batch of new RNs (≥ 3 RNs), before ending check whether each new RN has expected downstream — run the profile's traceability check (traceability skill, if available) or check the gaps in the matrix manually — and report explicitly: `RN without downstream in specs/ (DATA_MODEL/API_CONTRACTS/UI_SPEC) = pending item of the batch`. A batch is NOT closed while a new RN has no declared downstream destination (or an explicit justification of why it does not apply).
8. **Confidence of induced RNs (legacy):** when the source is a reverse-engineering report (`gm-reverse` — workspace with `sistema_existente: true`), each induced RN carries in the body the confidence tag of the reverse analysis: `**Confidence:** High` | `Medium` | `Low` (scale: High→🟢 CONFIRMED, Medium→🟡 INFERRED, Low→🔴 GAP; when in doubt, record the lowest level). An RN with **Low** confidence that does not go through human validation follows the promotion rule (becomes a PEND — never anchors a feature).

### Second calibrated classification layer (`kit.jev`, optional) — step 8

- Before recording the confidence tag of each legacy-induced RN, submit it to the kit's calibrated classifier (`kit.jev` — METHODOLOGY §10): text = RN body + cited evidence (`[file:line @hash]`); criteria = `{confirmed: "Cited evidence directly confirms the claim", inferred: "The claim is a pattern deduction, not a direct reading", gap: "Insufficient evidence to judge"}`.
- **Conservative rule:** if the classifier returns `confirmed` with probability < 0.7 (or returns `inferred`/`gap`), **downgrade** one level (High→Medium→Low) and note in the RN body: `Calibration: inferred (p=0.55)` — the calibration **only downgrades, never upgrades** the degree.
- Group the calls in a batch (one session for all the RNs of the batch), never 1 per RN.
- **Degradation (`kit.jev: heuristic`):** without the classifier available, the judgment is the agent's heuristic — apply the same conservative rule (when in doubt, downgrade), note `Calibration: heuristic` in the body and proceed; calibration is **optional** — never a blocking gate; if it fails, record the original tag and proceed without it (warn in the meeting checkpoint).

### Semantic contradiction in the merge (calibration, optional) — step 3

- A new induced RN from reverse re-analysis that touches the same domain as an existing confirmed RN → submit the PAIR (old text, new text) to the classifier with criteria `{consistent, contradictory, incomparable}`.
- `contradictory` with p >= 0.7 → **DO NOT silently overwrite**: record as a Change Request (CR) candidate in `CHANGE_REQUESTS.md` and flag in the CHANGELOG.md, following the existing CR flow.
- Without calibration available: proceed with the normal merge (general rule 2) and record the warning; never block.

## Commit format

```
docs: add/update requirements from meeting YYYY-MM-DD
```

## General Rules

0. **Propagate the charter's external demand** — if the profile uses an external tracker (FULL feature, e.g. an issue registered by the client), read the field in the charter and include `> **Demand:** #[number]` in REQUIREMENTS.md. Without a tracker (minimum profile), omit.

1. **Do not invent** — definitions, deadlines, rules or values that are not in the transcript. If something is not clear, use `ask` (no native ask: ask in chat and STOP).

2. **If the file already exists**, read it first and do incremental merge:
   - Never rewrite from scratch
   - New RNs follow sequential numbering from the last existing one
   - New PENDs follow sequential numbering from the last existing one
   - PENDs resolved in the current meeting → directive `> state: resolved → CR-NNN` (or RN/ADR destination) with the mark `[confirmed] (meeting date)`
   - Contradictions with the existing content → use `ask` instead of fixing

3. **If the file does not exist**, generate from scratch following the template.

4. **Every new RN must be recorded in the CHANGELOG.md** as a side effect.

5. **Markdown tables: the number of `|---|` segments in the separator must be identical to the number of columns in the header.** Count manually. Example: 4 columns → `|---|---|---|` (4 segments). 3 columns → `|---|---|` (3 segments). One segment more or less breaks rendering.

6. **Design/scope decisions** mentioned in the meeting must be recorded in DECISIONS.md in the MADR format:
   - Extract from the transcript **who decided** (author/decision-maker of the decision). It can be a person, a role ('Tech Lead', 'Client') or multiple names separated by comma.
   - If the decision-maker is not explicit in the transcript, use `ask` to ask the user.
   - Persist the decision-maker in the `**Decider:**` field of each new ADR (see template below).
   - New ADRs follow sequential numbering from the last existing one; never renumber old ADRs.
   - Existing ADRs without the `Decider:` field must be preserved unchanged (incremental merge; do not add `Decider:` retroactively).

7. **LINGUAGEM_UBIQUA.md** — if it exists in the workspace, use exactly the terms defined in it. Divergent term in the transcript: use the canonical term and record the variant in a footnote.

8. **Document split trigger** — if the resulting REQUIREMENTS.md exceeds ~600-700 lines, or the transcript covers more than one independent feature/module, warn the user that it may make sense to split into multiple files (e.g. `REQUIREMENTS_<TOPIC>.md`) and ask before deciding. Never split automatically without confirmation.

9. **Rule removed with external relevance** — if an RN no longer applies but has external relevance (e.g. referenced in a tracker task of the FULL profile), mark it as `[removed]` with a brief sentence of the reason instead of deleting silently. If it was purely internal and never referenced outside the document, the line can be removed — when in doubt, mark as removed.

10. **Promotion of PEND to RN** — a PEND leaves the open state by promotion to RN, by becoming a CR (changes a confirmed RN — record in `CHANGE_REQUESTS.md`) or by being closed as a decision; a PEND NEVER anchors a feature (METHODOLOGY §7.3, H1). When promoting, follow the "PEND to RN Promotion" section.

## PEND to RN Promotion

A PEND leaves the open state ONLY by promotion to RN (the resolution defines a
new/complementary requirement), by becoming a CR (the resolution reveals a
change to an already confirmed RN — CR recorded in `CHANGE_REQUESTS.md`) or by
being closed as a decision. A PEND NEVER anchors a feature (H1) — the feature
is born from the RN.

When promoting a PEND-NNN to an RN:

1. **NEW sequential numbering** — the RN receives the next sequential
   number of RNs in REQUIREMENTS.md; NEVER reuse the PEND number.
2. **Content derived from the PEND** — text of the clarified resolution
   (answers from the clarify checkpoint / client decision), in the EARS
   pattern of the other RNs, with the directive `> state: draft` and the tag `[confirmed]` + date.
3. **Mandatory provenance** — right below the new RN line, include:
   `> Promoted from PEND-NNN on DD/MM/YYYY.`
4. **Mark the source PEND** — keep the PEND section with the
   directive `> state: resolved → RN-XXX` and the mark
   `**Promoted to RN-XXX on DD/MM/YYYY**` (never delete the section
   silently — traceability).
5. **Record in the CHANGELOG.md** — standard side effect (RN added).
6. **The promoted RN is a regular RN** — any later change goes
   through a CR (record in `CHANGE_REQUESTS.md`); never edit the promoted RN directly.

The created RN is the legitimate anchor of the feature: `gm-taskspec` generates the
analysis and the Feature.md with the RN as anchor.

**Kit checkpoint (`post-write: validate`):** after writing REQUIREMENTS.md
(and DECISIONS.md/CHANGELOG.md), run `golmet validate` in the workspace and fix
what it points out — RNs must be in the legal vocabulary `draft|active|superseded|dropped`
(METHODOLOGY §7.2), PENDs in `open|deferred|resolved|dropped` (§7.3), ADRs in
`proposed|accepted|superseded` (§7.8). Without the kit available, note the pending item
"run golmet validate" for the next step.

## Template — REQUIREMENTS.md (11 sections)

```markdown
# [System Name] — [Descriptive Subtitle]

> **Demand:** #[number] (if the profile uses an external tracker — FULL)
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

## RN-001 — [short title]
> state: draft
- `[EARS type]` [sentence] `[confirmed]` (DD/MM/YYYY)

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

## PEND-001 — [pending item title]
> state: open
- (DD/MM/YYYY) — [description + clarify follow-up questions]

## PEND-002 — [pending item title]
> state: resolved → RN-003
- (DD/MM/YYYY) — [description] `**Promoted to RN-003 on DD/MM/YYYY**`
```

## Template — Meeting (Checkpoint)

File: `<Product>/meetings/YYYY-MM-DD-NN.md` (NN = next sequential)

```markdown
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
- RN-001: [description]

### Changed
- RN-002: [description of the change]

### Removed
- RN-003: [description]
```

## Template — DECISIONS.md

```markdown
# Architecture Decision Records — [Product Name]

## ADR-001 — [short title]
> state: proposed

**Date:** DD/MM/YYYY
**Decider:** [name of the decision-maker/author of the decision] | Not informed
**Context:** [survey that led to the decision]
**Decision:** [what was decided — use direct language]
**Consequences:** [positive impacts, negative impacts, risks, technical debt]
```

> **ADR invariant (METHODOLOGY §7.8):** the content of an `accepted` ADR is append-only — to change an accepted decision, create a new ADR with `> state: superseded → ADR-XXX` on the old one. Never edit an accepted ADR.

## Commit Example

```bash
git add REQUIREMENTS.md DECISIONS.md CHANGELOG.md meetings/
git commit -m "docs: update requirements from meeting YYYY-MM-DD

- Add RN-027 \`[event]\` and RN-028 \`[undesired]\` for batch validation
- Resolve PEND-001 (promoted to RN-029)
- Record decision on signup workflow (Decider: [name])"
```

## Edge Cases

- **Transcript without new RNs** — update only what changed (scope, decisions); do not generate empty sections.
- **Contradiction with an existing RN** — do not fix silently; use `ask` and, if confirmed, record a CR in `CHANGE_REQUESTS.md` (never edit the RN directly).
- **Document exceeding ~600-700 lines** — warn about splitting into multiple files and ask first.
- **Ubiquitous language diverging from the transcript** — use the canonical term and record the variant in a note (general rule).
- **RN with external relevance no longer applying** — mark `[removed]` with the reason instead of deleting.
- **Promotion of PEND to RN** — a PEND resolution defines a requirement: create a NEW sequential RN with provenance `> Promoted from PEND-NNN on <date>` and resolve the PEND citing the target RN (never reuse the PEND number; never edit the promoted RN without a CR). If the resolution changes an already confirmed RN, the destination is a CR, not a new RN.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing. Without `kit.jev`, confidence calibration becomes conservative heuristic judgment (rule: when in doubt, downgrade).
