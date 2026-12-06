---
name: gm-tasks-pending
description: >-
   Lists the tasks still to be completed (pending/in progress) in the pipeline, grouped by system → feature (RN anchor) → tasks (ID RN-NNN-M, title, status, type, repo). Sources: front matter `status` of the "RN-NNN — <title> — Feature.md" files (IMP-093; fallback `— Tasks.md` pre-rename IMP-092) located by recursive glob delivery/**/ (IMP-092 — agnostic to the delivery_style of the CONSTITUTION.md §9), legacy fallbacks (IMP-040 folder with 2 files, RN-*.md, TASKS*.md / TASKS.md) and, optionally, open GitHub issues via gh CLI (complement, never blocking). `PEND-NNN` anchors in features are pre-IMP-094 legacy (reading ok — IMP-094); nothing generates a PEND feature. Read-only — never edits an artifact, creates an issue or commits. If the system is NOT informed upfront, questions the operator before listing (each detected system + "Todos os sistemas") — never assumes scope by omission (IMP-031). Use when the user asks for "tasks pendentes", "listar tasks", "o que falta fazer", "backlog de tasks", "tasks em andamento" or "tasks pendentes do <sistema>".
requires: [file, glob, grep, shell]
---


# gm-tasks-pending — Pending Pipeline Tasks

Lists the tasks still TO BE completed (pending/in progress) in the pipeline,
grouped by system → feature (RN anchor) → tasks. Read-only — the output
in the session is the only effect; diagnoses and lists, never modifies anything.

## Differentiation

| Skill | Question it answers | Output |
|-------|----------------------|-------|
| `gm-tasks-pending` | "Which tasks are yet to be completed in system X?" | Pending/in-progress tasks per feature |
| `gm-next` | "What to do now?" | Next skill(s) of the DAG (does not list tasks) |
| `gm-progress` | "Where are we?" | Coverage/drift/phase dashboard (not task-level) |
| `gm-taskspec` | — (generates) | Creates the feature analyses (write, upstream of this one) |
| `gm-gh-issue-creator` | — (generates) | Creates the task issues (write, downstream of this one) |

## References

- RN-XXX / PEND-XXX IDs: `CONSTITUTION.md §1`
- IMP-092 delivery structure (file `RN-NNN — <title> — Feature.md` — IMP-093 — directly
  in the group; `delivery_style` §9) and IMP-037 (never build folder/file
  names — always glob)
- Zero Ambiguity / IMP-031 (inference by omission is forbidden)
- Grouped questions: IMP-043

## Path resolution

- **`<repo-docs>`**: resolve from the current working directory (cwd) — the
  product workspace where the session is positioned. NEVER
  hardcode the machine path.
- **`<system>`**: folder with `PROJECT_CHARTER.md` directly under `<repo-docs>`
  (e.g. `<repo-docs>/MyApp/`). Detect by glob, never build the name.
- Artifact paths follow IMP-011 (subfolder first, fallback root).

## Reads (upstream)

Task sources, in priority order (per system):

1. **IMP-092 features (primary source):** recursive glob
   `<system>/delivery/**/* — Feature.md` (fallback: `* — Tasks.md` pre-rename) → file
   `delivery/<group>/RN-NNN — <title> — Feature.md` at any
   depth/group (style-agnostic READING: `YYYY-MM`, `YYYY-MM-DD`,
   free name, `backlog`, `now|next|later`, epic, custom — IMP-092)
   - document front matter `status` (`draft` = generated for review;
     `in-progress` = in progress; `implemented` = implemented/completed;
     legacy `done`/`concluido` = completed)
   - `>` provenance lines (including `> Analysis: ../../analysis/RN-NNN — <title>/`; the PT form `> Análise: ...` in legacy artifacts is also recognized)
   - `## Task Summary` section (table `| Task | Tipo | Repo | Descrição |` — PT form read from existing artifacts, kept verbatim; EN form `| Task | Type | Repo | Description |` also recognized)
   - headings `### RN-NNN-M. [repo] title` (detailed tasks)
   - `## Main Issue` table (`Repositories` row — `Repositórios` in legacy PT artifacts, kept verbatim — GitHub repos mapped
     to the feature)
2. **Legacy (fallback, in order):** IMP-040 folder
   `<system>/delivery/<YYYY-MM>/RN-NNN — <title>/RN-NNN — Analise-Tecnica.md`
   (2 files; front matter `status`, `## Task Summary`, headings,
   `**Rastreamento:**` — kept verbatim, legacy-reader pattern) → flat `RN-*.md` files (pre-IMP-040 and IMP-034) →
   `<system>/delivery/<YYYY-MM>/TASKS*.md` (legacy sprint) →
   `<system>/delivery/TASKS.md` and `TASKS.md` at the system root (pre-IMP-034).
   Status is textual (`done`, `feito`, `✅`) or via complementary issues.
3. **Blocks visible in the artifacts:** `<system>/REQUIREMENTS.md` §11
   (open PEND-XXX — without the `[resolvido]`/`[bloqueado]` markers, kept verbatim, legacy-reader pattern).
4. **GitHub issues (optional complement, NEVER blocking):** repos mapped
   in the "Main Issue" table (`Repositories` row) of each `— Feature.md`
   (in legacy files, of each Analise-Tecnica), queried via
   `gh issue list --state all`.

## Generates (downstream)

- Nothing — the output is textual, displayed in the session. Read-only.

## Never edits

- Any module artifact (delivery/, analysis/, specs/, quality/...) — read-only.
- Never creates, closes, comments on or edits issues (that is the role of
  `gm-gh-issue-creator` via `@gm-github-orchestrator`).
- Never commits, pushes or creates branches.

## Tools

- `glob` (detect systems, delivery groups and features; always recursive glob — never build names, IMP-037)
- `read` (front matter, Task Summary, headings, PENDs)
- `grep` (locate statuses, completion markers, PEND-XXX)
- `question` (system not informed → choose system; group other decisions too, IMP-043)
- `bash` (READ-ONLY): `gh issue list/view`, `gh repo view`, `gh auth status`, `git status/log` — never write commands

## Error mode

`warn` — a missing or unreadable source (e.g. Feature.md without a task table, corrupted
doc) does not block: report "data not available" for the affected system/feature
and continue with the rest. `gh` unavailable or unauthenticated → skip the
issue complement, record a warning note in the output and continue only
with the filesystem. No condition is `strict` — diagnostics never stall the flow.

## Algorithm

### Step 0 — Deterministic pre-scan (R4, IMP-140)

For each system in scope, run the deterministic delivery parser and
consume `quality/tasks.json` instead of re-reading/grepping the Feature.md files:

```
node ~/.config/opencode/skills/gm-validate/scripts/gm-scan.mjs tasks <system-root>
```

- `features[]` (id, title, normalized status, repos, analise, tasks[]) is the
  ready evidence — filter by `statusNorm` (pending = `draft` +
  `in-progress`; completed = `done`) and complete with `pendencias.abertas`.
  (JSON keys kept verbatim — deterministic script output contract.)
- Anomalies in the JSON (status outside the vocabulary, 0 tasks) → report as
  "data not available" (`warn` mode), do not invent values.
- Legacy fallbacks (IMP-040/034/032) are already resolved by the parser; the
  Feature > Tasks > folder > flat > sprint priority is already applied (`duplicados` records
  discards). Textual judgment (e.g. grouping for the operator,
  issue complement via `gh`) remains yours.

### Step 1 — Detect systems

`glob` on `<repo-docs>/*/PROJECT_CHARTER.md`. Each returned directory is a
system. Zero systems → "No workflow product found in <repo-docs>.
Run gm-charter." and stop.

### Step 2 — Scope routing (Zero Ambiguity, IMP-031)

- **System informed upfront** (in the operator's request, e.g. "pending
  tasks of MyApp"): use it directly — WITHOUT asking anything.
- **System NOT informed**: issue ONE `question` BEFORE listing, with:
  (a) each system detected in Step 1 as an individual option (with a short
  summary: number of features with pending tasks and number of pending tasks);
  (b) the option "All systems".
  NEVER assume scope by omission — inference by omission is forbidden.
  Group in this same `question` any other pending decision (IMP-043,
  e.g. the issue complement).

### Step 3 — Collect tasks from the system(s) in scope

For each system:

1. **IMP-092 features:** recursive `glob` on
   `<system>/delivery/**/* — Feature.md` (fallback `* — Tasks.md` pre-rename; any depth/group). For
   each file:
   a. Read the front matter → document `status`.
   b. `status` in {`done`, `concluido`, `implemented`} → completed feature:
      do NOT list tasks; count it in the footer as completed.
   c. Any other `status` (`draft`, `in-progress`, ...) → read
      `## Task Summary` (fallback: the `### RN-NNN-M.` headings) and collect:
      ID (RN-NNN-M), Type, Repo, Description.
   d. Per-task completion status, in precedence order:
      i. explicit marker in the doc (`[done]`, `[concluída]` — PT marker kept verbatim, legacy-reader pattern, `✅`) → completed;
      ii. issue state in the mapped repo (Step 4, if enabled):
          `closed` → completed; `open` → in progress;
      iii. no marker and no issue → PENDING (displayed).
2. **Legacy:** IMP-040 folder — `glob` on
   `<system>/delivery/*/RN-*/* — Analise-Tecnica.md` (2 files per feature
   folder); then flat `RN-*.md` files, sprint `TASKS*.md` and
   `TASKS.md` at the system root. Parse the task tables/lists;
   textual status or issues complement; no record → pending.
3. **Blocks:** read `<system>/REQUIREMENTS.md` §11; extract open PEND-XXX.
   Highlight the ones referencing features in scope.

### Step 4 — Issue complement (optional, non-blocking)

Only runs if the operator asks for `--issues` (or confirms in the
Step 2 `question`, when grouped) AND `gh auth status` indicates a valid session.

1. Derive `org/repo` from the `Repositories` rows of the "Main Issue" table of
   each `— Feature.md` (in legacy files, of the Analise-Tecnicas; e.g.
   `Acme-Group/MyApp-API`).
2. `gh issue list --repo <org/repo> --state all --limit 200 --json number,title,state`.
3. Match each task to the issue title by the `RN-NNN-M` token (and the feature to
   the main issue's `RN-NNN` token). Do not match by free text.
4. Any gh failure (not installed, unauthenticated, inaccessible repo) →
   warning in the output ("Issues: complement NOT applied") and continue with
   the filesystem. Never create, close or comment on issues.

### Step 5 — Assemble and display the output

Group by system → feature (RN anchor) → tasks, using the template in the
"Output format" section. Highlight blocks (PEND-XXX) and affected features.
If the scope was "All systems": repeat the block per system, separated
by `---`, in the Step 1 detection order.

### Step 6 — Footer summary

Per system: number of features with pending items, number of pending/in-
progress tasks, distribution by repo (e.g. `MyApp-API 9 · MyApp-FE 5`).

## Output format

```text
═══ gm-tasks-pending — <system> ═══

📍 <system> — <N> features with pending items · <M> pending/in-progress tasks

[RN-082] Loyalty Program (delivery/2026-09 · doc: draft)
  ⚪ RN-082-1 · Backend   · MyApp-API · Migration: loyalty configs...
  🟡 RN-082-3 · Backend   · MyApp-API · Participation fields in the CRUD (#123 open)
  🔴 RN-082-5 · Frontend  · MyApp-FE   · Points usage in the wizard (blocked by PEND-007)
  ...

[RN-074] Waitlist (delivery/2026-09 · doc: draft)
  ⚪ RN-074-1 · Backend   · MyApp-API · Migration + queue service...

⚠️ Client pending items: PEND-007 (404 error...) — affects RN-082
⚠️ Issues: complement NOT applied (gh unavailable) — states may be outdated

Summary: MyApp-API 9 tasks · MyApp-FE 5 tasks
```

Legend: 🔴 blocked (PEND/blocked) · 🟡 in progress (open issue or doc
`in-progress`) · ⚪ pending (no record) · completed feature appears only in
the count.

## Commit format

Not applicable — read-only skill, never writes files or generates commits.

## Edge Cases

- **System without `delivery/`** → "No task recorded in delivery/ —
  generate the analyses with gm-taskspec (via @gm-quality-orchestrator or gm-dev)."
- **Feature with doc `done`/`implemented`** → do not list tasks; count as
  completed (`draft` and `in-progress` list tasks).
- **Feature.md without front matter `status`** → treat as `draft` (pending
  tasks) and flag it in the output (`warn` mode).
- **Task without issue and without marker** → pending (⚪); never assume completion.
- **gh unavailable/unauthenticated** → warning note; do not treat it as a skill failure.
- **"All systems"** → one block per system (same template), separated by `---`.
- **Pre-IMP-011 module** (artifacts at the root) → apply the IMP-011 path fallback.
- **Never build folder/file names** (IMP-037) → always derive from recursive
  glob; more than 1 feature with the same RN anchor → ask.
- **PEND blocking a feature** → highlight 🔴 on the feature and affected tasks.
- **Feature with legacy PEND anchor (pre-IMP-094)** → readable and listed
  normally (reading glob keeps `PEND-NNN` as legacy); nothing generates a
  PEND feature — the feature anchor is RN only (IMP-094).

## Skill-only — no deterministic MCP tool

This skill has no deterministic MCP tool today (multi-source reading of
`delivery/` with legacy structure fallbacks). It is a **future candidate for
a deterministic tool** — when the format consolidates, the natural path is
an MCP tool returning the same system → feature → task grouped list.
