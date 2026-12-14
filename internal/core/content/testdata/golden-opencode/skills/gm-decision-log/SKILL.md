---
name: gm-decision-log
description: >-
   Formalizes decisions in DECISIONS.md (ADR-NNN, MADR format) with incremental merge, RN/PEND traceability, supersede and immutable legacy DEC-XXX entries. Strict mode.
requires: [file, write, grep, glob, ask]
---


# gm-decision-log — Decision Log

Formalizes requirement decisions in `<module>/<project>/DECISIONS.md`
with incremental merge (never deletes existing decisions). Each entry
has a stable ID (ADR-NNN, MADR format — same template as `gm-requirements`)
and traceability to the affected RNs and PENDs.

## References

- ADR-NNN IDs: `CONSTITUTION.md §1` (pre-migration `DEC-XXX` entries = immutable legacy — never renumber)
- DECISIONS.md: module-root artifact (Phase 1 — Requirements)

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

**Fallback rule (transition):** when **READING** an artifact, check the
new path first; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/REQUIREMENTS.md` (existing RNs, PENDs)
- `<module>/<project>/DECISIONS.md` (existing decisions — incremental merge)
- `<module>/<project>/support/CHANGE_REQUESTS.md` (if it exists — verify linked CRs)
- Local operator profile (if the engine has one configured) — default source of the **Decider** field; missing file → ask the operator (manual fallback)

## Generates (downstream)

- `<module>/<project>/DECISIONS.md` (incremental merge — adds the new entry)

## Never edits

- Technical artifacts (DATA_MODEL, API_CONTRACTS, UI_SPEC, etc.)
- `REQUIREMENTS.md` (reads it for traceability, but does not alter it)
- Existing decision entries in DECISIONS.md (incremental merge, never overwrites)

## Capabilities

- `file` (read the existing DECISIONS.md, REQUIREMENTS.md, CHANGE_REQUESTS.md)
- `write` (update DECISIONS.md with incremental merge)
- `ask` (collect the decision details: alternatives, owner, justification — no native ask: ask in chat and STOP)
- `grep` (search existing ADR-NNNs to generate the next ID; legacy DEC-XXX does not enter the sequence)
- `glob` (check whether DECISIONS.md exists)

## Error mode

`strict` — DECISIONS.md is a governance artifact. A write failure must
be reported and blocks confirming the decision.

## Commit format

```
docs(requirements): add ADR-<NNN> — <short-title>
```

## Algorithm

### Step 1 — Discover module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No module found. Inform the module path."
- If 1 → use it.
- If multiple → `ask` to ask which module.

### Step 2 — Read the existing DECISIONS.md

Read `<module>/<project>/DECISIONS.md` (with fallback to the root if the
module predates the subfolder structure).

- If it does not exist → create a new one with the base template (front matter
  and header only).
- If it exists → extract the highest existing `ADR-NNN` to generate the next ID.
  Legacy `DEC-XXX` entries do not enter the sequence — if there is
  no ADR at all, start at `ADR-001`.

### Step 3 — Collect the decision details

Use `ask` to collect:

1. **Short title** of the decision (e.g. "Authentication via JWT")
2. **Context** (what motivated the decision — which problem or RN)
3. **Linked RN or PEND** (e.g. RN-015, PEND-003 — optional)
4. **Alternatives considered** (minimum 2, if applicable)
5. **Decision made** (what was decided)
6. **Decider** (who decided) — default: the **Name** field of the
   local operator profile; allow informing another decider when the
   decision belongs to a third party (e.g. PO or client). Missing profile →
   ask for the name (manual fallback)
7. **Justification** (why this alternative won)

### Step 4 — Generate the entry

Generate the entry in the template format and merge it with the existing
DECISIONS.md. **Never** rewrite previous entries — only add
the new entry in the correct section.

### Step 5 — Update CHANGELOG.md (optional)

If CHANGELOG.md exists, add a line referencing the new ADR.
(If it does not exist, do not create it — it is out of scope for this skill.)

## Template — Entry in DECISIONS.md

Same format as `gm-requirements` (MADR). File header:
`# Architecture Decision Records — [Module Name]`.

```markdown
## ADR-NNN: [short title]

**Status:** Accepted | Proposed | Rejected | Superseded by ADR-YYY
**Date:** DD/MM/YYYY
**Decider:** [name of the decision owner/author] | Not informed
**Context:** [context that led to the decision. Reference RN-XXX or PEND-XXX
if applicable; on supersede, reference the old ADR]
**Decision:** [what was decided — use direct language]
**Consequences:** [positive and negative impacts, risks, technical
debt; affected RNs, resolved PENDs and downstream artifacts, if
applicable]
```

## Incremental Merge

When adding an entry to DECISIONS.md:

1. Read the full existing content.
2. Locate the correct position (after the last ADR in the decisions section,
   or before the "Old/Superseded Decisions" section if it exists).
3. Insert the new entry **without altering** any existing entry.
4. If the current ADR supersedes a previous one, mark the previous one as
   `Superseded by ADR-YYY` (only update the Status field of the old ADR
   — do not remove the entry). Legacy `DEC-XXX` entries are never
   altered — reference them in the new ADR's Context when related.

## Edge Cases

- **DECISIONS.md does not exist:** create the file with front matter + the
  "Architecture Decision Records — [Module Name]" header + the first entry.
- **Decision superseding another:** mark the old ADR as `Superseded
  by ADR-NNN` and create the new one with status `Accepted`. Reference the old ADR
  in the "Context" section of the new one.
- **RN or PEND does not exist in REQUIREMENTS.md:** record it as a reference
  (the ID may belong to an RN that will be created in the future).
- **Multiple decisions in one session:** create separate entries (ADR-NNN,
  ADR-NNN+1, etc.) — never group distinct decisions into a single entry.
- **Decision reversed later:** create a new ADR with status `Accepted` and
  mark the previous one as `Superseded by ADR-NNN` — do not edit the content
  of the original ADR.
- **Legacy `DEC-XXX` entries in DECISIONS.md:** never renumber or
  migrate them — stable IDs are immutable. The new entry is always `ADR-NNN`
  (its own sequence); reference the legacy DEC in the Context when
  related.
