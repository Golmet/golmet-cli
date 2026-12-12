---
name: gm-stack-boilerplate
description: >-
   Template engine for bootstrapping projects from boilerplates curated by stack: reads the T3 registry (profile/stack-templates.yaml), clones, runs the post-clone setup (rename, env, restore) and prepares the empty repo for implementation. Avoids generic scaffold — uses the client profile's curated repo.
requires: [file, glob, shell, ask]
degrades: [edit, write, webfetch]
---

# gm-stack-boilerplate — Project Bootstrap from Boilerplates

Template engine for bootstrapping projects from pre-defined boilerplates
per stack. It reads the T3 registry of per-stack templates
(pack-first with fallback: `packs/<active-pack>/rules/stack-templates.yaml`
— the org's IN-PLACE registry in the state pack; absent → fallback
`profile/stack-templates.yaml`, kit-canonical — lazy-loaded via AGENTS.md),
clones the matching boilerplate (at a fixed ref when the template declares
`ref` — bootstrap determinism), runs the post-clone setup
(rename, env, restore; the boilerplate's own script when the template
declares `post_setup_script`) and prepares the project to receive implementation.
Invoked by `gm-dev-backend` and `gm-dev-frontend` when an empty repo is detected
(no source code, README only) or at the start of a new project via
`gm-intake-orchestrator`. It avoids the generic scaffold (`dotnet new webapi`)
— it uses an organization-curated repo (`boilerplate_org` from the
client profile).

## Scope

- **Input:** an empty repository (README only) + detected stack (e.g. `.NET`)
- **Output:** repository populated with the stack's boilerplate + renamed to the project
- **When to load:** at step 0 of `gm-dev-backend`/`gm-dev-frontend`, BEFORE implementing any task — if the repo is empty, load this stack-boilerplate first
- **Fallback:** no boilerplate in the registry → the executor generates the generic scaffold (`dotnet new webapi`)

## Reads (upstream)

- Boilerplate registries (T3), in order: 1) `packs/<active-pack>/rules/stack-templates.yaml` — the org's IN-PLACE registry in the state pack; if it exists, it is the primary source and OVERRIDES the kit per stack (same key = the pack wins; stacks only in the kit = kept); multiple packs with a registry → `ask`; 2) fallback `profile/stack-templates.yaml` — kit-canonical (lazy-loaded via AGENTS.md). Per template: `boilerplate` (relative to the `boilerplate_org` org — null = stack without a boilerplate), `detect`, `description`, `pre_setup`/`post_setup` (prose) and the OPTIONAL determinism fields: `ref` (fixed tag/branch to clone; absent = HEAD/main) and `post_setup_script` (path RELATIVE TO THE BOILERPLATE of an executable script the boilerplate ships, e.g. `scripts/setup.ps1`; present → deterministic post-clone execution and `post_setup` becomes a verification checklist)
- The target repo's `AGENTS.md` — project-specific conventions

## Generates (downstream)

- The target repository populated with the boilerplate + renamed + configured
- Summary report: boilerplate used, steps executed, post-setup pending items

## Never edits

- Boilerplate registries (`profile/stack-templates.yaml` and `packs/<active-pack>/rules/stack-templates.yaml` — adding stacks/boilerplates is done via the org pack or a CR, never by this skill)
- Boilerplate repos (they are read as templates, never modified)
- Existing code in the target repo (only writes to an empty repo)

## Tools

- `file` — read the YAML registry and the repo's AGENTS.md
- `shell` — `git clone` (with/without `--branch <ref>`), running the `post_setup_script` (`.ps1` → powershell, `.sh` → bash), `powershell rename-project.ps1`, `dotnet restore`
- `glob` — detect the stack in the target repo
- `ask` — confirm the stack when ambiguous or when there is no boilerplate

## Error mode

`warn` — the repo already has source code → skip the boilerplate (existing repo, not a bootstrap).
Boilerplate not found or private repo without access → guide toward the generic-scaffold fallback.

## Algorithm

1. **Detect the stack in the target repo:** use `glob` for the patterns in `templates.<stack>.detect`.
   If more than one stack matches, ask (`ask`). If none, report that the stack has no
   boilerplate in the registry and end (letting the executor fall through to the generic scaffold).

2. **Load the registry (pack-first with fallback):** if the org's active pack
   has `packs/<active-pack>/rules/stack-templates.yaml`, it is the primary
   source and OVERRIDES the kit per stack — same key = the pack wins; stacks
   that only exist in the kit are kept. Multiple packs with a registry →
   ask (`ask`). Pack registry absent → fallback
   `profile/stack-templates.yaml` (kit-canonical). Look up the
   detected stack's template in the effective registry.

3. **Check the boilerplate is available:** if `templates.<stack>.boilerplate` is `null`,
   report that there is no boilerplate for this stack and end (the executor will use the generic scaffold).

4. **Check whether the repo already has code:** if the target repo has more than README.md and
   minimal config files (`.gitignore`, `.env.example`, `LICENSE`), skip — the repo is not empty.

5. **Clone the boilerplate into the correct folder:**

   ```bash
   # With `ref` declared in the template — fixed state (determinism):
   git clone --branch <ref> --depth 1 https://github.com/<Org>/<Boilerplate> /tmp/<boilerplate>-tmp
   # Without `ref` — as always (HEAD/main):
   git clone --depth 1 https://github.com/<Org>/<Boilerplate> /tmp/<boilerplate>-tmp
   ```

   Ref missing from the remote repo → clear error: "create the `<ref>` tag/branch in the
   boilerplate or remove the `ref` field from the template".

6. **Run the `post_setup_script` (when the template declares one):** run the
   script INSIDE the cloned dir, choosing the shell by extension
   (`.ps1` → `powershell -File`, `.sh` → `bash`):

   ```bash
   cd /tmp/<boilerplate>-tmp
   powershell -File scripts/setup.ps1 <ProjectName>   # .ps1 example
   # bash scripts/setup.sh <ProjectName>              # .sh example
   ```

   - **Script failure = clear ERROR with the full output** — do not proceed
     with the copy; the bootstrap is deterministic, not "approximate".
   - Script missing from the cloned boilerplate (the template declares the path but the
     repo does not have it) → clear error: "the boilerplate should ship
     `<post_setup_script>` — create it in the boilerplate or remove the field from the template".
   - With the script executed successfully, the `post_setup` field (prose) becomes
     a **VERIFICATION checklist**: confirm each item (e.g. env created,
     connection string pointing to `<ProjectName>`) before copying.
   - Without `post_setup_script` → follow `post_setup` as guided prose
     (original behavior, step by step).

7. **Rename to the project name:** run the boilerplate's rename script (if it exists).

   ```bash
   cd /tmp/<boilerplate>-tmp
   powershell -File rename-project.ps1 <ProjectName>
   ```

   The project name (`<ProjectName>`) is derived from the target repo's name:
   - If the repo ends with `-API`, `-API` is stripped (e.g. `MyApp-API` → `MyApp`)
   - Otherwise, it uses the full repo name.
   - Ask via `ask` if the derivation is unclear.

8. **Copy the content into the target repo:**

   ```bash
   # Remove the boilerplate's .git
   Remove-Item -Recurse -Force /tmp/<boilerplate>-tmp/.git
   # Copy into the target repo
   Copy-Item -Recurse -Force /tmp/<boilerplate>-tmp\* <repo-target>\
   ```

9. **Post-clone configuration:**
   - Copy `.env.example` to `.env`
   - Run `dotnet restore` (if .NET)
   - Adjust the database connection string to `<ProjectName>` (in `appsettings*.json` or `.env`)

10. **Record in the report:** boilerplate used, cloned ref (or "HEAD/main"), post-clone script executed (or guided prose), rename applied, steps executed, compatibility break with
   the playbook (e.g. dependency version different from the documented one), post-setup pending items
   (e.g. configuring secrets, running migrations, adjusting docker-compose ports).

## Output report

```
═══ gm-stack-boilerplate — .NET ═══
Boilerplate: <boilerplate_org from the profile>/<Boilerplate>.NET-API (e.g. Acme-Group/Boilerplate.NET-API)
Ref: v1.2.0 (or "HEAD/main" — template without ref)
Post-setup: scripts/setup.ps1 executed (or "guided prose" — template without post_setup_script)
Rename: <ProjectName> (MyApp)
Steps executed:
  - git clone --branch v1.2.0 --depth 1
  - scripts/setup.ps1 MyApp (OK)
  - post_setup verification checklist confirmed
  - Copied to the target repo
  - .env created from .env.example
  - dotnet restore (OK)
Compatibility breaks:
  - (none — boilerplate up to date)
Post-setup pending items:
  - Configure GitHub secrets
  - Adjust docker-compose ports if needed
```

## Commit format

```
(Does not commit directly — the executor (gm-dev-backend) commits the bootstrap)
```

## Edge cases

- **Repo already has code:** skip silently (existing repo, in development). Report "skipped — repo not empty".
- **Boilerplate not found:** guide toward the generic-scaffold fallback (`dotnet new webapi`). The registry does not need an entry for every stack.
- **`ref` missing from the remote repo:** clear error with the remediation — "create the `<ref>` tag/branch in the boilerplate or remove the `ref` field from the template". Never fall back silently to HEAD/main (determinism is the field's purpose).
- **`post_setup_script` missing from the cloned boilerplate:** clear error — "the boilerplate should ship `<post_setup_script>` — create it in the boilerplate or remove the field from the template". Do not invent the script's steps.
- **`post_setup_script` fails on execution:** stop with the script's full output in the report; the boilerplate's raw content stays in the cloned directory, and the operator decides between fixing the boilerplate/ref or proceeding manually.
- **rename-project.ps1 fails:** report the error and stop; the boilerplate's raw content stays in the directory, and the operator can rename manually.
- **Multiple stacks detected (e.g. `*.csproj` + `angular.json` in the same repo):** ask via `ask` which stack to use.
- **Stack without a boilerplate in the registry:** report and end; do not fail (the executor does the generic scaffold).
- **Project without a clear name (e.g. repo `MyApp` with no suffix):** ask for the project name for the rename. The .NET project name (solution name) may differ from the repo name.
