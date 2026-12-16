<p align="center">English | <a href="METHODOLOGY.pt-br.md">Português (Brasil)</a></p>

# METHODOLOGY v1 — Normative Specification of the GOLMET Workspace

> **Alias rule:** `FORMAT §N` == `METHODOLOGY §N` (renamed 2026-12). The
> machine key in `golmet.yaml` is now `methodology: 1`. It was `format: 1`;
> the old key is still accepted as a deprecated alias (see §3).

> **Version:** 1 (draft F1) · **Consumers:** the GOLMET kit (validates) ·
> agentic engines (execute transitions) · future external ingestors.
> This document is **the contract** third parties implement. It lives in the
> public repo as a snapshot.

**Requirement convention** (RFC 2119 adapted):
- **MUST / MUST NOT** — violation = **hard** error (`golmet validate` exit ≠ 0, blocks CI).
- **WARNING** — violation reported by `golmet doctor`, **does not block**.
- **MAY** — optional, unchecked.

---

## 1. Scope (D1 — declared truth vs. inferred)

The METHODOLOGY governs only the **normative state** of the product: what was decided and formalized in a document. **Implementation** state is inferred by code analysis — never claimed by the methodology. The kit detects **stale evidence** (hash ≠ current HEAD); it never declares "not implemented".

## 2. Workspace layout

```
<Product>/                          # workspace (user-versioned root)
├── golmet.yaml                     # manifest — MUST exist
├── golmet.index.json               # States Index — WRITTEN ONLY BY THE KIT (§8)
├── .golmet/                        # KIT ZONE — vendored (DR-008: update rewrites, preserving modified files)
│   ├── skills/gm-*/SKILL.md        #   embedded MINIMUM subset
│   └── manifest.json               #   VERSION + SHA-256 per skill
├── PROJECT_CHARTER.md              # Charter entity
├── REQUIREMENTS.md                 # RN + PEND entities
├── CHANGE_REQUESTS.md              # CR entity
├── DECISIONS.md                    # ADR entity
├── analysis/<RN-NNN — <title>/     # Spec entity (functional + technical)
│   ├── RN-NNN — Analise-Funcional.md
│   └── RN-NNN — Analise-Tecnica.md
├── delivery/<group>/RN-NNN — <title> — Feature.md   # Feature + Tasks
├── reverse/CANDIDATES.md           # Candidate entity (optional)
│   └── guide/                      # the legacy's human layer (gm-legacy-guide): OVERVIEW.md,
│                                   #   IMPACT_MAP.md, GUIDES/<domain>.md, FORMS/<domain>.md
│                                   #   (+ LEGACY_CONTEXT.md) — the jury on top, the reading in guide/
└── specs/                          # technical downstream (DATA_MODEL, API_CONTRACTS, UI_SPEC…)
                                    #   single aggregate (specs/DATA_MODEL.md) OR split
                                    #   by micro-context (specs/data_model/ + INDEX.md — §7.7.1)
```

`golmet init` creates this layout **never silently** — it asks what to
initialize, confirms before creating and, in scripts, requires explicit
flags (§2.4).

### 2.1 GOLMET content layers (DR-021)

The content installed by the kit follows four layers, weakest to
strongest: **L0 embedded** (the MINIMUM subset inside the binary),
**L1 FULL** (the canonical components embedded — the kit is the single
writer), **L2 packs** (organization/community layers) and **L3 local**
(the operator's creations and customizations). The precedence is
`local > pack > full > minimum`. *(Legacy note: the layer value `base` —
the MINIMUM zone's historical name — is still dual-read by the binaries
wherever the layers model appears.)*

- `golmet install --full` materializes L1 into the engine config; the kit
  is the single writer of the rendered artifacts.
- The manifest records `layer`, origin and SHA-256 per file; older
  manifests without those fields remain valid.
- `golmet update --full --engine <id>` applies the overlay with 3-way
  detection: a local file diverging from the last recorded SHA is
  preserved and reported as a conflict; it is never silently overwritten.
  `--force` is the explicit exception for local customizations, without
  overwriting files managed by packs.
- **Evolution (M32):** the external-core mechanism (DR-021 — the `--core`
  acceptance of a Git/local source by the CLI and the MCP tools) was
  **superseded by the pack model**: the content variant is the **L2 pack
  mounted over the embedded FULL** (the decision dates from the extinction
  of the core repo — the term "core" now designates only the embedded
  content). The embedded FULL is the only L1 path.

> **NOTE (CLI profiles):** the `golmet install` profiles are `essencial`
> (L0+MINIMUM into the workspace `.golmet/` zone — the repository's kit,
> versioned with the repo, any engine) and `completo` (L1 FULL into the
> engine with native skills — today only opencode and claude-code, derived
> via the `SkillsDir` criterion; engines without native skills fail
> fail-closed at the entry points). The **LAYER** names L0–L3 remain those
> of DR-021 — a profile is an experience contract, a layer is content
> provenance; the legacy values `base`/`full` remain accepted as internal
> aliases of the flags.

**Zone counts (reconciled 2026-12):** the registry
(`coredata/registry.yaml`) registers **127 components**; the FULL bodies
live flat in `coredata/full/` — **125 canonical `<id>.md` bodies plus 6
`<id>.agent.md` subagent variants** (§10.1) — plus the
`gm-knowledge-graph/` asset subdir. The MINIMUM zone ships **exactly 16
skills** (`coredata/minimum/gm-*/SKILL.md`). The former "93 components"
count is stale.

- **Delivery group** = free subfolder (`2026-10`, `core`, …) — the kit does not interpret the name.
- **Kit zone (`.golmet/`)**: vendored MINIMUM skills + manifest (DR-008) — the engine adapters written by `init` (`.opencode/`, `.mcp.json`, `.cursor/`) point here; that is what makes the workspace multi-engine without global config.
- **Legacy variant tolerated by `golmet adopt`:** `delivery/<group>/<RN-NNN — <title>>/RN-NNN — <title> — Feature.md` (the Feature inside its own folder). `adopt` does not move files; `validate` accepts both and recommends the normalization.
- **Organization container** (optional): a root with `golmet.yaml` (`container: true`), `CONSTITUTION.md`, `INDEX.md` (generated by the kit) and workspaces as subfolders — canonical structure in §2.3.

### 2.2 Stack-templates registry (kit-canonical — the kit knows HOW, the organization defines WHAT)

The per-stack boilerplates registry is KIT-CANONICAL content (a kit asset,
organization-neutral — IMP-105): the source lives in
`coredata/rules/stack-templates.yaml` and the install materializes it into
`<config>/profile/stack-templates.yaml` (core layer). The kit knows HOW to
bootstrap (clone mechanics, rename, env, `post_setup_script`); the
organization defines WHAT via the `boilerplate_org` field of
`profile/client-profile.md` (IMP-103) — the `boilerplate` field is RELATIVE
to the org and the boilerplates themselves live in the organization's
REPOS: the kit never embeds them.

```yaml
boilerplate_org: <from the client-profile — the boilerplate_org field (IMP-105)>  # <...> placeholder accepted
templates:
  <stack>:                # e.g. .NET, Angular, Rust — id used by the playbooks and the detector
    boilerplate: <boilerplate_org>/<repo> | null   # null = stack without a boilerplate created in the org yet
    detect: [<glob>, …]   # file patterns to detect the stack
    description: …        # required when boilerplate is non-null
    ref: <tag|branch>     # OPTIONAL — determinism: clones a fixed state (`git clone --branch <ref> --depth 1`)
                          #   instead of HEAD/main, which can move and break the post-clone; absent = HEAD/main
    post_setup_script: <path rel. to the boilerplate>  # OPTIONAL — script the BOILERPLATE itself ships
                          #   (e.g. scripts/setup.ps1); present → deterministic post-clone execution
                          #   (shell by extension: .ps1 → powershell, .sh → bash; failure = a clear error)
                          #   and `post_setup` (prose) becomes a VERIFICATION checklist; absent → guided prose
    pre_setup: … | null   # prose — what to do before cloning
    post_setup: … | null  # guided prose (no script) or a verification checklist (with script)
    base_image / db_image / compose_ports / conventions: …   # stack metadata
```

Local editing of the materialized `profile/stack-templates.yaml` =
detected customization (the file is managed by the content manifest; the
FULL install re-materializes the canonical one over it).

**The organization's registry IN-PLACE in the pack (pack-first — M15):**
the organization's FILLED-IN registry (real boilerplates + `ref`s) lives in
the org's state pack: `packs/<id>/rules/stack-templates.yaml` (the shelf's
T3 convention: config `profile/*` · pack `packs/<id>/rules/*`) — there the
team inherits the org's boilerplates via `golmet pack add`/`pack update`,
with no silent local customization. `gm-stack-boilerplate` loads
PACK-FIRST with fallback: an existing pack registry OVERRIDES the kit's
per stack (same key = the pack wins; stacks only in the kit = kept);
multiple packs with a registry → `ask`; absent → fallback to the kit's
canonical `profile/stack-templates.yaml`.

The lint validates the minimum schema of BOTH registries with the same
rule (check **L9** — §9.1): parseable YAML, `boilerplate_org` present,
every template with a non-empty `detect` and a `boilerplate` key present
(null accepted), `description` present when `boilerplate` is non-null;
missing file = silent skip (the install materializes the kit's; a pack
without a registry is a legitimate state).

**Boilerplate release (the org's cycle, 4 steps):** (1) tag the
boilerplate (e.g. `v0.1.1` in the `Boilerplate.*` repo) → (2) update the
`ref` in the pack's `rules/stack-templates.yaml` → (3) commit +
`golmet pack publish` → (4) team: `golmet pack update`.

### 2.3 Organization container — canonical structure and the scoping rule

The root of a container (`golmet.yaml` with `container: true`) is NOT a
product workspace: it does not run the RN pipeline (no index/charter/entity
scan — the doctor runs the hierarchy checklist; the lint validates the
container's L7/L1). Canonical root structure:

```
<Container>/
├── golmet.yaml            # methodology: 1 · container: true · versioning: org-repo | products-repo · products: [<Product>, …]
├── CONSTITUTION.md        # the organization's principles
├── INDEX.md               # container navigation (IMP-012) — the index of products
├── .gitignore             # the ORG's (M29): .golmet/* (working zone) + OS/editor
├── .golmet/               # the kit's WORKING ZONE in the org — GITIGNORED (M19):
│   ├── meetings/          #   org-wide checkpoints
│   ├── migrations/        #   org process history (pilots, audits, plans)
│   └── skills/            #   OPTIONAL (org-repo): the org's KIT zone — the essential
│                          #   profile installs the MINIMUM skills here and gains the !.golmet/skills/
│                          #   exception in .gitignore (the org team inherits everything on clone)
├── <Product>/…            # child workspaces — the §2 layout varies BY MODEL (below)
└── .git/                  # meta (hidden/tooling files stay outside the contract)
```

**The 2 organization versioning models (`versioning:` in the container's
golmet.yaml — M29):**

- **`org-repo`** (the reality of orgs that version everything in a single
  repo — the org is the Git repo and the products are its folders): the
  ORGANIZATION is the repo — the `.gitignore` belongs to
  the org root (`init --org` creates it: `.golmet/*` + OS/editor), the kit
  zone belongs to the ORG (optional — `golmet update` essential at the root
  installs `.golmet/skills/` and gains the `!.golmet/skills/` EXCEPTION in
  the gitignore: `.golmet/*` ignores the CONTENT so the negation works;
  without update, the org stays without a kit zone) and the **product
  workspace is born WITHOUT its own `.golmet/`** (golmet.yaml + charter +
  entities + reverse/ + specs/ + golmet.index.json — the org's versioning
  already covers it; a product's own `.gitignore` is NOT created).
- **`products-repo`** (the classic DR-008 model — the retroactive default
  of containers without the field): each product is its own repo — each
  product's `.golmet/` is ITS repo's kit (versioned, the product team
  inherits) and the `.gitignore` belongs to each product.

`init --org` declares `versioning: org-repo` (the init --org default —
the case of such orgs) and is idempotent (existing golmet.yaml/.gitignore
are never overwritten). `init --into` RESPECTS the declared model and
reports it ("organization versioning model: org-repo").

**The `org-repo` Organization is the versioning repository: products
version inside the org's repo.** Init creates the structure and the
`.gitignore` (the `.golmet/*` working zone protected); the `git init` and
the commits are **the operator's Git operation** — the kit never runs git
on its own (the `init --org` output guides the step; the versioning policy
belongs to each container's CONSTITUTION).

**Contextual semantics of `.golmet/`** — the same kit folder in any
context, with distinct roles (M19): in the **product workspace** it is
VERSIONED (DR-008 — the repository's kit, vendored); in the **engine
CONFIG** it is kit STATE (manifest, personal.json); in the organization
**CONTAINER** it is the un-versioned WORKING zone (gitignored):
checkpoints (`meetings/`) and process history (`migrations/`) are kit
WORK, not organization content.

- **`products:`** lists the declared child workspaces — declared without a dir on disk = error (stale); a product dir at the root outside the list = warning (`golmet init <product> --into <container>` declares and scaffolds it).
- **Scoping rule (M19):** *product docs → in the product · kit-project docs → in the kit repo · checkpoints and histories → `.golmet/` (working zone, gitignored) · strategy → org-private.* Cross-cutting subjects (no workspace) are written to the working zone (`.golmet/meetings/`, `.golmet/migrations/`) — never at the root.
- **Escape valve (M19+):** *a created file that fits no canonical structure → the container's `.golmet/` (working zone, temporary). It is never born loose at the root — it is born in the zone and is either promoted by operator decision or dies ignored by Git (`.golmet/` is gitignored).* **Promotion:** a temporary that gained a function → promoted to canonical structure by the corresponding canonical writer (`gm-datamodel` for specs, `gm-rule-keeper` for rules, `gm-doc` for documentation), with the operator's decision. The knowledge router (`gm-knowledge-route`, question 5) is the valve's gateway; `gm-agent-health-monitor` suggests promotion when a temporary gains signs of function.
- **`meetings/`/`migrations/` at the container root = warning** (M19 — they left the canonical root; they were confused with the product data-migration layer): move them to `.golmet/meetings/` / `.golmet/migrations/`.
- **`docs/` at the container root = warning** (non-canonical since M18): "product docs go in the product; kit docs go in the kit repo; histories in `.golmet/migrations/`".
- **Loose org-level artifact at the root** (`*.md` outside the canonical, e.g. one-off audits/reports) = warning — move it to `.golmet/` (the kit's working zone) or declare an allowlist. Missing `CONSTITUTION.md`/`INDEX.md` = warning (the stub comes from `golmet init --org` — idempotent).
- **Unknown dir at the root** = warning (same policy as the config §9.1).

### 2.4 Starting a workspace — `golmet init`

`golmet init` creates a workspace **never silently**: it asks what to
initialize and **confirms before creating** (name and destination shown;
nothing is written before the final confirmation).

**What it can initialize (3 options):**

1. **Organization** (the user-facing term; internally a `golmet.yaml` with
   `container: true` — §2.3).
2. **A product workspace inside an existing Organization.**
3. **A free-standing root product workspace.**

**Wizard.** Visual with arrows on a TTY (`↑/↓ moves · enter confirms · esc
cancels`; items with a short detail beside them and the active item's
contextual description below the frame — the same pattern as install);
numbered as fallback (`--plain` or a terminal without VT). Text fields and
the final confirmation are line-by-line. **No implementation jargon in the
menu** — `golmet.yaml`/`container: true`/`CONSTITUTION.md` are consequences
of the choice, shown in the confirmation summary.

**Scripts and CI** require explicit flags (`--org` or `--into <container>`)
with `--yes`; no TTY and no flags → fail-closed with the command to run
(exit 2, nothing written).

**Guards:**

- Existing-Organization detection: the cwd's **parent** directory, when it
  is a container, becomes the wizard's suggestion — the disk is **not**
  globbed (the operator points explicit paths).
- **init never creates at the home root** — `~/.golmet/` is the kit's
  global zone (the real case that motivated it: a bare init on HOME created
  a workspace mixed with the global installation — codegraph's 333 MB were
  nearly wiped along with it; home subfolders are legitimate).

### 2.5 Global catalog of organizations

`~/.golmet/organizations.json` — the kit's global zone (alongside `skills/`
and `tools/`) — lists the organizations the kit created or adopted:
`{organizations: [{name, path, created}]}`.

- **Source of truth**: the container's `golmet.yaml` (structure + products).
  The catalog serves the wizard. The kit never creates an organization
  without registering it; organizations outside the kit enter the catalog
  **by adoption** (`golmet init --org` over an existing directory — reports
  "(adoption)", the scaffold idempotency intact).
- **Uniqueness**: same name + same path = idempotent; same name + different
  path = a clear error **before** creating ("use another name or remove the
  entry").
- **Prompt privacy (M24)**: the manual-path example is a generic placeholder
  (`C:\Projects\MyOrganization`) — **never** a path from the catalog (it
  would expose the user's username/folder structure). The catalog only
  feeds the selection list and the dead-path warning, where the path is
  functional.
- The wizard for the "inside an Organization" option lists organizations
  with a **live** path (dead path = skipped with a discreet warning) and
  "Other — manual path" last; empty catalog → straight to the manual path
  with a creation warning. The manual path **validates with re-asking**:
  nonexistent folder → "check the path"; no `golmet.yaml` → "not a declared
  Organization — run `golmet init --org` on it"; `golmet.yaml` without
  `container: true` → "this is a product workspace, not an Organization".
  `esc` cancels the whole wizard.

### 2.6 Product documentation — outside the DAG

Documentation is **post-release output, not a requirement**:

- The **kit's** public doc lives in the kit repo (rich README +
  `docs/concepts/`, `docs/getting-started/`, `docs/reference/` — the
  public site renders later; the repo is the source).
- Post-release **product** doc lives in the product (`docs/howto/` —
  `gm-howto` runs by design when a feature is marked done; error mode
  continue — it does not block).
- The DAG/`validate` **does not sweep documentation**: what is truly a
  requirement enters as a normal RN (the doc that MUST exist is defined in
  a requirement); docs generate no validate findings.
- The kit's lint watches the **kit's** doc (L1 dead refs; L6 cited `gm-*`
  that don't exist in the registry). The public reference
  (`docs/reference/commands` + `tools`) is synchronized with the registry
  and watched by L6 + a sync test.

### 2.7 Bilingual convention of the public documentation

The base language is **English** (the file without a suffix — the
international default, consistent with the EN `README.md`); the PT-BR
translation uses the **`.pt-br.md`** suffix. Every public doc carries the
**alternation badge at the top** (`English | Português (Brasil)`) with the
cross links; the PT content is natural PT-BR (not robot translation). The
METHODOLOGY spec ships a full EN translation — **this document**
(`METHODOLOGY.md`), translated 1:1 from `METHODOLOGY.pt-br.md` (the
original normative text; the § numbering matches section by section).
Internal cross-links link the **same language** (the PT doc links the
`.pt-br.md` pairs; the EN links the bases). The tree's sync is watched by
a test (`internal/cli/docs_sync_test.go` — PT↔EN pair + badges).

### 2.8 CLI wizard UX (single pattern — init, install, uninstall)

**Confirm-frame (M28).** The `?` frame sits **isolated below the summary**
(a blank line between them — never glued) and **re-renders on every
re-ask**. Behavior per command:

| Command | ENTER | `n` | `s` | esc/ctrl-c |
|---|---|---|---|---|
| **init** | confirms and creates (default) | back to editing (M27) | confirms as alias | cancel everything |
| **install** | confirms | cancel | — | cancel |
| **uninstall** | cancels (destructive) | cancel | confirms | cancel |

**Single cancellation (M24/25/26).** In **RAW** mode (TTY+VT — the init
wizard is entirely raw: menus and fields), **keyboard esc and CTRL+C cancel
at any step** (esc never leaks as a character into the input). In the
**COOKED** fallback (no VT / `--plain`): cancellation is **CTRL+C** (the
read returns EOF = clean cancel) **or** the literal line `esc` (the
keyboard esc is not deliverable in cooked on the Windows console). Clean
cancellation = *"cancelled — nothing was created | applied | removed"*,
exit 0; a true EOF outside a TTY = the script message with the command to
run. Cancelling at any step = **nothing modified** (the wizards only create
after the final confirmation). The pattern lives in single helpers
(`readWizardLine` cooked + `rawEditLine` raw — the single source of the
wizards).

## 3. `golmet.yaml`

```yaml
methodology: 1           # MUST — supported spec version
container: false         # true at an organization container's root
versioning: products-repo # only when container: true — org-repo | products-repo (§2.3/M29; absent = products-repo)
products: [MyApp]         # only when container: true
packs: []                # [{id, repo, pin}] — the organization's overlays (§Pack)
```

**Legacy key.** Before the rename FORMAT → METHODOLOGY, the version key was `format`. The kit still accepts `format: 1` as a deprecated alias until the next major release. `golmet validate` reports it as an H5 warning and `golmet doctor` as a warning, both with a fix that tells the operator or the agent to rename the key. `golmet validate --fix` (or `golmet adopt --apply`) renames only that line. The same applies to the `format` key of `golmet.index.json`, which `golmet validate --fix` rebuilds with `methodology`. For the same period, `golmet status --json` emits both `methodology` and the deprecated `format`.

### 3.1 Pack contract (L2) — overlay and state archetypes

A shareable pack is a Git repository with `pack.yaml` at its root. The
`kind` field chooses the archetype (default: `overlay` — omitting the field
keeps the original behavior):

```yaml
id: community-accessibility
version: 1.0.0
name: Accessibility helpers
kind: overlay            # optional — overlay is the default
requires-core: ">=0.1"
no-override: true
provides:
  - skills/gm-a11y/SKILL.md
  - agents/gm-a11y-reviewer.md
```

| Semantics | `overlay` (default) | `state` |
|---|---|---|
| Content | the files declared in `provides` | the Git working copy itself (everything except `pack.yaml`) |
| Local copy | read-only cache in `~/.golmet/packs/<slug>` | bidirectional working copy in `<config>/packs/<id>` (full clone) |
| `provides` | required, restricted to `agents/` and `skills/` | **forbidden** (error — in state the content is the clone) |
| Materialization | 3-way overlay of `provides` into the engine config | 3-way overlay of the working copy's `skills/` and `agents/` (the pack's ownership replaces the core render for the same path) — nothing else is copied to the config |
| `knowledge/`, `accumulation/` and `rules/` | - | **not materialized — read IN-PLACE from the working copy**; the readers (gm-domain-research, pattern library, lazy index) point at `packs/<id>/...` (e.g. the org norm in `packs/<id>/rules/<subject>.md` — **one norm per file, each with its own reading trigger** in the lazy index) |
| Sync (`pack update`) | `pull --ff-only` on the cache (dirty cache = error) | commit of the local WIP (`"sync: local accumulation <UTC>"` — the data is never lost) + `fetch` + `rebase origin/<branch>`; conflict = FAILURE with remediation (`git rebase --continue/--abort` and run again) |
| Push | — | manual by design: `golmet pack publish <source>` (commits the WIP as `"publish: <message>"` + `push origin <branch>`) |
| Pre-existing working copy | n/a | **adopted** (`pack add`/`pack update` with `.git` and `origin` equal to the source — never recloned or overwritten; divergent origin = a clear error) |
| Doctor | the config's cache/manifest | the working copy's files are safe (versioned in the pack's repo); only uncommitted changes count as risk |

`provides` may only point at `agents/` or `skills/` inside the pack; path
traversal is rejected. `golmet pack add <source> --engine <id>` syncs the
repo, validates the contract and applies the overlay; `golmet pack update
<source> --engine <id>` repeats the sync (the `--engine` is required in
both). Divergent local files are preserved and reported; `no-override:
true` prevents collisions even when the previous file was installed by
another layer. The pack is pinned by the SHA resolved in the content
manifest.

`requires-core` accepts only the `>=X.Y` format (e.g. `">=0.3"`) — ranges
(e.g. `">=X <Y"`) and other operators are rejected with an error quoting
the accepted format, in both archetypes. The organization's central pack
(remote) distributes the `state` archetype to every collaborator; forks
branch from it. **The way up is `publish` — manual by design:** the commit
of the working copy's WIP (`"publish: <message>"`) + `git push origin
<branch>` — the kit never publishes on its own (the `pack update` sync
never pushes). The AI path: the MCP tool **`gm_pack_publish`** (the same
core as `golmet pack publish` — without `confirm=true` it returns the
PREVIEW of the proposed push: working copy, WIP, commit and push target;
the operator's `confirm=true` applies — the confirm pattern of the
`gm_update`/`gm_pack_update`/`gm_pack_publish`/`gm_upgrade` mutations).

## 4. ID grammar

| Entity | Form | Example | Sequence |
|---|---|---|---|
| Charter | (no ID — single file) | — | — |
| RN | `RN-NNN` | `RN-109` | per workspace |
| PEND | `PEND-NNN` | `PEND-007` | per workspace |
| CR | `CR-NNN` | `CR-013` | per workspace |
| ADR | `ADR-NNN` | `ADR-021` | per workspace |
| IMP | `IMP-NNN` | `IMP-143` | **workflow-global** (never per workspace) |
| Candidate | `CAND-NNN` | `CAND-044` | per workspace |
| Task | `RN-NNN-M` | `RN-109-3` | M sequential within the Feature |

- `NNN` = 1–4 digits, zero-padding recommended (3). IDs are **unique and
  immutable** (H2) — renaming an ID breaks `validate` (the section hash in
  the index) and rewrites history.
- The RN/Feature heading uses an em-dash: `## RN-109 — <title>`.

## 5. Evidence grammar

Canonical **parseable** form:

```
[relative/path.ext:NNN @hash]
```

- Recognition regex: `\[[^\[\]:\n]+:\d{1,6}\s+@[0-9a-f]{7,40}\]`
- `path` is relative to the root of the repo registered in the **charter §1**.
- `hash` (SHA-1, minimum 7 chars) resolves **by membership** against the
  charter §1 repo registry: the kit queries each repo (`git cat-file`) and
  the hash MUST exist in exactly 1 repo — ambiguity = error (H7).
- Evidence without a hash (`[file:line]`) is accepted as **legacy** in
  `adopt`, but stays a permanent **WARNING** until refreshed.
- The `doctor` compares each hash vs the repo's HEAD and emits a **refresh
  worklist** (S2). The kit NEVER re-pins a hash without the agent (§Who
  writes).

## 6. State: directives and front matter

Two mechanisms, chosen by granularity (D2 — no per-section YAML, no HTML
comments):

| Level | Mechanism | Entities |
|---|---|---|
| **Whole file** | YAML front matter `status:` | Charter, Feature |
| **Section within a file** | Directive in a blockquote `> estado: <value>` | RN, PEND, CR, ADR, CAND, Task, Spec |

**Directive grammar:**

```
> estado: active                          # simple state
> estado: superseded → RN-142             # transition with a target (RN/ADR/Spec)
> estado: resolved → CR-013               # a PEND's resolution cites the target
> estado: stale · reason: CR-021          # stale Spec — reason REQUIRED (H9)
```

- Missing directive = the entity's **default state** (§7). `golmet adopt`
  writes the initial directives.
- State is **never** maintained by the agent directly in the index — the
  agent edits the directive in the prose; the kit recomposes the index.

### 6.1 Accepted YAML subset (normative — DR-018)

The kit implements **its own parser** (zero deps). The METHODOLOGY accepts
ONLY:

- **Keys:** simple scalars (`status`, `anchor`, `name`) — no nesting beyond 1 level
- **Values:** scalars (`draft`, `true`, `42`, `RN-109`) or an **inline array of scalars at top-level keys** (`[file, ask, kit.jev]`)
- **1-level maps** (`kit:`, `degrades:`): values **always scalars** — no arrays, no multiline and no inner colons; the dot capability notation (`kit.jev`) is valid as an **array item** in `requires`, never as a key
- **Strings:** bare or single/double quoted — **no multiline** (`|`, `>`) in this version
- **No** anchors/aliases (`&`, `*`) and no tags (`!!`) — rejected with a structured error (§11)
- **Comments** `#` tolerated on any line and ignored
- Front matter delimited by `---` on the first line and the closing line

Any construct outside the subset = a parse error with a suggested fix —
the `doctor` reports it (S-level) and `validate` blocks illegible required
front matters (H5).

## 7. Entities and the state machine

**Default states (absence of directive/front matter — §6):**
`RN=draft · PEND=open · CR=pending · ADR=proposed · CAND=pending ·
Task=todo · Spec=current` · Charter/Feature have no default — front matter
required (H5).

### 7.1 Charter — `PROJECT_CHARTER.md`

| | |
|---|---|
| Front matter | `status: draft \| confirmed` (+ optional `compliance`, `legado`, `sistema_existente`) |
| States | `draft → confirmed` |
| `confirmed` precondition | §1 registers each product repo: path + branch + **frozen HEAD** |

### 7.2 RN — `REQUIREMENTS.md`, sections `## RN-NNN — <title>`

| | |
|---|---|
| States | `draft · active · superseded · dropped` |
| Legal transitions | `draft→active` · `active→superseded` (→RN-XXX) · `active→dropped` |
| Preconditions | `draft→active`: **≥1 parseable evidence** in the section (H4) · `superseded`: cites the successor RN · `dropped`: reason in the body |
| Invariant | `dropped` **never reverts** |

### 7.3 PEND — `REQUIREMENTS.md`, sections `## PEND-NNN — <title>`

| | |
|---|---|
| States | `open · deferred · resolved · dropped` |
| Legal transitions | `open→resolved` (cites the RN/CR/ADR target) · `open→deferred` · `→dropped` (an ADR cites the closing) |
| **Hard** invariant | a PEND **NEVER** anchors a Feature (H1) — a PEND is not a requirement; only an RN anchors |

### 7.4 CR — `CHANGE_REQUESTS.md`, sections `## CR-NNN — <title>`

| | |
|---|---|
| States | `pending · approved · rejected · implemented` |
| Legal transitions | `pending→approved` · `pending→rejected` · `approved→implemented` |
| `approved` precondition | decision recorded with `{owner, date}` |
| WARNING | `implemented` with the Spec still `stale` = overdue propagation (S1) |

### 7.5 Feature — `delivery/<group>/RN-NNN — <title> — Feature.md`

| | |
|---|---|
| Required front matter | `status: draft \| ready \| in_progress \| done \| cancelled` · `anchor: RN-NNN` |
| Transitions | sequential between neighbors; `→cancelled` from any non-final |
| Preconditions | `ready` requires an **`active`** anchor RN (H3) · `done` requires all Tasks `done` |
| Body | `### RN-NNN-M. [repo] <title>` — one section per Task; free-form field table |

### 7.6 Task — section `### RN-NNN-M` within the Feature

| | |
|---|---|
| States | `todo · in_progress · done · blocked` |
| Transitions | **free** between non-final states |
| State | per-section `> estado:` directive — the MINIMUM zone works **without an external tracker**; a Tracking ID (issue/PR) is optional metadata for FULL users |

### 7.7 Spec — `analysis/RN-NNN — <title>/*.md`

| | |
|---|---|
| States | `current · stale` (↔) |
| Writer | **the kit writes `stale`** when a CR `implemented` invalidates it (the only directive with a non-agentic writer) |
| **Hard** invariant | `stale` MUST carry `reason: CR-XXX` (H9) |

### 7.7.1 `specs/` technical aggregates — single and split by micro-context

Downstream aggregates (`DATA_MODEL`, `API_CONTRACTS`, `UI_SPEC`) accept
**two canonical forms, simultaneously valid** — no workspace is forced to
split:

| Form | Layout | Rule |
|---|---|---|
| **Single** | `specs/DATA_MODEL.md` | valid for small workspaces — still canonical |
| **Split** | `specs/data_model/` | `INDEX.md` **REQUIRED** — the master (overview, global ER, the scopes' index; the reader starts there) + **self-contained** `<scope>.md` micro-contexts (the entities, relationships and RNs *of that scope* — no mandatory cross-reading) |

- **Generic:** the pattern holds for any aggregate (`specs/api_contracts/`,
  `specs/ui_spec/`) — the rollout starts with DATA_MODEL.
- **The scope cut is a content decision** (gm-datamodel + operator:
  aggregates/domains identified in the content) — never mechanical.
- **Finer traceability:** the matrix maps RN → the specific scope path
  (e.g. `RN-012 → data_model/scheduling.md`), not the whole aggregate.
- **Enforcement (L7):** a split aggregate without `INDEX.md` = **error**;
  a single aggregate above the split threshold (**800 lines** — a constant
  declared in the lint, shared with gm-datamodel) = a **warning**
  recommending the split. The next candidates (`DECISIONS`,
  `ERROR_CATALOG`, `KNOWN_ERRORS`, `GLOSSARY`) get an **early size
  warning** (`L7-size` category) — detection without grammar: it triggers
  planning with gm-doc; each artifact's split grammar will be declared
  here when the volume justifies it (detail in §9.1).

### 7.8 ADR — `DECISIONS.md`, sections `## ADR-NNN — <title>`

| | |
|---|---|
| States | `proposed · accepted · superseded` (→ADR-XXX) |
| Invariant | accepted ADR content is **append-only** — modification detected by the section hash in the index (H8) |

### 7.9 Candidate — `reverse/CANDIDATES.md`, entries `### CAND-NNN — <title>`

| | |
|---|---|
| States | `pending · approved · rejected · promoted` |
| Transition precondition | a `{owner, date}` record |
| `promoted` | cites the RN that formalized the candidate |

## 8. States Index — `golmet.index.json` (D2)

A **committed** cache, with a **single writer = the kit** (the
registry-render pattern: canonical = prose, cache = index):

```jsonc
{
  "methodology": 1,
  "generated_at": "2026-11-08T12:00:00Z",
  "workspace": "MyApp",
  "entities": {
    "rn":     { "RN-109": { "estado": "active", "secao_hash": "…", "evidencia": [{"path": "…", "line": 42, "hash": "a1b2c3d", "head_ok": true}] } },
    "feature":{ "RN-109": { "status": "in_progress", "anchor": "RN-109", "tasks": {"RN-109-1": "done"} } }
  },
  "counts": { "rn": 12, "pend_open": 3, "cr_pending": 1, "features_done": 7 }
}
```

- `golmet validate` recomputes and compares; a prose↔index divergence
  without a recorded transition = error (H6).
- A post-merge conflict = mechanical: `golmet validate --fix` recomposes
  (a prose conflict is human).
- NEVER edited by hand; NEVER the source of truth for content.

## 9. Enforcement (D3 — two levels)

**Hard — `validate` exit ≠ 0 (blocks done/CI):**

| Rule | Statement |
|---|---|
| H1 | a PEND never anchors a Feature (`anchor: PEND-XXX` = error) |
| H2 | IDs unique and immutable (a duplicate or a section rename with an ID = error) |
| H3 | Feature `ready`/`done` requires an `active` anchor RN |
| H4 | RN `active` requires ≥1 parseable evidence |
| H5 | required front matter present and parseable (Charter, Feature, `golmet.yaml`) |
| H6 | states in the entity's vocabulary; only legal transitions (the index is the history) |
| H7 | every piece of evidence MUST parse; the hash resolves in exactly 1 charter §1 repo |
| H8 | an accepted ADR is immutable (section hash ≠ index = error) |
| H9 | a `stale` Spec requires `reason: CR-XXX` |
| H10 | cross-references resolve — every cited `RN/PEND/CR/ADR/CAND/IMP` exists |

**Soft — the `doctor` reports (WARNING, does not block):**

| Rule | Statement |
|---|---|
| S1 | CR `implemented` with a `stale` Spec (overdue propagation — tolerated by practice) |
| S2 | evidence hash ≠ the repo's HEAD (refresh worklist) |
| S3 | a skill's `requires` not satisfied by the detected engine |
| S4 | legacy evidence without a hash |
| S5 | a kit capability (`kit.jev`/`kit.graph`) declared and absent from the environment — the `doctor` emits a WARNING with remediation (DR-015/016) |

**Execution context (M21) — `validate` and `doctor` are context-aware.**
The mode is detected from the given dir (its `golmet.yaml`, or the match
with the engine's config root — `--engine`/home) and directs which checks
apply; the product-workspace grammar NEVER applies outside it:

| Context | Detected by | `golmet validate` | `golmet doctor` |
|---|---|---|---|
| container | `golmet.yaml` with `container: true` | validates the **org declaration** — rule **C1**: a product declared in `products:` without a dir on disk = error (exit 0 ⇔ the declaration is intact) — and reports the adoption state: a child product with its own `golmet.yaml` = **adopted** (the product's validate available via `golmet validate <product>`), a dir without a `golmet.yaml` = **not-adopted** (a legitimate state, no finding). Report: `container <name>: N product(s) — Y adopted · Z not-adopted` | the container hierarchy checklist (§2.3) + machine checks |
| product workspace | `golmet.yaml` without `container` | as always — the full grammar (H1–H10/S1–S5) + the §8 index | as always — index + S1–S5 + manifest + capabilities + machine (compact engine-config) |
| engine-config | dir == the engine's config root (resolved by `--engine`/home; no `golmet.yaml` by nature) | not applicable — validate requires a `golmet.yaml` (the "none" context error) | **the engine config's FULL state as the main body** (managed by layer, personal-by-design listed, non-reconstructible with files, state packs) + ONLY the machine checks (git/kit.jev/kit.graph) — the product-workspace checks don't apply (the config is not a workspace; before M21 the doctor here reported an invalid "0 ok, 0 warning, 1 failure" — the failure was the missing `golmet.yaml`, which is not the config's disease) |
| none | no `golmet.yaml` and no config-root match | a clear error (exit 2): "not a workspace nor a container — run `golmet init` on the dir, or `golmet init <product> --into <container>` to create inside an existing container" | a clear error (exit 2): uninitialized workspace (run `golmet init`) |

The human report carries the context message: `context: container |
product workspace` (validate) and `context: engine-config | container |
product workspace` (doctor, on the first line next to the kit version).

### 9.1 `golmet lint` — deterministic structural sweep (read-only)

The lint loads the whole state and POINTS at inconsistencies; the fix
belongs to the agent/operator. Executor: the L1-L9 checks run via the
**`golmet lint` CLI** (or the **MCP `gm_lint`** — read-only, no confirm).
Maintenance skills that invoke it: gm-agent-health-monitor (structural
health), gm-setup (post-install validation), gm-workflow-improver
(post-fix gate), gm-pack-orchestrator (post publish/update). Exit 0 clean,
2 with findings. No legacy-vocabulary check (L2 out of scope by operator
decision).

| Check | Severity | Statement |
|---|---|---|
| L1 | error | Dead reference: a path cited in `` `backticks` ``/a `*.md` link (kit, config, rules) that doesn't exist in a known root |
| L3 | warning | Orphan: a config file with no manifest provenance, no personal designation, outside a state pack, outside the allowlist and not cited |
| L4 | error | Stale entry in the content manifest (the file doesn't exist on disk) |
| L5 | warning | Structural name outside ASCII kebab-case (canonical dirs/themes; names with an extension are exempt) |
| L6 | error/warning | Ghost component: a cited `gm-*` that doesn't exist in the registry — **error** in `coredata/full` (the live contract), **warning** in docs/AGENTS.md (historical) |
| L7 | error | Structure outside the declared canonical pattern (below) |
| L7-size | warning | Workspace single-aggregate size warning: DATA_MODEL above the split threshold (the §7.7.1 grammar declared — the gm-datamodel split) and the 4 early candidates (DECISIONS 800 · ERROR_CATALOG 600 · KNOWN_ERRORS 400 · GLOSSARY 300 lines) above the warning threshold — **detection without grammar**: the warning only recommends planning the split with gm-doc; each artifact's split grammar will be declared in the METHODOLOGY when the volume justifies it |
| L8 | warning | Definitive ↔ template structural conformance: the definitive file (AGENTS.md, profiles) lost the declared structural MINIMUM (marker blocks/sections/fields). Extra content = OK (evolution); a missing definitive = skip; a template deposited into the config = L7 warning |
| L9 | error | Stack-templates registry schema — the kit's materialized file (`profile/stack-templates.yaml`) AND the orgs' in-place registries in packs (`packs/*/rules/stack-templates.yaml` — M15 pack-first, same rule, contract §2.2): parseable YAML, `boilerplate_org` present (`<...>` placeholder accepted), every template with a non-empty `detect`, a `boilerplate` key present (`null` accepted) and `description` present when `boilerplate` is non-null. Missing file = silent skip (the install materializes the kit's; a pack without a registry is a legitimate state). Deliberately a separate check from L7: L7 is directory structure; L9 is content schema — by_check diagnoses with precision |
| L10 | error/warning | The internal state of state packs in `packs/<id>/` (M20 — the lint points, the canonical writer fixes): `rules/*.md` without an explicit trigger at the top (warning/file — the `gm-rule-keeper` format: H1 + "> Trigger: WHEN …", one norm per file); `accumulation/patterns/<type>/` outside the EN taxonomy `process\|architecture\|code\|ui\|test\|data` (warning/dir — `gm-pattern-extractor` owns the taxonomy; it was PT until the uniformization); `domains/` without INDEX.md or `domains/<domain>/` without KNOWLEDGE.md (warning — `gm-domain-research`); a working copy with `.git` and no `pack.yaml` (**error** — the pack's source of truth vanished). A dir without pack.yaml and without `.git` is not a working copy — it stays with the existing checks, without duplicating |
| L11 | warning | Broken/malformed Mermaid diagram in the targets' `*.md` (kit, config, packs, workspace): a ```mermaid``` block without a valid diagram type on the first line (`flowchart`, `sequenceDiagram`, `erDiagram`, `stateDiagram`, `gantt`, `pie`, `mindmap`, `C4*`... — a declared list), unbalanced `\[ \] \( \) \{ \}` delimiters **inside the block** (outside quotes — the ER attribute pattern opens and closes on different lines), an odd number of quotes, an arrow without source/target, a `subgraph` without `end`, an open fence without a close. **A deterministic heuristic without parser/Node** — catches the common errors that break the render (the viewer shows the raw code); a false positive is worse than a false negative: exotic valid constructions pass (sequenceDiagram `->>` without endpoint validation). It is render quality, it does not block the flow |
| L12 | error (BOM = warning) | Encoding and broken text in the content files (`*.md` + `*.yaml`): invalid UTF-8 (raw Latin-1/Windows-1252 bytes), replacement character U+FFFD (the content is ALREADY corrupted in the file), PT-BR accent double-encoding patterns (UTF-8 read as Latin-1 and re-saved — the accents become illegible pairs; the exemplified bigrams are NOT quoted in this doc so L12 doesn't flag it), a UTF-16 BOM (**error**), a UTF-8 BOM (**warning** — IMP-096: no BOM). Evals are out of scope (fixtures may contain intentional content) |

**Template is a build-time step — it lives in the kit, it is not
installed; the config carries only the definitives.** The render emits the
templates (golden/docs byte-equality), but the materialize does NOT deposit
them (`nonDepositTemplates`); whoever needs the skeleton uses `golmet
template <agents|client-profile|operator-profile>` (`--out` writes to a
file). The L8 anti-noise policy: the structural minimum is DECLARED in the
lint (l8*) — if the template gains a new section in a release, old
definitives do NOT flag (retroactive evolution doesn't obligate); only the
LOSS/absence of the declared minimum flags.

**Declared canonical structure (single source in code —
`internal/core/lint`):**

- **State pack** (`packs/<id>/`): `pack.yaml` + any subset of
  {`skills/`, `agents/`, `rules/`, `domains/`, `accumulation/`}; inside
  `accumulation/` only {`patterns/`, `metrics/`, `nuances/`};
  `accumulation/patterns/<type>/<slug>/PATTERN.md` with type in
  {process, architecture, code, ui, test, data}.
- **Engine config** (1st level): dirs {agents, skills, profile, packs,
  plugins, knowledge (legacy), .golmet} + files {AGENTS.md, opencode.jsonc}
  — an unknown dir = warning; a template deposited into the config
  (AGENTS.template.md) = L7 warning (the template lives in the kit — M12).
  **T3 convention (M13):** the agent's operation profile lives in the
  config's `profile/` (kit-canonical kit resources — context7,
  stack-templates — and personal-by-design operation data — client/
  operator; the OWNER is in the manifest/personal.json); the ORG's norms
  stay IN-PLACE in the pack (`packs/<id>/rules/`, one per file with a
  trigger). T3 = "config: `profile/*` · pack: `packs/<id>/rules/*`".
- **Kit repo**: `coredata/{full/, minimum/, rules/, templates/, registry.yaml}` with the FULL
  zone FLAT (`*.md` + `*.agent.md`, plus the `gm-knowledge-graph/` asset subdir); the kit's
  canonical rules = `rules/*.md` + `rules/*.yaml` (context7, client/operator profile
  templates — IMP-103/136, the stack-templates boilerplates registry — M14); `coredata/minimum/` = exactly 16
  skills (`coredata/minimum/<gm-x>/SKILL.md`); the `testdata/golden-opencode/` golden mirrors the
  render ({agents, skills, profile} + AGENTS.template.md — destination `profile/` since M13).
- **Product workspace — specs aggregates (§7.7.1):** `specs/` accepts the
  single aggregate (`specs/DATA_MODEL.md`) or the split (`specs/data_model/`
  WITH a mandatory `INDEX.md` — same for `api_contracts/`, `ui_spec/`);
  split without an INDEX = L7 error; a single one above the split threshold
  (`DataModelSplitLines` = 800 lines, a constant declared in the lint and
  shared with gm-datamodel) = an **L7-size** warning.
- **Organization container (§2.3):** the doctor runs the hierarchy
  checklist (products ↔ disk, the canonical base, loose org-level
  artifacts, the `.golmet/` working zone; `docs/` non-canonical since M18
  and `meetings/`/`migrations/` at the root move to `.golmet/` since M19 —
  their own messages) in place of the product-workspace checks; the lint
  validates the same structure (L7) and sweeps the container's navigation
  layer with L1 (the root's CONSTITUTION.md/INDEX.md/README.md + the legacy
  `docs/` during the transition — **the `.golmet/` zone is NOT swept**
  (declared skip: the kit's temporary work) and the loose org-level `*.md`
  at the root stay out (L7 already points at moving them to `.golmet/`)).
  Refs anchored in the legacy container (`docs/`) are verifiable; the
  remaining product-workspace stores — incl. `meetings/`/`migrations/`,
  now inside the zone — stay exempt (the same policy as the kit). The
  container's L1 ALSO resolves the engine's config root when known
  (`--engine`/`--home`): container docs cite the agent's runtime (e.g.
  `profile/client-profile.md` exists in `~/.config/opencode/profile/`)
  — a ref that resolves in the config is not a finding; without a known
  config, the ref is reported again.
- **Early warning for the split candidates (L7-size):** `DECISIONS.md` (800
  lines — self-contained ADRs; a split `decisions/` will be planned),
  `specs/ERROR_CATALOG.md` (600, root fallback), `support/KNOWN_ERRORS.md`
  (400, root fallback) and `GLOSSARY.md` (300) trigger the warning BEFORE a
  split grammar exists for them — the warning points at no layout: it
  recommends PLANNING the split with gm-doc, and each artifact's grammar
  enters the METHODOLOGY when the volume justifies it (no workspace is
  forced to split).

**Declared anti-false-positive heuristics:** URLs/anchors/`<placeholders>`/
wildcards/braces are not candidates; paths WITHOUT `/` (a bare name) are
not checked when they don't resolve (the open family of product-repo
markers: `angular.json`, `Cargo.toml`, `LEGACY_CONTEXT.md`); product
workspace store paths (`delivery/`, `specs/`, `accumulation/`, `docs/`,
`evals/`, `scripts/`, `config/`, `~/`, `$ENV`, `.opencode/`, `guide/`,
`howto/`, `migration/`, `quality/`, `ci/`, `.vscode/` and the names in
`moduleStoreNames`) are runtime by design — L1 has no opinion; code blocks
marked ```` ```exemplo ````/```` ```example ```` are not checked; pack
`*.md` files are not swept by L1 v0.1 (business docs cite product paths by
design). Declarative, versioned allowlists in the lint:
`orphanAllowlist` (plugins/, quality/health, .github/, root settings,
AGENTS.md, .gitignore), `ghostAllowlist` (legacy/example names and
org-pack-provided components, with a reason), `refAllowlist` (dead refs with a declared pendency — e.g.
`AGENTS.template.md`, the template wave). The config's `packs/` is excluded
from L3 (the pack's own provenance). A `gm-x` match followed by
`*`/`{`/`-`/`/` is a family prefix in prose — not a ghost.

## 10. Skill contract (capabilities front matter)

```yaml
---
name: gm-requirements          # MUST be unique; gm- prefix in the MINIMUM zone
description: One sentence — it is what MINIMUM routing reads.   # scalar — no multiline
requires: [file, ask, kit.jev] # inline arrays at TOP-level keys
degrades:                      # 1-level map — values ALWAYS scalars
  ask: chat-stop               # ask in the chat and STOP — never guess
kit:                           # 1-level map — values ALWAYS scalars
  jev: heuristic               # kit capability degradation (a dot-key is an array item, not a key)
  checkpoints: post-write validate   # "<moment> <what>" — no inner colon
---
```

**Capability vocabulary:** `file · shell · mcp · ask · kit · subagent ·
parallel · workspace-ops · db-introspect`. — `kit` = the golmet binary's
presence (checkpoints §10, `golmet update`); provided by the kit itself
when installed in the workspace (`.golmet/manifest.json`).

**Environment capabilities provided by the kit:** `kit.jev` (calibrated
classification — DR-015) · `kit.graph` (code graph — DR-016, the
**graph-first** policy — DR-020). Declared in `requires`, checked by the
`doctor` (S5), heuristic degradation always declared. **Graph-first
(DR-020):** with `kit.graph` present and a fresh index, structured
navigation is the FIRST instance — grep/glob stay for literals and for
what the graph doesn't resolve; the discipline is mandatory, the infra is
never a precondition: a stale index requires re-indexing before use (an
old graph answers with the wrong confidence — worse than grep); without a
graph, the `grep-fallback` degradation is declared in the report
(observable, never blocking). Service MCPs are NOT kit capabilities — they
stay under the runtime's management (DR-016).

**Degradation ladders:** `ask`: native → chat+stop → async checklist ·
`subagent`: spawn → inline sequential → disabled with a FULL
recommendation · `parallel`/`background`: sequential/synchronous.

**Profiles:** `MINIMUM = file + shell (+ recommended mcp, + ask with
degradation)` · `FULL = MINIMUM + native ask + subagent + parallel +
workspace-ops`. The `doctor` compares `requires` vs the detected engine's
capabilities (S3).

## 10.1 Skill + subagent dual registration (same id)

A skill and a subagent with the same id **coexist by need, not by
symmetry** — the **skill is the contract** (the procedure: trigger,
Reads/Generates, format, error mode, portable to any engine); the
**subagent is the specialized executor** (an isolated child session, its
own temperature and permissions, the primary's context preserved).

**The criterion for creating the pair's subagent** — it exists when at
least one of these holds:

- **Dense work** that would burn the primary's context (e.g.
  `gm-pattern-extractor` processing a long retrospective);
- **Orchestrated delegation** — an orchestrator opens the isolated
  executor (e.g. `gm-project-retrospective` → `@gm-pattern-extractor`);
- **Cross-engine availability** for the same id on any engine (e.g. the
  navigation pairs `gm-next`, `gm-progress`).

**Skill-only** when the work is **light, immediate and conversed** (the
session's context provides the value) — e.g. `gm-nuance-collector` (caught
on the spot), `gm-rule-keeper` (a norm decided with the operator, with
confirmations in the flow). The pair can be completed later, when one of
the criteria starts to hold.

## 11. Structured errors

`golmet validate --json` emits an array consumable by the agent in the
loop:

```jsonc
[{ "file": "REQUIREMENTS.md", "entity": "RN", "id": "RN-042",
   "rule": "H4", "message": "RN active without parseable evidence",
   "fix": "add [path:line @hash] to the section body" }]
```

## 12. Versioning

`methodology: 1` in `golmet.yaml`. A kit version X supports Methodology versions `1..X`. A
format change = a new version + `golmet update` migrates (idempotent,
preserves the prose). The spec versions semantically: a new optional field
= minor; a parse break = major.

## 13. Scope guard — what does NOT enter

Commercial product lifecycle · severity as state (stays a label) ·
assignees/deadlines · compliance states · content-quality validation (the
clarify's territory). Entry criterion: only formalize what the **three
consumers** need — the kit (to validate), the engines (to execute
transitions), the ingestors (to export).

## 14. Minimal conforming workspace example

```markdown
<!-- golmet.yaml -->
methodology: 1

<!-- PROJECT_CHARTER.md -->
---
status: confirmed
---
# Charter — MyApp
## 1. Repos
| Repo | Branch | HEAD |
|---|---|---|
| ../MyApp-API | main | a1b2c3d |

<!-- REQUIREMENTS.md (excerpt) -->
## RN-001 — Scheduling with confirmation
> estado: active
The system MUST confirm bookings within 24h `[src/Agenda.cs:88 @a1b2c3d]`.

## PEND-001 — Define the no-show policy
> estado: open
The client hasn't defined the charging policy.

<!-- delivery/2026-11/RN-001 — Scheduling — Feature.md -->
---
status: ready
anchor: RN-001
---
### RN-001-1. [MyApp-API] Confirmation endpoint
> estado: done
```
