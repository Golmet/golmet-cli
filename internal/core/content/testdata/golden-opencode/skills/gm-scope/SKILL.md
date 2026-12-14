---
name: gm-scope
description: >-
   SCOPE_AGREEMENT.md — scope agreement with the client in business language: unifies scope, confirmed RNs, changes in progress and approval status. Updated on each new batch or approved CR.
requires: [file, write, grep]
---


# gm-scope — Scope Agreement with the Client

Generates `<Produto>/delivery/SCOPE_AGREEMENT.md` — a living document in
business language that serves as a commitment contract between
the technical team and the client.

## References

- RN/CR/PEND entities (content source): METHODOLOGY §7.2/§7.4/§7.3
- Workspace layout (`delivery/` folder): METHODOLOGY §2

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout — the output goes to
`delivery/SCOPE_AGREEMENT.md`.

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the legacy
path at the workspace root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Workspaces not yet adopted remain readable
during the transition.

## Path resolution (FULL)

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
**WRITING/GENERATING**, use always the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<Produto>/PROJECT_CHARTER.md` (identification, scope, risks)
- `<Produto>/REQUIREMENTS.md` (RNs, PENDs, decisions)
- `<Produto>/CHANGE_REQUESTS.md` (requested and approved changes; fallback: root)
- `<Produto>/CHANGELOG.md` (history of additions/changes)
- User-language documents (if any, for vocabulary)
- `<Produto>/delivery/SCOPE_AGREEMENT.md` (if it exists, for incremental merge; fallback: root)
- Writing T1 bases of the active pack (conditional — if present in `packs/<pack>/domains/`): `neurociencia-atencao-leitor` v1.0.0 (attention/engagement — opening hook, "you" self-reference, narrative transportation, fluency) and `clareza-textual` v1.0.0 (comprehension/usage — plain language, given-new order, referential ambiguity forbidden; counterweight: **clarity > informality**) — source of the voice Rule 5 criteria (IMP-024; ROUTE, DO NOT REPLICATE)

## Generates (downstream)

- `<Produto>/delivery/SCOPE_AGREEMENT.md`

## Never edits

- `REQUIREMENTS.md`
- `PROJECT_CHARTER.md`
- No technical or requirements document
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read upstream documents and write SCOPE_AGREEMENT.md
- **This skill does NOT declare `ask`:** without interactive questioning, content doubts are recorded as pending items in the document itself (section §6) — never invent approval or content.

## Error mode

`continue` — on failure, log a warning. It is a communication document and does
not block the technical flow.

## Algorithm

1. Read REQUIREMENTS.md, `CHANGE_REQUESTS.md`, CHANGELOG.md and the existing SCOPE_AGREEMENT.md (if any)
2. Translate RNs and changes into business language — no internal IDs visible in the main text (IDs only in the traceability section)
3. If the document exists, do an incremental merge (sections add items, approved CRs are reflected, resolved pending items are removed); if not, generate all template sections
4. Update the date and the version status (`proposed` | `active`)
5. Write `delivery/SCOPE_AGREEMENT.md`
6. Run `golmet validate` (post-write checkpoint) — or note the pending item if the kit is unavailable

## Commit format

```
docs: update scope agreement for <produto>
```

## Rules

1. **Business language** — NEVER use EARS, technical terms or internal
   IDs (RN-XXX) in the main text. Use clear paraphrases.
   Internal IDs go in a footnote or a separate column
   only in the traceability section.

2. **Target audience of the language:** the business stakeholder who approved
   the project — not the end user, not the developer.

3. **The latest version always replaces the previous one** — SCOPE_AGREEMENT.md
   is the most up-to-date document. It does not keep historical versions in
   the same file (CHANGELOG.md takes care of that).

4. **If it exists, do an incremental merge** — preserve the sections the
   client already approved, add only the new batch.

5. **Humanized voice and writing (IMP-024)** — in the main text, apply the
   principles of the writing T1 bases (conditional — active pack:
   `neurociencia-atencao-leitor` v1.0.0 — opening hook, "you" self-reference,
   narrative transportation; `clareza-textual` v1.0.0 — plain language,
   given-new order, referential ambiguity forbidden; **clarity >
   informality**): §1 opens with a narrative hook; §2 groups items that
   form a natural flow in short prose — bullets only for discrete items;
   §4 remains a TABLE (verifiability). **Humanization applies only to
   NEW content:** sections and items already approved by the client are NOT
   rewritten in the incremental merge.

## Template — SCOPE_AGREEMENT.md

```markdown
# Scope Agreement — [System Name]

> **Client:** [contractor name]
> **Last updated:** DD/MM/YYYY
> **Version status:** proposed | active

---

## 1. Project Objective

[short narrative with a hook — the client's situation and what the project changes in
their operation; beginning-middle-end in prose (IMP-024 — clarity > informality)]

## 2. What Will Be Delivered

### 2.1 [Theme/Feature 1]

[items that form a natural flow → short prose; discrete, comparable items
→ bullets in clear language]

### 2.2 [Theme/Feature 2]

- Scope item in clear language

## 3. What Is Not in Scope

- Out-of-scope item
- Out-of-scope item

## 4. Confirmed Business Rules

| # | Rule | Status |
|---|---|---|
| 1 | [description in business language] | ✅ confirmed |
| 2 | [description in business language] | 🔄 changed on DD/MM |

> The technical details of each rule are in REQUIREMENTS.md.

## 5. Changes in Progress

| # | Change | Status | Date |
|---|---|---|---|
| — | No pending change | — | — |

## 6. Pending Items and Future Decisions

| Item | Expected by |
|---|---|
| [pending item](/question) | [date or empty] |

## 7. Risks and Assumptions

- [assumption/risk relevant to the client]

---

> This document is sent to the client for reading and verbal approval.
> It does not replace a formal contract — it is a continuous alignment tool.
```

## Sections that change on each run

On the first run, generate all template sections.
On subsequent runs (incremental merge):

- **§2 and §4** — add new items without removing the existing ones.
  If an RN was changed by a CR, mark it as `🔄 changed` instead of
  rewriting.
- **§5** — CRs with `pending` status enter as pending; `approved` CRs
  enter as "in implementation"; `implemented` CRs are
  moved to the CHANGELOG (§4 section with `✅ confirmed` status).
- **§6** — PENDs resolved since the last run are removed
  (`> state: resolved → ...` directive in the source).

## Example of §4 (RNs in business language)

```markdown
## 4. Confirmed Business Rules

| # | Rule | Status |
|---|---|---|
| 1 | Every registered client must have a linked responsible party | ✅ confirmed |
| 2 | The system must validate the responsible party's document at registration | ✅ confirmed |
| 3 | When an appointment is scheduled, the client receives a notification with the date | ✅ confirmed |
| 4 | Appointments can be recorded offline and sync automatically | 🔄 changed on DD/MM |
```

## Edge Cases

- **First run** — generate all template sections; do not leave empty sections without the placeholder.
- **Implemented CR** — move the change to the confirmed-changes section with `✅ confirmed` status and remove it from pending.
- **Pending CR** — keep it as pending; do not anticipate approval.
- **RN changed by a CR** — mark `🔄 changed on DD/MM` instead of rewriting the line.
- **PEND resolved since the last run** — remove it from the pending section.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing.

## Convergence with the minimum twin (FULL)

The minimum twin `gm-scope` published in the kit covers the essential flow (legacy
path fallback rule preserved inline). This FULL edition adds the
explicit path resolution section (module folder map) and
keeps ALL the minimum content, with no removals.
