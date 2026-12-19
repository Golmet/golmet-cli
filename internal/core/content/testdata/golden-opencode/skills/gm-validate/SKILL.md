---
name: gm-validate
description: >-
   Walks the project document graph and validates integrity: RN without an expected downstream, broken ID, approved CR without reflection. Generates the VALIDATION_REPORT.md report. Supports the --fix flag for auto-correction. Use when the user asks for "validar integridade", "checar a DAG", "validar referências cruzadas" or "validação do módulo".
requires: [file, glob, grep, shell]
---


# gm-validate — Integrity Validation

Walks the project document graph and validates the integrity of the
references and coverage. Generates `<module>/<project>/quality/VALIDATION_REPORT.md`.

## Step 0 — Deterministic pre-scan (R4)

Before reading the module, run the deterministic validator and consume its
findings — the mechanical grammar checks come ready as evidence; judgment
(cat. 1, 3, 4) remains agentic. The scanner was absorbed by the kit core
(`internal/core/scan`) — the retired gm-scan.mjs script no longer exists:

```
golmet validate <module-root> --json    # CLI — exit 1 = hard violations (strict by default)
gm_validate {workspace: <module-root>}  # MCP tool — same engine
```

- Output: findings JSON — every finding carries `rule` (H1–H10/S1–S6),
  `severity` (`error|warning|info` — lowercase, kit-wide vocabulary),
  `file` + `line`, `entity`, `id`, `message` and an actionable `fix`.
- `H2`/`H10` = cat. 2 ready (broken IDs and unresolvable cross-references);
  `H5`–`H9` = front matter, state-grammar and staleness checks, all
  deterministic.
- Cat. 1 candidates (does the RN involve data/API/UI?) remain YOUR
  judgment: locate the RN in DATA_MODEL/API_CONTRACTS/UI_SPEC via `grep`
  before reporting — the engine does not resolve downstream coverage.
- Warnings (`S1` overdue propagation, `S2` hash ≠ HEAD, `S6` pending
  entries registered in PROPAGATION_STATUS.md) = bonus findings — report
  them; they do not fail the gate.
- Confidence calibration (workflow step 4, CONFIDENCE_REPORT) remains
  agentic — scan the markers yourself (UTF-8) and pair them with the
  validate findings.
- Re-run validate before writing the report; the findings JSON is
  evidence — never hand-edit generated artifacts.

## References

- Document graph: `docs/CONSTITUTION.md §15`
- Primary data source: `docs/CONSTITUTION.md §6`
- Error strategy: `docs/CONSTITUTION.md §10`

## Path resolution (IMP-011)

Module artifacts follow the structure with subfolders (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`reverse/`:** REVERSE_REPORT_*.md, REVERSE_STATE.md, CANDIDATES.md, COVERAGE.md (IMP-142); a large system may be partitioned — `reverse/<BC>/` with the same files per Bounded Context + `reverse/reverse-index.md` as TOC (IMP-143). Resolve CANDIDATES/COVERAGE/reports by glob `reverse/**/...` (covers flat AND staged)
- **`migration/` (optional):** MIGRATION_PLAN.md, PARITY_CHECKLIST.md, DATA_MAP.md (IMP-142)
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the legacy path
at the module root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- All the documents existing in `<module>/<project>/` — at the root (REQUIREMENTS.md, DECISIONS.md) and in the IMP-011 subfolders (specs/DATA_MODEL.md, specs/API_CONTRACTS.md, specs/ERROR_CATALOG.md, specs/UI_SPEC.md, quality/TRACEABILITY.md, support/CHANGE_REQUESTS.md), with fallback to the root in pre-IMP-011 modules

## Generates (downstream)

- `<module>/<project>/quality/VALIDATION_REPORT.md` (report, does not alter other docs)
- `<module>/<project>/quality/CONFIDENCE_REPORT.md` (confidence report — see its own section)

## Never edits

- No source document (it is read-only, except with the `--fix` flag)

## Tools

- `read` (read all the project documents)
- `grep` (search for ID references)
- `write` (write VALIDATION_REPORT.md)
- `question` (confirm corrections, if applicable)

## Error mode

`strict` — if validation fails, the commit must not proceed.

## Commit format

```
docs: run validation for <project>
```

## Workflow

1. Read all the project documents
2. Validate each category below
3. Generate `quality/VALIDATION_REPORT.md` with the results
4. **Scan the module artifacts** (REQUIREMENTS.md and `specs/`) for confidence markers (🟢/🟡/🔴 and `**Confidence:**`) — **read the files in UTF-8** (scanning in ANSI encoding/default `Get-Content` masks the emojis and falsely reports "0 markers" in a calibrated module) and generate `quality/CONFIDENCE_REPORT.md` with: count per document, overall percentage per artifact — formula `(🟢 + 0.5×🟡)/total` — and the list of 🔴/Low with links to the corresponding PEND-XXX. Module without markers → report with the warning "no confidence calibration (reverse analysis not applied)" — **never fail the gate because of this**. Legacy pt-BR artifacts use `**Confiança:**` — treat as identical to `**Confidence:**`.

Note: the "ADR without Decisor field" category treats the `Decider:` field
as **optional for old ADRs** (pre-IMP-010). Validation only
flags it as a warning, without blocking the pipeline or requiring retroactive
correction.

## Validation Categories

### 1. RN without expected downstream

For each RN in REQUIREMENTS.md, check:
- If the RN involves persisted data → it must have an entry in DATA_MODEL.md
- If the RN involves an API → it must have an entry in API_CONTRACTS.md
- If the RN involves an interface → it must have an entry in UI_SPEC.md

**Severity:** warning (non-blocking, may be intentional)

### 2. Reference to a nonexistent ID

Search all the documents for references to `RN-XXX`, `CR-XXX`, `ADR-NNN` (legacy: `DEC-XXX`),
`PEND-XXX` and check whether the ID exists in the source document.

**Severity:** error (blocking — broken reference)

### 3. Approved CR without reflection

For each CR with status `approved` in CHANGE_REQUESTS.md, check whether
the affected RN has already been updated in REQUIREMENTS.md and whether the marked downstreams
were re-propagated.

**Severity:** error (blocking — approved change not implemented)

### 4. Obsolete DEC not marked

For each DEC in DECISIONS.md, check whether there is a cross-reference to
another DEC that supersedes it. If a more recent DEC addresses the same topic,
the old one must be `superseded`.

**Severity:** warning

### 5. ADR without Decisor field

For each ADR in DECISIONS.md, check whether the `Decider:` field exists.
ADRs created before the IMP-010 fix may not have the field — in that
case, record it as an **observation** (warning) and move on. Do not
treat it as a blocking error and do not require retroactive filling.
If the field exists but is empty or `Not informed`, also record it
as a warning.

**Severity:** warning

### 6. New tables without audit columns (if required by CONSTITUTION.md)

For each table in DATA_MODEL.md marked as **new** (not reused from the legacy), check whether the audit columns defined in the project's CONSTITUTION.md are present. If CONSTITUTION.md does not define audit columns, this validation is skipped.

**Severity:** error (blocking — audit columns are mandatory when defined in CONSTITUTION.md)

### 7. Missing mandatory compliance (IMP-102)

If the module's PROJECT_CHARTER.md contains `compliance: true` (product handles personal data), check whether `specs/COMPLIANCE.md` exists (fallback: root, pre-IMP-011 modules).

- `compliance: true` and artifact absent → **finding "mandatory compliance missing"**
- Artifact present → check whether axis 1 clearly declares whether the product handles personal data (empty/placeholder artifact is also a finding)
- No flag in the charter (pre-IMP-102 modules or product without personal data) → N/A, no finding
- Corrective skill: `gm-compliance` (via `@gm-compliance-orchestrator`)

**Severity:** error (blocking — personal data in production without an LGPD check)

### 8. Approved candidate without RN (IMP-142)

For each candidate with status `approved→RN-NNN` in the `reverse/**/CANDIDATES.md` files (flat or per-BC — IMP-143),
check whether the RN-NNN exists in REQUIREMENTS.md and carries the provenance of the
candidate (evidence/reverse). Product without `reverse/` → N/A.

**Severity:** error (blocking — approved candidate without graduation to RN)

### 9. Reverse-origin RN without candidate (IMP-142)

For each RN in REQUIREMENTS.md with reverse engineering provenance
(reference to `reverse/REVERSE_REPORT` or evidence from the report), check whether
a corresponding candidate exists in `reverse/**/CANDIDATES.md` (flat or per-BC — IMP-143). Product without
`reverse/` → N/A.

**Severity:** error (blocking — RN without a tracked origin in the live queue)

### 10. reverse/ without COVERAGE.md (IMP-142)

If the product has `reverse/` with reports but no `COVERAGE.md`
(glob `reverse/**/COVERAGE.md` — flat or per-BC, IMP-143), coverage is not
comparable across rounds (KNOWLEDGE.md v1.2.0 P-11). Corrective skill:
`gm-restructure` (reverse-layer mode generates the retroactive one).

**Severity:** warning

### 11. Old pending items in the candidate queue (IMP-142)

`pending` candidates in the `reverse/**/CANDIDATES.md` files (flat or per-BC — IMP-143) with no status change for 2+
rounds (or more than 30 days since the last movement) are re-flagged
for the `gm-doc` follow-up (KNOWLEDGE.md AP-10 — a queue without owner/movement is an
anti-pattern). Product without `reverse/` → N/A.

**Severity:** warning

### 12. Anti-gigantism of the reverse/ layer (IMP-143)

Two checks, both **warning** (they never block — sharding is born in the next reverse):

- **Documented trigger but flat layout:** the report (`REVERSE_REPORT_*`) or the
  `REVERSE_STATE.md` records the sharding trigger hit (`>3 BCs` / `>80 tables` /
  `>60 endpoints` / projection `>1,500 lines`) and the `reverse/` layout remains flat
  (no `reverse/<BC>/` folders) → warning `shard per BC recommended (IMP-143)`.
- **Staged without `reverse-index.md`:** `reverse/` with per-BC folders (staged) and
  `reverse/reverse-index.md` absent → warning
  `reverse-index.md missing — non-selective downstream reading (IMP-143)`.

### 13. Visual capture integrity (IMP-144)

Three checks on the runtime visual capture layer (`reverse/UI_CAPTURE.md` +
`reverse/ui/**`):

- **Nonexistent PNG:** reference to a PNG file in `reverse/UI_CAPTURE.md` whose
  file does not exist in `reverse/ui/**` (resolve the paths relative to the
  manifest) — broken visual evidence.
- **PII image without marking:** screenshot listed in the manifest and cited as
  evidence (in candidates/report) containing possible personal data without the
  `⚠️ PII` marking on the corresponding manifest line.
- **No capture:** product without `reverse/UI_CAPTURE.md` AND without `reverse/ui/` →
  N/A (visual capture is optional — it is never a finding).

**Severity:** error (referenced PNG nonexistent) | warning (image without
PII marking) | N/A (no capture). Personal data triage:
`gm-compliance` — never opine on handling.

### 14. Reverse aggregates with unmarked PII ⚠️ (IMP-146)

In the `reverse/**/REVERSE_REPORT_*.md` reports (flat or per-BC — IMP-143),
for each aggregate of section §2 (Data Model), check whether fields whose name matches
PII patterns (`Cpf`, `Cnpj`, `Email`, `Telefone`/`Celular`, `Endereco`/
`Endereço`, `DataNascimento`, `NumeroCartao`/card and variants) carry the
tag `⚠️ PII`. Sensitive field without the tag → finding (pre-standardization
report earlier than IMP-146 or omission of the orchestrator's Slice 2). Product without
`reverse/` → N/A. Personal data triage: `gm-compliance` — never
opine on handling.

**Severity:** warning (never error — reports are append-only, IMP-146;
the marking applies to new rounds).

## Resilience to missing documents

If TRACEABILITY.md does not exist (basic tier), skip the validations that depend
on it (approved CR without reflection, RN without downstream). Validate only what
exists.

## Template — VALIDATION_REPORT.md

```yaml
---
project: <NAME>
module: validation
audience: [technical]
status: draft
---
```

```markdown
# Validation Report — [System Name]

> **Date:** DD/MM/YYYY
> **Result:** ✅ Approved | ⚠️ Approved with reservations | ❌ Rejected

---

## Summary

| Category | Errors | Warnings | Status |
|---|---|---|---|
| RN without expected downstream | 0 | 2 | ⚠️ |
| Reference to a nonexistent ID | 1 | 0 | ❌ |
| Approved CR without reflection | 0 | 0 | ✅ |
| Obsolete DEC not marked | 0 | 1 | ⚠️ |
| ADR without Decisor field | 0 | 1 | ⚠️ |
| New tables without audit columns | 0 | 0 | ✅ |
| Missing mandatory compliance | 0 | 0 | ✅ |
| Approved candidate without RN (reverse/) | 0 | 0 | ✅ |
| Reverse-origin RN without candidate | 0 | 0 | ✅ |
| reverse/ without COVERAGE.md | 0 | 0 | ✅ |
| Old pending items in the candidate queue | 0 | 0 | ✅ |
| reverse/ anti-gigantism (IMP-143) | 0 | 0 | ✅ |
| Visual capture integrity (IMP-144) | 0 | 0 | ✅ |
| Reverse aggregates with unmarked PII (IMP-146) | 0 | 0 | ✅ |

---

## 1. RN Without Expected Downstream

| RN | Missing downstream | Suggestion |
|---|---|---|
| RN-012 | UI_SPEC | RN involves a user interface |

---

## 2. Reference to a Nonexistent ID

| File | Line | Reference | Problem |
|---|---|---|---|
| API_CONTRACTS.md | 45 | RN-999 | RN not found in REQUIREMENTS.md |

---

## 3. Approved CR Without Reflection

| CR | RN | Affected downstreams | Status |
|---|---|---|---|
| CR-001 | RN-001 | DATA_MODEL | ❌ Not reflected |

---

## 4. Obsolete ADR Not Marked (legacy: DEC)

| ADR | Topic | Most recent ADR | Action |
|---|---|---|---|
| ADR-001 | Authentication | ADR-005 | Mark ADR-001 as Superseded |

---

## 5. ADR Without Decisor Field

| ADR | Field | Severity | Action |
|---|---|---|---|
| ADR-001 | Decisor missing | warning | Fill in if the author is known; otherwise, keep it and proceed |

---

## 6. New Tables Without Standard Audit Columns

| `<table>` | Missing columns | Severity | Action |
|--------|-----------------|------------|------|
| `TABELA_EXEMPLO` | CTR_DTH_INC, CTR_USU_INC | error | Re-run gm-datamodel |

---

## 7. Findings per Document

| Document | Findings | Severity | Corrective skill |
|-----------|---------|------------|-----------------|
| DATA_MODEL.md | 1 error (RN-999), 1 warning | 🔴 error | gm-datamodel |
| API_CONTRACTS.md | 1 warning (RN-012 without UI) | 🟡 warning | gm-apicontracts |
| UI_SPEC.md | — | ✅ ok | — |
| ARCHITECTURE.md | — | ✅ ok | — |
| REQUIREMENTS.md | 1 warning (RN-015 orphaned) | 🟡 warning | gm-requirements |
| DECISIONS.md | 1 warning (ADR-001 without Decisor) | 🟡 warning | gm-requirements |
| reverse/CANDIDATES.md | 1 error (approved without RN), 1 warning (old pending) | error | gm-doc / gm-requirements |


---

## 8. Approved Candidate Without RN (reverse/)

| Candidate | Pointed RN | Problem |
|---|---|---|
| #3 (CANDIDATES.md) | RN-021 | RN does not exist in REQUIREMENTS.md |

---

## 9. Reverse-Origin RN Without Candidate

| RN | Provenance | Problem |
|---|---|---|
| RN-014 | reverse/REVERSE_REPORT_2026-10-01 | No corresponding candidate in CANDIDATES.md |

---

## 10. reverse/ without COVERAGE.md

| Product | Detail |
|---|---|
| <name> | reverse/ with N reports, COVERAGE.md missing — coverage not comparable (P-11) |

---

## 11. Old Pending Items in the Candidate Queue

| Candidate | Status | Last movement | Action |
|---|---|---|---|
| #7 (CANDIDATES.md) | pending | 2026-09-01 (3 rounds) | Re-flag in gm-doc |

---

## 12. Anti-Gigantism of the reverse/ Layer (IMP-143)

| Check | Product | Detail | Severity |
|---|---|---|---|
| Documented trigger, flat layout | <name> | N BCs / N tables / N endpoints in the report — shard per BC recommended | warning |
| Staged without reverse-index.md | <name> | reverse/<BC>/ present, reverse-index.md missing | warning |

---

## 13. Visual Capture Integrity (IMP-144)

| Check | Reference | Problem | Severity |
|---|---|---|---|
| Nonexistent PNG | `reverse/ui/servicos-novo/erro-validacao-mobile.png` | Cited in UI_CAPTURE.md, file missing in reverse/ui/ | error |
| PII image without marking | client listing (UI_CAPTURE.md) | Cited in a candidate without `⚠️ PII` on the manifest line | warning |

---

## 14. Reverse Aggregates with Unmarked PII (IMP-146)

| Report §2 — Aggregate | Field | Problem | Severity | |---|---|---|---|
| reverse/REVERSE_REPORT_2026-09-19.md — ClienteAgendamento | `email` | Without the `⚠️ PII` tag (pre-standardization) | warning |
```

## Findings per Document section

Always include the `## 7. Findings per Document` section in the report.
For each document with findings, list:
- **Document:** file name
- **Findings:** list of problems found (with reference to the line/section of the previous category)
- **Severity:** `error` (blocking) or `warning` (non-blocking)
- **Suggested corrective skill:** name of the Phase 1/2 skill that must be re-run to fix it

| Severity | Action |
|------------|------|
| `error` | Mandatory re-run of the corrective skill before proceeding |
| `warning` | Re-run recommended; may proceed with a reservation |

## Confidence Report (CONFIDENCE_REPORT.md)

Generated from the 🟢/🟡/🔴 markers and `**Confidence:**` present in REQUIREMENTS.md and in the `specs/` artifacts. Legacy pt-BR artifacts use `**Confiança:**` — treat as identical to `**Confidence:**`:

| Artifact | 🟢 | 🟡 | 🔴 | Overall percentage |
|---|---|---|---|---|
| REQUIREMENTS.md | 12 | 3 | 1 | (12 + 0.5×3)/16 = 84% |

- **Overall percentage per artifact:** formula `(🟢 + 0.5×🟡)/total`.
- **List of 🔴/Low** with links to the corresponding PEND-XXX (an RN induced with Low confidence not validated by a human follows IMP-094 — PEND).
- **Module without markers:** issue the report with the warning `⚠️ No confidence calibration (reverse analysis not applied)` — warning, never a gate failure.

### Disguised-🟢 anti-audit (Jev, optional)

- In step 4, in addition to the marker grep, the statements marked 🟢 (or a sample, if >20) go to the `@gm-jev-classifier` with a question like "is there inference language (probably/must/appears) or missing evidence in this statement?" — criteria: `{evidencia_direta, linguagem_inferencia, sem_evidencia}`.
- The result becomes a **column** in the CONFIDENCE_REPORT (e.g., `🟢⤵ Jev suggestion: downgrade (p=0.4)`) — **it never edits the source artifact**; reclassification belongs to a human/reverse re-run.
- Jev is **optional** — never a blocking gate; if unavailable/it fails, generate the report without the column and record the warning in the CONFIDENCE_REPORT.

## Flag --fix

If the user passes `--fix`, the following automatic corrections are applied:

1. Orphan IDs (reference to a nonexistent ID) → remove the reference
2. Obsolete DECs → mark as `superseded` with a reference to the most recent DEC

**Never** auto-correct:
- RN without downstream (may be intentional)
- Approved CR without reflection (requires human action)

## Edge Cases

- **Missing document** — skip the validations that depend on it; validate only what exists.
- **Pre-IMP-011 module** — resolve paths with fallback to the root before reporting "missing document".
- **`--fix`** — only auto-corrects structural items; never an RN without downstream nor an approved CR without reflection.
- **No findings** — issue an `✅ Approved` report; do not invent problems to fill the report.
- **Old ADR without a registered decisor** — warning only; do not block nor require retroactive correction.
- **Module without confidence markers** — generate CONFIDENCE_REPORT.md with the warning "no confidence calibration (reverse analysis not applied)"; this NEVER fails the gate (markers only exist when reverse engineering has been applied).
- **Product without `reverse/`** — categories 8-12 and 14 (IMP-142/IMP-143/IMP-146) become N/A and generate no finding; `--fix` never applies categories 8-11 (candidate graduation is a human decision).
- **Product without visual capture** (without `reverse/UI_CAPTURE.md` and without `reverse/ui/`) — category 13 (IMP-144) becomes N/A; capture is optional and NEVER fails the gate.
- **Pre-IMP-146 reverse report** (§2 without PII marking): category 14 reports a warning with the note "pre-standardization" — it NEVER requires rewriting the report (append-only — IMP-146 errata convention); the marking applies to new rounds.
- **Flat `reverse/` of a small/medium system** — valid layout (IMP-143); category 12 only triggers with the gigantism trigger DOCUMENTED in the report/STATE — never by the skill's own estimate.
