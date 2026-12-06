# gm-quick-task — Fast-path for small requests

Executes small-scope requests without the ceremony of the full track
(RN → feature → task → QA → reviewer → PR), PRESERVING what is
non-negotiable: minimum verification and a documentary trail. The canonical
source of the criteria is the T1 base `lightweight-execution` — principles
P-01..P-06 of this base override local interpretation.

## Differentiation

| Skill/subagent | Does | Difference |
|----------------|-----|-----------|
| `gm-prompt-gate` | Qualifies the PROMPT clarity/completeness before the flow | Only evaluates the prompt; does not decide the track nor execute |
| `gm-taskspec` | Functional analysis + feature file with RN anchor | Full track — requires an RN; quick task is ad-hoc, without an RN |
| `gm-dev-orchestrator` | Closing cycle of an approved RN-NNN-M task | Assumes an approved task; quick task assumes nothing |
| `gm-dev-backend` / `gm-dev-frontend` | Executors with a stack playbook | Can be REUSED as the quick task's engine when the volume justifies it (Step 3) |
| `gm-change-request` | Records a change to a confirmed requirement | A CR changes confirmed scope; quick task does not touch scope |

## Reads (upstream)

- `packs/techminds/domains/lightweight-execution/KNOWLEDGE.md` — canonical
  source of the eligibility, severity and anti-pattern criteria (T1)
- The engine's `AGENTS.md` — conventions and lazy index
- State of the target repo (working tree, branch, build/test of the stack playbook)
- `<REPO_DOCS>/<Product>/quality/QUICK_TASKS.md` — existing ledger
  (to record and to detect recurrence)

## Generates (downstream)

- Code changes in the target repo (scoped local commit)
- Append-only entry in the ledger `<REPO_DOCS>/<Product>/quality/QUICK_TASKS.md`
  (creates the file if absent)
- Mini-contract and gate verdict ONLY in the chat — never a spec file

## Never edits

- DAG artifacts of the module (REQUIREMENTS.md, DATA_MODEL.md,
  API_CONTRACTS.md, UI_SPEC.md, specs/*, quality/TRACEABILITY.md) —
  a quick task never documents itself as an RN
- Repo history (no forced push, reset, rebase of someone else's branch)
- Remote: NEVER push, NEVER PR without the operator's explicit request
- Schema/migration, API contract, authentication/authorization,
  payment, personal data — if the request touches these, it is Critical: refuse
  and route (see Step 1)

## Tools

- `glob` / `read` / `grep` — map the files of the scope and read the ledger
- `shell` — build/test of the stack playbook and scoped commit (by explicit
  paths — never `git add -A`); without shell the skill does not execute: declare
  the impossibility and end with an explicit refusal (no half-execution)
- `ask` — operator exception at the limit (Medium) and route confirmation
- `write` / `edit` — code of the scope and the module's ledger
- `skill` — load the stack playbook when one exists (e.g.
  `gm-stack-dotnet-csharp`, `gm-stack-angular`); without a playbook, minimum
  verification = the build/test command the operator informs

## Error mode

`strict` — a failed gate blocks the execution (refusal with an alternative
route); a red minimum verification blocks the commit (fix
before closing, P-04). No phase "skips for convenience".

## Commit format

Code (target repo — repo's Conventional Commits):

```
fix(<scope>): <what was fixed in ≤50 chars>
```

Ledger (docs repo, optional — follows the operator's commit rhythm):

```
chore(quality): quick task <target-repo> <date>
```

## Algorithm (or Workflow)

### Step 0 — Bound the request

Extract from the operator's request: objective in 1 sentence, target repo(s),
observable expected result. If the operator did not give a repo, locate it by the
context of the module (charter/AGENTS.md of the project); ambiguous → `ask` before
the gate, never after.

### Step 1 — Eligibility gate (blocking)

Apply ALL the criteria — a single "no" fails it (P-03):

| # | Criterion | Base |
|---|----------|------|
| G1 | ≤ 3 files changed, 1 repo | P-01 |
| G2 | No new or altered schema/migration | T1 Critical |
| G3 | No new/altered/removed API contract | T1 Critical |
| G4 | No new/altered RN (does not become a feature, does not change scope) | T1 Critical |
| G5 | No touch on authz/authn, payment, personal data, security | T1 Critical |
| G6 | Reversible with a simple `git revert` (no irreversible data/infra) | P-01 |
| G7 | Estimated effort ≤ ~2h | P-01 |

Verdict:
- **REJECTED by G2-G5 (Critical)** → hard-line refusal: state WHAT
  fails (translated: what the code/scope would require) and route — new RN
  → `gm-req`; code feature → `gm-dev` with a full task. Operator exception does
  NOT apply to Critical.
- **Eligible at the limit (e.g. 3 files at the ceiling, ambiguous domain — Medium)**
  → `ask`: execute on the fast-path with the risks declared, or full
  track? The operator may authorize an exception (recorded as
  `exception: true` in the ledger with justification).
- **APPROVED** → Step 2.

### Step 2 — Mini-contract in the chat (before touching code)

State in 4 lines, in the chat, without creating a file (P-02):

```
QUICK <date> <target-repo>
Objective: <1 sentence>
Files: <expected list, ≤3>
Acceptance: <observable criterion in 1 line>
Verification: <build/test command of the stack playbook>
Risk: <what may break beyond the scope — 1 sentence>
```

Proceeding without this block is a violation of P-02 — the contract is the record of the
decision on the fast-path.

### Step 3 — Execute inline

- Micro-scope (1 file or trivial change): execute DIRECTLY in the session —
  spawning a subagent is unnecessary overhead (P-05, AP-05).
- Larger volume (2-3 files with logic): may delegate to the stack
  executor (`gm-dev-backend`/`gm-dev-frontend`) loading the playbook — but
  the gate, the contract and the ledger remain this skill's.
- Work by explicit paths; files outside the scope declared in the
  contract = scope creep → Step 6 (escalation).

### Step 4 — Minimum verification (blocking)

Run the build/test of the stack playbook declared in the contract (P-04).
- **Fails** → fix and re-run. Do not commit red, do not "record and
  move on" (AP-02). Verification that does not exist (repo without tests): run at
  minimum the build/compilation; declare in the ledger that the verification was
  build-only.
- **Passes** → Step 5.

### Step 5 — Scoped local commit

Commit in the target repo with the explicit paths of the scope (never `git add -A`;
a working tree dirty with OTHER changes stays untouched — if you need
to organize, suggest `gm-split-commits-by-diff`). No push, no PR, no
touch on remote without an explicit request.

### Step 6 — Append-only ledger

Add ONE entry in `<REPO_DOCS>/<Product>/quality/QUICK_TASKS.md`
(create with the template below if absent) — never edit old entries:

```
| date | repo | description | files | commit | verification | notes |
|------|------|-----------|----------|--------|-------------|-----|
| 2026-11-19 | APP-API | fixes label of form X | 2 | a1b2c3d | test ✓ | — |
```

Exception/escalation fields in the `notes` column: `exception: <justification>`,
`build-only`, `escalated: <reason>`.

**Escalation (scope creep discovered DURING execution):** if the
work reveals the need for a migration/contract/RN (G2-G5), STOP,
preserve the safe state (or revert the partial work), record
`escalated: <reason>` in the ledger and route to the full track. A quick task
does not become a full track halfway through.

**Without a docs module for the repo:** record declared N/A in the chat and
ask the operator where to keep the ledger — trace debt (AP-04)
declared, never silent.

### Step 7 — Recurrence loop

When recording, read the ledger: if the same domain/repo accumulates **3+
quick tasks in ~30 days**, flag at closing: "recurring pattern —
candidate for a feature on the full track (anchor RN via `gm-req`)". The
ledger feeds the promotion; the skill never promotes on its own.

## Output template (if applicable)

Creation template of the `QUICK_TASKS.md` (first entry of the module):

```markdown
# QUICK_TASKS — <Product>

Append-only fast-path ledger (skill gm-quick-task). Records never
edited; fixes become a new line. 3+ records in the same domain in
~30 days = feature candidate (promote via gm-req).

| date | repo | description | files | commit | verification | notes |
|------|------|-----------|----------|--------|-------------|-----|
```

## Edge Cases

- **Non-eligible request**: explicit refusal + declared route (never
  executes "pushing through"); Critical accepts no exception.
- **Operator insists on an exception (Medium/Low)**: allowed with record
  `exception: <justification>` in the ledger — owner's decision, trail kept.
- **Dirty working tree with unrelated changes**: commit only the
  paths of the scope; never `git add -A`; suggest gm-split-commits-by-diff
  if the operator wants to organize.
- **Scope creep during execution**: see Step 6 — escalation with safe
  state and route to the track.
- **Repo without tests**: minimum verification = build/compilation; ledger
  marks `build-only`.
- **Quick task only in the docs repo** (e.g. fix a spec, typo in a doc):
  valid — ledger with `repo: TM.RDD.DOCS`; never touches the DAG specs
  as if it were code (a spec fix may require validation — evaluate
  G4).
- **Multiple small requests in one turn**: treat them as separate quick
  tasks — one gate, one contract and one record per task.
- **Big request packaged as quick** ("just adjust it and while you're at it
  add the new endpoint"): the gate catches the endpoint (G3) — refuse the
  package, offer to split the eligible part.
