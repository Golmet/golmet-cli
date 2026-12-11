---
name: gm-legacy-guide
description: >-
   Generates docs/legacy/ - the human layer of the legacy for migrations and evolutives: overview by domains derived from the code, impact map (pitfalls + confirmed rules with teeth), per-domain guides as the confirmation surface of the CANDs (rule-by-rule detail with lifecycle) and a form for the client to answer the business rules (Confirma/Correcao/Nao e regra/Nao sei with write-back to RN/CR/PEND). Reads reverse + LEGACY_CONTEXT + DECISIONS + legacy code (read-only). Anti-hallucination: every technical fact traces to reverse, DECISIONS or code with path.
requires: [file, shell]
---


# gm-legacy-guide — The Human Layer of the Legacy

The reverse produces the **jury substrate** (CANDIDATES with anchors, COVERAGE,
LEGACY_CONTEXT — machine- and audit-readable). This skill produces the
**human layer**: organized prose so that (a) the operator CONFIRMS the extracted
rules and (b) anyone can understand and safely EVOLVE the legacy.

## Anti-hallucination rule (the heart)

**Every technical fact cited in the human layer traces to a source**:
a reverse artifact (CANDIDATES/REVERSE_REPORT/LEGACY_CONTEXT), the org's DECISIONS,
or real code with path. Prose without a source is the same poison as
reverse without evidence. **A business rule extracted from the legacy is born as a CAND**
(pending) — never a direct RN; graduation only happens with human
confirmation (Step 4).

## Reads (upstream)

- `reverse/CANDIDATES.md` (all CANDs: approved, pending, rejected)
- `reverse/REVERSE_REPORT.md` + `reverse/COVERAGE.md` + `reverse/UNKNOWNS.md`
- `support/LEGACY_CONTEXT.md` (stack, integrations, pitfalls)
- The org's `DECISIONS.md` (decisions with teeth: DEC-002 UTC-3 etc.)
- Legacy code (read-only — domain grouping, real paths)

## Generates (downstream) — `reverse/guide/` (the human layer lives in the legacy folder; **FILE names in English**, content in the client's language)

| Artifact | Role | Audience |
|---|---|---|
| `guide/OVERVIEW.md` | Orientation: what the system is, domains (derived from the code), how they talk to each other, where to start | everyone |
| `guide/IMPACT_MAP.md` | The mine map: global technical pitfalls + **confirmed** rules with teeth (penalty/money/tenants), classified 🔴🟡🟢 | whoever will touch it (mandatory before) |
| `guide/GUIDES/<domain>.md` | **The confirmation + evolutive surface**: domain narrative + ALL rules with lifecycle (✅ graduated RN-NNN / ⏳ pending CAND) + real files + evolutive scenarios | operator + implementer |
| `guide/FORMS/<domain>.md` | The client's form: each pending CAND as a question in client language with **FREE RESPONSE** (no multiple choice — the client writes; the agent classifies in the write-back) | the client/product owner |

## Never edits

- `reverse/*` and `CANDIDATES.md` (the ledger is the source of STATE — the skill reads and
  points; the confirmation write-back is done by the workflow in the conversation)
- REQUIREMENTS.md, charter, legacy code

## Capabilities

- `file` — read the substrate and code, write docs/legacy/
- `shell` — glob/grep in the legacy code (domain grouping, real paths)
- `ask` — confirmation mode (conversation) and scope decisions

## The 3 confirmation modes (ask in Step 2)

1. **Operator in the conversation**: batch per domain or one at a time
2. **Client via form**: generates `guide/FORMS/<domain>.md` for the client to answer and return
3. **Hybrid (recommended default)**: operator pre-triage (obvious rules → batch;
   rules only the client knows → form)

## The form write-back (fixed mapping — the CAND lifecycle)

| Client response | Write-back |
|---|---|
| **Confirma** | CAND `approved` → graduates to **RN-NNN** in REQUIREMENTS.md |
| **Confirma com correção** | RN is born with the **content corrected by the client** (the client's wording wins over the code) + the code↔intent divergence becomes a note — and if it requires a code change, the agent asks whether to record it as a **CR** |
| **Não é regra** | CAND `rejected` + question: the system does X by accident — record it as a **CR** (bug/client decision)? |
| **Não sei** | CAND → **PEND-XXX** in REQUIREMENTS.md (uncertainty recorded, never lost) |

(The first-column vocabulary is the fixed parseable enum read from returned forms — kept verbatim: Confirma / Confirma com correção / Não é regra / Não sei; EN glosses: Confirm / Confirm with correction / Not a rule / Don't know.)

The form uses the **fixed parseable vocabulary** (Confirma / Confirma com
correção / Não é regra / Não sei) so the read-back is deterministic.

## Workflow

### Step 1 — Derive the domains from the code (never invent)

Group the legacy code's controllers/features by prefix/folder
(e.g. `Scheduling*`, `WhatsApp*`, `Subscription*` → the Scheduling domain).
**The domain exists if and only if real code exists for it.**

### Step 2 — Join the CANDs per domain

For each domain, join the CANDs (any status) whose evidence
points to the domain's files. CANDs from unmapped files
stay in a "no domain assigned" block at the end (never discarded).

### Step 3 — OVERVIEW + IMPACT_MAP

OVERVIEW: narrative per domain + conversation map (only already
confirmed rules feed the "how they talk to each other" — pending ones do not assert).
IMPACT_MAP: technical pitfalls (LEGACY_CONTEXT + DECISIONS) + rules
**confirmed with teeth**, classified 🔴🟡🟢.

### Step 4 — GUIDES: rule-by-rule detail (the confirmation surface)

Per domain: narrative (end-to-end flow in prose) → real files →
**rules in 2 blocks**: ✅ already confirmed (graduated RN-NNN, prose +
evidence + date) and ⏳ pending (detailed CAND in business prose +
evidence + decision prompt). **Evolutive scenarios** per domain.

### Step 5 — FORMS (if the mode is client/hybrid)

Per domain: each pending CAND as a question in client language
(business prose; the technical anchor goes to the appendix), with **FREE
RESPONSE** — no multiple choice (the Confirm/Correct/Reject vocabulary is
workflow JARGON: never push it to the client). The response field is
open; the agent classifies in the write-back.

### Step 6 — Write-back and regeneration (the agent classifies the free response)

Read the client's free response and CLASSIFY it into the workflow
vocabulary (the client writes freely; the class decision is the agent's,
documented):
- positive response, possibly correcting a detail → CAND `approved`
  (the RN is born with the content corrected by the client — the client's wording wins over the
  code) + the code↔intent divergence becomes a note; if it requires a code
  change, ask whether to record it as a **CR**
- negative response ("that's not how it should be") → CAND `rejected` +
  ask whether to record it as a **CR** (bug/client decision)
- uncertain response ("I don't know", "I need to check") → CAND → **PEND-XXX**
  (uncertainty recorded, never lost)
- no response in the returned form → the CAND stays pending (never invent)
**Regenerate the guides of the affected domains** (the confirmed rule changes from
⏳ to ✅ RN-NNN). Delta: reverse gained a new round → only the affected
domains regenerate.

## Negative scope

- Does not document a new feature (that is gm-howto post-`[done]`)
- Does not replace the jury (CANDIDATES/COVERAGE stay as they are)
- Does not create a domain without real code, nor a rule without a CAND (every rule in the
  human layer was born a CAND — the prose narrates, the ledger governs)

## Commit format

```
docs: human layer of the legacy for <product> (overview, impact map, guides)
```
