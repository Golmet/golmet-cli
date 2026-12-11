---
name: gm-pack-update
description: >-
   Updates packs installed in the engine — `golmet pack update <repo> --engine <id>` resynchronizes the `~/.golmet/packs/` cache and reapplies the overlay validating `requires-core` (BREAKING-CHANGES.md) and no-override; the `golmet.yaml` pin rules and only moves under an explicit operator request. `golmet pack list`/MCP `gm_pack_list` for inventory.
requires: [file, glob, grep, shell, ask]
degrades: [edit, write, webfetch]
---


# gm-pack-update — Updating installed packs

Keeps the packs installed in the engine in sync with the remotes. The **pin**
rules: reapplying reinstalls from the state synchronized in the
`~/.golmet/packs/` cache; moving the pin (actually updating the version) is always
an explicit operator decision. `pack.yaml` contract in METHODOLOGY §3.1;
compatibility in `BREAKING-CHANGES.md`.

## Reads (upstream)

- `golmet.yaml` — registry (`packs: [{id, repo, pin}]`)
- Local cache `~/.golmet/packs/` — already synchronized packs (`pack.yaml`,
  `provides` paths)
- Engine content manifest — `pack:<id>` layer with origin and SHA
- Registry + `BREAKING-CHANGES.md` — core version and compatibility
  (`requires-core`)

## Generates (downstream)

- Overlay reapplied in the engine — copy of the `provides` paths (never
  `accumulation/` — which does not even enter `provides`)
- Pin updated in `golmet.yaml` only under an explicit request
- Delta report (old version → new, written/preserved/conflicts).
  **Never persists anything beyond that.**

## Never edits

- Canonical core components (L1) — only installs `provides` paths without
  collision; `no-override: true` prevents overwriting even a file managed by
  another pack
- `golmet.yaml` outside the `pin` field
- Remote repos — never commits or pushes (publish belongs to another skill)

## Tools

- `file`/`glob`/`grep`: **allow** — `golmet.yaml`, manifest, cache
  `pack.yaml`
- `shell`: **ask** — `golmet pack list`/`pack update`, read-only git on the cache
- `skill`: **allow** — `gm-pack-publish` when the operator wants to ADVANCE the
  pin
- `edit`/`write`: **only** `golmet.yaml` (the `pin` field)

## Error mode

- **Pack missing/corrupted in the cache** → resynchronize from the registered
  repo (`golmet pack add <repo> --engine <id>` — idempotent) and
  reapply.
- **`requires-core` incompatible** with the local core version → **clear
  FAILURE** pointing to `BREAKING-CHANGES.md`; skip the pack and record a pending item.
- **Path collision** (a `provides` collides with a canonical component) →
  **aborts without installing anything** from this pack (transactional — the runtime is never left half-applied).

## Workflow

1. **Inventory:** `golmet pack list` (or MCP `gm_pack_list`) + read the
   `golmet.yaml` — build the target pack list: all registered, or the
   `<id>` requested by the operator.
2. **Synchronize and reapply:** for each pack, `golmet pack update <repo>
   --engine <id>` resynchronizes the cache and applies the overlay (validates
   `requires-core` and no-override BEFORE writing — transactional per pack).
   Agentic alternative: MCP `gm_pack_update` with `source`, `engine` and
   `confirm=true` (`dry_run=true` to rehearse without writing).
3. **Resolve the version:** the `golmet.yaml` **pin** is the reproducibility
   reference. Moving the pin (version bump on the remote) happens **ONLY under an explicit operator
   request** ("update to the latest" moves it; "update the
   packs" reapplies the current pin). Reapplying by any other path is an error.
4. **Report:** per pack — synchronized version, files
   written/preserved/conflicts, pin (moved or kept), pending items (⚠️).

## Edge cases

- **Pin vs new version:** the `golmet.yaml` entry authorizes the destination; the
  pin guarantees reproducibility. **Never move the pin without an explicit request.**
- **Multiple packs:** processed independently — one failing does not
  block the others; pending items go to the final report.
- **Divergent local file:** preserved and reported as a conflict by the
  3-way overlay — never silently overwritten (`--force` is an explicit
  exception and still does not touch files managed by packs).
- **Cache wiped (disk cleanup):** `golmet pack add <repo> --engine
  <id>` rehydrates from the repo and reapplies at the `golmet.yaml` pin (the
  engine returns to the exact pin state).
