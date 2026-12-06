---
name: gm-clarify
description: >-
   Questions ambiguities with a score of 0-100 per item (>= 70 becomes an RN/CR, < 70 becomes a PEND with follow-up); incremental re-evaluation; triage of existing PENDs with Zero Ambiguity; checkpoint in meetings/.
requires: [file, ask]
---


# gm-clarify — Structured Questioning with Ambiguity Score

Before generating or updating `REQUIREMENTS.md`, run this mode to
identify gaps, ambiguities and assumptions in the user's description.
Each RN candidate item receives an ambiguity score (0-100) that
determines whether it becomes a direct RN or enters as a PEND-XXX
with follow-up.

## References

- RN/PEND entities (states and directives): METHODOLOGY §7.2/§7.3
- IDs RN-NNN, PEND-NNN: METHODOLOGY §4

## Reads (upstream)

- `<Product>/meetings/` (previous checkpoints, for incremental re-evaluation of PENDs)
- `<Product>/REQUIREMENTS.md` (if it exists, to detect conflicts with existing RNs/PENDs)
- Local operator profile, if the engine has one configured — source of the **Owner** field in PEND triage; missing profile → ask the operator for the name (manual fallback)
- `CONSTITUTION.md` of the organization container (if present — for the questioning categories)
- Accumulated organization patterns (pack overlay, if configured in the `golmet.yaml` — conditional): before proposing RNs for a feature of a domain already covered by another product, consult the applicable patterns (**process** type)

## Generates (downstream)

- `<Product>/meetings/YYYY-MM-DD-NN.md` (persistent checkpoint with scores, NN = next sequential in the folder)

## Never edits

- `REQUIREMENTS.md` (read-only by definition)
- `DECISIONS.md`
- No requirement or decision file

## Capabilities

- `ask` — exclusively for asking (does not write requirements; no native ask: ask in chat and STOP — never guess)
- `file` — read previous checkpoints and the existing REQUIREMENTS.md, list meetings/ to find the next NN

## Error mode

`strict` — if it cannot ask, the requirements flow cannot proceed.

## Commit format

```
docs: add clarify responses for <project> YYYY-MM-DD
```

## Ambiguity Score

### Scale

Each RN candidate item receives a score from **0 to 100**:

- **0** = completely ambiguous (no criterion met)
- **100** = completely clear (all criteria met)

### Criteria and Weights

| # | Criterion | Weight | What it evaluates |
|---|----------|------|-------------|
| C1 | Explicit business rule | 30 | Describes condition AND action (not just "what"). E.g.: "validate the CPF" without "if invalid → reject" fails. |
| C2 | Vague terms defined | 25 | No "fast", "adequate", "when necessary", "automatically" without a metric, condition or reference. |
| C3 | Edge cases | 20 | Behavior for empty, duplicate, out-of-range, null is mentioned or clearly not applicable. |
| C4 | Clear actor/origin | 15 | Who performs the action and/or where the data comes from is identified. |
| C5 | Conflict with existing | 10 | No contradiction with RNs/PENDs in REQUIREMENTS.md or previous checkpoints. |

**Score per item** = sum of the weights of the met criteria.
E.g.: C1(30) + C2(25) + C4(15) = 70/100.
E.g.: C1(30) + C3(20) + C4(15) + C5(10) = 75/100.

### Threshold

| Score | Classification | Action |
|-------|--------------|------|
| >= 70 | ✅ Clear | Becomes an RN candidate in REQUIREMENTS.md — or a **direct CR** (recorded in `CHANGE_REQUESTS.md`) when the item alters an already confirmed RN |
| < 70 | ❌ Ambiguous | Becomes a PEND-XXX with follow-up questions (clarify first; then it becomes a CR or an RN by promotion) |

**Default threshold: 70.** This value can be adjusted per project (e.g.:
critical projects may require 85; proofs of concept may accept 50).
To change it, the user informs the desired threshold at the start of the run.

### Rules per Criterion (detail)

**C1 — Explicit business rule (weight 30)**
The item describes not only WHAT must happen, but WHEN/HOW.
- ✅ "If the CPF is invalid, display an error message and block saving"
- ❌ "The system must validate the CPF"

**C2 — Vague terms defined (weight 25)**
Words like "fast", "automatically", "adequate", "necessary",
"intuitive", "simple" need an anchor.
- ✅ "The system must show loading for up to 3s; beyond that, show timeout"
- ❌ "The response must be fast"
- ❌ "Generate automatically" (no trigger: at what moment?)

**C3 — Edge cases (weight 20)**
The item covers the exception scenarios or declares them not applicable.
- ✅ "If the field is empty, keep the previous value. If duplicate, reject."
- ✅ Applies only if the criterion makes sense (an item with no relevant edge
  cases, e.g.: "the button must be blue" has no relevant edge cases) →
  counts as met.
- ❌ The validation does not mention what happens if the field comes in
  empty, duplicate or out of the expected range.

**C4 — Clear actor/origin (weight 15)**
The agent of the action and the origin of the data are identified.
- ✅ "The registered user enters the CPF in field X. The system queries the
  people API."
- ❌ "The field must be validated" (who validates? the frontend? the backend?
  the user?)

**C5 — Conflict with existing (weight 10)**
Compares with `REQUIREMENTS.md` and previous checkpoints.
- ✅ New item, no contradiction with existing content
- ❌ "The field must be editable" contradicts RN-018 "Date locked in edit mode"
- ✅ Conflict identified but already recorded as an existing PEND-XXX
  (not penalized again)

## Incremental Re-evaluation

When a subsequent meeting provides answers to an existing `PEND-XXX`:

1. Read the previous checkpoint that created the PEND-XXX.
2. Compare the new answers with the recorded follow-up questions.
3. **Recalculate the score only for this item**, using the same 5 criteria.
4. If the new score >= 70 → item promoted to RN candidate. Mark it in
   the checkpoint as `[PEND-XXX → RN-NNN]`. If the answer reveals that the
   point is a **change to an already confirmed RN**, the destination is a CR
   (recorded in `CHANGE_REQUESTS.md`). The feature is born from the RN/CR —
   never from the PEND (a PEND does not anchor a feature).
5. If the new score < 70 → the PEND remains. Increment the attempt
   counter (e.g.: "2nd attempt") and record the new questions.

**Items not revisited** keep their previous score and status — they are not
re-evaluated from scratch.

## Destinations of an Open PEND

An open PEND-XXX **NEVER anchors a feature** — the feature file is only
born with an RN anchor (`RN-NNN — <title> — Feature.md`). The PEND leaves
the open state ONLY through one of these destinations:

| Destination | When | How |
|---|---|---|
| **(a) Promote to RN** | The clarified resolution defines a new requirement (or a complement that does not alter a confirmed RN) | New sequential RN in REQUIREMENTS.md (never reuses the PEND number) with provenance note `> Promoted from PEND-NNN on <date>` + origin `requisito-mal-capturado` — mechanism in `gm-requirements`; the RN anchors the feature |
| **(b) Become a CR** | The resolution, once worked on, turns out to be a **change to an already confirmed RN** | Record the CR in `CHANGE_REQUESTS.md` (section `## CR-NNN — <title>`, METHODOLOGY §7.4). With score >= 70 the CR is born direct; with score < 70 it is born as a PEND and the cycle restarts |
| **(c) Close as a decision** | The discussion closes the point without generating a requirement | Record an ADR in `DECISIONS.md` with `[confirmed] (date)` — without an RN or a CR |

**Default guidance to the operator:** "promote the PEND to an RN first (new
sequential RN in REQUIREMENTS.md citing the origin), then generate with the
RN as anchor" — `gm-taskspec` aborts a PEND anchor.

## Conflict Detection

Before scoring C5, do the following:

1. Read the existing `REQUIREMENTS.md` (if any) and extract all the RNs.
2. Read previous checkpoints and extract open PENDs.
3. For each new candidate item, check for semantic contradiction
   with existing RNs or PENDs.
4. If a conflict is detected:
   - C5 fails (weight 0 for this item).
   - Generate a clarification question about the conflict.
   - Record the conflict in the checkpoint.
5. If the conflict was already recorded as an open PEND-XXX, do not
   penalize it again — the item is already known.

## Question Strategy

### General rules (apply to every `ask`)

1. **Group by affinity** — ask at most 3 blocks of 2-3 questions
   each. NEVER one question at a time.

2. **NEVER include "Type now", "Other" or "Custom" as an option.**
   Native ask interfaces already offer a free-text answer; without native ask,
   ask in chat in open format and STOP for the answer.

3. **Use real examples in options** — instead of a generic option, show
   an example from the user's domain. E.g.:

   ```
   // GOOD: contextual example
   { label: "Producer CPF", description: "Validate the CPF in the rural producer registration" }

   // BAD: abstract option
   { label: "Yes", description: "Required field" }
   ```

4. **Do not ask all categories** — select only the
   categories where there is real ambiguity. Skip those already clear
   in the user's description.

5. **Contextualize** — show the excerpt of the description that raised the doubt.

6. **Do not ask the obvious** — skip fully covered categories.
   If the user already said "it needs login", do not ask about authentication.

### Suggested blocks (max 3)

**Block 1 — Scope and actors** (if ambiguous):
- In/out of scope, involved roles

**Block 2 — Rules and data** (if ambiguous):
- Non-obvious business rules, required fields

**Block 3 — Exposure strategy** (if ambiguous):
- Will the feature be exposed as screen-only, REST API, or both?
- If REST API: which target API?
- If screen-only: how will the data be consumed?
- Does the feature need to be consumed by external systems or only by the frontend?
- Is there an existing API that already covers part of the functionality?

**Block 4 — Flow and legacy** (if ambiguous):
- Main flow, integrations, migration

### What to do if there is no ambiguity

If the user's description is already complete and clear in all relevant
categories, skip the whole clarify (do not force unnecessary questions).
Record in the checkpoint that there were no questions and that the score of
all items was >= 70.

## Workflow

1. Read the container's `CONSTITUTION.md` (if present) for the questioning categories.
2. Read `<Product>/meetings/` (previous checkpoints to detect
   existing PENDs and incremental re-evaluation).
3. Read `<Product>/REQUIREMENTS.md` (if it exists, to detect
   conflicts in C5).
4. Receive the meeting description/transcript from the user.
5. Identify the **candidate items** in the transcript — each
   requirement point that could become an RN.
6. Split the items into two groups:
   - **Re-evaluation**: existing PENDs that received new answers in the
     current meeting. Recalculate the score only for these (Step 7).
   - **New**: items that did not exist before. Calculate the score
     from scratch (Step 7).
7. For each item (re-evaluation or new), apply the 5 criteria:
   - C1: Explicit business rule (weight 30)
   - C2: Vague terms defined (weight 25)
   - C3: Edge cases (weight 20)
   - C4: Clear actor/origin (weight 15)
   - C5: Conflict with existing (weight 10)
   - Score = sum of the weights where the criterion was met.
8. Classify each item by score:
   - **Score >= 70**: mark it as an RN candidate.
   - **Score < 70**: generate a set of follow-up questions
     specific to the criteria that failed. These questions must
     be directed (e.g.: "If the field comes in empty, what is the expected
     behavior?") — never generic (e.g.: "explain better").
9. Ask questions via `ask` — at most 3 blocks. Prioritize
   questions about items with score < 70 and about detected conflicts.
   No native ask: ask in chat and STOP — never guess.
10. Record the answers and **recalculate** the scores of the items affected
    by the answers.
11. Generate the checkpoint:
    - **Detect the context:** if the cwd is the root of an organization
      container (golmet.yaml with `container: true`), resolve the
      destination via the **Container context** section below — never write
      at the root without knowing the context
    - List the existing checkpoints in `<Product>/meetings/`.
    - Find the highest sequential number (NN).
    - Write `<Product>/meetings/YYYY-MM-DD-NN.md` with the
      template below, including scores, criteria, follow-up questions for
      each PEND, and indicating which items are RN candidates.

## Container context (org)

The checkpoint writes to the workspace OF THE SUBJECT — never at the root
of a container without context (METHODOLOGY §2, scoping rule). If the cwd is the
root of an organization container (golmet.yaml with `container: true`):

- **(a) TRANSVERSAL org subject** (does not belong to a product) → write to the
  kit working zone in the container (METHODOLOGY §2.3, M19):
  `<container>/.golmet/meetings/YYYY-MM-DD-NN.md`
- **(b) Subject belongs to a child workspace** → ask which one via `ask`
  with the container's `products:` list and write there
  (`<container>/<product>/meetings/YYYY-MM-DD-NN.md`)
- **(c) Product not declared in the `products:`** → ask via `ask`:
  "declare the product in the container (`golmet init <product> --into <container>`)
  or write it as cross-cutting in the container?" — never decide by omission
- Without a container (cwd is a product workspace), the current behavior —
  `<Product>/meetings/` — stays unchanged

## Questioning Categories

See the organization container's `CONSTITUTION.md` (if present) for the
complete list of categories; without a container, use the suggested blocks
above as the minimal script.

## Checkpoint Format

File: `<Product>/meetings/YYYY-MM-DD-NN.md` (NN = next sequential)

```markdown
# Clarify — DD/MM/YYYY

**Summary:** [brief description of the identified ambiguities]

## Requirement Items

### Item 1: [descriptive requirement title]

**Score:** 85/100 ✅ | **Outcome:** RN candidate

| Criterion | Weight | Status | Note |
|----------|------|--------|------------|
| C1 — Explicit business rule | 30 | ✅ | Condition and action clearly defined |
| C2 — Vague terms defined | 25 | ✅ | No subjective terms |
| C3 — Edge cases | 20 | ✅ | Behavior for empty/null defined, or not applicable |
| C4 — Clear actor/origin | 15 | ✅ | Actor identified in context |
| C5 — Conflict with existing | 10 | ✅ | No contradictions |

---

### Item 2: [descriptive requirement title]

**Score:** 45/100 ❌ | **Outcome:** PEND-XXX

| Criterion | Weight | Status | Note |
|----------|------|--------|------------|
| C1 — Explicit business rule | 30 | ❌ | Describes what to do but not the behavior on error |
| C2 — Vague terms defined | 25 | ✅ | Specific terms |
| C3 — Edge cases | 20 | ❌ | Does not mention what happens if the field is empty |
| C4 — Clear actor/origin | 15 | ❌ | It is not clear who performs the action |
| C5 — Conflict with existing | 10 | ✅ | No contradictions |

**Follow-up questions:**
1. What is the expected behavior if validation fails?
2. Who triggers this validation? The system or the user?
3. What happens if the field comes in empty?

---

### Item 3: [re-evaluation of PEND-001]

**Score:** 80/100 ✅ (previous: 40/100) | **Outcome:** PEND-001 → RN-NNN (promoted)

| Criterion | Weight | Status | Note |
|----------|------|--------|------------|
| ... | | | |

---

### Item 4: [re-evaluation of PEND-002, 2nd attempt]

**Score:** 50/100 ❌ (previous: 35/100) | **Outcome:** PEND-002 (remains)

**Still pending after the 2nd attempt.** Criteria that still fail:
- C1: The answer is still vague about the error condition
- C3: The empty-field edge case still has not been addressed

**Follow-up questions (new attempt):**
1. [question rephrased differently from the 1st attempt]
2. [additional question]

---

## Questions and Answers

### [question]

**Answer:** [answer]

### [question]

**Answer:** [answer]
```

## Edge Cases

### Complete item without ambiguity

If an item meets all 5 criteria (score = 100), do not force
unnecessary questions. A closed enum without edge cases is not
penalized — C3 counts as met when not applicable.

### Update meeting with contradiction

If the client contradicts an existing RN in `REQUIREMENTS.md`:
- C5 fails for this item (score reduced by 10).
- Generate a clarification question: "The new description contradicts
  the current RN-NNN. Should the RN be updated or is it a different case?"
- Record the conflict in the checkpoint.
- **Do not silently overwrite** the old RN.

### PEND without resolution after multiple attempts

If a PEND-XXX remains pending after a new round of questions:
- Increment the attempt counter in the checkpoint.
- Rephrase the follow-up questions (different approach).
- Never enter an infinite loop — after 3 attempts without progress,
  record it as `[blocked]` and still allow moving on to
  `gm-requirements`, with an explicit note in the checkpoint.

### Same item mentioned by several sources

If the same ambiguity appears in different items, do not duplicate
questions. Group them into a single question and reference the affected
items.

### Re-evaluation without new answers

If a meeting brought no answers for an existing PEND-XXX, the
PEND remains with its previous score. It is not re-evaluated.

## Compatibility with gm-requirements

The checkpoint generated by this skill is consumed by `gm-requirements`.
The "Requirement Items" section provides structured data that the
requirements skill can use to:

- Items with score >= 70 → generate as RNs (sections `## RN-NNN — <title>`).
- Items with score < 70 → generate as PENDs (sections `## PEND-NNN — <title>`),
  including follow-up questions.
- Items with `[PEND-XXX → RN-NNN]` → resolve the PEND and create the RN.
- Items with `[blocked]` → create the PEND with a blocking note.

## Triage of Existing PENDs

When the user already has PENDs documented in `REQUIREMENTS.md` and wants
to classify them (and is not bringing new requirements), run this
alternative flow instead of the main Workflow.

### Trigger

- The user says "triage PENDs", "classify PENDs", "what to do with the PENDs"
- The profile routing recommends PEND triage (if available)
- The user has open PENDs and asks "what is the next step"

### Triage Workflow

1. Read `<Product>/REQUIREMENTS.md` and extract all open PENDs
   (sections `## PEND-NNN — <title>`, directive `> state: open`).
2. Read previous checkpoints in `<Product>/meetings/` for the history
   of previous triage attempts.
3. **Present each PEND individually** to the user with:
   - The PEND ID (e.g.: PEND-001)
   - The description/summary of the PEND
   - Explicit classification options:
     a. **🔧 Direct dev** — clear technical action, no business decision needed
     b. **❓ Awaiting decision** — needs a PO/client/architecture decision
     c. **✅ Already resolved** — already resolved or decided in a previous meeting
     d. **📋 Other (explain)** — the user types the classification manually
4. **NEVER infer a classification by omission.** If the user does not select
   a PEND in a multi-select question, ask explicitly about it
   instead of assuming "direct dev".
5. **Explicit confirmation:** after classifying all PENDs, present
   a summary of the complete classification and ask for the user's
   confirmation before finishing.
6. Record the classification in the checkpoint with:
   - Timestamp of the classification
   - Decision owner — from the local operator profile (if the engine
     has one configured); missing profile → ask the operator for the name
     and record the informed value (manual fallback)
   - For PENDs "Awaiting decision": the specific question that needs to be answered
   - For PENDs "Direct dev": the summarized technical action
   - For PENDs "Already resolved": the outcome and date
7. Generate the checkpoint following the template of the "Checkpoint Format"
   section, including the "PEND Triage" section with the complete classification.

### Triage Rules

1. **Zero Ambiguity:** every classification must be explicit. No PEND
   can be classified without the user having seen and chosen its destination.
2. **Individuality:** each PEND is presented individually or in batches
   of at most 3, with individual options. Never group PENDs into a single
   question where non-selection implies a classification.

3. **Traceability:** the classification of each PEND is recorded with
   timestamp and owner (source: local operator profile; manual fallback
   if the profile is missing), allowing later audit.
4. **Re-triage:** if the user has already triaged PENDs before, present
   only the PENDs not yet classified or whose classification changed.
5. **A PEND does not anchor a feature:** no classification generates
   a feature with a PEND anchor. "Direct dev" that results in a feature
   requires prior promotion of the PEND to an RN (new sequential RN in
   REQUIREMENTS.md citing the origin) — see "Destinations of an Open PEND".

### Template — Triage Section in the Checkpoint

Add to the checkpoint, after the "## Questions and Answers" section:

```markdown
## PEND Triage

### PEND-001 — [descriptive title]

**Classification:** 🔧 Direct dev
**Owner:** [name] — DD/MM/YYYY HH:mm
**Action:** [brief description of the technical action]

---

### PEND-003 — [descriptive title]

**Classification:** ❓ Awaiting decision
**Owner:** [name] — DD/MM/YYYY HH:mm
**Question:** [specific question that needs to be answered by the PO/client]

---

### PEND-011 — [descriptive title]

**Classification:** ✅ Already resolved
**Owner:** [name] — DD/MM/YYYY HH:mm
**Outcome:** [description of the outcome and date]
```

### Origin of the PEND

PENDs born from ambiguity carry the origin provenance
`requisito-mal-capturado`. When the PEND leaves the open state, the origin
accompanies the resolution:

- **PEND→RN promotion (destination a):** the provenance note of the new
  RN includes the origin — `> Promoted from PEND-NNN on <date> — origin:
  requisito-mal-capturado` — mechanism in `gm-requirements`.
- **PEND→CR (destination b):** the CR recorded in `CHANGE_REQUESTS.md`
  receives the field `**Origin:** requisito-mal-capturado`.

Invariant: a CR without the origin field = incomplete record — the
outcome metrics aggregation treats it as N/A, never invents.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-clarify` published in the kit covers the essential flow. This FULL
edition preserves the INTEGRAL twin (no minimum step removed) and adds the
FULL extras of the pipeline (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum had already consolidated the FULL content of the source.
