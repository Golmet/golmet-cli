---
name: gm-azure-workitem-creator
description: >-
   Creates work items in Azure Boards from the delivery tasks (IMP-092/093): STRUCTURE from Feature.md (main + child tasks with parent link, Activity), BODY from Analise-Funcional.md. Feature/User Story → Tasks hierarchy (asks the operator). Azure DevOps MCP strict (no CLI fallback); PAT never logged. Tracker capability FULL-only.
requires: [file, write, glob, ask, tracker]
degrades: [edit, shell]
---


# gm-azure-workitem-creator — Work Items in Azure Boards from delivery tasks (`tracker` capability)

**`tracker` capability (FULL-only):** all tracker content (work
items, Boards, AreaPath/IterationPath, Azure PAT) is gated — engines
without tracker capability do not run this skill; routing stays with
the `gm-azure-orchestrator`.

Creates work items in Azure DevOps corresponding to the features specified in
`delivery/<group>/RN-NNN — <title> — Feature.md` (IMP-092/IMP-093 — DIRECT file per
feature, no subfolder). Fixed source split (mirrors `gm-gh-issue-creator`):
the **STRUCTURE** of the work items (main work item, task IDs `RN-NNN-M`,
`Activity`, repositories) comes from `— Feature.md` (fallback: pre-rename `— Tasks.md`); the **BODY/description** comes from
`RN-NNN — Analise-Funcional.md` in `analysis/RN-NNN — <title>/` (business
language — the `> Analysis:` line (legacy pt `> Análise:`) of Feature.md points to the relative path).

## Hierarchical mapping (Azure Boards)

| Module element | Azure Boards work item |
|---|---|
| Main issue (`## Main Issue` — legacy pt `## Issue principal` — of Feature.md) | `Feature` **or** `User Story` — ask the operator which one (never decide by omission) |
| Task `RN-NNN-M` (`### RN-NNN-M.`) | `Task` **child** of the main work item (parent link) |
| `**Activity**` field of the canonical template | `Activity` field of the work item (`Development` etc.) |

## Prerequisites

- **Azure DevOps MCP configured and enabled** in the environment (tools of the
  `azure-devops` server — discovery/listing and creation of work items). If the server is
  unavailable, the Error mode guides configuration and the skill ABORTS —
  there is no CLI fallback for creation.
- `— Feature.md` file reviewed (fallback: pre-rename `— Tasks.md`; plus the corresponding `Analise-Funcional.md` in
  `analysis/`; see fallbacks)
- Azure parameters (org, project, AreaPath, IterationPath) — see own section

## Feature file location (IMP-092/IMP-093; fallbacks: pre-rename — Tasks.md + preserved legacies)

Since the title is variable, ALWAYS resolve by glob — NEVER build the exact
name. For location, the `<group>` under `delivery/` depends on the §9 style of the
CONSTITUTION (monthly, sprint, release, flow, horizon, epic, custom — see
`gm-taskspec`); **reading is style-agnostic** (recursive glob). In
order:

1. glob `<module>/<project>/delivery/**/RN-NNN — * — Feature.md` (fallback: repeat with pre-rename `— Tasks.md` — IMP-092) — when the RN is
   known (must return exactly 1 file; more than 1 → ambiguity:
   ask; 0 → next step)
2. No specific RN: glob `delivery/**/* — Feature.md` (then pre-rename `* — Tasks.md`) — list all (or the most
   recent, per the request)
3. **Legacy fallback IMP-040** (pre-IMP-092): feature folder
   `delivery/**/RN-NNN*/` with the PAIR of 2 files — the STRUCTURE comes from
   `RN-NNN — Analise-Tecnica.md` and the BODY from `RN-NNN — Analise-Funcional.md`
   inside the folder
4. Legacy fallback pre-IMP-040: flat file `delivery/<YYYY-MM>/RN-NNN — <title>.md`
5. Legacy fallback IMP-034: `delivery/RN-*.md` at the root of `delivery/`
6. Legacy fallback IMP-032: most recent sprint `delivery/<YYYY-MM>/TASKS*.md`
7. Fallback: `<module>/<project>/delivery/TASKS.md`
8. Fallback pre-IMP-011: `<module>/<project>/TASKS.md`

Once the `— Feature.md` (or pre-rename `— Tasks.md`) is resolved, read the provenance line `> Analysis: ../../analysis/RN-NNN — <title>/` (or legacy pt `> Análise:`)
and use the `RN-NNN — Analise-Funcional.md` of that folder as BODY.
If the line exists but the Funcional does NOT (partially migrated feature),
use the `— Feature.md` itself as body with a WARNING in the output (see Error mode).

## Reads (upstream)

- `<module>/<project>/delivery/<group>/RN-NNN — <title> — Feature.md` — STRUCTURE: main issue, tasks `RN-NNN-M`, `Activity`, repositories (glob resolution — section above)
- `<module>/<project>/analysis/RN-NNN — <title>/RN-NNN — Analise-Funcional.md` — BODY of the main work item: "What this delivery does", "Expected behavior", "Business rules" (1..N), "Out of scope" (path from the `> Analysis:` line of Feature.md — legacy pt `> Análise:`; fallbacks from the section above)
- `<module>/<project>/REQUIREMENTS.md` — RNs referenced in the tasks
- `<module>/<project>/specs/*.md` — associated specs (API_CONTRACTS, UI_SPEC, DATA_MODEL) for the references section
- CONSTITUTION.md §9 of the product docs repo — `tracker` field (github|azure): azure confirms this destination

## Generates (downstream)

- Work items in Azure DevOps via MCP (1 main `Feature`/`User Story` + N `Task` children with parent link)
- `<module>/<project>/delivery/<group>/ISSUES_CREATED.md` — summary of the created work items, in the folder of the group of the read feature file (same pattern as `gm-gh-issue-creator`; if read from a legacy location, in the same folder as the read file)

## Never edits

- The `— Feature.md` file (fallback: pre-rename `— Tasks.md`; primary source — task creation belongs to `gm-taskspec`)
- The `analysis/` files (body source)
- The module's spec artifacts
- Already existing work items (never duplicates — query first; commenting/editing someone else's work item is out of scope)
- Engine config (AGENTS.md, config JSON, skills, agents)

## Tools

- Tools of the Azure DevOps MCP (server `azure-devops`): query of existing work items (before creating — dedupe by title containing `RN-NNN`/`RN-NNN-M`) and work item creation with fields (title, type, area path, iteration path, activity, description, parent link). Discover the exact names of the available tools in the environment (e.g.: via search in the engine's tool catalog) — DO NOT assume names
- `file` (read the Feature.md, the Funcional, REQUIREMENTS.md, specs)
- `glob` (resolve the feature file — never build the exact name)
- `write` (generate ISSUES_CREATED.md)
- `ask` (Azure parameters, main work item type, dry-run confirmation — group into ONE call, IMP-043)

## Azure parameters (grouped question — IMP-043)

Ask in a SINGLE question (environment defaults — org/project/repos/user
from the client profile: `profile/client-profile.md` (IMP-103), mirrored in the
`azure-devops` block of the global AGENTS.md — pre-offered, ALWAYS accepting override;
never hardcode them as the only option):

| Parameter | Environment default | Note |
|---|---|---|
| Org | `<org-from-profile>` | Azure DevOps organization — see `profile/client-profile.md` (IMP-103) |
| Project | `<project-from-profile>` | product project — see `profile/client-profile.md` (IMP-103) |
| AreaPath | project default area | accept override |
| IterationPath | current project iteration | accept override; never invent |
| Main type | `Feature` or `User Story` | mandatory question — no default by omission |
| Tracker §9 | — | if CONSTITUTION §9 `tracker: azure`, destination confirmed; if `github`, confirm the destination change |

If the request already brings an explicit parameter, do not re-ask the informed one.

## Error mode

- `strict` for the MCP: `azure-devops` server unavailable → guide the configuration
  of the Azure DevOps MCP in the environment and ABORT (nothing is created via fallback). Never
  log, print or persist tokens/pat — access is the MCP's problem, not this skill's.
- Feature file not found in any location of the
  location section → abort with a clear message.
- `Analise-Funcional.md` missing with the `> Analysis:`/`> Análise:` line present (partial
  migration): WARN and use the `— Feature.md` itself as the main work item
  body, signaling to regenerate via `gm-taskspec` or complete the migration
  via `gm-restructure` (split-delivery mode).
- Azure error on creation (permission, nonexistent area/iteration): report the
  error exactly as returned by the MCP, stop the batch and record in
  ISSUES_CREATED.md what was created up to the failure point.

## Workflow

### Step 1 — Validate environment

Confirm that the `azure-devops` server tools are available. If not:
guide the Azure DevOps MCP configuration and abort (strict).

### Step 2 — Read the feature file + the analysis

Locate the `— Feature.md` (fallback: pre-rename `— Tasks.md`; location section) and read the `> Analysis:` (or legacy pt `> Análise:`) provenance
line; read the `RN-NNN — Analise-Funcional.md` it points to. From `— Feature.md`
(STRUCTURE), identify: main issue (title, milestone, repos) and child
tasks: title, RNs, `Activity`, prefix (`[Database]`, `[DevOps]`, `[<repo>]`).
From the Funcional (BODY): "What this delivery does", "Expected behavior",
"Business rules" (1..N), "Out of scope". Never use technical snippets
(endpoints, tables, frameworks) from `Analise-Tecnica.md`/pure spec in the body —
they stay in the child `Task` description and in the references.

### Step 3 — Deduplicate (never duplicates)

Query existing work items in the target project (query by title containing the
`RN-NNN` and `RN-NNN-M` tokens). Already existing work item → skip and record in the
report as "already existing (not duplicated)". Match by the ID token, never
by free text.

### Step 4 — Ask parameters (1 grouped question)

Org, project, AreaPath, IterationPath, main type (Feature/User Story) —
environment defaults pre-offered, always with override. Include the dry-run of
Step 5 in the SAME interaction when possible (IMP-043: single decision).

### Step 5 — Dry-run (confirmation)

Display the complete list of work items that will be created:

```
⚠️ Dry-run — NOTHING has been created yet.

Work items to create at https://dev.azure.com/<org>/<project> (AreaPath: <area> · IterationPath: <iteration>):
1. [Feature] [MyApp] RN-082 — Loyalty Program
   RNs: RN-082, RN-083
   Body: <"What this delivery does" from the Funcional>
2.   └─ [Task] [MyApp-API] RN-082-1 — Migration: PontosFidelidade table (Activity: Development)
3.   └─ [Task] [MyApp-FE]  RN-082-3 — Points statement in the portal (Activity: Development)

Total: 1 Feature + N Tasks · Already existing (skipped): <M>

Create? (yes/no)
```

If the operator says no, abort without creating anything.

### Step 6 — Create work items

Order: (1) main work item (`Feature`/`User Story`) with the functional body;
(2) each `Task` child with parent link to the main one. Child `Task`
description: the corresponding block of `— Feature.md` (Description, Contract, Validations,
Acceptance Criteria, Dependencies, Technical notes — conditional blocks of the
canonical template) + the **RNs** field. Never concatenate two tasks into one work item
(single scope per task).

**Main work item body** — functional sections of
`Analise-Funcional.md`; `## RNs` from the **RNs** field of the `— Feature.md` tasks:

```markdown
## Description
<paragraph "What this delivery does" from Analise-Funcional.md>

## Expected behavior
<bullets from the "Expected behavior" section of Analise-Funcional.md>

## Business rules
<numbered table 1..N from the "Business rules" section of Analise-Funcional.md>

## Out of scope
<bullets from the "Out of scope" section of Analise-Funcional.md>

## RNs
- RN-XXX
- RN-YYY

## References
- [RN-NNN — Analise-Funcional.md](<path in analysis/>)
- [RN-NNN — <title> — Feature.md](<path in delivery/>)
- [API_CONTRACTS.md](<path in specs/>)
- [UI_SPEC.md](<path in specs/>)
- [DATA_MODEL.md](<path in specs/>)
```

### Step 7 — Record ISSUES_CREATED.md

After creating all work items, generate `delivery/<group>/ISSUES_CREATED.md`
(folder of the group of the read feature file; legacy → same folder as the file):

```markdown
# Work Items Created — <module> (Azure DevOps)

> Created on <date> via gm-azure-workitem-creator · <org>/<project> ·
> Iteration: <iteration> · Area: <area>

| # | Task | Work item | Type | Link |
|---|------|-----------|------|------|
| 1 | (main) RN-NNN — <title> | #<id> | Feature/User Story | <url> |
| 2 | RN-NNN-1 | #<id> | Task | <url> |
| 3 | RN-NNN-2 | #<id> | Task | <url> |

Skipped (already existing): <list or "none">
```

## Commit format

```
feat(tasks): create Azure DevOps work items for <module>
```

## Edge Cases

- **Azure MCP unavailable** — abort (strict) with configuration guidance; never try to create via manual REST with a token in the command.
- **Main type not informed** — mandatory question (Feature vs User Story); never assume by omission.
- **Invalid AreaPath/IterationPath in the project** — Azure error reported; suggest override on the next attempt; nothing is "almost created".
- **Work item already exists (dedupe by RN-NNN/RN-NNN-M)** — skip and record; never create a duplicate nor edit the existing one.
- **Partially migrated feature (`> Analysis:`/`> Análise:` line without Funcional)** — body from the Feature.md itself with a warning.
- **Delivery style other than monthly (sprint/release/flow/horizon/epic/custom)** — irrelevant for reading: the recursive glob resolves the `— Feature.md` (or pre-rename `— Tasks.md`) in any group; ISSUES_CREATED.md is written to the group of the read file.
- **Legacy IMP-040 (folder with 2 files)** — uses the Técnica(structure)+Funcional(body) pair from the folder, without requiring prior migration.
- **Multi-feature batch** — one feature (anchor RN) at a time: main + children; repeat the cycle per target `— Feature.md` (or pre-rename `— Tasks.md`) file.
- **Feature with legacy PEND anchor (pre-IMP-094)** — readable (read glob keeps `PEND-NNN` as legacy); nothing generates a PEND feature — new features are born only from RN (IMP-094).
