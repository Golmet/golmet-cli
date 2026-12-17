---
name: gm-kit-upgrade
description: >-
   Self-update of the Golmet kit binary - single end-to-end purpose: gm_upgrade{check:true} -> no update: reports and ends; major jump: cite BREAKING-CHANGES.md MANDATORILY in the confirm; single ask with effect+risk -> gm_upgrade{confirm:true}; post: rollback available at <bin>.old, under npm management guide `npm update -g golmet-cli`, dev build NEVER self-updates (guides the operator). Does NOT include engine content materialization (gm-kit-sync) nor packs (gm-pack-update). Mutations exclusively via the MCP tool with confirm=true obtained through ask.
requires: [file, glob, shell, ask]
degrades: [edit, write, webfetch]
---

# gm-kit-upgrade - Binary self-update

Standalone purpose of the `kit` domain: update the kit **binary**
(`golmet-cli`) end to end - check, major-jump decision, single operator
confirmation, application and post-guidance. It is the P1 step of
`gm-maintain` extracted. ONE mutation, ONE tool (`gm_upgrade`), ONE
confirmation - never touching engine content (that is `gm-kit-sync`) or
packs (that is `gm-pack-update`).

## Differentiation

| Skill/tool | Does |
|------------|------|
| `gm-kit-upgrade` (this) | Binary cycle: check -> ask -> confirm -> apply -> post-guidance |
| `gm_upgrade` (tool) | The primitive: `{ check: true }` read-only / `{ confirm: true }` applies - this skill is the guard and the flow around it |
| `gm-kit-sync` | Materializes the kit CONTENT into the engine (`gm_update`) - complementary, not included here |
| `gm-kit-diagnose` | Full read-only diagnosis - to know WHETHER updating is worth it |
| `gm-maintain` | The full cycle - invokes this skill as step P1 |

## Reads (upstream)

- `BREAKING-CHANGES.md` (kit repo root) - MANDATORY citation in the
  confirm when there is a major jump; missing locally -> consult the kit
  repo release notes and point to them
- `docs/reference/tools.md` (kit repo) - contract of the `gm_upgrade`
  tool and the cross-cutting rule: mutation requires `confirm=true`
- Output of `gm_upgrade { check: true }` - current version, `has_update`,
  major jump, binary management (npm / dev build)

## Generates (downstream)

- **Report IN THE CHAT** (template below) - cycle outcome, nothing
  persisted to a file without an explicit request
- The mutation itself is EXCLUSIVELY `gm_upgrade { confirm: true }` - the
  kit guards are the mechanism; native rollback at `<bin>.old`

## Never edits

- No direct edits - no `edit`/`write`; the mutation goes ONLY through the
  tool with `confirm=true`
- `gm_upgrade { confirm: true }` NEVER without the `ask` approved FOR THIS
  upgrade (effect + risk in the question; a previous blanket "yes to
  everything" does not count)
- A major jump WITHOUT citing `BREAKING-CHANGES.md` in the ask is
  forbidden
- Does NOT materialize engine content (`gm_update` belongs to
  `gm-kit-sync`) - do not run `gm_update` here, not even "for
  convenience"
- Does NOT touch packs (`gm_pack_update` belongs to the pack domain)
- No `force` exists in this tool - if the output indicates manual
  intervention, guide the operator; no git operations

## Tools

- **Kit MCP tools:** `gm_upgrade { check: true }` (read-only) and
  `gm_upgrade { confirm: true }` (applies - only after an approved ask)
- **`ask`** - the ONLY confirm channel: one ask with declared effect +
  risk (and `BREAKING-CHANGES.md` cited when major)
- **`read` / `glob`** - read `BREAKING-CHANGES.md` and check outputs
- **Read-only CLI fallback**: `golmet upgrade --check` when the tool does
  not cover - mutation commands NEVER via shell (the path is ALWAYS MCP)
- No `edit`/`write`; no git operations

## Error mode

`continue` - the check ALWAYS runs; a failed or denied application never
leaves the runtime half-done (the kit tool is transactional by design,
rollback at `<bin>.old`): report the state and end. Ask denial = end
without mutation, recorded in the report.

## Algorithm

### Step 1 - Check

`gm_upgrade { check: true }` - current version, `has_update`, major jump,
binary management.

### Step 2 - Decide

- **No update** (`has_update: false`): report "binary up to date at
  <version>" and END (nothing to confirm)
- **`dev` build**: NEVER self-updates - guide the operator (`npm update
  -g golmet-cli` under npm management; manual rebuild if locally built)
  and end
- **Update available**: go to Step 3

### Step 3 - Confirm (single ask)

One `ask` with: current version -> target version, effect (binary
self-update, rollback at `<bin>.old`), declared risk and - on a major
jump - the summary of `BREAKING-CHANGES.md` MANDATORILY cited (missing
file -> kit repo release notes). Denial = end without mutation.

### Step 4 - Apply

`gm_upgrade { confirm: true }` - report the outcome.

### Step 5 - Post-guidance

- Rollback available at `<bin>.old` (always mention)
- Binary under npm management -> guide `npm update -g golmet-cli`
- Engine content possibly stale relative to the new binary -> POINT to
  `gm-kit-sync` as the next step (do not run it)

## Report template

```markdown
# BINARY UPGRADE - <YYYY-MM-DD HH:MM>
- Check: <current version> -> <target version | "up to date"> · major: <yes/no> · management: <npm | dev | other>
- BREAKING-CHANGES cited: <yes/no/n.a.>
- Approved by operator: <yes/no>
- Result: <applied | denied | failure (<reason>) | nothing to do>
- Post: rollback at <bin>.old · <npm/dev guidance>
- Suggested next step: gm-kit-sync (materialize content) - not executed
```

## Edge Cases

- **`dev` build** (`go install`/npm link): never self-update - guide and
  end
- **Major jump with no local `BREAKING-CHANGES.md`**: cite the kit repo
  release notes in the ask - never confirm a major without a breaking
  reference
- **Application failure**: transactional tool - report state + rollback
  `<bin>.old`, no automatic retry
- **Operator asks "check only"**: run Step 1 and end at Step 2 without
  ask (check is read-only)
- **Operator approved the whole cycle beforehand** (e.g.: came from
  `gm-maintain`): the individual ask remains MANDATORY - the composer
  enforces the toll, this skill does not waive it
