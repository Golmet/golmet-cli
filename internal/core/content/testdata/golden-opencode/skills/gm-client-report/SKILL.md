---
name: gm-client-report
description: >-
   Generates delivery/CLIENT_REPORT_<period>.md — periodic report for the client in business language: deliveries of the period, work in progress, client decision pendings and scope changes (by CR Origin — IMP-099). Read-only on inputs; technical IDs only in the appendix. Continue mode (missing data = declared N/A).
requires: [file, write, glob, grep, ask]
degrades: [edit, shell, webfetch]
---


# gm-client-report — Periodic Report for the Client

Generates `<module>/<project>/delivery/CLIENT_REPORT_<period>.md` — a
periodic report in **business language** for the client: deliveries of the
period, work in progress, pending decisions and scope changes. Closes the
orphan artifact `CLIENT_REPORT_*.md` of the module structure (IMP-011).

## Path resolution (IMP-011)

- **`delivery/`:** SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md (this artifact), feature files (IMP-093)
- **`support/`:** CHANGE_REQUESTS.md
- **Fallback rule:** when READING, new path first; root as fallback (pre-IMP-011 modules). When WRITING, always `delivery/`.

## Reads (upstream)

- `<module>/<project>/delivery/SCOPE_AGREEMENT.md` — confirmed RNs and approval status (fallback: root)
- `<module>/<project>/delivery/CLIENT_REQUIREMENTS.md` — current business-only view (fallback: root)
- `<module>/<project>/delivery/**/RN-NNN — <title> — Feature.md` — metadata: `status` in the front matter, `entregue_em` (recursive glob; fallback `— Tasks.md` IMP-092)
- `<module>/<project>/support/CHANGE_REQUESTS.md` — CRs of the period with `Origin:` (IMP-099)
- Output of the golmet kit progress dashboard (`progress`, block **E. Outcome** — IMP-099): open/resolved PENDs, CRs by origin, delivered features and pending drift-check. If the dashboard was not run in this session, recommend running it first — or derive the same data directly from the artifacts (same sources as the progress dashboard).
- `<module>/<project>/REQUIREMENTS.md` — PEND provenance (for client language)
- T1 writing bases of the active pack (conditional — if they exist in `packs/<pack>/domains/`): `neurociencia-atencao-leitor` v1.0.0 (attention/engagement — opening hook, self-reference "you", narrative transportation, fluency) and `clareza-textual` v1.0.0 (comprehension/usage — plain language, given-new order, referential ambiguity forbidden; counterweight: **clarity > informality**) — source of the writing criteria for the section "In client language" (IMP-024; ROUTE, DO NOT REPLICATE)

## Generates (downstream)

- `<module>/<project>/delivery/CLIENT_REPORT_<yyyy-MM>.md` — one file per
  period (default: current month `yyyy-MM`; the operator may pass an
  arbitrary period, e.g.: `CLIENT_REPORT_2026-Q4.md`)

## Never edits

- Any input — SCOPE_AGREEMENT, CLIENT_REQUIREMENTS, Feature.md,
  CHANGE_REQUESTS, REQUIREMENTS are **read-only** for this skill
- Technical IDs in the executive body — RN-XXX/CR-XXX/PEND-XXX stay in the
  technical appendix, never in the "In client language" section

## Tools

- `file` (read the inputs)
- `glob` (locate Feature.md and previous reports)
- `grep` (search status, entregue_em, CR origin)
- `write` (write only the CLIENT_REPORT)
- `ask` (confirm the period and the highlighted facts)

## Error mode

`continue` — missing input → the corresponding section comes out as "no
data in the period", never invented. Feature.md without front matter
`status` → treat it as "in progress" with a note. Missing data →
declared `N/A (no data)` (IMP-099), never an estimated number.

## Algorithm

1. **Period** — confirm with the operator (one question if ambiguous):
   default current month (`yyyy-MM`); accept an arbitrary period.
2. **Collect deliveries** — glob of `delivery/**/*Feature.md` (fallback
   `— Tasks.md`); filter those with `entregue_em` within the period; for
   each one, extract the functional description from the RN-NNN — Analise-Funcional.md.
3. **Collect work in progress** — features of the period with status
   `in_progress`/`approved` (not delivered); CRs of the period by status and
   `Origin` (requisito-mal-capturado, evolucao, bug, decisao-cliente).
4. **Collect pending decisions** — open PENDs awaiting the client
   (from progress/REQUIREMENTS) — these are **action requests to the client**,
   highlighted at the top.
5. **Write in business language** — executive section "In client
   language" without technical IDs; technical appendix with the
   traceability table (feature → RN → status). Humanized writing (IMP-024):
   open the period with a hook (what changed in the client's operation), write
   for the reader ("you/your operation") and prefer ONE NARRATIVE PARAGRAPH per
   front over dry bullet lists — the "Overview" table and the appendix
   technical stay as they are (scanning and traceability). Clarity >
   informality: no ambiguous reference, each front named by its proper
   name. Sources of the criteria (conditional — active pack): T1
   `neurociencia-atencao-leitor` v1.0.0 + T1 `clareza-textual` v1.0.0.
6. **Compare with the previous report** (if it exists, same name pattern) —
   do not repeat deliveries already reported; highlight PEND/CR variation.
7. Write `delivery/CLIENT_REPORT_<period>.md` and report the path.

## Template — CLIENT_REPORT_<period>.md

```yaml
---
project: <NAME>
module: client_report
audience: [business]
status: final
period: <yyyy-MM>
---
```

```markdown
# Project Report — [System Name] — [period]

> **Client:** [contracting party name]
> **Period:** DD/MM to DD/MM/YYYY
> **Generated on:** DD/MM/YYYY

## ⚡ We need you

[decisions/definitions awaiting the client — empty = "no pending
decision in this period"]

## In client language

### Delivered in this period
[1 narrative paragraph per delivered front — what the client's operation
gained and how the day-to-day changes; limit: 1 paragraph per front (IMP-024).
A discrete and comparable item can become a bullet]

### In progress
[short paragraph or bullets — what is advancing and the forecast]

### Scope changes
[change requested/approved in business language — origin: client
  request | adjustment on our side | correction]

## Overview

| Front | Status |
|---|---|
| [scope theme] | ✅ done / 🔄 in progress / ⏸️ awaiting decision |

---

## Technical appendix (traceability)

| Feature | RN | Status | Delivered on |
|---|---|---|---|
| RN-010-M1 | RN-010 | done | 12/10/2026 |
```

## Commit format

```
docs: client report <period> for <project>
```

## Edge Cases

- **Period without deliveries** — report honestly: "no delivery
  completed in the period" + what advanced; never disguise work in
  progress as a delivery.
- **Report for the period already exists** — ask: overwrite (same period,
  revision) or generate a revision with a suffix? Never overwrite without confirming.
- **CR of origin `requisito-mal-capturado`** — in the executive body, present
  it as "an adjustment to the understanding of the requirement" (no blame
  tone); the technical classification stays only in the appendix/CHANGE_REQUESTS.
- **PEND of our origin vs. the client's** — only PENDs awaiting the client
  enter "We need you"; the others go in the overview as
  "being handled by the team".
- **Multi-repository (unified product)** — the report is for the PRODUCT
  (unit = product); do not split sections by repo, only by theme/functionality.
