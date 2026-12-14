---
name: gm-compliance
description: >-
   LGPD checklist in specs/COMPLIANCE.md with the 10 axes (survey, legal basis, consent, minimization, retention, data subject rights, security, records, third parties, internationalization), gap plan and RN/CR candidates.
requires: [file, glob, grep, write, ask]
---


# gm-compliance — Workspace Data Protection Checklist

Generates `<Product>/specs/COMPLIANCE.md` — the product's data protection
compliance record, filled from the RNs, the data
model and the API contracts. Pragmatic: covers what a software
product needs to answer to an inspector or a data subject — it is not legal advice.

**Reference implementation: LGPD (Lei 13.709/2018 — Brazil).** Adapt the
cited articles to the data protection legislation of the product's jurisdiction;
the structure of the 10 axes holds for any regime.

## References

- LGPD (Lei 13.709/2018) — legal basis articles (Art. 7), sensitive (Art. 11),
  data subject rights (Art. 18), security (Art. 46), impact report (Art. 38)
- Optional `compliance` charter field (trigger): METHODOLOGY §7.1

## Path resolution

- **Workspace root:** PROJECT_CHARTER.md, REQUIREMENTS.md
- **`specs/`:** COMPLIANCE.md (this artifact), DATA_MODEL.md, API_CONTRACTS.md, UI_SPEC.md, SECURITY.md
- **Fallback rule:** when READING, try `specs/<artifact>.md`; if absent, root. When WRITING, always `specs/`.

## Reads (upstream)

- `<Product>/PROJECT_CHARTER.md` — `compliance: true` flag (trigger) and product context
- `<Product>/REQUIREMENTS.md` — RNs (§6 Data and Fields indicates personal data)
- `<Product>/specs/DATA_MODEL.md` — tables/columns that persist personal data
- `<Product>/specs/API_CONTRACTS.md` — endpoints exposing personal data
- `<Product>/specs/UI_SPEC.md` — acceptance/consent flows in the interface
- `<Product>/specs/SECURITY.md` — security controls already specified
- `<Product>/reverse/LEGACY_CONTEXT.md` — pre-existing processing (if any)

## Generates (downstream)

- `<Product>/specs/COMPLIANCE.md` — filled checklist

## Never edits

- REQUIREMENTS.md, DATA_MODEL.md, API_CONTRACTS.md or any source artifact
- `golmet.index.json` (the kit is the only writer)
- If an axis reveals a new RN or a change to a confirmed RN → record it as
  an **RN/CR candidate** at the end of the report and route it to
  `gm-requirements` (never edit requirements directly)

## Capabilities

- `file` — read charter, REQUIREMENTS and specs; locate workspace artifacts; write specs/COMPLIANCE.md
- `ask` — clarify processing questions with the operator (no native ask: ask in chat and STOP — never guess)

## Error mode

`interactive` — workspace without `compliance: true` in the charter → ask whether the
product processes personal data before generating (avoids a ghost COMPLIANCE.md).
Missing source artifact → fill the axis with `⚠️ Not verifiable
(<artifact> absent)` and continue; never invent an answer. Real legal doubt
(e.g. legal basis ambiguous between legitimate interest and consent) → mark
`❓ To decide` and recommend validation with the client's DPO/legal team — the skill
NEVER decides the legal basis alone when there is reasonable doubt.

## Algorithm

1. **Trigger** — read PROJECT_CHARTER.md: `compliance: true` present (or
   the operator explicitly asked)? If absent and the operator asked, proceed and
   recommend updating the charter at the end.
2. **Inventory** — sweep REQUIREMENTS.md (§6), DATA_MODEL.md, API_CONTRACTS.md
   and UI_SPEC.md and list EVERY personal data processing: table/column,
   endpoint, screen/flow. If nothing processes personal data, generate the COMPLIANCE.md
   with axis 1 = "Does not process personal data" and finish (a negative artifact counts
   as a record).
3. **Fill the 10 axes** of the checklist (below), each with status
   (✅ compliant / ⚠️ partial / ❌ gap / ❓ to decide / N/A) and evidence
   (`[artifact:section]`).
4. **Gap plan** — for each ❌/⚠️, list the suggested corrective action and
   who resolves it (new RN via gm-requirements, spec via the specs skills, client decision).
5. Write `specs/COMPLIANCE.md`.
6. Run `golmet validate` (post-write checkpoint) — or record the pending item if the kit is unavailable.

## The 10 axes of the checklist

1. **Survey** — does the product process personal data? Which categories
   (identification, contact, financial, location, service usage)?
   Does it include **sensitive** personal data (LGPD Art. 11: racial origin, religion,
   health, biometrics...)? Does the data subject include **minors** (specific
   guardian consent, Art. 14)?
2. **Legal basis per processing** — for each processing category,
   which Art. 7 basis (consent, legal obligation, contract
   performance, legitimate interest...)? Sensitive: only the Art. 11 bases.
3. **Consent** — when the basis is consent: **versioned** acceptance
   (which terms version the subject accepted, with timestamp)? **Granular**
   (separate purposes, not a single bundle)? **Revocable** (path as easy as giving)? Reference pattern: versioned acceptance with
   offline sync.
4. **Minimization and purpose** — does every collected field have a declared
   purpose? Is there collection "just in case it is needed one day" (violation of Art. 6, I and III)?
5. **Retention and disposal** — is a retention period defined per data item? What
   happens to the data after the relationship ends (deletion, anonymization)?
6. **Data subject rights (Art. 18)** — are there flows/endpoints for
   access, correction, deletion, portability and information about
   sharing? Which RN/spec covers each right?
7. **Security (Art. 46)** — encryption in transit/at rest for personal
   data? Role-based access control? Access log for personal data?
   (cross-check with SECURITY.md — do not duplicate, reference).
8. **Records** — is there a record of the processing operations (RTD — record of
   processing operations, Art. 37)? Is an impact report (RIPD/DPIA, Art. 38)
   needed (high-risk processing: sensitive, monitoring, scale)?
9. **Third parties and sharing** — is the data shared with
   processors (cloud, payment gateway, analytics)? Is there an operator contract (Art. 39)? Who is the **controller** and is there a **DPO/officer**
   (the client's or the organization's)?
10. **Internationalization** — does the data leave the country (international
    transfer, Art. 33)? To which jurisdiction and with which safeguard?

## Template — COMPLIANCE.md

```markdown
# Compliance — Data Protection — [System Name]

> **Date:** DD/MM/YYYY
> **Reference framework:** LGPD (Lei 13.709/2018) — adapt to the local jurisdiction
> **Trigger:** charter `compliance: true` | direct demand
> **Verdict:** ✅ Compliant | ⚠️ Compliant with gaps (N) | ❌ Non-compliant (N)

## 1. Processing survey

| Data | Category | Sensitive? | Where (table/endpoint/screen) | RN |
|---|---|---|---|---|

**Does the data subject include minors?** Yes | No
**Does the product process personal data?** Yes | No (negative artifact — record that the analysis was performed)

## 2. Legal basis per processing

| Processing | Legal basis (Art. 7/11) | Justification | Status |
|---|---|---|---|

## 3. Consent

| Axis | Status | Evidence |
|---|---|---|
| Versioned acceptance | | |
| Granular by purpose | | |
| Revocable | | |

## 4. Minimization and purpose
## 5. Retention and disposal
## 6. Data subject rights (Art. 18)
## 7. Security (Art. 46)
## 8. Records (RTD / RIPD)
## 9. Third parties and sharing
## 10. Internationalization

## Gap plan

| # | Axis | Gap | Corrective action | Resolved via |
|---|---|---|---|---|

## RN/CR candidates

- [list of findings that require a requirement change — route via gm-requirements]
```

## Commit format

```
docs: compliance data-protection check for <product>
```

## Edge Cases

- **Product does not process personal data** — generate the negative artifact (axis 1 +
  declaration); it records that the analysis was performed and sustains the
  `golmet validate` checkpoint.
- **Charter without the `compliance` flag** — ask the
  operator before generating; if yes, recommend adding `compliance: true`.
- **Personal data in the legacy** — cross-check with LEGACY_CONTEXT.md; pre-existing
  processing enters the inventory tagged "legacy".
- **Non-applicable axis** — mark N/A with a 1-line justification
  (e.g. no international transfer).
- **Conflict between SECURITY.md and this checklist** — do not decide; record
  it in the gap plan and flag it to the profile's specs skills.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing.

## Convergence with the minimum twin (FULL)

The minimum twin `gm-compliance` published in the kit covers the essential flow (legacy
path fallback rule preserved inline). This FULL edition adds the
explicit path resolution section (module folder map) and
keeps ALL the minimum content without removals.
