---
name: gm-change-request
description: >-
   Records a requested change to an already confirmed requirement — CHANGE_REQUESTS.md with pending/approved/rejected/implemented status. Score gate (IMP-094 R3): >= 70 is born as a direct CR; < 70 is born as a PEND. Mandatory Block 0 approach validation; Origin field (IMP-099); design-first loop for CR with visual impact (IMP-128).
requires: [file, write, ask]
degrades: [edit, shell, webfetch]
---


# gm-change-request — Change Management (CR)

Records changes to existing requirements in `CHANGE_REQUESTS.md`.
Every change to a confirmed RN must go through this flow.

## References

- CR-XXX IDs: `docs/CONSTITUTION.md §1`
- Approval process: `docs/CONSTITUTION.md §5`
- Who approves: `docs/CONSTITUTION.md §5.3`

## Path resolution (IMP-011)

Module artifacts follow the subfolder structure (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** feature files, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** the 3 glossaries and variations
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (product workspace keeps `meetings/`; organization container writes to the kit working zone — `.golmet/meetings/`, METHODOLOGY §2.3/M19)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g.: `specs/DATA_MODEL.md`); if it does not exist, use the
legacy path at the module root (e.g.: `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/REQUIREMENTS.md` (to identify the affected RNs)
- `<module>/<project>/quality/TRACEABILITY.md` (if it exists, to identify affected downstreams; fallback: module root)

## Generates (downstream)

- `<module>/<project>/support/CHANGE_REQUESTS.md`
- After approval: optionally runs `gm-datamodel`, `gm-apicontracts`, `gm-uispec` with scope restricted to the delta

## Never edits

- `REQUIREMENTS.md` directly (the change is only reflected there after approval)

## Tools

- `file` (read the existing REQUIREMENTS.md, TRACEABILITY.md)
- `write` (write CHANGE_REQUESTS.md)
- `ask` (to confirm approval with the user)

## Error mode

`strict` — if the CR is not recorded, the change cannot proceed.

- **Ambiguity score < 70 (IMP-094 R3)**: do NOT record a CR — record
  a PEND in REQUIREMENTS.md §11 (with follow-up questions) and guide a
  new attempt after clarification; an ambiguous request is born as a PEND,
  not a formal change. No CR file is created in this case.

## Commit format

```
docs: add CR-XXX for <title>
```

## Question Strategy

### Rules

1. **NEVER include "Type now" as an option.** The question already adds
   "Type your own answer" automatically.

2. **Group related questions.** Maximum 2 blocks for the whole CR.

3. **Use contextual examples** in options, never generic options.

### Blocks (max 3)

**Block 0 — Approach Validation** (mandatory before recording the CR):
- **Target repository/system**: where should it be implemented? (e.g.: `<name>.API`, external system)
- **Architectural approach**: new endpoint, adaptation, external service?
- **Visual impact (IMP-128)**: does the change alter visual/UI presentation (layout, screen copy, component, visual hierarchy)? If yes and the module front end is derived from Figma design (existing UI_SPEC/Figma prompts), the CR activates the **design-first loop** (see step 7.1) — design before code.
- **Actors and permissions**: who uses it? authenticated, public, admin?
- **Alternatives**: other approaches considered?
- **Confirmation**: "Is the approach correct? May I proceed?"

**Block 1 — Change data** (single question):
- Brief description of the change
- Affected RNs (already identified when reading REQUIREMENTS.md)
- Justification
- **Origin** of the change (IMP-099): `requisito-mal-capturado | evolucao | bug | decisao-cliente` — ask (options with the 4 origins); in non-interactive mode, infer from context and record the inference in the CR's `Origin` field
**Block 2 — Approval** (single question):
- Is the change approved?
- If yes, do you want to re-propagate to downstreams?

## Workflow

0. **APPROACH VALIDATION** — Before recording any change:
   - Ask the user — Block 0 (approach validation)
   - Confirm WHERE (target repository/system), HOW (architecture), WHO (actors/permissions) and ALTERNATIVES
   - **Only proceed after the user explicitly confirms the approach**
   - Record the approach decision in the CR (`Target repository` field or similar)

1. Receive the description of the requested change
2. Read `REQUIREMENTS.md` to identify the affected RNs
3. **SCORE GATE (IMP-094 R3)** — every change request goes through the
   clarify/ambiguity score (0-100, criteria C1-C5 from `gm-clarify`)
   BEFORE being recorded:
   - **Score >= 70** → the change is born as a **direct CR** — go to step 4.
   - **Score < 70** → ambiguous request: do NOT record a CR. Record/update
     a **PEND** in REQUIREMENTS.md §11 (via `gm-requirements`/`gm-clarify`)
     with follow-up questions and guide returning after clarification — the
     resolved PEND comes back as a CR (if it alters a confirmed RN) or as a
     new RN (IMP-094).
4. Ask the user — Block 1 (change data)
5. Record the CR in `support/CHANGE_REQUESTS.md` with status `pending` — every CR includes the `**Origin:**` field (IMP-099). A CR without the origin field = incomplete record (outcome metrics aggregation treats it as N/A, never invents)
6. Ask the user — Block 2 (approval)
7. If approved, update the status to `approved` and ask whether to re-propagate to downstreams
7.1. **DESIGN-FIRST LOOP for CR with visual impact (IMP-128)** — if the CR
     alters visual/UI presentation and the module front end is derived from
     Figma design (UI_SPEC/FIGMA_PROMPTS exist or the charter indicates a
     Figma design):
     1. Route to `gm-design-orchestrator` → `gm-figma-prompt` (design delta:
        only the screen/section affected by the CR) — the prompt feeds the
        Figma agent; record the resulting prompt/frame in the CR's
        `Figma design` field.
     2. After the operator **validates the design in Figma**, capture the new
        version with `gm-figma-tasks` (UI_SPEC delta + feature handoff).
     3. Only then is the feature/code specified (`gm-taskspec`) and
        implemented (`gm-dev`) from the captured design — NEVER
        implement a visual change directly in code from the CR text.
     - **Non-Figma mode (conditional):** a module without a Figma workflow (no
       UI_SPEC, no Figma MCP, front end not derived from design) follows the
       normal flow — the gate does not apply.
8. If rejected, record the rejection justification

## Template — CHANGE_REQUESTS.md

```yaml
---
project: <NAME>
module: changes
audience: [technical, business]
status: draft
---
```

```markdown
# Change Record

## CR-XXX: [title]

**Status:** pending | approved | rejected | implemented
**Date:** DD/MM/YYYY
**Requested by:** [name]
**Affected RN:** RN-XXX, RN-YYY
**Origin:** requisito-mal-capturado | evolucao | bug | decisao-cliente (IMP-099)
**Visual impact:** yes | no (IMP-128)
**Figma design:** [frame/URL of the validated design or "prerequisite — prompt to be generated"; n/a when visual impact: no]
**Description:** [requested change]
**Justification:** [why the change is necessary]
**Affected downstreams:** DATA_MODEL, API_CONTRACTS, UI_SPEC
**Approval:** [who approved/rejected, date]
**Rejection reason:** [if rejected]
```

## Edge Cases

- **Affected RN does not exist in REQUIREMENTS.md**: do not record a CR pointing to a nonexistent ID — confirm whether it is a new requirement (forward to `gm-requirements`) or a reference error.
- **Approved CR without re-propagation**: record status `approved` and keep the downstreams in the "Affected downstreams" field — the golmet kit (`propagation-guard`) flags the stale state later.
- **Change affects multiple RNs**: record a single CR listing all affected RNs — do not open one CR per RN for the same request.
- **Change already recorded**: check CHANGE_REQUESTS.md before creating — if a CR is already open for the same RN, update/reference instead of duplicating.
- **Block 0 without explicit confirmation**: do not proceed to recording — approach validation is mandatory; without approval, the CR is not created.
- **Change originated from a PEND (IMP-094 R2)**: when the resolution of an open PEND turns out to be a change to an already confirmed RN, record the CR normally and state the origin in the Description/Justification fields (`Promoted from PEND-NNN on <date>`); the source PEND must be marked as resolved in REQUIREMENTS.md with the CR-XXX as destination.
- **CR without the `Origin` field (IMP-099)**: it is an incomplete record — do not finish the flow without classifying the origin (via question or recorded inference). The metrics aggregation skill treats a CR without origin as N/A; never invent the origin retroactively.
- **Visual CR approved without design (IMP-128)**: a CR with `Visual impact: yes` in a Figma-derived module stays at `Figma design: prerequisite` until the 7.1 loop completes (prompt → validation in Figma → capture with `gm-figma-tasks`); code implementation does not start before that. The golmet kit (`propagation-guard`) flags the pending UI_SPEC delta.
