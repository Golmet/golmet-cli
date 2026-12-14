---
name: gm-figma-tasks
description: >-
   Extracts the real design from a Figma frame via MCP (figma-developer-mcp), cross-checks it against the module docs and generates the specs/UI_SPEC.md delta + UI RN/CR proposals + handoff of candidate features (anchor RN + scope RNs) for gm-taskspec. Figma → module direction — inverse of gm-figma-prompt. Fallback: operator notes.
requires: [file, edit, write, glob, grep, ask]
degrades: [shell, webfetch]
---


# gm-figma-tasks — Figma design → UI_SPEC delta + feature handoff

Closes the inverse cycle of the Figma domain: instead of generating the prompt FOR Figma Make,
it reads a REAL design (frame/file in Figma) via MCP and translates it into the module
artifacts — UI_SPEC.md delta, UI RN/CR proposals and a handoff of candidate
features in the format `gm-taskspec` consumes (anchor RN + scope RNs).
Generation of the analysis (`analysis/RN-NNN — <title>/`) and of the tasks
(`delivery/<group>/RN-NNN — <title> — Feature.md`) remains the exclusive role of
`gm-taskspec` (reuse — this skill does NOT generate analysis/ or delivery/).

## Differentiation

| Component | Direction | Role |
|---|---|---|
| `gm-figma-prompt` | module → Figma | Textual prompt for the prototype in Figma Make |
| `gm-design-brief` | module → Figma | Product context (identity, style) for Figma Make |
| **`gm-figma-tasks`** (this one) | **Figma → module** | Real design → UI_SPEC delta + RN/CR proposals + feature handoff |
| `gm-taskspec` | docs → analysis/ + delivery | Generates `analysis/RN-NNN — <title>/` + `delivery/<group>/RN-NNN — <title> — Feature.md` (IMP-093; handoff consumer) |
| `gm-mcp-figma-setup` | infra | Figma MCP token/connection wizard |

## Prerequisite — Figma MCP

- Server `figma` (`figma-developer-mcp`) configured and enabled — wizard: skill `gm-mcp-figma-setup`.
- Tools available with the `figma_` prefix: `figma_get_metadata`, `figma_get_code`,
  `figma_get_screenshot`, `figma_get_variable_defs`.
- **Fallback (MCP unavailable):** accept from the operator a text summary of the design
  (pasted in the chat or in `FIGMA_DESIGN_NOTES.md` at the module root) — flag in the
  handoff that the source was "operator notes" and not the design extracted via MCP.

## Path resolution (IMP-011)

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, UI_SPEC.md, ARCHITECTURE.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`docs/`:** FIGMA_TASKS_HANDOFF.md and auxiliary documents
- **`analysis/`:** folders `RN-NNN — <title>/` (RN-NNN — Analise-Funcional.md +
  RN-NNN — Analise-Tecnica.md) — analysis layer generated ONLY by
  gm-taskspec (IMP-092)
- **`delivery/<group>/`:** files `RN-NNN — <title> — Feature.md` (IMP-093;
  group per the `delivery_style` of CONSTITUTION.md §9) — generated ONLY
  by gm-taskspec
- Read fallback: new path first; if it does not exist, legacy path at the module root

## Reads (upstream)

- **Figma MCP** — from the node link provided by the operator (`https://www.figma.com/design/<fileKey>/<Name>?node-id=<x-y>`):
  - `figma_get_metadata` — frames, file name, page structure
  - `figma_get_code` — screen composition/structure (components, hierarchy)
  - `figma_get_screenshot` — visual reference of the states
  - `figma_get_variable_defs` — design tokens (colors, spacings, typography)
- `<module>/<project>/specs/UI_SPEC.md` (fallback: root) — screens/components/states already specified
- `<module>/<project>/REQUIREMENTS.md` — confirmed RNs (`[confirmed]` tag), UI sections
- `<module>/<project>/specs/DATA_MODEL.md` (optional) — fields to enrich the delta
- `<module>/<project>/specs/API_CONTRACTS.md` (optional) — existing frontend validations
- `<module>/<project>/PROJECT_CHARTER.md` — module repositories (for the handoff to indicate the frontend repo)
- MCP fallback: `FIGMA_DESIGN_NOTES.md` (module root) or summary pasted by the operator

## Generates (downstream)

- **Delta of `specs/UI_SPEC.md`** — screens/components/states to add or change; applied via `edit` ONLY after explicit operator approval (the `ask` permission reinforces this)
- **`<module>/<project>/docs/FIGMA_TASKS_HANDOFF.md`** — append-only, with timestamp: proposed delta (when not applied), UI RN/CR proposals and a `## Candidate features` section in the gm-taskspec handoff format (which will generate the analysis `analysis/RN-NNN — <title>/` + the feature file `delivery/<group>/RN-NNN — <title> — Feature.md` — IMP-092/IMP-093)
- **Report in the chat** — summary of the cross-check + next step (invoke `gm-taskspec` with the handoff)

## Never edits

- **REQUIREMENTS.md** — RN/CR proposals live ONLY in the handoff; formal registration is the role of `gm-requirements` / `gm-change-request`
- **Application code** — this skill is documentation
- **The design in Figma** — read-only via MCP
- **Engine config** (skills, agents, JSON config) — setup is the role of `gm-mcp-figma-setup`
- **The FIGMA_API_KEY token** — never log it, never write it to a file
- **`gm-taskspec`, analysis/ and delivery/** — analysis and task generation is
  its role (`analysis/RN-NNN — <title>/` + `delivery/<group>/RN-NNN — <title> — Feature.md`,
  IMP-092); this skill only delivers the handoff
- **UI_SPEC.md without approval** — the delta is proposed in the chat/file; application only with explicit operator confirmation

## Available tools

- `figma_get_metadata` / `figma_get_code` / `figma_get_screenshot` / `figma_get_variable_defs` — extract the design from the node
- `file` / `glob` / `grep` — read the module documents
- `ask` — confirm scope (target frame(s)), delta approval, feature anchor RN
- `write` — write `docs/FIGMA_TASKS_HANDOFF.md` (new)
- `edit` — apply the approved delta to `specs/UI_SPEC.md` (existing file)

## Error mode

`warn` — design extraction is the critical part: if the MCP fails, the skill does NOT abort —
it falls back to operator notes (flagged in the handoff). Severe requirement inconsistency
(design exceeds confirmed RNs) does NOT block either: it becomes an RN/CR proposal
in the handoff, for the operator to decide. Abort (strict) only when: neither MCP nor design
notes exist, or no module document exists to cross-check.

## Commit format

```
docs(tasks): Figma feature handoff (UI_SPEC delta + candidate features) for module <name>
```

## Workflow

### Phase 0 — Prerequisites

1. Confirm the `figma_*` tools are available (server enabled). If not:
   inform and apply the fallback (operator notes) or abort with the instruction to run `gm-mcp-figma-setup`.
2. Locate the module: glob `**/REQUIREMENTS.md` (or ask if there is more than one).
3. Check `specs/UI_SPEC.md` (fallback: root) — does it exist, or is this the initial creation?

### Phase 1 — Extract the design

1. Ask the operator for the Figma node link (URL with `node-id`).
2. Extract in order: `figma_get_metadata` (structure) → `figma_get_code` (composition) →
   `figma_get_screenshot` (visual) → `figma_get_variable_defs` (tokens).
3. If the link comes without `node-id`: ask for the specific frame (never extract the whole file without confirming — context).

### Phase 2 — Design inventory

Build the inventory from the extraction:

| Item | MCP source |
|---|---|
| Screens/frames | `figma_get_metadata` |
| Components and hierarchy | `figma_get_code` |
| Fields, texts, visual states | `figma_get_code` + `figma_get_screenshot` |
| Tokens (colors, spacing, typography) | `figma_get_variable_defs` |

### Phase 3 — Cross-check with the docs

1. **vs UI_SPEC.md:** classify each screen/component of the design as `new`, `changed` or `no change` → delta formation.
2. **vs REQUIREMENTS.md:** for each delta, identify the related UI RN (`§5` UI RNs / use cases). Design exceeds requirements → flag as `RN proposal` (with the business question that would originate it).
3. **vs DATA_MODEL.md / API_CONTRACTS.md:** enrich the delta's fields and frontend validations.
4. Confirmed RNs cited by the design but with no screen in Figma → record as `gap` in the handoff (requirement without design).

### Phase 4 — UI_SPEC delta (with approval)

1. Present the delta in the chat, per screen: blocks to add/change in UI_SPEC.md.
2. Ask the operator: apply now (edit) or leave it only proposed in the handoff.
3. Apply via `edit` ONLY what was approved — keep the rest of the file intact.

### Phase 5 — RN/CR proposals

1. For each item flagged as `RN proposal`: draft the rule in business language + the business question that would originate it.
2. If a confirmed RN is being CHANGED by the design → propose `CR-XXX` (formal role of `gm-change-request`; here only the proposal).
3. Never number a new RN nor edit REQUIREMENTS.md — sequential numbering belongs to `gm-requirements`.

### Phase 6 — Candidate features (handoff)

Group the approved/proposed deltas into candidate features, each with:

- **Feature title** (derived from the design/discussion; sanitized — IMP-037)
- **Suggested anchor RN**: first RN of the scope — PREFER an existing confirmed RN; if the scope depends on a proposed RN, state the dependency explicitly
- **Scope RNs**: anchor + the others (confirmed and proposed, flagged)
- **Frontend repository** (from PROJECT_CHARTER.md) and affected screens
- **Status**: `ready for gm-taskspec` (confirmed RNs only) or `blocked — register RNs first` (depends on a proposal)
- **Output gm-taskspec will generate (IMP-092)**: analysis in
  `analysis/RN-NNN — <title>/` (Analise-Funcional + Analise-Tecnica) + tasks in the
  file `delivery/<group>/RN-NNN — <title> — Feature.md` — the handoff states
  anchor RN + scope RNs, never the final artifact paths

### Phase 7 — Write handoff + report

1. Write/update `docs/FIGMA_TASKS_HANDOFF.md` (append-only: new timestamped entry per run).
2. Report in the chat: delta summary, proposals, candidate features and next step —
   invoke `gm-taskspec` (via `gm-quality-orchestrator` or direct demand) using the handoff as input.
