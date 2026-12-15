---
name: gm-pack-publish
description: >-
   Publishes the organization's pack to the remote repo — validates the clone's working tree, runs the pack evals, commits by explicit path, pushes to origin main (never force), reapplies the overlay in the engine (`golmet pack update <repo> --engine <id>` or MCP `gm_pack_update` with confirm), moves the `golmet.yaml` pin to the new SHA and reports the delta. Publishing counterpart of `gm-pack-update` (which consumes).
requires: [file, glob, grep, shell, ask]
degrades: [edit, write, webfetch]
---


# gm-pack-publish — Publishing the organization's pack

Closes the maintainer loop: edited the pack content → publish (commit +
push) → reapply in the engine → move the pin. Mirror of the pair:
`gm-pack-update` brings from the remote to the engine; this skill takes from
the clone's working tree to the remote and the engine. `pack.yaml`
contract in METHODOLOGY §3.1; compatibility in `BREAKING-CHANGES.md`.

## Reads (upstream)

- Pack clone — working tree, git state, `pack.yaml`
- `pack.yaml` — version/requires-core/no-override/provides
- `golmet.yaml` — pack registry (`packs: [{id, repo, pin}]`)
- Registry + `BREAKING-CHANGES.md` — core version and compatibility
- Engine content manifest — `pack:<id>` layer with origin and SHA-256

## Generates (downstream)

- Commit + push of the pack repo (origin main) — never force pushes
- Version bump in `pack.yaml` **only as a fallback** (pack WITHOUT
  `.github/workflows/version.yml`, SemVer). With the workflow, the CI owns
  `version`, `CHANGELOG.md` and tags — see *Versioning owner*
- Overlay reapplied in the engine — `golmet pack update <repo> --engine
  <id>` (or MCP `gm_pack_update` with `confirm=true`)
- Pin moved in `golmet.yaml` to the new SHA
- Delta report (files ±, new version and SHA, written/conflicts).
  **Never persists anything beyond that.**

## Never edits

- Canonical core components (L1) — no-override: `provides` only installs
  new paths; collision with a canonical path aborts the entire apply
- Pack `accumulation/` — it is organization content: publish via a normal
  pack commit, but NEVER alter the accumulated content yourself
- Third-party packs — only the pack registered in the operation
- `golmet.yaml` outside the `pin` field — repo/id are a scaffold decision

## Tools

- `file`/`glob`/`grep`: **allow** — `pack.yaml`, `golmet.yaml`, manifest,
  compat
- `ask`: **allow** — grouped confirmations (commit message, push, expected
  bump (informative, computed by the CI), pin move)
- `shell`: **ask** — `git status/diff/add/commit/push` on the pack clone,
  `golmet pack update`, `golmet eval`
- `edit`/`write`: **only** `golmet.yaml` (`pin` field); `pack.yaml` (the
  `version` line only) solely in the fallback (no `version.yml`). **NEVER**
  edit the `version` line when `.github/workflows/version.yml` exists

## Error mode

- **Clean working tree and nothing to publish** → reports *"nothing to
  publish"* and finishes without touching anything.
- **Push rejected (non-FF)** → **ABORTS** and guides a manual rebase on the clone;
  never force pushes.
- **`requires-core` incompatible** with the local core → **ABORTS** pointing to
  `BREAKING-CHANGES.md` (what changed in the major and how to migrate).
- **Canonical path × `provides` collision** → **ABORTS** without applying
  anything from this pack (no-override — transactional; the runtime is never left half-applied).
- **Pack regression eval failed** → do NOT publish; fix first
  (`golmet eval <fixture> --workspace <ws> --json`).

## Versioning owner

Detection (before the commit): if `.github/workflows/version.yml` exists in
the clone, versioning belongs to the CI — do NOT touch `version` in
`pack.yaml`, do NOT write `CHANGELOG.md`, do NOT create tags. The version is a
function of the Conventional Commit type: `feat` → minor, `fix` → patch,
`!`/`BREAKING CHANGE` → major, anything else (docs, chore, ci, style, build,
refactor, test) → none. Without `version.yml`: fallback to the manual bump
in `pack.yaml` (SemVer).

## Workflow

1. **Validate the id:** check the pack `<id>` in `golmet.yaml`; absent →
   ask (may be a new pack — offer `gm-pack-scaffold`).
2. **Inspect the clone:** `git status` + `git diff` — summarize the delta
   (files ±).
3. **Run the pack evals** (if there are fixtures): score with `golmet eval
   <fixture> --workspace <ws> --json` — all with PASS status before
   publishing.
4. **Confirm (a single round):** present the complete package — files,
   suggested commit message (Conventional Commits) / PR title, expected
   bump (informative, computed by the CI from the commit type), push and
   pin move — options approve / adjust / cancel.
5. **Commit:** `git add` by explicit path (never `git add -A`/`git add .`)
   + commit with a Conventional Commits subject (`feat: …`, `fix: …`,
   `docs: …`); bump `version` in `pack.yaml` only in the fallback (no
   `version.yml`). With a squash PR, the PR title follows Conventional
   Commits (it becomes the subject on main).
6. **Push:** `git push origin main` without hanging on a credential prompt
   (fail fast); missing credential → local commit kept + push
   pending item in the report.
7. **Reapply:** `golmet pack update <repo> --engine <id>` — validates
   `requires-core` × local core and no-override, resynchronizes the
   `~/.golmet/packs/` cache and applies the overlay; divergent local files are
   preserved and reported. Agentic alternative: MCP `gm_pack_update` with
   `source`, `engine` and `confirm=true` (`dry_run=true` to rehearse without
   writing).
8. **Move the pin:** update the `pin` in `golmet.yaml` to the new SHA.
9. **Report:** file delta (±), version expected by the CI (or the new
   version in the fallback) and SHA, apply result
   (written/preserved/conflicts). Guide the operator to check after the
   merge: `chore(release)` commit + tag created by the CI.

## Commit format

A real Conventional Commits subject (e.g. `feat(skills): add resumo skill`).
Only in the fallback (no `version.yml`):

```
release(pack): v<new-version> of pack <id>
```

## Edge cases

- **Merge conflict in `pack.yaml`:** keep the `version` line from the base
  side (main); NEVER "resolve" it by writing the computed version (the CI
  guard aborts with "bump não aplicado").
- **First publish post-scaffold:** pack repo without the `origin` remote →
  publishes locally only (commit ok, push pending) and records the
  `git remote add origin` pending item in the report.
- **Pack without changes:** clean working tree and HEAD == origin/main → *"nothing to
  publish"*; nothing is committed or reapplied.
- **`provides` colliding with a core path:** aborts the apply
  (no-override) — commit/push already done remain; guide renaming the path
  in `pack.yaml`.
- **Multiple packs:** run per pack, one at a time — never in batch; one
  failing does not publish the others over it.
