---
name: gm-gh-issue-creator
description: >-
   Creates GitHub issues from the feature file (IMP-092/093): STRUCTURE from Feature.md (main issue, RN-NNN-M tasks, labels by prefix, milestone), BODY from Analise-Funcional.md (business language). Legacy fallbacks preserved. Batch gh CLI with dry-run. Tracker capability FULL-only.
requires: [file, write, glob, shell, ask, tracker]
degrades: [edit]
---


# gm-gh-issue-creator — GitHub issue creation from the feature file (`tracker` capability)

**`tracker` capability (FULL-only):** all tracker content (issues,
labels, milestones, GitHub secrets) is gated — engines without the tracker
capability do not run this skill; routing stays with
`gm-github-orchestrator`.

Creates GitHub issues corresponding to the features specified by
`gm-taskspec` (IMP-092): analysis in `analysis/RN-NNN — <title>/` (ANALYSIS
layer, 2 files) and tasks in the FILE
`delivery/<group>/RN-NNN — <title> — Feature.md` (IMP-093 — directly in the group folder,
no subfolder per feature — IMP-035/037/039/092). Fixed source split: the
**STRUCTURE** of the issues (main issue, task IDs `RN-NNN-M`, labels,
milestone, repos) comes from the `— Feature.md` file (fallback: pre-rename `— Tasks.md`); the **BODY/description** comes from the
`RN-NNN — Analise-Funcional.md` of the analysis folder (business language).
Golden rule: one-way tasks→analysis dependency. Each task becomes an
issue with labels, milestone, and a body containing the functional description, RNs and
references to the module's analyses and artifacts.

## Pre-conditions

- `gh` CLI installed and authenticated (`gh auth status`)
- Reviewed `— Feature.md` file (IMP-093; fallbacks: pre-rename `— Tasks.md` and the legacies in the section below) and
  the correlated analysis folder with its `RN-NNN — Analise-Funcional.md`
- Milestone defined (or creation without milestone)

## Feature file location (IMP-092/IMP-093/IMP-035/IMP-039)

Tasks live in the FILE `delivery/<group>/RN-NNN — <title> — Feature.md`
(IMP-092/IMP-093) — directly in the group folder, WITHOUT a subfolder per feature. The group
(`<group>`) depends on the `delivery_style` persisted in CONSTITUTION.md §9
(monthly `YYYY-MM`, `YYYY-MM-DD`, free name, `backlog`, `now|next|later`,
epic, custom template) — READING is style-agnostic: always resolve by
recursive glob `delivery/**/`, at any depth/group — NEVER build
the exact name. When you find the file, read it (STRUCTURE) and resolve the correlated analysis
folder (BODY) by the provenance line
`> Analysis: ../../analysis/RN-NNN — <title>/` (or legacy pt `> Análise:`) and/or by prefix glob
`analysis/RN-NNN*` — NEVER build the exact folder name; read from inside it
the `RN-NNN — Analise-Funcional.md` (issue bodies):

1. glob `<module>/<project>/delivery/**/RN-NNN — * — Feature.md` (fallback: repeat with pre-rename `— Tasks.md` — IMP-092) —
   when the RN is known (must return exactly 1 file; more than
   1 → ambiguity: ask the user; 0 → next step)
2. If not: recursive glob `delivery/**/* — Feature.md` (then pre-rename `* — Tasks.md`) — without a specific RN,
   list all (or the most recent, per the request)
3. Legacy fallback IMP-040: feature FOLDER with 2 files — prefix glob
   `delivery/[0-9][0-9][0-9][0-9]-[0-9][0-9]/RN-NNN*` (current sprint →
   most recent); read BOTH files from inside it — the
   `RN-NNN — Analise-Funcional.md` (issue bodies) and the
   `RN-NNN — Analise-Tecnica.md` (issue structure)
4. Legacy fallback pre-IMP-040: flat file `delivery/<YYYY-MM>/RN-NNN — <title>.md` in the sprint (read the file directly)
5. Legacy fallback IMP-034 (pre-IMP-035): `delivery/RN-*.md` at the root of
   `delivery/`
6. Legacy fallback IMP-032: **most recent** sprint in `delivery/` (glob
   `delivery/[0-9][0-9][0-9][0-9]-[0-9][0-9]/TASKS.md`)
7. Legacy fallback: `<module>/<project>/delivery/TASKS.md`
8. Pre-IMP-011 fallback: `<module>/<project>/TASKS.md`

If none exists, abort with a clear message.

## Reads (upstream)

- `<module>/<project>/delivery/<group>/RN-NNN — <title> — Feature.md` — issue STRUCTURE: main issue, task IDs `RN-NNN-M`, labels by prefix, milestone, repos (resolved by recursive glob — IMP-092/IMP-093; fallbacks: pre-rename `— Tasks.md` and preserved legacies)
- `<module>/<project>/analysis/RN-NNN — <title>/RN-NNN — Analise-Funcional.md` — issue body CONTENT: "What this delivery does", "Expected behavior", "Business rules" (1..N) and "Out of scope" (folder resolved by prefix glob `analysis/RN-NNN*` — IMP-037/IMP-092; in legacy fallbacks, `RN-NNN — Analise-Funcional.md` inside the feature's IMP-040 folder)
- `<module>/<project>/REQUIREMENTS.md` — RNs referenced in the tasks
- `<module>/<project>/specs/*.md` — associated specs (API_CONTRACTS, UI_SPEC, DATA_MODEL)

## Generates (downstream)

- Issues on GitHub via `gh issue create`
- (Optional) `<module>/<project>/delivery/<group>/ISSUES_CREATED.md` — summary of the created issues, in the `delivery/<group>/` group folder of the read feature file (if read from a legacy location, in the same folder as the read file)

## Never edits

- Feature file (`— Feature.md`; pre-rename fallback `— Tasks.md` / TASKS.md — primary source)
- Analyses (`analysis/` and IMP-040 folders)
- Module spec artifacts
- Already existing issues (never duplicates — checks first)

## Tools

- `shell` (gh CLI — `gh issue create`, `gh issue list`, `gh api`)
- `file` (read `— Feature.md`, analyses, specs)
- `write` (generate ISSUES_CREATED.md)
- `ask` (confirm dry-run before creating)

## Error mode

`interactive` — if `gh` is not available, guide the installation and abort.
If the feature file does not exist in any of the locations of the "Feature file
location" section, abort with a clear message.
If the `— Feature.md` links the analysis (`> Analysis:` or legacy pt `> Análise:` line) but the
`RN-NNN — Analise-Funcional.md` does not exist in the analysis folder (partial
migration), warn and use the Feature.md ITSELF as the body fallback, flagging
to regenerate via `gm-taskspec` or migrate via `gm-restructure`.
In the legacy IMP-040 fallback (folder with 2 files), if the
`RN-NNN — Analise-Funcional.md` does not exist in the feature folder (unmigrated
pre-IMP-040 feature), warn and use the `RN-NNN — Analise-Tecnica.md` as
body fallback with the same flag.
If `gh auth status` fails, guide `gh auth login`.

## Edge Cases

- **Duplicate issue already existing:** before creating, search for an equivalent issue in the repo (`gh issue list --search "<title/task RN-NNN-M>"`). Found → skip, report the link and do NOT duplicate.
- **Milestone not existing in the repo:** do not fail silently — announce milestone creation in the dry-run (Step 4) and only create after user confirmation.
- **Label outside the prefix convention:** task without a recognizable prefix (`[Database]`, `[DevOps]`, ...) → use `task` and flag the drift in the dry-run; never invent a new label without confirmation.
- **RN referenced in the task not present in REQUIREMENTS.md:** flag in the dry-run list and ask before creating — it may be a typo in Feature.md.
- **Feature glob returns 0 or more than 1 file:** 0 → abort with a clear message (location section); >1 → ambiguity — ask the user, never choose by inference.
- **`gh` not installed or without auth (`gh auth status` fails):** abort and refer to `gm-gh-setup` before retrying.

## Commit format

```
feat(tasks): create GitHub issues for <module>
```

## Workflow

### Step 1 — Validate environment

```bash
gh auth status 2>&1
```

If it fails → guide `gh auth login` and abort.

### Step 2 — Read the feature file

Locate the `— Feature.md` file (fallback: pre-rename `— Tasks.md`) per the "Feature file
location" section. From `RN-NNN — <title> — Feature.md`
(STRUCTURE), identify:

- Main issue (title, milestone, repo)
- Child tasks (`### RN-NNN-M`): title, RNs, prefix (`[Database]`, `[DevOps]`, `[<repo>]`)

Then resolve the correlated analysis folder (`> Analysis:` or legacy pt `> Análise:` provenance
line and/or prefix glob `analysis/RN-NNN*`) and read the
`RN-NNN — Analise-Funcional.md` (body CONTENT), extracting: "What this
delivery does", "Expected behavior", "Business rules" (numbered 1..N)
and "Out of scope". Never use technical excerpts (endpoints, tables,
frameworks) in the body — they remain only in the reference.

### Step 3 — Derive labels

| Prefix in title | Label |
|-------------------|-------|
| `[Database]` | `database` |
| `[DevOps]` | `devops` |
| `[Backend]` or `<repo>.API` | `backend` |
| `[Frontend]` or `<repo>.MFE/FE` | `frontend` |
| `[<repo>.CORE]` | `core` |
| No clear prefix | `task` |

### Step 4 — Dry-run (confirmation)

Display the complete list of issues to be created in the format:

```
⚠️ Dry-run — NOTHING has been created yet.

Issues to create in <org/repo>:
1. [<label>] <title>
   RNs: RN-001, RN-002
   Body: <description>
   Milestone: <milestone>

Total: <N> issues

Create? (yes/no)
```

Use `ask` to confirm. If the user says no, abort.

### Step 5 — Create issues

For each task in Feature.md:

```bash
gh issue create \
  --repo "<org>/<repo>" \
  --title "[<prefix>] <description>" \
  --label "<label>" \
  --milestone "<milestone>" \
  --body "<body>"
```

**Issue body** — the functional sections come from the `RN-NNN — Analise-Funcional.md`
(from the `analysis/RN-NNN — <title>/` analysis folder; in legacies, from the feature's
IMP-040 folder); `## RNs` comes from the **RNs** field of the tasks in `— Feature.md`
(in legacies, from `Analise-Tecnica.md`):

```markdown
## Description
<"What this delivery does" paragraph from Analise-Funcional.md>

## Expected behavior
<bullets of the "Expected behavior" section from Analise-Funcional.md>

## Business rules
<numbered table 1..N of the "Business rules" section from Analise-Funcional.md>

## Out of scope
<bullets of the "Out of scope" section from Analise-Funcional.md>

## RNs
- RN-XXX
- RN-YYY

## References
- [RN-NNN — Analise-Funcional.md](<link> — analysis/RN-NNN — <title>/)
- [RN-NNN — <title> — Feature.md](<link> — delivery/<group>/)
- [API_CONTRACTS.md](<link>)
- [UI_SPEC.md](<link>)
- [DATA_MODEL.md](<link>)

## Full specification
See `RN-NNN — Analise-Tecnica.md` in the analysis folder and artifacts in `<module>/<project>/`
```
