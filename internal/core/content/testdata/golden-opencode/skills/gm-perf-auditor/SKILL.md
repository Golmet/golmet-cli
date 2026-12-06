---
name: gm-perf-auditor
description: >-
   Performance audit (read-only, post-hoc) of the engine runtime — per-turn latency, user→response, context bloat and p50/p95/max per day/agent/model from the local SQLite (v2 via node:sqlite, Node >= 22.5; fallback v1 via CLI). warning/critical thresholds; heuristic roll-up per feature (IMP-099 — approximate, unmapped ones never attributed). db-introspect capability FULL-only (declared N/A fallback). Generates quality/PERF_REPORT and hand-off to gm-metrics-collector.
requires: [file, write, shell, ask, skill]
degrades: [edit, glob, webfetch]
---


# gm-perf-auditor — Engine Runtime Performance Auditor

**`db-introspect` capability (FULL-only):** reading the runtime's SQLite
database requires the `db-introspect` capability — engines without it (or without
shell access to the database file) load the methodology, but collection
reports `db-introspect: not available` and the report comes out "no data" with
verdict `N/A` — standard fallback clause (IMP-080), never invented numbers.

Post-hoc, read-only audit of the engine's response latency in
AI interaction. Reads the runtime's local SQLite and detects performance gaps
caused by context overload (context bloat) or other causes.

**Scope decision:** auditor skill only — **no** real-time
telemetry plugin exists (user decision) and the skill **never** writes
to the runtime database.

## Differentiation

| Skill | Scope | Timing |
|-------|-------|--------|
| `gm-perf-auditor` | Runtime latency (turn_ms, tok_in, context bloat) | When suspecting slowness/performance gap |
| `gm-metrics-collector` | Project metrics (coverage, issues, quality gate) | Post-retrospective |
| `gm-drift-detector` | Temporal degradation of artifact quality | Before deliveries |
| `gm-agent-health-monitor` | Conformance of agents/skills (front matter, permissions) | Workflow health check |
| golmet kit `progress` | Pipeline progress (RN coverage, phase) | Status meeting |

## Data source

**Engine v2 (default — IMP-104):**

- Runtime SQLite database (engine data directory) — v2 schema with
  the tables `session_v2` (id, directory, title, agent, model,
  tokens_input/output, time_created, time_updated) and `session_message`
  (session_id, type `user`/`assistant`, time_created, `data` JSON with
  `$.time.created`, `$.time.completed`, `$.tokens.input`,
  `$.tokens.output`, `$.agent`, `$.model`).
- **Read-only access** via `node:sqlite` (`DatabaseSync` with
  `{ readOnly: true }`) — official script
  `scripts/get-perf-metrics-v2.mjs`. Requires **Node ≥ 22.5**
  (`node --version`).
- The engine's embedded CLI was **removed in v2.0.26** (breaking
  change — evidence: `ERROR Unrecognized flag: --format`). Never use it
  on v2.

**Engine v1 (fallback — detect with `opencode --version` or equivalent):**

- Same database, v1 schema: table `message` (`session_id`, `time_created`,
  `data` with `$.role`, `$.time.created`, `$.time.completed`,
  `$.tokens.input`, `$.tokens.output`, `$.modelID`) + `session` (agent).
- Access via the v1 embedded CLI (`"<SELECT>" --format json`;
  external `sqlite3` is NOT installed — never use it), script
  `scripts/get-perf-metrics.ps1`.

**Schema detection:** the presence of the `session_v2` table indicates a v2 database;
`message` without `session_v2` indicates v1. The v2 script detects it via
`sqlite_master` and exits with code 2 pointing to the fallback.

**Facts verified on this machine:**

- TTFT unavailable in both schemas (`time.first` null on v1; v2 does not
  expose it) — do not use.
- `session.agent`/`session_v2.agent` is **mutable** in an active session — use
  the message's `data.agent` when present (the v2 script does this).
- A turn in progress has `time.completed` null (filter it out).
- `turn_ms` is wall-clock: it includes tools, subagents, human `question` and
  **machine suspension** (evidence: 12 h turns with tok_in 0).
- Optional secondary source: engine stats command with `--days N`
  (tokens/cost — qualitative report context only).

## Path resolution (IMP-049)

The PERF_REPORT is **workflow domain** telemetry (not product
documentation nor accumulation — never write to the active pack's
`accumulation/` nor to product repos):

- Fixed destination: `quality/PERF_REPORT_<yyyy-MM-dd-hh:mm>.md` in the
  engine config directory (next to `WORKFLOW_IMPROVEMENTS.md`)
- **Eval sandbox exception:** when the runner provides a module root, write to
  `<sandbox>/quality/` for deterministic verification.

## Reads (upstream)

- Runtime SQLite database (read-only — v2 via `node:sqlite`, v1 via CLI; `db-introspect` capability FULL-only)
- `gm-metrics-collector` — accumulation METRICS.md schema contract
- Active pack `accumulation/metrics/METRICS.md` (IMP-061/IMP-111;
  if it exists — append hand-off target)

## Generates (downstream)

- `quality/PERF_REPORT_<timestamp>.md` in the engine config (IMP-049)
- `## Runtime Performance` block intended for the
  active pack's `accumulation/metrics/METRICS.md` — **delivered via hand-off to
  `gm-metrics-collector`**
  (writing METRICS.md is the collector's job; see §Hand-off)

## Never edits

- The runtime database — **never** (no INSERT/UPDATE/DELETE; the v2 script opens the
  database with `readOnly: true`, v1 only does SELECT via the CLI)
- Engine logs
- `accumulation/metrics/METRICS.md` directly (the append is
  `gm-metrics-collector`'s responsibility)
- Module artifacts (REQUIREMENTS, DATA_MODEL, TRACEABILITY, etc.)
- Skills, agents and engine config

## Tools

- `shell` + `db-introspect` capability (FULL-only) — runs the collector via Node (v2):
  `node <skill>/scripts/get-perf-metrics-v2.mjs --days <N> --out-file <temp>/perf-metrics-v2.json`;
  v1 fallback: `powershell -File <skill>/scripts/get-perf-metrics.ps1 -Days <N>`
- `file` — `gm-metrics-collector` (contract), active pack `accumulation/metrics/METRICS.md`
- `write` — generate `quality/PERF_REPORT_<timestamp>.md`
- `skill` — invoke `gm-metrics-collector` for the hand-off
- `ask` — confirm the hand-off

## Error mode

`warn` — failures (database unavailable, script error) do not block the
pipeline: the skill reports the reason with an actionable message and exits
without generating an incomplete report. A window without data produces a report marked
"no data" with verdict `N/A`. Never interrupts the session. Script v2
exit 2 = v1 schema database → rerun with the `.ps1` fallback.

## Thresholds (defaults — adjustable at invocation)

| Metric | ⚠️ Warning | ❌ Critical |
|--------|-----------|------------|
| p95 turn_ms (window/day) | > 30,000 ms (30 s) | > 120,000 ms (120 s) |
| Session context bloat | final/initial tok_in ratio > 3× **AND** 2nd-half p95 > 2× 1st-half p95 | same + session p95 > 120 s |
| Session runaway context (IMP-042) | any turn with tok_in > 200,000 (`--runaway-tok-in`, adjustable) | same + tok_in > 500,000 in 2+ turns |
| Interaction latency p95 (user→1st response) | > 30,000 ms | > 120,000 ms |

**Percentiles:** nearest-rank — index = `ceiling(p/100 × N)` over the vector
sorted ascending (1-based). SQLite has no `percentile()`: the calculation is
always done in the script (v2 in JS, v1 in PS1 — deterministic, no native
aliases).

## Commit format

```
docs(quality): perf audit <timestamp> — p95 <X>s (<verdict>)
```

## Algorithm

### Step 1 — Report destination

Fixed: `quality/PERF_REPORT_<timestamp>.md` in the engine config (IMP-049 —
workflow domain; **no** module discovery and no question — runtime
telemetry is not a product artifact). In an eval sandbox, use
`<sandbox>/quality/`.

### Step 2 — Resolve the window

Parameter `--days` (default **7**). The cutoff (epoch ms = now − N days)
is computed inside the script (`Date.now() − days × 86400000`).

### Step 3 — Collect metrics (v2 helper script)

Run the collector — it opens the database read-only (`node:sqlite`), detects the
schema (v1 vs v2), deduplicates forks (IMP-062) and does all the calculations
(turn_ms, user→response interaction, percentiles, aggregations, bloat, roll-up):

```bash
node "<skill>/scripts/get-perf-metrics-v2.mjs" --days <N> --top-slow 10 --runaway-tok-in 200000 --out-file "<temp>/perf-metrics-v2.json"
```

Verifiable criteria:

- exit code 0 and `has_data = true` → proceed to Step 4.
- `has_data = false` → Edge case "empty window" ("no data" report
  with N/A verdict).
- exit code 2 → v1 schema database (`message` without `session_v2`): rerun
  with the `get-perf-metrics.ps1` fallback (engine v1).
- error opening the DB (exit ≠ 0) → exit with `warn` (database
  unavailable), no report.

JSON output contract: `generated_at`, `days`, `cutoff_ms`, `source`,
`has_data`, `summary` (turns, sessions, p50_ms, p95_ms, max_ms, verdict,
bloat_sessions, runaway_sessions, insufficient_sessions), `by_day[]`
(day, turns, p50_ms, p95_ms, max_ms, verdict), `by_agent[]` (agent, ...),
`by_model[]` (model, ...), `top_slow[]` (session, agent, model, day,
tok_in, turn_ms + `wall_clock`/`label` when > 10 min), `context_bloat[]`
(session, turns, tok_in_first, tok_in_last, ratio, p95_early_ms,
p95_late_ms, flag), `context_runaway[]` (session, agent, turns,
turns_over, max_tok_in, flag), `interaction` (samples_first,
p50_first_ms, p95_first_ms, samples_interaction, p50_interaction_ms,
p95_interaction_ms) and `rollup_099` (features, unmapped — IMP-099).

### Step 4 — Evaluate thresholds

1. Classify the global p95 and each day's p95 with the Thresholds table
   (`OK` / `WARNING` / `CRITICO`).
2. Mark the sessions in `context_bloat` and the worst agents/models as
   suspected performance gaps.
3. Cross-reference: `CRITICO` days + dominant agent → targeted recommendation.

### Step 5 — Generate the report

Assemble `quality/PERF_REPORT_<timestamp>.md` with the template below,
converting ms → s (1 decimal place) in the tables.

### Step 6 — Hand-off to gm-metrics-collector

Generate the block in the §Hand-off format and invoke `gm-metrics-collector`
via the `skill` capability asking for the append into the active pack's
`accumulation/metrics/METRICS.md`. If the collector cannot
be invoked, leave the block intact inside the PERF_REPORT and
instruct the user to invoke it later.

### Step 7 — Output summary

Present: report path, verdict, p50/p95/max, number of sessions with
context bloat and the hand-off state (attached / pending).

## Collection queries (v2 reference — executed by the script)

```sql
-- Schema detection (v1 vs v2)
SELECT name FROM sqlite_master
WHERE type = 'table' AND name IN ('session_v2', 'message');

-- Sessions (metadata; agent is mutable — fallback only)
SELECT id, directory, title, agent, model, tokens_input, tokens_output,
       time_created, time_updated
FROM session_v2;

-- Window messages (data is JSON — parsed in the script)
SELECT session_id, type, time_created, data
FROM session_message
WHERE type IN ('user', 'assistant')
  AND time_created >= :cutoff_ms   -- epoch ms = now − days × 86400000
ORDER BY session_id, time_created;
```

- `assistant` without `data.time.completed` is a turn in progress — filtered out.
- Fork dedupe by the `t_created|t_completed|type` signature (IMP-062).
- Turn agent = `data.agent` when present; else
  `session_v2.agent`.
- (The v1 reference SQL remains documented inside
  `get-perf-metrics.ps1` itself.)

## v2 helper script — scripts/get-perf-metrics-v2.mjs

- **Interface:** `node get-perf-metrics-v2.mjs [--days 7] [--top-slow 10]
  [--runaway-tok-in 200000] [--out-file <path>]` (out-file default:
  `<os.tmpdir()>/perf-metrics-v2.json` — `%TEMP%` with
  `os.tmpdir()` fallback).
- **Does:** `node:sqlite` `DatabaseSync { readOnly: true }` → schema
  detection → SELECT (only) → parse of the `data` JSON → IMP-062 dedupe →
  turn_ms per turn → user→response interaction → nearest-rank percentiles →
  aggregations per day/agent/model → slowest top-N → bloat/runaway →
  heuristic IMP-099 roll-up → JSON to `--out-file` (UTF-8 without BOM) +
  summary to stdout.
- **Invariants (mandatory):** absolute read-only (never open without
  `readOnly: true`; no write command in the script); nearest-rank
  percentiles; turns without `completed` filtered out; bloat only in sessions
  with ≥ 4 turns; unmapped sessions counted and never attributed
  (IMP-099); outlier > 10 min labeled wall-clock; UTF-8 output without
  BOM; no hardcoded machine paths (IMP-016); requires Node ≥ 22.5.
- **Formulas:**
  - `turn_ms = data.time.completed − data.time.created` (assistant;
    null/negative values discarded)
  - `first_response_ms = t_completed of the first completed assistant with
    t_completed ≥ user.t_created − user.t_created` (latency up to the
    **COMPLETION** of the 1st response — IMP-104; the turn-start marker, used
    by the emergency collector, has no analytical value)
  - `interaction_ms = t_completed of the last completed assistant before the
    next user − user.t_created`
  - tok_in ratio = `tok_in(last turn) / tok_in(first turn)` of the
    session (≥ 4 turns; first = 0 → N/A)
  - bloat flag = ratio > 3 **AND** `p95(2nd half) > 2 × p95(1st half)`
  - runaway (IMP-042) = any session turn with
    `tok_in > --runaway-tok-in` (default 200,000); `turns_over` = number of
    turns above the limit, `max_tok_in` = peak
  - verdict = p95 > 120,000 → `CRITICO`; > 30,000 → `WARNING`; else `OK`

## v1 fallback — scripts/get-perf-metrics.ps1

- Kept for those running **engine v1** (detect the version; or database with
  the `message` table and no `session_v2` — the v2 script warns with exit 2).
- **Interface:** `param([int]$Days = 7, [int]$TopSlow = 10,
  [int]$RunawayTokIn = 200000, [string]$OutFile = "")`
- **Does:** engine CLI (SELECT only) → same calculation pipeline →
  same JSON contract (without `rollup_099` — the roll-up is assembled by the skill).
- **Code discipline (mandatory):** PowerShell 5.1; only cmdlets with
  **full names** (`Get-Content`, `Sort-Object`, `Where-Object`,
  `ForEach-Object`, `Set-Content`) — **native aliases forbidden** (`ri`,
  `rd`, `gc`, `iex`, `select`, `sort`, `where`, `foreach`): an alias collision
  with destructive cmdlets deletes files. No `Invoke-Expression`.
  No hardcoded machine paths (portability — IMP-016).

## Aggregation per Feature/Primary (heuristic — IMP-099)

Roll-up of time (turn_ms) and tokens (tok_in/tok_out) per **feature**
(anchor RN), per **primary** and per **model tier**:

1. **Heuristic session ↔ module/feature join:** map each session to a
   module/feature by the session's working directory and/or title words
   (e.g. title contains `RN-012` or the module directory name).
   Sessions with more than one module in the history join the dominant feature
   (most turns).
2. **Roll-up:** sum and average of turn_ms and tokens of the mapped sessions,
   per feature, per primary and per model tier.
3. **Unmapped sessions:** EXCLUDED from the roll-up and counted in the
   `unmapped sessions: N` line — never attributed by guesswork.

**Invariant (IMP-099):** the join is heuristic and the metric is approximate —
state this explicitly in the section header of the report and in the
hand-off to `gm-metrics-collector`. No session is attributed to a
feature without directory/title evidence.

Section in the PERF_REPORT (when there are mapped sessions):

```markdown
## Roll-up per Feature/Primary (approximate — heuristic join, IMP-099)

| Feature/RN | Sessions | Turns | Σ turn_ms | Σ tokens | p95 (s) |
|------------|----------|-------|-----------|----------|---------|

> Unmapped sessions: N (excluded from the roll-up — counted, never attributed).
```

## Template — PERF_REPORT_<timestamp>.md

```yaml
---
project: WORKFLOW_RUNTIME
module: perf-report
audience: [governance, technical]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
window_days: <N>
---
```

```markdown
# Perf Report — Engine Runtime

> **Generated at:** DD/MM/YYYY HH:MM
> **Window:** last N days
> **Source:** runtime database (read-only) — N turns, M sessions
> **Verdict:** ✅ OK | ⚠️ WARNING (p95 > 30s) | ❌ CRITICAL (p95 > 120s)

---

## Executive Summary

| Metric | Value |
|--------|-------|
| Turns analyzed | N |
| Sessions | N |
| p50 turn_ms | X.X s |
| p95 turn_ms | X.X s |
| Max turn_ms | X.X s |
| Sessions with context bloat | N |
| Sessions with runaway context | N |
| p95 user→1st response | X.X s |
| Verdict | ✅/⚠️/❌ |

---

## Latency per Day

| Day | Turns | p50 (s) | p95 (s) | Max (s) | Verdict |
|-----|-------|---------|---------|---------|---------|

## Latency per Agent

| Agent | Turns | p50 (s) | p95 (s) | Max (s) | Verdict |
|-------|-------|---------|---------|---------|---------|

## Latency per Model

| Model | Turns | p50 (s) | p95 (s) | Max (s) | Verdict |
|-------|-------|---------|---------|---------|---------|

## Top-10 Slowest Turns

| # | Session | Agent | Model | Day | tok_in | turn_ms | turn (s) | Note |
|---|---------|-------|-------|-----|--------|---------|----------|------|

## Context Bloat (candidate sessions)

| Session | Turns | 1st tok_in | last tok_in | Ratio | 1st half p95 (s) | 2nd half p95 (s) | Flag |
|---------|-------|------------|-------------|-------|------------------|------------------|------|

### Runaway Context (absolute size — IMP-042)

Sessions with any turn whose `tok_in` exceeds `--runaway-tok-in`
(default 200,000). Unlike bloat (which measures *growth*), runaway
detects statically huge context (inherited/imported/committed since the
1st turn). Per-turn context should never exceed the tens of
k tokens range — above that, the session is probably carrying poisoned
context (import of an old session, accumulated huge tool output).

| Session | Agent | Turns | Turns > limit | Max tok_in |
|---------|-------|-------|---------------|------------|

## Interaction Latency (user → response)

| Metric | p50 (s) | p95 (s) | Samples |
|--------|---------|---------|---------|
| 1st response | | | |
| Turn completion | | | |

## Recommendations

| Priority | Finding | Suggested action |
|----------|---------|------------------|

## Methodology and Limitations

- Roll-up per feature/primary is a heuristic join — approximate metric; unmapped sessions excluded and counted (IMP-099).
- Nearest-rank percentiles; turns with `time.completed = null` (in
  progress) filtered out.
- TTFT is not measured in any schema (`time.first` null on v1; v2 does not
  expose it) — source limitation.
- "1st response" = latency up to the COMPLETION of the 1st response (IMP-104).
- Context bloat evaluated only in sessions with ≥ 4 completed turns.
- `session.agent`/`session_v2.agent` is mutable — the per-agent breakdown
  uses the message's `data.agent` when present; when comparing runs,
  compare global aggregates first.
- Read-only reading; no data is written to the runtime database.
```
