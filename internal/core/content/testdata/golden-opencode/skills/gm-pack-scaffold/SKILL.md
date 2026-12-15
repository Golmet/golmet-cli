---
name: gm-pack-scaffold
description: >-
   Onboarding of a NEW organization into the pack ecosystem (L2) — creates the complete pack skeleton from ONLY the METHODOLOGY §3.1 contract (pack.yaml, README, example components, empty accumulation), makes the first commit, creates the remote repo (`gh repo create <org>/<name> --private`), applies the `golmet-pack` topic on public packs (community discovery), registers in `golmet.yaml` and installs with `golmet pack add --engine <id>`. External-effect steps only with explicit operator confirmation.
requires: [file, write, glob, grep, shell, ask]
degrades: [edit, webfetch]
---


# gm-pack-scaffold — Organization pack scaffold

Onboarding of a new organization into the pack ecosystem (L2 layer): from
**only** the pack contract (METHODOLOGY §3.1), creates the complete
pack skeleton — nothing in the template assumes a specific organization.
External-effect steps (remote repo, `golmet.yaml` registration, engine
installation) only happen with explicit operator confirmation.

## Reads (upstream)

- `docs/METHODOLOGY.md` §3.1 — minimum pack contract: `id`, `name`, `version`,
  `requires-core`, `no-override`, `provides` (`agents/` and `skills/` only)
- `golmet.yaml` — already registered packs (`packs: [{id, repo, pin}]`)
- Local registry + `BREAKING-CHANGES.md` — core version to derive the
  `requires-core` range
- Pack cache (`~/.golmet/packs/`) — style reference and id uniqueness

## Generates (downstream)

- Pack skeleton in `packs/<id>/` (NEW):
  - `pack.yaml` (v0.1.0) — complete METHODOLOGY §3.1 contract, derived from the
    answers. `version: 0.1.0` is the baseline; if the pack later gains
    `.github/workflows/version.yml`, the CI takes over the `version` line from
    then on
  - Pack `README.md` — purpose, example installation, requirements
  - `agents/` and/or `skills/` — at least 1 example component
  - `accumulation/` (optional) — organization content that NEVER enters
    `provides`
- First commit in the pack repo (`git init -b main`)
- Remote repo — `gh repo create <org>/<name> --private` + `git remote add
  origin` + push (only with explicit confirmation)
- GitHub topic `golmet-pack` on the repo when PUBLIC — community discovery
  convention (`gh repo edit --add-topic golmet-pack`); a private pack does
  not get the topic
- Entry in `golmet.yaml` — `packs: [{id, repo, pin}]` (under confirmation)
- Installation in the engine — `golmet pack add <repo> --engine <id>` (pin at the
  resolved SHA)

## Never edits

- Existing core paths (L1) — no-override also holds at creation:
  `provides` colliding with a canonical component is renamed before installing
- Other organizations' packs
- `accumulation/` with real content — the scaffold only creates a skeleton with a README

## Tools

- `file`/`glob`/`grep`: **allow** — contract, registry, `golmet.yaml`, existing
  packs
- `ask`: **allow** — grouped questions (a single round per decision
  block)
- `shell`: **ask** — `git init`/`commit`/`push`, `gh repo create`,
  `golmet pack add`
- `edit`/`write`: **only** `packs/<id>/**` (NEW) and `golmet.yaml` (with
  confirmation)

## Error mode

- **Pack id already exists** (entry in `golmet.yaml` or the
  `~/.golmet/packs/` cache) → **ABORTS** with guidance: the pack exists, use
  `golmet pack update <repo> --engine <id>` to reapply.
- **`requires-core` incompatible** with the local core → aborts pointing to
  `BREAKING-CHANGES.md` (what changed in the major and how to migrate).
- **`provides` outside `agents/`/`skills/`** → aborts (the kit rejects it at
  installation — fix the path in `pack.yaml` before publishing).
- **`gh` not authenticated** → creates the complete local repo and records the
  remote pending item (`gh repo create` + push) in the report.
- **Operator refuses any confirmation** → still delivers the local skeleton and lists
  the pending items (remote, registration, installation).

## Workflow

1. **Collection (ONE round of grouped questions):**
   - organization name
   - pack id (`lowercase-hyphen`)
   - GitHub org (`<org>`; default: the one from `gh api user`, if any)
   - repo name (default `<org>-pack-<id>`; validate with the operator)
   - visibility (default `private`; public → the `golmet-pack` topic)
   - initial components (1+ example skill and/or agent)
2. **Validate:** id uniqueness (cache + `golmet.yaml`), absence of collision
   of the proposed `provides` with canonical paths (L1) and compatibility of the proposed
   `requires-core` range against the registry + `BREAKING-CHANGES.md`.
3. **Create the skeleton** in `packs/<id>/`:
   - `pack.yaml` v0.1.0 — `id`, `name`, `version: 0.1.0`, `requires-core`
     derived from the local core version, `no-override: true`, `provides` with the
     example components
   - Pack `README.md` — purpose, example `golmet pack add`, requirements
   - `agents/`/`skills/` — example components in the target engine format
   - `accumulation/{patterns,metrics}/README.md` (optional — only if the
     organization wants to accumulate knowledge in the pack repo)
4. **First commit:** `git init -b main` + initial commit in the pack repo
   (record the SHA for the pin).
5. **Question — remote repo:** confirmed → `gh repo create <org>/<name>
   --private` (or `--public`, with the operator aware) + `git remote add
   origin` + `git push -u origin main`. **Public → add the
   `golmet-pack` topic** (`gh repo edit <org>/<name> --add-topic golmet-pack`) — it is
   the marker the community uses to discover packs.
6. **Question — registration:** confirmed → entry in `golmet.yaml`
   (`packs: [{id, repo, pin: <sha>}]`).
7. **Question — install now:** confirmed → `golmet pack add <repo>
   --engine <id>`; report the overlay writes/preservations/conflicts.
8. **Final report:** what was created (files, commit, remote, topic,
   registration, installation) and what stayed pending (⚠️).

## Commit format

```
feat(pack): initial scaffold of pack <id>
```

## Edge cases

- **Id with an invalid character** (space, uppercase, `_`) → normalize to
  `lowercase-hyphen`; refuse if there is no unambiguous form.
- **Organization without a GitHub org** → ask for the org in the collection (do not assume).
- **Machine without `gh`** → complete local skeleton + explicit
  remote pending item in the report.
- **Public pack with organization data** → refuse the public push; suggest
  going back to `--private` (the `golmet-pack` topic only without sensitive data).
- **`provides` colliding with a core path** → aborts (no-override also holds at
  creation): rename the path in `pack.yaml` before installing.
