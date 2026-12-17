---
name: gm-kit-diagnose
description: >-
   Read-only diagnosis of the Golmet kit - the integral F0 of gm-maintain extracted as a standalone purpose: gm_upgrade{check} with the major-jump flag, gm_doctor with engine_config sections, gm_lint (L1-L15 with the canonical writer), gm_next, gm_status and gm_pack_list, IN THIS ORDER, recording the integral doctor+lint output (the "before" baseline for any future delta). Consolidated report IN THE CHAT. ZERO mutation - no tool runs with confirm=true. Parameters: workspace (if not informed, ASK - never assume) and engine (default opencode).
requires: [file, glob, grep, shell, ask]
degrades: [edit, write, webfetch]
---

# gm-kit-diagnose - Read-only diagnosis of the Golmet kit

Standalone purpose of the `kit` domain: run the **integral diagnosis** of
the kit (binary + engine + packs + docs workspace) in **100% read-only**
mode and produce the baseline that any future mutation compares against.
It is the F0 of `gm-maintain` extracted as a purpose of its own - when
called inside the cycle, the composer uses this output as the "before"
baseline; when called standalone, it is a full health check. Zero
mutation: no tool runs with `confirm=true`, nothing is applied, nothing
is written to a file without an explicit request.

## Differentiation

| Skill/tool | Does |
|------------|------|
| `gm-kit-diagnose` (this) | Integral F0 in canonical order + integral doctor+lint baseline + chat report |
| `gm-doctor` / `gm-lint` (tools) | One slice each (health / L1-L15) - this skill orchestrates the 6 slices in order |
| `gm-next` | Recommends ONE next action - here it is just one of the 6 report inputs |
| `gm-maintain` | The full transactional cycle (diagnosis -> plan -> mutations -> re-verification) |
| `gm-kit-upgrade` / `gm-kit-sync` | Mutation purposes (binary / materialization) - never called from here |

## Reads (upstream)

- `docs/reference/tools.md` (kit repo) - contract of the `gm_*` tools
- `docs/reference/lint.md` - the L1-L15 layers and the **canonical
  writer** of each remediation
- `coredata/registry.yaml` (T5) - kit component inventory
- Output of the tools themselves (`gm_doctor`, `gm_lint`, `gm_pack_list`)
  - the real state of binary, engine, packs and workspace

## Generates (downstream)

- **Consolidated report IN THE CHAT** (template below - sections 1, 5 and
  6 of the `gm-maintain` template). Never persists to a file without an
  explicit request.
- **Integral baseline**: the COMPLETE output of `gm_doctor` and `gm_lint`
  recorded in the report - the "before" reference for the delta of any
  future F3 (from `gm-maintain` or a manual operator round).
- No mutation - zero `confirm=true` on any tool.

## Never edits

- **Nothing** - zero mutation: no tool with `confirm=true`, no mutation
  `dry_run`, no file written without an explicit request
- Pack `accumulation/` and the `sources.yaml` pin (untouchable - do not
  even read them to suggest changes)
- No git operations
- Module artifacts and application code (outside the kit scope)

## Tools

- **Kit MCP tools (all read-only, in this order):** `gm_upgrade
  { check: true }`, `gm_doctor { workspace, engine }`, `gm_lint
  { workspace, engine }`, `gm_next { workspace }`, `gm_status
  { workspace }`, `gm_pack_list`
- **`read` / `glob` / `grep`** - check outputs, `registry.yaml`,
  contracts in `docs/reference/`
- **Read-only CLI fallback via shell**: `golmet upgrade --check`,
  `golmet doctor --engine`, `golmet lint` - when a tool does not cover
- No `edit`/`write`; no mutation `ask` (nothing to confirm - diagnosis
  runs directly)

## Error mode

`continue` - the diagnosis ALWAYS runs to completion: one failing tool
does not block the next ones (packs are independent of each other; doctor
and lint are independent). Partial failure -> the report carries what was
achieved + the declared pending item with the missing tool.

## Algorithm

Input parameters: `workspace` (the docs workspace - if not informed, ASK
before starting; never assume) and `engine` (default `opencode`).

Run in the canonical order, recording each output:

1. `gm_upgrade { check: true }` - `has_update`? major jump? (major ->
   store the flag: any future plan MUST cite `BREAKING-CHANGES.md`)
2. `gm_doctor { workspace, engine }` - health checklist + the
   `engine_config` section: managed / personal-by-design /
   non-reconstructible. Record the INTEGRAL output (baseline)
3. `gm_lint { workspace, engine }` - findings L1-L15 with severity +
   remediation (the canonical writer comes with the remediation itself).
   Record the INTEGRAL output (baseline)
4. `gm_next { workspace }` - the next action recommended by the pipeline
5. `gm_status { workspace }` - RN/PEND/CR dashboard (content context)
6. `gm_pack_list` - inventory of installed packs (id, kind, version vs
   remote)

## Report template (sections 1, 5 and 6 of gm-maintain)

```markdown
# KIT DIAGNOSIS - <YYYY-MM-DD HH:MM> (engine: <id>)

## 1. Diagnosis (read-only)
- Binary: <current version> · update available: <yes/no> · major jump: <yes/no>
- Doctor: <N checks ok · N alerts> · engine_config: managed <N> / personal-by-design <N> / non-reconstructible <N>
- Lint: <N findings - N error · N warning>
- Packs: <id | kind | state (up-to-date/outdated/incompatible)>
- gm_next: <recommended action> · gm_status: <RN/PEND/CR summary>

## 5. Findings -> canonical writer
| Layer | Finding | Remediation | Canonical writer |
|-------|---------|-------------|------------------|

## 6. engine_config - human pending items
- Non-reconstructible: <list or "none"> - operator decision

## Integral baseline (doctor + lint)
<complete output recorded for future delta>
```

## Edge Cases

- **No update available anywhere** (`has_update: false` everywhere): the
  run is a valid **health check** - "nothing to apply" report, baseline
  recorded all the same
- **`gm_doctor` reports non-reconstructible components**: declared as a
  HUMAN pending item in section 6 - never rebuild on its own
- **`gm_upgrade` reports a `dev` build**: report the dev-build version
  and guide the operator (`npm update -g golmet-cli` under npm
  management; manual rebuild if locally built) - do not attempt update
- **Partial tool failure**: `continue` - report carries what was achieved
  + pending item for the missing tool (the baseline is PARTIAL and that
  is declared)
- **Missing workspace**: ASK before starting - never assume the projects
  directory
- **Findings whose canonical writer belongs elsewhere** (e.g.: a skill of
  another domain): cite the writer in section 5 - do not run the
  remediation here
