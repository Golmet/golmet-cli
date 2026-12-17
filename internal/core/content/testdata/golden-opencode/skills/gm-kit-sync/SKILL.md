---
name: gm-kit-sync
description: >-
   Materialization of the Golmet kit content into the engine - single end-to-end purpose: gm_update{dry_run:true} (official rehearsal - lists what would be written and what DR-008 would preserve) -> ask with effect+risk+preserved files -> gm_update{confirm:true} (full:true per the installation profile, essential default). force:true NEVER without an explicit operator request (discards customizations preserved by DR-008). Does NOT include the binary (gm-kit-upgrade) nor packs (gm-pack-update). Mutations exclusively via the MCP tool with confirm=true obtained through ask.
requires: [file, glob, grep, shell, ask]
degrades: [edit, write, webfetch]
---

# gm-kit-sync - Materializing the kit into the engine

Standalone purpose of the `kit` domain: materialize the kit **content**
(skills, agents, managed templates) into the engine config end to end -
rehearsal, single operator confirmation, application. It is the P2 step
of `gm-maintain` extracted. ONE mutation, ONE tool (`gm_update`), ONE
confirmation - never touching the binary (that is `gm-kit-upgrade`) or
packs (that is `gm-pack-update`).

## Differentiation

| Skill/tool | Does |
|------------|------|
| `gm-kit-sync` (this) | Materialization cycle: dry_run -> ask -> confirm -> apply -> DR-008 reconciliation |
| `gm_update` (tool) | The primitive: `{ dry_run: true }` rehearses / `{ confirm: true }` applies - this skill is the guard and the flow around it |
| `gm-kit-upgrade` | Updates the BINARY (`gm_upgrade`) - complementary, not included here |
| `gm-pack-update` (skill) | Syncs PACKS (per-pack overlay) - pack domain, reused without wrapping |
| `gm-maintain` | The full cycle - invokes this skill as step P2 |

## Reads (upstream)

- `docs/reference/tools.md` (kit repo) - contract of the `gm_update`
  tool, `full`/`essential` profile semantics and the `confirm=true` rule
- `docs/migration.pt-br.md` (Post-migration section) - the canonical
  per-repo update routine (convention `Golmet-<repo>-<action>`)
- Output of `gm_update { dry_run: true }` - what would be written + what
  **DR-008** would preserve (locally modified files)
- Installation profile (indicated by `gm_doctor`/install) - defines
  `full: true` or the essential default

## Generates (downstream)

- **Report IN THE CHAT** (template below) - rehearsal, decision,
  outcome, reconciliation; nothing persisted to a file without an
  explicit request
- The mutation itself is EXCLUSIVELY `gm_update { confirm: true }` - the
  kit writes its own state (content manifest, lockfile, pack overlay)
- Manual reconciliation pending item when DR-008 preserves modified
  files - DECLARED in the report, never resolved here

## Never edits

- No direct edits - no `edit`/`write`; the mutation goes ONLY through the
  tool with `confirm=true`
- `gm_update { confirm: true }` NEVER without the `ask` approved FOR THIS
  materialization (effect + risk + preserved-files list in the question;
  a previous blanket "yes to everything" does not count)
- `dry_run` ALWAYS before the first application - never confirm without
  rehearsal
- `force: true` NEVER without an EXPLICIT operator request (discards
  customizations preserved by DR-008)
- Pack `accumulation/` and the `sources.yaml` pin untouchable
- Does NOT update the binary (`gm_upgrade` belongs to `gm-kit-upgrade`);
  does NOT touch packs (`gm_pack_update` belongs to the pack domain); no
  git operations
- "Non-reconstructible" components pointed by `gm_doctor` - declared as a
  human pending item, never rebuilt on its own

## Tools

- **Kit MCP tools:** `gm_update { dry_run: true }` (rehearsal) and
  `gm_update { confirm: true }` (applies - only after an approved ask)
- **`ask`** - the ONLY confirm channel: one ask with declared effect +
  risk + files preserved by DR-008
- **`read` / `glob` / `grep`** - check dry_run output, content manifest,
  installation profile
- **Read-only CLI fallback**: `golmet update --check` when the tool does
  not cover - mutation commands NEVER via shell (the path is ALWAYS MCP)
- No `edit`/`write`; no git operations

## Error mode

`continue` - the rehearsal ALWAYS runs; a failed or denied application
never leaves the runtime half-done (the kit tool is transactional by
design - the overlay applies entirely or aborts without partial state):
report the state and end. Ask denial = end without mutation, recorded in
the report.

## Algorithm

### Step 1 - Rehearse (nothing is applied)

`gm_update { dry_run: true }` - the official rehearsal: lists what would
be written and what DR-008 would preserve.

### Step 2 - Confirm (single ask)

One `ask` with: effect (materializes managed content into the engine -
profile `<essential | full>` per the installation), risk (overwrites
stale managed content) and the list of files DR-008 would preserve. If
there are preserved files: the manual reconciliation pending item enters
the question itself. Denial = end without mutation.

### Step 3 - Apply

`gm_update { confirm: true }` - `full: true` if the installation profile
is complete (indicated by `gm_doctor`/install); essential default.
Report the outcome.

### Step 4 - Reconcile (declare, do not resolve)

Files modified and preserved by DR-008 -> **manual reconciliation
pending item** declared in the report (the operator decides: fold the
customization in, accept the kit version, or force - which only the
operator can request). New content in the engine -> point to an **engine
restart** for it to take effect.

## Report template

```markdown
# ENGINE MATERIALIZATION - <YYYY-MM-DD HH:MM> (engine: <id>)
- Profile: <essential | full> · Rehearsal: <N files to write · N preserved by DR-008>
- Approved by operator: <yes/no> · force: <no | yes (explicit request)>
- Result: <applied | denied | failure (<reason>) | nothing to do>
- DR-008 reconciliation: <list of preserved files or "none">
- Suggested next step: engine restart - operator decision
```

## Edge Cases

- **DR-008 preserved modified files**: manual reconciliation pending item
  DECLARED - `force: true` only under an explicit operator request
  (never proactively suggested as a shortcut)
- **Engine without skills dir / empty config** (new machine): the
  dry_run shows it; application with `full: true` (if complete profile)
  materializes - confirm the profile before the confirm
- **Operator asks "rehearse only"**: run Step 1 and end - the dry_run is
  read-only by definition
- **Operator approved the whole cycle beforehand** (e.g.: came from
  `gm-maintain`): the individual ask remains MANDATORY - the composer
  enforces the toll, this skill does not waive it
- **Application failure**: transactional tool (the overlay applies
  entirely or aborts) - report state, no automatic retry
- **Pack requests in the middle of the sync**: re-route to
  `gm-pack-update` (pack domain) - do not mix overlays in this run
