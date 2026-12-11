---
name: gm-clientreq
description: >-
   CLIENT_REQUIREMENTS.md from REQUIREMENTS.md — filtered view for the client, no implementation vocabulary; sync via Git delta; client decision pendings in Open Questions.
requires: [file, glob, grep, write, edit, shell]
---


# gm-clientreq — Client Requirements

I read `REQUIREMENTS.md` (the source of technical truth) and generate or
update `delivery/CLIENT_REQUIREMENTS.md` — a filtered, rewritten view for
client/business stakeholder consumption, with no implementation vocabulary.

`REQUIREMENTS.md` is always the source. `CLIENT_REQUIREMENTS.md` is always derived
from it. This skill never edits `REQUIREMENTS.md`, and never accepts
new information that is not there.

Both documents are versioned in Git. To find out what changed since
the last sync, use the Git history of `REQUIREMENTS.md`
(`git log` / `git diff` on the file) as the source of truth for changes — there is
no internal changelog in either file.

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout — the output goes to
`delivery/CLIENT_REQUIREMENTS.md`.

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g.: `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the workspace root (e.g.: `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Workspaces not yet adopted remain readable
during the transition.

## When to use me

Use this skill whenever `REQUIREMENTS.md` has been created or updated and the client-facing document needs to reflect it. It covers both cases automatically:

- **`CLIENT_REQUIREMENTS.md` does not exist** → I generate it from scratch from the current `REQUIREMENTS.md` (saved in `delivery/`).
- **`CLIENT_REQUIREMENTS.md` already exists** (in `delivery/` or at the root) → I sync only what changed in `REQUIREMENTS.md` since the last sync, preserving the rest.

Expected input: locate and read `REQUIREMENTS.md`. If it does not exist, report that there is no source and stop. If there is access to the Git repository, check the commit history of the file since the last sync date recorded in `CLIENT_REQUIREMENTS.md` (see Header) to identify precisely what changed, instead of comparing the whole document from scratch.

## Structure of CLIENT_REQUIREMENTS.md

1. **Header** — title, last sync date, business objective in 1-3 sentences (no internal systems, technical acronyms or table names).
2. **Scope** — what is included, in business language.
3. **Actors and Permissions** — kept as in `REQUIREMENTS.md`.
4. **Business Rules** — rewritten without technical identifiers and without the internal IDs (`RN-XXX`) visible in the body text — see the filtering rules below.
5. **Use Cases** — flows from the point of view of who uses it, without mentioning modules, layers, or internal architecture.
6. **Outputs** — documents, communications or results visible to the client.
7. **Data Guarantees** — "Persistence and Audit" rewritten as business guarantees, without tables, keys or database structure.
8. **Decisions and Out of Scope** — kept as in `REQUIREMENTS.md`.
9. **Open Questions for the Client** — only pendings (`PEND-XXX`) that depend on a client decision or answer. Internal technical pendings do not enter — see the triage rule.
10. **Summary of Changes** — summary in business language of what changed since the last sync, derived from the Git history of `REQUIREMENTS.md`, not from a manual changelog.

Omit a section if there is no corresponding content relevant to the client.

## Filtering and rewriting rules

- **Never include technical identifiers.** Field, table, enum, class, endpoint, or anything in `code formatting` in `REQUIREMENTS.md` becomes natural business language here.
- **Never expose the internal IDs (`RN-XXX`, `PEND-XXX`) in the client text body** — they are internal traceability instrumentation, not something the client needs to see. Internally (in your own working records, if you need to track the correspondence), you may keep the reference, but not in the file delivered to the client.
- **Never include internal architecture** — modules, layers, services, technical integrations.
- **Preserve the meaning of the rule, not the form.** Removing technical jargon must not weaken or oversimplify the rule itself.
- **Pending triage:** for each `PEND-XXX`, ask "does this depend on a client decision, or is it a technical choice the team resolves on its own?". Only the first type enters "Open Questions for the Client". When in doubt, do not include it.

## Voice and writing (IMP-024)

The document is read by business people — the FORM is as much part of the deliverable as the content:

- **Opening with a hook** — the Header opens with what changes in the client's operation ("with this project, your team will now be able to..."), not with a description of the system.
- **Self-reference** — write for the reader: "you/your team/your operation" instead of "the user/the client" where the recipient is the reader themselves.
- **Prose flow** — where the content is a natural sequence (usage, benefits, what changes), prefer a short paragraph over rigid bullets; bullets are for discrete and comparable items.
- **Clarity > informality (declared anti-pattern)** — the narrative NEVER creates an ambiguous reference: every "he/it/that" is resolved by the proper name; short sentence (≤ ~25 words); new data only after the context that supports it.
- **Source invariant** — humanization is of FORM: nothing is invented, added or softened to the point of weakening the rule ("Preserve the meaning of the rule, not the form" — rule above — still rules). Sources of the criteria (conditional — active pack): T1 `neurociencia-atencao-leitor` v1.0.0 + T1 `clareza-textual` v1.0.0.

## Synchronization rules

- **Do not regenerate the whole document on every sync.** Use the Git history of `REQUIREMENTS.md` since the last sync to identify exactly which rules/sections changed, and update only those.
- **A technical change with no effect perceived by the client** generates no change in `CLIENT_REQUIREMENTS.md` and does not enter "Summary of Changes".
- **Pending resolved in `REQUIREMENTS.md`:** if it was in "Open Questions for the Client" and now has a decision recorded as a Business Rule, move it to the definitive section and remove it from the pendings.
- **Never let `CLIENT_REQUIREMENTS.md` silently diverge from `REQUIREMENTS.md`.** If a rule changed in the source, the client version reflects the new rule, and that appears in the Summary of Changes.
- If the change in `REQUIREMENTS.md` is ambiguous as to whether it impacts the client experience or not, apply the conservative decision (rule below) and record the doubt in your reply.

## Expected output

Produce **the complete `delivery/CLIENT_REQUIREMENTS.md` file**, ready to save or replace the previous one — not a diff. Do not include meta-commentary about the triage process in the document body ("Summary of Changes" is the only exception, since it is part of the file). At the end of the reply, suggest an objective commit message (e.g. `docs: sync CLIENT_REQUIREMENTS.md with rule update`). If `REQUIREMENTS.md` cannot be located, report it and do not proceed.

**Kit checkpoint (`post-write: validate`):** after writing, run `golmet validate` in the workspace and fix whatever it points out before proceeding. Without the kit available, note the pending item "run golmet validate" for the next step.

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

- `REQUIREMENTS.md` (workspace root) — single source of technical truth
- Git history of `REQUIREMENTS.md` (`git log` / `git diff`) — delta since the last sync
- `delivery/CLIENT_REQUIREMENTS.md` (or root, pre-adoption) — previous version for sync
- T1 writing bases of the active pack (conditional — if they exist in `packs/<pack>/domains/`): `neurociencia-atencao-leitor` v1.0.0 (attention/engagement — opening hook, self-reference "you", narrative transportation, fluency) and `clareza-textual` v1.0.0 (comprehension/usage — plain language, given-new order, referential ambiguity forbidden; counterweight: **clarity > informality**) — source of the criteria for the "Voice and writing" subsection (IMP-024; ROUTE, DO NOT REPLICATE)

## Generates (downstream)

- `<Product>/delivery/CLIENT_REQUIREMENTS.md` — creates from scratch or syncs only what changed

## Never edits

- `REQUIREMENTS.md` — source, read-only
- Technical spec artifacts (DATA_MODEL.md, API_CONTRACTS.md, Features in delivery/, etc.)
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — locate and read REQUIREMENTS.md and workspace artifacts; write `delivery/CLIENT_REQUIREMENTS.md`
- **This skill does NOT declare `ask`:** without an interactive question, apply the conservative decision on ambiguities — in doubt about impacting the client, omit it from the client document and record the doubt in your reply to the operator (never invent).

## Error mode

`strict` — without a locatable `REQUIREMENTS.md`, report it and do not proceed; a change ambiguous as to client impact → conservative decision with a record (Capabilities rule).

## Algorithm

1. Locate and read the workspace `REQUIREMENTS.md` — without it, report and end (Error mode)
2. Identify the delta: with Git, use `git log`/`git diff` on `REQUIREMENTS.md` since the date recorded in the Header of `CLIENT_REQUIREMENTS.md`; without Git, compare the whole document
3. Rewrite the content in business language applying the filtering rules (no technical identifiers, internal IDs or internal architecture)
4. Triage the pendings (`PEND-XXX`) — only those that depend on a client decision enter "Open Questions for the Client"; when in doubt, omit and record in your reply
5. Apply the synchronization rules: update only what changed; Summary of Changes consistent with the delta
6. Write the complete `delivery/CLIENT_REQUIREMENTS.md`
7. Run `golmet validate` (post-write checkpoint) — or note the pending item if the kit is not available

## Commit format

```
docs: sync CLIENT_REQUIREMENTS.md (<product>)
```

## Edge Cases

- **CLIENT_REQUIREMENTS.md nonexistent** — generate from scratch from the current REQUIREMENTS.md.
- **CLIENT_REQUIREMENTS.md at the root (pre-adoption of the layout)** — sync and relocate it to `delivery/`.
- **Technical change with no effect perceived by the client** — changes neither the document nor the Summary of Changes.
- **Internal technical PEND** — does not enter "Open Questions for the Client" (triage rule).
- **Resolved PEND** — move it to the definitive section and remove it from the pendings (directive `> state: resolved → ...` in the source).

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing.

## Convergence with the minimum twin (FULL)

The minimum twin `gm-clientreq` published in the kit covers the essential flow (legacy
path fallback rule preserved inline). This FULL edition adds the
explicit path resolution section (module folder map) and
keeps ALL the minimum content with no removals.
