# gm-dev-waves — Wave scheduling for multi-task features

Schedules N tasks of a feature into parallel waves with per-worktree
isolation, following the canonical `parallel-agent-execution` base
(P-01..P-08 override local interpretation). The scheduler COORDINATES — it
never implements (P-02): execution belongs to the existing executors
(`gm-dev-backend`, `gm-dev-frontend`), QA to `gm-dev-qa` on the integrated
result, review to `gm-dev-reviewer`.

## Differentiation

| Component | Does | Difference |
|-----------|-----|-----------|
| Sequential cycle of the `gm-dev-orchestrator` | One task at a time: executor → QA → reviewer → PR | Default mode for a 1-task feature or a pure dependency chain |
| `gm-dev-backend` / `gm-dev-frontend` | Executors with a stack playbook | They are the ENGINE of the wave — this skill decides who runs, where (worktree) and when |
| `gm-dev-qa` / `gm-dev-reviewer` | Independent QA and formal review | In waves mode, they run on the INTEGRATED feature (not per task) |
| `gm-quick-task` | Ad-hoc fast-path without an approved task | Waves assume approved tasks (RN-NNN-M) in the delivery |

## Reads (upstream)

- `packs/techminds/domains/parallel-agent-execution/KNOWLEDGE.md` —
  canonical source of the wave-splitting, isolation and severity criteria
  (T1)
- `delivery/**/RN-NNN — <title> — Feature.md` + front matter status —
  inventory of the feature's pending tasks
- `analysis/RN-NNN — <title>/RN-NNN — Analise-Tecnica.md` — files declared
  per task (basis of the dependency analysis)
- Code graph (`codegraph trace_path`) — contract dependency when the spec
  doesn't declare it; grep/glob fallback (never blocks for lack of a graph)
- `specs/API_CONTRACTS.md` — endpoints exposed/consumed per task

## Generates (downstream)

- Worktrees per task (`worktree_create` — branch `feature/<task-slug>` from
  the `branch-base`)
- Executor spawns with full boundary (Step 4)
- Sequential branch merges + per-wave integration gate
- Waves report (format below) for `gm-dev`

## Never edits

- Application source code (the scheduler doesn't implement — P-02)
- Module specs (`delivery/`, `analysis/`, `specs/`) — scope change belongs
  to `gm-req`/`gm-doc`
- Remote: push/PR only under explicit operator request (canonical route
  kept: `gm-gh-pr-creator` creates the PR of the integrated feature)
- Git history (no reset/rebase on branches it doesn't own)

## Tools

- `glob`/`read`/`grep` — inventory of tasks, specs and declared files
- `graph` — contract dependency when the spec doesn't declare it (grep
  fallback — a task never fails for lack of the graph)
- `worktree_create`/`worktree_list`/`worktree_remove` (native engine
  capability) — per-task isolation; UNAVAILABLE → fallback: sequential mode
  of the normal cycle (no waves) with an explicit degradation statement
- `subagent` — executor spawns (N calls in one message, ≤ limit)
- `shell` — sequential merge, integration gate (joint build/test),
  `git worktree remove` post-merge
- `ask` — unresolvable merge conflict, ambiguous dependency

## Error mode

`strict` — a failed wave blocks the merge (overlap detected → regroup
before spawn); a red integration gate blocks the next wave; a critical
isolation error (duplicate branch, executor outside the worktree) aborts
the whole wave with a report.

## Commit format

The scheduler doesn't commit code. Integration merges use:

```
chore(integration): merge wave <N> of feature RN-XXX (<tasks>)
```

## Algorithm (or Workflow)

### Step 0 — Eligibility gate (P-04, P-07)

- Feature with **1 task** or a purely sequential chain → STOP: recommend
  the normal sequential cycle (no wave).
- **2+ tasks** with independence potential → continue.
- Concurrency limit: **3** (`max-parallel` parameter, default 3 — the
  operator may adjust per feature).

### Step 1 — Task inventory

List the feature's pending tasks (front matter `status` in
`delivery/**/RN-NNN — *`). For each task, extract from the
Analise-Tecnica: declared files, exposed (new) endpoints, consumed
endpoints, migrations. Spec without declared files → resolve via the graph
(`trace_path` of the endpoint/RN) → grep fallback.

### Step 2 — Dependency analysis (P-01)

For each pair of tasks (A, B), mark a dependency if:

1. **File overlap** — some file is declared in both;
2. **Contract dependency** — B consumes an endpoint/DTO/type that A
   exposes;
3. **Migration** — a task with a migration depends on every prior task and
   becomes the FIRST of the first wave (the schema is a serial bottleneck).

A file/contract shared READ-ONLY is not a dependency.

**Calibrated tie-break (Jev):** when contract consumption/exposure between
A and B cannot be determined from the spec nor is conclusive in the graph,
classify with `gm_jev_classify` (inline questions below):

```json
{ "dependent": {"type": "noul", "criteria": {"false": "task B does not consume any contract that task A exposes and the declared files do not overlap", "true": "task B consumes an endpoint/DTO/type that task A exposes, or the declared files overlap"}},
  "complexity": {"type": "score", "criteria": ["trivial - mechanical change in 1 file", "simple - 2-3 files of a single domain", "medium - multiple domains or integration between modules", "complex - architecture decision or multi-repo"]} }
```

- P(dependent) ≥ 0.7 → dependent (separate waves)
- P(dependent) ≤ 0.3 → independent (same wave)
- Gray zone (between the thresholds) → `ask` the operator BEFORE spawning
- High complexity score on a single task → reinforces the sequential cycle
  (P-04)

Without Jev in the session (offline/absent): manual judgment with the
uncertainty declared in the waves report and a conservative preference
(treat as dependent — never spawn with uncertain dependency).

### Step 3 — Wave grouping

- **Bolt 0 — verified skeleton (mandatory — IMP-015):** the first wave is
  always SERIAL and alone — build + test + end-to-end smoke approved on it
  before ANY parallel spawn. Bolt 0 = first task of the topological graph
  (migration/contracts/bootstrap when present; otherwise the task with the
  fewest dependencies — the slice the others consume). Waived only when
  the graph is empty AND smoke makes no sense (e.g.: independent screens),
  WITH an explicit justification in the waves report — never silently.
- Wave = maximal set without mutual dependencies (dependency graph →
  topological levels). Migration task → wave 1 alone (or with the ones
  that don't touch the schema).
- Overlap discovered WITHIN the assembled wave → regroup (conflicting
  tasks in separate waves). A failed wave never triggers a spawn (AP-03 of
  the base is Critical).
- Chained waves: wave N+1 may consume what wave N exposed (contracts
  already merged).

### Step 4 — Wave execution (spawn with full boundary — P-03)

Read the `autonomy` front matter of Feature.md (IMP-018 — default
`review-each-task`): `review-each-task` → before spawning EACH task
(except the first of the feature), `ask` the operator with the previous
task's receipt (executor report + commit evidence); `continue-waves` →
spawn the wave's tasks without pausing and accumulate receipts in the
waves report (Step 8) for the operator's consolidated review at the end of
the wave. In NEITHER mode are the automatic gates skipped (independent QA,
pre-PR review, security audit, PR only under explicit request — hard lines
untouched).

For each task of the wave (batch ≤ `max-parallel`):

1. `worktree_create` → exclusive path, branch `feature/<task-slug>` from
   the confirmed `branch-base` (one branch per worktree — P-05).
2. Spawn the executor (`gm-dev-backend` or `gm-dev-frontend`, by stack) —
   prompt with a COMPLETE boundary:
   - `task:` RN-NNN-M + title · `worktree:` <path> ·
     `branch-base:` + `branch-feature:` · `files:` declared list ·
     `RN:` affected · report format (the executor's canonical format)
3. All spawns of the wave in ONE message (real parallelism — R3).

### Step 5 — Collect with spot-check (P-08)

Per executor: canonical-format report received? **AND** deterministic
evidence: commit present on the worktree branch
(`git log worktree-branch`). No completion signal → verify state, don't
wait blindly (AP-06). Executor with `not-verified`/`quality-gate: FAIL` →
route back to the executor itself (with the report) before the merge.

### Step 6 — Integration gate PER WAVE (P-06 — blocking)

1. Sequential merge of the wave's branches into the main tree (order:
   migrations first, then by task ID). Conflict → routed resolution
   (`ask` if unresolvable by the repo's pattern).
2. Build/test **of the whole set** (command from the stack playbook). In
   Bolt 0, the gate includes end-to-end SMOKE of the slice (minimal
   executable route) in addition to the build/test.
3. RED → blocks the next wave; isolate (simple bisect of the wave's
   branches), route the fix to the executor of the guilty task, re-run the
   gate.
4. GREEN → `worktree remove` for the wave's worktrees (clean), next wave.

### Step 7 — Independent QA + review on the integrated result

Waves exhausted → the canonical `gm-dev-orchestrator` route with
ADDITIONAL input: all executors' reports + the waves report. `gm-dev-qa`
and `gm-dev-reviewer` evaluate the INTEGRATED feature (once).
FAILED/request-changes → route to the executor of the specific task (the
waves report identifies which branch introduced it).

### Step 8 — Waves report

```text
=== gm-dev-waves — <feature RN-XXX> ===
tasks: <N total> · waves: <M> · parallelism: ≤<max-parallel>
bolt 0: <task — build/test/smoke GREEN | waived — <justification>> · autonomy: <review-each-task | continue-waves> · receipts: <accumulated (continue-waves) | per-task review>
wave 1: [RN-XXX-1, RN-XXX-2, RN-XXX-3] → commits <hashes> → gate: GREEN
wave 2: [RN-XXX-4] (depended on -1) → commit <hash> → gate: GREEN
conflicts: <none | resolved — which>
worktrees: <N created, N removed> · degradation: <none | sequential>
QA/review: <routed to the integrated result — pending | approved>
pendings: <list or "none">
```

## Output template (if applicable)

Executor boundary block (spawn prompt template):

```text
task: RN-012-2 — Product CRUD
worktree: <exclusive path>
branch-base: main (confirmed by the operator)
branch-feature: feature/rn-012-2-product-crud
files: src/products/**, tests/products.spec.ts
RN: RN-012, RN-013
return format: gm-dev-backend canonical report
```

## Edge Cases

- **1-task feature**: no wave — sequential cycle (P-04).
- **All tasks interdependent**: no wave — sequential in dependency order;
  report why parallelism doesn't apply (P-01).
- **`worktree_create` unavailable in the session**: degrade to the
  sequential cycle with an explicit statement in the report
  (`degradation: sequential`) — never parallelize on the same tree (AP-04
  is Critical).
- **Spec doesn't declare files**: graph → grep; ambiguous → `ask` before
  spawning (never spawn with an incomplete boundary).
- **Executor fails mid-wave**: the wave's other executors finish; the
  failed task does NOT merge — the gate runs over what merged, the guilty
  task goes back to its executor in a correction wave.
- **Operator requests a PR mid-way (task ready before the feature)**:
  allowed — PR of the specific task via canonical routing; the wave
  continues without the PR'd branch (its merge becomes a pull into the
  tree).
- **Two features in the same repo in simultaneous waves**: out of scope —
  one skill per repo/feature at a time (merge conflict between features is
  the operator's domain).
