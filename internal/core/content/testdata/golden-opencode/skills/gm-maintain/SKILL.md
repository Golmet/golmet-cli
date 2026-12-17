---
name: gm-maintain
description: >-
   Composer of the transactional kit maintenance cycle - one entry point for the complete maintenance of an adopted installation (binary + engine + packs + docs workspace), in four phases that DELEGATE to the purpose skills: F0 invokes gm-kit-diagnose (integral read-only baseline), F1 consolidates the numbered plan with dry_run/preview applying NOTHING, F2 runs each step after an INDIVIDUAL ask delegating to gm-kit-upgrade (binary), gm-kit-sync (engine materialization) and gm-pack-update (packs - failed requires-core skips THAT pack, blocking pending item of it, the others continue), F3 delta (doctor+lint against the baseline + gm_validate) closing with the consolidated report. A blanket "yes" at the start does NOT authorize the next step. Publishing a pack (commit/push/pin move) is the gm-pack-publish boundary; no git operations.
requires: [file, glob, grep, shell, ask, skill]
degrades: [edit, write, webfetch]
---

# gm-maintain - Transactional kit maintenance cycle (composer)

One entry point for the complete maintenance routine - a **thin composer
of the cycle**: read-only diagnosis -> plan -> execution with per-step
confirm -> re-verification. The phases DELEGATE to the purpose skills
(`gm-kit-diagnose`, `gm-kit-upgrade`, `gm-kit-sync`, `gm-pack-update`)
and to the kit MCP tools (the AI path, where the `confirm`/`dry_run`
guards are applied); the operator approves EACH step individually. This
skill does NOT reimplement the purposes - it composes them and enforces
the toll.

## Differentiation

| Skill/tool | Does |
|------------|------|
| `gm-maintain` (this) | The FULL cycle: F0 diagnose -> F1 plan -> F2 mutations with per-step confirm -> F3 re-verification + report |
| `gm-kit-diagnose` | Standalone purpose: integral read-only diagnosis (F0) + baseline |
| `gm-kit-upgrade` | Standalone purpose: binary self-update (check -> ask -> confirm -> post) |
| `gm-kit-sync` | Standalone purpose: content materialization into the engine (dry_run -> ask -> confirm) |
| `gm-pack-update` (skill) | Pack domain purpose: syncs packs - reused without wrapping |
| `gm_doctor` / `gm_lint` (tools) | One diagnosis slice each - consumed by F0/F3 |
| `gm-cli-orchestrator` | Router subagent: ISOLATED requests go straight to the purpose; the full cycle comes here |
| `gm-next` | Recommends ONE next action (read-only) - never runs a mutation |
| `gm-adopt` / `gm-setup` | Format adoption handshake / first-time configuration - not the update routine |
| `gm-pack-publish` | Publishes the pack (commit + push + pin move) - EXPLICIT boundary: out of scope |

## Reads (upstream)

- Purpose skills (flow sources): `gm-kit-diagnose`, `gm-kit-upgrade`,
  `gm-kit-sync` (each SKILL body)
- `docs/reference/tools.md` (kit repo) - contract of the `gm_*` tools and
  the cross-cutting rule: mutations require `confirm=true`, `dry_run`
  applies nothing
- `docs/reference/lint.md` - the L1-L15 layers and the **canonical
  writer** of each remediation
- `docs/migration.pt-br.md` (Post-migration section) - the canonical
  per-repo update routine (convention `Golmet-<repo>-<action>`)
- `BREAKING-CHANGES.md` (kit repo root) - cited MANDATORILY when there is
  a major jump (the `gm-kit-upgrade` ask requires it); missing locally ->
  kit repo release notes
- `coredata/registry.yaml` (T5) - kit component inventory
- Tool output (`gm_doctor`, `gm_lint`, `gm_pack_list`, `gm_pack_update`
  without confirm) - the real state and the previews

## Generates (downstream)

- **Consolidated report IN THE CHAT** (template below). Never persists to
  a file without an explicit request
- Mutations applied EXCLUSIVELY via purpose skills and kit tools with
  `confirm=true` - the kit writes its own state (content manifest,
  lockfile, pack overlay)
- Pending items delegated to their own skills: `gm-pack-publish`
  (publish/pin move), `gm-setup` (config repair), canonical lint writers

## Never edits

- **Never runs a mutation without `confirm=true` obtained via `ask` FOR
  THAT STEP** - a blanket "yes" at the start does not authorize the next
  step
- Never reimplements a purpose - the F0 IS `gm-kit-diagnose`; binary IS
  `gm-kit-upgrade`; materialization IS `gm-kit-sync`; packs IS
  `gm-pack-update`
- Never discards pack `accumulation/` (accumulated data is never lost)
- Never touches the `sources.yaml` pin - moving the pin is an operator
  decision via `gm-pack-publish` (the skill only MENTIONS the path)
- No git operations - no commit, push or publish (the operator decides
  when to publish)
- Never runs `force=true` on `gm_update` - only under an explicit
  operator request (discards customizations preserved by DR-008)
- Never rebuilds "non-reconstructible" components pointed by `gm_doctor`
  - they become human pending items declared in the report
- Module artifacts and application code (outside the kit scope)

## Tools

- **Purpose skills (via the `skill` capability):** `gm-kit-diagnose` (F0
  and baseline), `gm-kit-upgrade` (P1), `gm-kit-sync` (P2)
- **Kit MCP tools:** `gm_doctor`, `gm_lint`, `gm_validate` (F3 - delta
  and payload §11), `gm_pack_update` WITHOUT confirm (F1 preview), `gm_next`,
  `gm_status`, `gm_pack_list` (read-only)
- **`ask`** - the only confirm channel: one ask PER mutation step, with
  declared effect and risk; denial/skip becomes a pending item in the
  plan
- **CLI fallback via shell** (read-only, when a tool does not cover):
  `golmet doctor --engine`, `golmet lint` - mutation commands ALWAYS go
  through the MCP/skills path with confirm
- No `edit`/`write` - mutations go through the purpose skills/tools (the
  kit guards are the mechanism); no `shell` for git

## Error mode

`continue` - the diagnosis (F0) ALWAYS runs to completion; a pending or
failed mutation does not block the following steps (packs are independent
of each other). Partial diagnosis failure -> the report carries what was
achieved + the declared pending item. No update failure ever leaves the
runtime half-done: the kit skills/tools are transactional by design; the
skill only reports.

## Algorithm

Input parameters: `workspace` (the docs workspace - if not informed, ASK
before F0; never assume) and `engine` (default `opencode`).

### Non-negotiable guards (hold in every phase)

1. `confirm=true` NEVER without operator approval for THAT specific step
   (individual ask per step)
2. `dry_run`/preview ALWAYS before the first application of
   `gm_update`/`gm_pack_update`
3. Pack `accumulation/` untouchable; `sources.yaml` pin untouchable (only
   mention `gm-pack-publish` as the operator path)
4. Pack publish/push is NOT in scope (`gm-pack-publish` boundary)
5. No git operations
6. Files modified and preserved by DR-008 (update without force) ->
   manual reconciliation pending item in the report; `force` only under
   an explicit request

### F0 - Diagnosis (100% read-only)

Invoke the **`gm-kit-diagnose`** skill (parameters `workspace`, `engine`)
and adopt its report as the baseline: INTEGRAL `gm_doctor` + `gm_lint`
output, major-jump flag from `gm_upgrade`, pack inventory, `gm_next` and
`gm_status`. Nothing is re-run here - the purpose skill is the source.

### F1 - Plan (nothing is applied here)

1. Consolidate the F0 findings into a list of required mutations
2. Rehearse each mutation WITHOUT applying:
   - Materialization: the `gm_update { dry_run: true }` rehearsal comes
     from `gm-kit-sync` when needed - otherwise rehearse now
   - Packs: `gm_pack_update { repo, engine }` WITHOUT confirm - the guard
     fails with an explicit message and returns the preview of what it
     would apply
3. Present the NUMBERED plan (P1..Pn) - each step with skill/tool,
   effect, risk and the dry_run/preview attached - and WAIT for the
   operator

### F2 - Execution with per-step confirm

Each step only runs after an `ask` with SPECIFIC approval for it (effect
+ risk in the question; denial or skip = pending item in the report).
Execution DELEGATES to the purpose skill (which repeats its own
individual ask - the toll is double and non-negotiable):

- **P1** `gm-kit-upgrade` - if `has_update`; major jump -> the skill cites
  `BREAKING-CHANGES.md` in the confirm; dev build -> guidance without
  mutation
- **P2** `gm-kit-sync` - materializes kit content into the engine;
  `full: true` if the installation profile is complete (essential
  default); DR-008 preserved -> reconciliation pending item in the report
- **P3** `gm-pack-update` - ONE per outdated pack, in plan order; a
  `requires-core` failure -> skip THIS pack (blocking pending item of
  that pack) and continue with the others

### F3 - Re-verification (before/after delta)

1. Re-run `gm_doctor` + `gm_lint` with the same F0 parameters - compare
   against the F0 baseline: resolved x remaining findings
2. `gm_validate { workspace }` - workspace payload (errors/warnings §11)
3. Anything that persists = remaining, with the canonical writer of its
   remediation

### Output

Consolidated report in the chat (template below). End WITHOUT executing
anything beyond scope - publishing/pinning stays as a suggested next step
for the operator to decide.

## Report template

```markdown
# MAINTENANCE REPORT - <YYYY-MM-DD HH:MM> (engine: <id>)

## 1. Diagnosis (F0 - gm-kit-diagnose)
- Binary: <current version> · update available: <yes/no> · major jump: <yes/no>
- Doctor: <N checks ok · N alerts> · engine_config: managed <N> / personal-by-design <N> / non-reconstructible <N>
- Lint: <N findings - N error · N warning>
- Packs: <id | kind | state (up-to-date/outdated/incompatible)>
- gm_next: <recommended action> · gm_status: <RN/PEND/CR summary>

## 2. Plan (F1) - nothing applied
| # | Step | Skill/Tool | Effect | Risk | dry_run/preview |
|---|------|------------|--------|------|-----------------|

## 3. Execution (F2) - per-step confirm (delegated to the purpose)
| # | Step | Skill | Approved by operator? | Result (done/skipped/failed) |
|---|------|-------|----------------------|-------------------------------|

## 4. Re-verification (F3)
- Lint delta: <N resolved · N remaining> · Doctor delta: <...>
- gm_validate: <N errors · N warnings>

## 5. Remaining findings -> canonical writer
| Layer | Finding | Remediation | Canonical writer |
|-------|---------|-------------|------------------|

## 6. engine_config - human pending items
- Non-reconstructible: <list or "none"> - operator decision

## 7. Reconciliation and boundaries
- DR-008 preserved (local customizations): <list or "none">
- sources.yaml pin: <kept> - moving the pin/publishing = gm-pack-publish (operator decision)

## 8. Next steps
- <ordered suggestions - never executed without a request>
```

## Edge Cases

- **No update available anywhere** (`has_update: false` everywhere): the
  routine becomes a health check - F0 + light F3, "nothing to apply"
  report; F2 does not exist. Still valid as a periodic health check
- **Pack incompatible with `requires-core`**: `gm_pack_update` fails with
  a message pointing at `BREAKING-CHANGES.md` -> BLOCKING pending item of
  that pack (recorded in section 7); the other packs continue
  (independent processing)
- **Engine without skills dir / empty config** (new machine or clean
  config): `gm_doctor` points it; step P2 (`gm-kit-sync`) materializes -
  `full: true` if the profile is complete
- **`gm_upgrade` reporting a `dev` build** (binary is a local build): P1
  guides the operator without attempting an update - the purpose skill
  handles it
- **`gm_update` preserved modified files (DR-008)**: manual reconciliation
  pending item in section 7; `force: true` ONLY under an explicit
  operator request (discards customizations)
- **Blanket "yes" given in advance**: does not authorize - re-confirm each
  step individually (guard 1; the purpose skill repeats the toll)
- **`gm_doctor` points non-reconstructible components**: human pending
  item declared in section 6 - the skill never rebuilds on its own
- **Operator asks for a single purpose** ("binary only", "materialize
  only"): NOT this skill - route to the standalone purpose (via
  `gm-cli-orchestrator` or direct invocation)
