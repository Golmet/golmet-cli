---
name: gm-setup
description: >-
   First-configuration wizard of the workflow on a new machine — idempotent and executed on demand. Asks for the default projects directory, collects the client defaults (Azure org, project, repos, user) and writes `profile/client-profile.md` (IMP-103), collects the operator identity (name, e-mail, role, git/GitHub accounts) and writes `profile/operator-profile.md` (IMP-136), creates/repairs the local AGENTS.md FROM the versioned `AGENTS.template.md` (neutral — IMP-105), restores the lazy index of `profile/` (IMP-048), applies the permission overrides of the dev subagents (gm-dev-backend, gm-dev-frontend) in opencode.jsonc, installs the packs declared in the profile (`packs:` — clone into `packs/<id>/`, installs `provides`, writes `sources.yaml`), delegates to gm-azure-setup, gm-gh-setup, gm-aws-setup and gm-jev-setup (optional) and, when present in the installation (optional pack skill — IMP-105), gm-pia-connect-setup; validates the environment per the **adoption profile** — **core-only** (workflow only: no tracker/infra, validates only gh/git) or **full** (Azure tracker + infra + packs + stack validations). Use when the user asks for "configurar o workflow", "setup do workflow", "primeira configuração", "onboarding do workflow" or when migrating machines.
requires: [file, edit, glob, grep, shell, ask]
---

# gm-setup — Workflow First-Time Setup Wizard

New-machine onboarding: configures the **local** (unversioned)
artifacts with this machine's paths and validates the environment. Idempotent
— can be re-run; already-complete steps are skipped.

## Problem context it solves

The kit components (`agents/gm-*.md`, `skills/gm-*/SKILL.md`) are
a rebuildable CACHE (materialized by `golmet install --profile
completo`) — what varies per machine lives in two local artifacts:

| Artifact | What it contains | Versioned? |
|----------|-------------|-------------|
| `AGENTS.md` (`~/.config/opencode/`) | `<!-- azure-devops -->`, `<!-- org-pack -->` blocks (when the client has a pack — IMP-105), `<!-- projeto-padrao -->`, `<!-- gm-pack-accumulation -->`, `<!-- knowledge-routing -->` + lazy Reference Index (`profile/`, IMP-048) | ❌ gitignored — born from the kit template via `golmet template agents` (IMP-105) |
| `opencode.jsonc` (`~/.config/opencode/`) | `permission.external_directory` + `agent.gm-dev-*.permission` (path overrides) | ❌ gitignored |
| `profile/client-profile.md` (`profile/`) | client defaults (Azure org, project, repos, user, projects directory — IMP-103) | ❌ explicit gitignore (client data never versioned) |
| `profile/operator-profile.md` (`profile/`) | operator identity of this machine (name, e-mail, role, git/GitHub accounts — IMP-136) | ❌ explicit gitignore (personal data never versioned) |
| `.secrets/` (`~/.config/opencode/.secrets/`) | credentials (APM keys, PATs, tokens) referenced via `{file:...}` | ❌ gitignored |

This wizard fills in/restores these artifacts and validates the environment. The versioned
AGENTS.md template is obtained via `golmet template agents` (emitted from the embed
— the kit does NOT deposit the template into the config: **the template is a build step —
it lives in the kit; the config carries only the final files**). The local one is generated from it +
client-profile; never invent content outside the marker blocks. Profiles:
`golmet template client-profile` / `golmet template operator-profile`.

## Reads (upstream)

- `~/.config/opencode/AGENTS.md` — existing blocks (azure, projeto-padrao, repositorios) and the lazy index
- `~/.config/opencode/profile/*.md` — existing lazy reference files (IMP-048)
- `profile/client-profile.md` — client profile (IMP-103); new skeleton via `golmet template client-profile` (the kit does not deposit the template into the config — M12)
- `profile/operator-profile.md` — operator profile (IMP-136); new skeleton via `golmet template operator-profile`
- `~/.config/opencode/opencode.jsonc` — existing permission and agent overrides
- `~/.config/opencode/skills/gm-azure-setup/SKILL.md` — Azure prerequisites
- `<projects-root>/REPOSITORIES.md` (or the path from the `<!-- repositorios -->` block) — repo inventory for clone validation — OPTIONAL: only in the **full** profile; core-only neither reads nor validates it

**Personal-by-design (mandatory at the end of setup):** register in `<config-root>/.golmet/personal.json` (`{"version": 1, "paths": [...], "updated_at": RFC3339}`) every personal-state file created/edited in this run — `AGENTS.md`, `profile/client-profile.md`, `profile/operator-profile.md`, `opencode.jsonc`, `cli.json`, `service.json` — so that `golmet doctor --engine <id>` classifies them as **personal-by-design (exempt)** instead of "unversioned at risk" (IMP-103/136: client/operator data never versioned). Exact file path, or ending in `/` for a subtree.

- Session tool catalog — presence of the `jev_classify` tool (Jev runtime provided by the session harness; Step 5d delegates to `gm-jev-setup`)
## Generates (downstream)

- Edits to `~/.config/opencode/AGENTS.md` — the `<!-- projeto-padrao -->` block and the lazy Reference Index (merge, idempotent)
- Replacement in the generated AGENTS.md: the `rules/<org-pack>.md` placeholder (lazy index and `<!-- org-pack -->` block) is swapped for the profile's "Organization rule" value (e.g.: `packs/<id>/rules/<topic>.md` — IN-PLACE reading of the state pack's working copy, **one rule per file with its own trigger**; the kit does NOT copy the rule into the config); with no pack, the index line is removed (IMP-115)
- Edits to `~/.config/opencode/opencode.jsonc` — `permission.external_directory` + `agent.gm-dev-backend/frontend.permission` with this machine's paths
- Textual environment-validation report (does not persist a file)
- Creation/update of `~/.config/opencode/profile/client-profile.md` — client defaults (gitignored; IMP-103)
- Creation/update of `~/.config/opencode/profile/operator-profile.md` — operator identity (gitignored; IMP-136)

## Never edits

- Kit-generated agents and skills (`agents/gm-*.md`, `skills/gm-*/SKILL.md`) - they are a rebuildable CACHE; repair via `golmet install --profile completo` (the kit never hand-edits what the kit materializes)
- The `provider`, `model`, `mcp` blocks of opencode.jsonc — only `permission` and `agent`
- Workflow module artifacts (REQUIREMENTS, TASKS, etc.)
- Remote — this wizard never commits or pushes

## Tools

- `read` (AGENTS.md, opencode.jsonc, REPOSITORIES.md)
- `glob` (detect modules/repos on the filesystem)
- `question` (ask paths and options — 1 question per block)
- `edit`/`write` (edit the local artifacts — AGENTS.md, opencode.jsonc and the `profile/` profiles)
  gm-pia-connect-setup only if it exists in the installation — optional pack skill, IMP-105)
- `bash` (environment validation per the adoption profile: core-only validates only gh/git; full validates Test-Path, java -version, mvn -version, node -v)
- `skill` (delegate gm-azure-setup / gm-gh-setup / gm-aws-setup / gm-jev-setup; gm-pia-connect-setup only if it exists in the installation — optional pack skill, IMP-105)

## Error mode

`warn` — failed environment validations do not block completion:
 they enter the report as ⚠️ with remediation guidance. Only `strict`
 when writing opencode.jsonc (invalid JSONC breaks OpenCode — validate
 the result with a parse before finishing).

## Commit format

None — this wizard edits only **local** (gitignored) artifacts and
never commits.

## Algorithm

### Synchronous flow (mandatory)

The wizard executes the steps in **sequential order**, waiting for each one
to complete before proceeding. The user may **skip** any optional
step, but must never run two steps in parallel.

```
Step 0 → Step 1 → Step 2 → Step 2b (client profile) → Step 2c (operator profile) → Step 3 → Step 4 (Azure) → Step 5 (PIA) → Step 5b (gh) → Step 5c (AWS) → Step 5d (Jev) → Step 6 → Step 6b (Packs) → Step 6c (hardening) → Step 7
    ↓          ↓           ↓           ↓                ↓              ↓
 [defines]   [skip]     [skip]     [skip]          [skip]        [skip]
```

### Step 0 — Adoption profile (first question — IMP-043, grouped with Step 1)

A single `question`: **"What is the adoption profile?"** with two options:

- **Core-only** (suggested as the default when opencode.jsonc does not have the
  MCP `azure-devops` enabled and the user did not mention a tracker): workflow
  only. No Azure tracker, no dev-stack validations (mvn/ng/JDK
  become informational in the report), no repo inventory/REPOSITORIES.md.
  Profile recorded with tracker/infra fields as
  `<not configured — core-only>`. **Skipped steps**: 4 (Azure), 5 (PIA) and
  the Step 7 stack validations — marked "not applicable" in the report.
  **Kept steps**: 1, 2, 2b (user + directory + org_github only),
  2c (operator profile), 3, 5b (gh, optional), 5c (AWS, optional), 5d (Jev, optional), 6, 6b (Packs), 6c (hardening), 7.
- **Full** — the complete flow (Azure tracker, infra, packs, validations).

The mode is recorded in the final report and in the profile (`modo` field in the
client-profile) — re-running the wizard allows switching it.

### Step 1 — Detect current state

Read AGENTS.md and opencode.jsonc and build the diagnosis:

| Item | Source | Expected state |
|------|-------|----------------|
| `<!-- azure-devops -->` block | AGENTS.md | org, project, team, iteration filled in |
| `<!-- projeto-padrao -->` block | AGENTS.md | projects directory provided |
| `<!-- repositorios -->` block | AGENTS.md | REPOSITORIES.md path |
| Reference Index (lazy) | AGENTS.md | section present, 1 line per `profile/*.md` (IMP-048) |
| `profile/*.md` files | `~/.config/opencode/profile/` | every file referenced in the index exists |
| `permission.external_directory` | opencode.jsonc | includes the projects directory |
| `agent.gm-dev-backend` / `agent.gm-dev-frontend` | opencode.jsonc | edit/write overrides with the path |

Display the diagnosis before changing anything.

### Step 2 — Ask for the projects directory

Via `question`, a single question: "What is the default directory where your
projects live (e.g.: `<projects-root>`)?"

- If `<!-- projeto-padrao -->` already exists, offer the current value as the default
- Validate: if the directory does not exist on the filesystem, confirm (it may be
  intentional — new machine) and flag it as ⚠️ in the report

### Step 2b — Client profile (profile/client-profile.md — IMP-103)

Collects this machine's client defaults and writes them to
`~/.config/opencode/profile/client-profile.md`, from the versioned
template: skeleton via `golmet template client-profile`. The profile is the client's SOURCE OF
TRUTH for the workflow — tracker skills (Azure DevOps,
GitHub) read the profile instead of hardcoding.

1. Via `question` (consolidated question), collect:
   - Azure DevOps organization and default project — in **core-only**, record
     `<not configured — core-only>` and skip these fields
   - user (name + e-mail)
   - sector default repos (e.g.: `PROD.*` prefixes) — in **core-only**, skip
   - projects directory (if not already collected in Step 2)
   - GitHub organization (org_github) — used by packs and gh-setup
2. Write `profile/client-profile.md` filling in the template. The file is
   gitignored — NEVER version client data; if the `.gitignore` does not
   contain `profile/client-profile.md`, add the line.
3. The Azure wizard (Step 4) and any tracker then validate against the
   profile — never against hardcoded values.
4. Re-runnable: if the profile already exists, show the values and ask whether
   to update them (stale = update).

### Step 2c — Operator profile (profile/operator-profile.md — IMP-136)

Collects the operator identity of THIS machine and writes it to
`~/.config/opencode/profile/operator-profile.md`, from the versioned
template: skeleton via `golmet template operator-profile`. The profile is the operator's SOURCE OF
TRUTH: gm-clarify (PEND triage — Responsible field),
gm-decision-log (Decider field) and the IMP registry (Author field) read the
profile instead of asking every session.

1. Via `question` (consolidated question), collect:
   - operator name and e-mail
   - role (e.g.: architect, dev, PO)
   - git commit identity (user.name / user.email — suggest the current
     `git config` values as defaults)
   - GitHub account (username — suggest the active login from `gh auth status` as
     the default)
2. Write `profile/operator-profile.md` filling in the template. The file is
   gitignored — NEVER version personal data; if the `.gitignore` does not
   contain `profile/operator-profile.md`, add the line.
3. Re-runnable (idempotent): if the profile already exists, show the values and
   ask whether to update them (stale = update). 1 operator per
   machine — switching operators = edit the file.

### Step 3 — Apply local config

1. **AGENTS.md (from the template — IMP-105):**
   - If `AGENTS.md` does NOT exist (new machine or post-`self-update` that
     removed the file from versioning): emit the skeleton with `golmet template agents`
     (versioned, neutral; `--out` writes to a file) to `AGENTS.md` and fill in the placeholders
     `<preenchido pelo gm-setup>` with the values from
     `profile/client-profile.md` (tracker, projects directory,
     accumulation pack). The kit does NOT deposit the template into the config — the template is a build step: it lives in the kit; the config carries only the final files (M12).
   - `<!-- org-pack -->` block: fill it in ONLY if the client profile
     has an organization pack (e.g.: Acme → `packs/<id>/rules/<topic>.md`);
     client without a pack → keep the template placeholder.
   - If `AGENTS.md` already exists: only synchronize the marker blocks
     (`<!-- projeto-padrao -->`, `<!-- gm-pack-accumulation -->`, azure/org-pack)
     with the profile (if it already exists with the same value, skip — idempotent; with
     a different value, confirm the swap first).
2. **AGENTS.md — lazy index (IMP-048):** if the "Índice de
   Referências — lazy loading" section is missing (old machine), restore the
   default: CRITICAL instruction (read only on demand) + 1 line per
   `profile/*.md`. If any referenced `profile/*.md` does not exist,
   guide resynchronizing the versioned state (`golmet pack update`
   on the pack that provides the org's rules (packs/<id>/rules/), or a fresh kit install) and record ⚠️ —
   never create org rules/ content on your own.
3. **opencode.jsonc**:
   - `permission.external_directory["<dir>/**"] = "allow"`
   - `agent.gm-dev-backend.permission = { edit: { "<dir>/**": "allow", "*": "ask" }, write: { ... } }`
   - `agent.gm-dev-frontend.permission = { ... same ... }`
   - **Preserve** all existing keys (provider, model, mcp, hooks).
     Edit by surgical insertion — never rewrite the whole file.
   - After editing, validate that the JSONC still parses.

### Step 4 — Azure (synchronous, optional)

If the `<!-- azure-devops -->` block is missing or incomplete →
ask: "Do you want to configure Azure DevOps now?"

- **Yes** → load `gm-azure-setup` and **wait** for full
  completion before proceeding to Step 5.
- **Skip** → record it as a pending item in the report and proceed to Step 5.

### Step 5 — PIA (synchronous, optional)

If the `pia-broker` provider does not exist in opencode.jsonc → ask:
"Do you want to configure PIA now?"

- **Yes** → check whether the `gm-pia-connect-setup` skill exists in this
  installation (it is an optional pack skill — IMP-105, may not be present).
  Exists → load it and **wait** for full completion before proceeding
  to Step 5b. Does not exist → record an ⚠️ pending item in the report (pattern
  of `@gm-onboarding-orchestrator` — IMP-080) and proceed to Step 5b.
- **Skip** → record it as an optional pending item in the report and proceed to
  Step 5b.

### Step 5b — GitHub CLI / gh (synchronous, optional)

If `gh auth status` fails (or `gh --version` is absent) → ask:
"Do you want to set up the GitHub CLI (gh) now?"

- **Yes** → load `gm-gh-setup` and **wait** for full completion
  before proceeding to Step 6.
- **Skip** → record it as a pending item in the report and proceed to Step 6.

### Step 5c — AWS (synchronous, optional)

If the AWS CLI is absent (`aws --version` fails — default path
fallback `C:\Program Files\Amazon\AWSCLIV2\aws.exe`) or no profile
is configured (`aws configure list-profiles` lists no profiles) → ask:
"Do you want to set up AWS access now?"

- **Yes** → load `gm-aws-setup` and **wait** for full completion
  before proceeding to Step 6.
- **Skip** → record it as an optional pending item in the report and proceed to
  Step 6.

### Step 5d — Jev (synchronous, optional)

If the `jev_classify` tool is ABSENT from the session (the executor confirms in the
session's tool catalog — the runtime is provided by the harness; there is no
binary or file config) → ask: "Do you want to set up/verify the
Jev now?"

- **Yes** → load `gm-jev-setup` and **wait** for full completion
  before proceeding to Step 6.
- **Skip** → record it as an optional pending item in the report and proceed to
  Step 6.

Present → pass straight through without asking (idempotent, same pattern as its siblings).

### Step 6 — Validate the environment

Use `bash` (read-only) to check and report in a table:

| Check | Command | What it confirms |
|-------------|---------|----------------|
| REPOSITORIES.md accessible | `Test-Path` on the block's path | inventory available |
| Repos cloned | `Test-Path` on each repo in REPOSITORIES.md | development possible |
| Git | `git --version` | traceability |
| JDK | `java -version` | Java/Quarkus repos |
| Maven | `mvn -version` (else `mvnw` in the repo) | backend build |
| Node | `node -v` | frontend repos |
| Angular CLI | `npx ng version` (optional) | Angular MFE |
| GitHub CLI | `gh --version` + `gh auth status` | precondition of `gm-gh-issue-creator`/`gm-gh-pr-creator` (issues/PRs) |
| Jev runtime | `jev_classify` tool available in the session (executor confirms; mechanism: `plugins/jev-tool.js` plugin + `TYPESAFE_API_KEY` env — details in `gm-jev-setup`) | workflow semantic layer functional (`gm-jev-classifier`, calibration in `gm-decision-audit`/`gm-quality-gates`) |

Missing repos: **do not clone automatically** — list the suggested
`git clone` commands in the report for the user to decide.

Jev absent: **does not block setup** — record it as a pending item in the report
("Jev runtime unavailable — semantic calibration skills degrade to
model opinion; remediation via gm-jev-setup — runtime provided by the
session environment, verify with the organization's environment/harness
provider") and continue; the affected skills already have a fallback without Jev.

**Organization container:** if the cwd is the root of a container
(golmet.yaml with `container: true` — METHODOLOGY §2), environment validation
includes the hierarchy — run `golmet doctor` (container checklist:
declared products vs disk, canonical foundation, loose org-level artifacts).

### Step 6b — Packs (optional)

If `profile/client-profile.md` declares `packs:` (an `<id>@<range>` list),
install each pack. No `packs:` in the profile → skip silently. One pack failing
**does not block the others** (record a pending item — Step
PIA pattern). Full contract in
`PACK_SCHEMA.md`; compatibility in
`BREAKING-CHANGES.md`.

For each pack:

1. **Clone:** `git clone <pack-repo> packs/<id>/` into the runtime
   (`~/.config/opencode/`; `packs/` is gitignored by the core). Already exists →
   `git -C packs/<id> fetch` and proceed.
2. **`requires-core`:** read the clone's `pack.yaml` and validate the range against
   the local core version (`version` field of `registry.yaml`). Mismatch →
   read `BREAKING-CHANGES.md`, record ⚠️ with migration guidance and
   skip the pack.
3. **no-override:** no `provides` path may collide with a core path
   — on collision → do NOT install anything from this pack and record the pending item.
4. **Installation:** copy the clone's `provides` paths into the runtime
   (by copy; `accumulation/` is NEVER installed) and generate/update the section in the
   `.gitignore` local for the installed paths.
5. **Lockfile:** write/update the pack's record in `golmet.yaml` with an exact commit pin
   (pack → version, commit, paths[]).

### Step 6c — Hardening (optional): neutrality pre-push hook

Installs the neutrality hook in the core (blocks pushing client data):

1. Check existing hooks FIRST: `git config core.hooksPath` and
   `.git/hooks/` — if hooks are already configured, WARN that the installation
   will **replace** the existing hooks and only proceed with confirmation.
2. Confirm that `evals/neutrality/git-hooks` exists in this installation.
   Missing → skip with ⚠️ (optional pack pattern — IMP-110).
3. Install: `git config core.hooksPath evals/neutrality/git-hooks`.

### Step 7 — Final report

**Structural validation of the config (after the FULL install):** run `golmet lint`
(deterministic L1-L8 sweep — dead refs, orphans, stale manifest, names,
ghosts, canonical structure, final↔template) on the freshly
installed config; findings enter this report with severity + remediation
(trivial ones directly; decisions → operator). Via MCP: `gm_lint`.

```text
═══ gm-setup — <RESULT> ═══

✅ Local config applied:
   AGENTS.md: projeto-padrao = <dir> | lazy profile/ index = <N> refs OK
   opencode.jsonc: external_directory + gm-dev-backend/frontend overrides
   Profiles: profile/client-profile.md (client — IMP-103) | profile/operator-profile.md (operator — IMP-136)

✅ Azure: complete | ⚠️ Configure via gm-azure-setup
✅ PIA: configured | ℹ️ Optional pending item: gm-pia-connect-setup
✅ GitHub (gh): authenticated | ⚠️ Pending item: gm-gh-setup
✅ AWS: configured | ℹ️ Optional pending item: gm-aws-setup
✅ Jev: runtime present (smoke test ok) | ℹ️ Optional pending item: gm-jev-setup
✅ Packs: <N> installed, pinned in `golmet.yaml` | ℹ️ No `packs:` in the profile
✅ Hardening: neutrality hooks active | ⚠️ Optional pending item: pre-push hook (IMP-110)

🔍 Environment:
| Check | State | Note |

⚠️ Restart OpenCode for the new config to take effect (permission/agent are not hot-reloaded).
Suggested next step: @gm-next in the module you will work on.
```

## Edge Cases

- **Re-run (idempotent):** items already configured with the same value
  are skipped; different values ask for confirmation before swapping.
- **JSONC with comments:** preserve existing comments; validate
  the parse after editing (JSONC tolerates `//` and `/* */` blocks).
- **Projects directory different from the example:** no path is fixed —
  the wizard always uses the informed value; the `<!-- repositorios -->` may
  point to another clone of the core (in any location).
- **Azure block complete but stale (org changed):** the wizard does not guess —
  ask for confirmation and then delegate the re-setup.
- **`gh` absent or unauthenticated:** does not block setup — record a
  `gm-gh-setup` pending item in the report; without it, `gm-gh-issue-creator`/
  `gm-gh-pr-creator` abort at the precondition.
- **AWS CLI absent or no profile configured:** does not block setup —
  record an `gm-aws-setup` pending item in the report; without it, AWS uses
  (infra/audit) point to the dedicated wizard.
- **`jev_classify` tool absent from the session:** does not block setup — record a `gm-jev-setup` pending item in the report; without Jev, `gm-decision-audit`/`gm-quality-gates`/`gm-prompt-gate` degrade to fallback (model opinion); remediation belongs to the environment/harness provider, not local.
- **No cloned repos:** normal on a new machine; report the
  `git clone` commands from REPOSITORIES.md and flag ⚠️.
- **Malformed opencode.jsonc (parse breaks after editing):** revert the
  last edit and report — never leave the config in an invalid state.
- **Lazy index missing or `profile/*.md` missing (old machine):**
  restore the index (Step 3.2); a missing `profile/` file is
  resolved by resynchronizing the versioned state (`golmet pack update` or
  a fresh kit install) - the wizard does not invent rule content.
- **Client profile missing or stale (IMP-103):** re-run Step 2b before Step 4 (Azure) — never run a tracker with hardcoded defaults.
- **Operator profile missing (IMP-136):** consuming skills (gm-clarify, gm-decision-log, IMP registry) fall back to manual mode — they ask the operator for the data on the spot; re-run Step 2c to eliminate the fallback.
- **`azure-devops` blocks in AGENTS.md (legacy):** still supported for compatibility, but the wizard's source of truth becomes `profile/client-profile.md` (IMP-103); synchronize the block from the profile when they diverge.

## Kit update (self-update)

The `golmet` binary has its own self-update and the MCP tool `gm_upgrade` exposes it
to engines. **Explicit triggers:** the operator asks to "update the
Golmet CLI", "is there a new update for the Golmet CLI?", "upgrade the kit" or
reports behavior that seems fixed in a new version.

Guided flow (the tool covers the deterministic part; this skill guides the
judgment about when to check, when to skip a version and how to react to
a checksum error):

1. **Read-only check first:** `golmet upgrade --check` (or MCP
   `gm_upgrade` with `check=true`) and **report** local vs latest version to the
   operator (`{current, latest, has_update}`) — never download anything in this
   step. A local `dev` version (local build) is not semver: the tool reports
   an update available — confirm with the operator before applying.
2. **Only apply with the operator's explicit confirmation** — the MCP requires
   `confirm=true` and the CLI applies directly: remind that the replacement swaps
   the running binary (the previous one is kept at `<bin>.old`).
3. **After applying, re-materialize the managed files:** `golmet install --engine
   <id> --profile completo --yes` (or MCP `gm_update` with `confirm=true`)
   so the content (agents/skills/registry) follows the new binary — the
   config is the kit's CACHE; a binary update does not re-materialize it by itself.
4. **Report the rollback path:** the previous binary stays at `<bin>.old` — the
   operator restores it by renaming back. A SHA-256 checksum
   error (missing/mismatched) ABORTS without touching the binary — report the error and
   suggest retrying later or installing manually from the release; never
   force applying without a valid checksum.
