---
name: gm-knowledge-auditor
description: >-
   Audit of the knowledge metrics PAIR (P-09) — hit rate + knowledge tokens per task — in DEGRADED MODE: denominators are PROXY (glob heuristic), mandatory declaration in every report. Metrics global, per store (T1/T2/T3) and per model (P-11); incremental merge in the pack's METRICS.md (T2). Capability db-introspect FULL-only (declared N/A fallback). T1 foundation: knowledge-management v1.5.0.
requires: [file, glob, shell, ask, skill]
degrades: [edit, write, webfetch]
---

# gm-knowledge-auditor — Knowledge Metric Pair Auditor (P-09, degraded mode)

**`db-introspect` capability (FULL-only):** reading the runtime's SQLite
database requires the `db-introspect` capability — engines without it (or
without a shell with access to the database file) load the methodology, but
collection reports `db-introspect: not available` and the metrics become
`N/A (no data)` — standard fallback clause (IMP-080), never invented
numbers.

Measures the **metric pair** of knowledge-base principle P-09
(`packs/<active-pack>/domains/knowledge-management/KNOWLEDGE.md` v1.5.0 — Reads upstream): **(1)
hit rate** — the fraction of tasks that actually loaded relevant
knowledge — and **(2) knowledge tokens per task** — what it costs to
hit. Cheap instrumentation PRECEDES infrastructure decisions (D8 of the
v5 plan).

**DEGRADED MODE — primary path (D12):** denominators are **PROXY**
(glob heuristics), not calibrated measurement. This declaration is
mandatory in this skill and in **every generated report**. Jev calibration
(`Noul`/relevance classifiers — D15) is a FUTURE variant of Phase 5,
conditioned on a baseline of ≥ 2 cycles (D17). What the open core uses
must not rot — hence the golden eval is mandatory.

**Scope decision:** read-only auditor skill over the database — **never**
writes to the runtime database. Unlike `gm-perf-auditor` (which delegates
the append to `gm-metrics-collector`), this skill **writes directly** the
merge into the pack's METRICS.md (contract of the v5 plan, §6), with
merge incremental discipline.

## Differentiation

| Skill | Scope | When |
|-------|--------|---------|
| `gm-knowledge-auditor` | P-09 PAIR: hit rate + knowledge tokens per task (glob proxy) | Monthly metrics cycle (§5 Governance of the v5 plan) or "does knowledge routing work?" |
| `gm-perf-auditor` | Runtime latency (turn_ms, bloat, p50/p95) | Suspected slowness/performance gap |
| `gm-metrics-collector` | Project metrics (coverage, issues, quality gate) | Post-retrospective |
| `gm-drift-detector` | Temporal degradation of module artifacts | Before deliveries |
| `gm-agent-health-monitor` | Config agents/skills compliance | Workflow health check |

## Data source

The runtime's local SQLite database (`opencode.db` in the engine's data
directory) — reading **exclusively read-only** via `node:sqlite`
(`DatabaseSync` with `{ readOnly: true }`; requires **Node ≥ 22.5**).
Precedent and access pattern: `gm-perf-auditor`
(scripts/get-perf-metrics-v2.mjs). The engine's embedded CLI was removed
in v2.0.26 — never use it.

**Schema discovered in this installation (2026-10-21):**

- `session_v2` (id, directory, title, agent, `model` TEXT-JSON
  `{"id","providerID","variant"}`, tokens_*, time_created, time_updated, …).
- `session_message` (id, session_id, type, seq, time_created, time_updated,
  `data` JSON). Types: `assistant`, `user`, `idle`, `system`, `synthetic`,
  `agent-switched`, `model-switched`, `compaction`.
- **Tool calls have NO table of their own**: they live as blocks
  `data.content[].type='tool'` of `assistant` messages (new schema —
  no `parts`), each block with `{id, name, executed, state:{status:
  'running'|'completed'|'error', input:{...}}}`:
  - `read` → `state.input.path`
  - `grep` → `state.input.path` (optional) + `pattern`
  - `glob` → `state.input.path` (optional) + `pattern`
- The assistant's `data.model` = `{id, providerID, variant}` object (the same
  JSON serialized as string in `session_v2.model`).

If the schema does not expose tool calls/paths (a different future version),
degrade to the closest available proxy and **document the limitation** —
never invent numbers.

## Degraded heuristic (PROXY declared everywhere)

| Concept | Proxy (glob) | Declared limitation |
|----------|--------------|------------------|
| Session that **needed** knowledge | ≥ 1 read tool call (read/grep/glob, status `completed`) with path in an engineering T4 artifact: a `specs/`, `analysis/`, `delivery/` segment or a `REQUIREMENTS.md` file (any module under the projects directory) | Real knowledge need is not observable — it is activity inference |
| Knowledge **hit** | read tool call with path in `knowledge/**` (T1), `patterns/INDEX.md` or `**/PATTERN.md` (T2), `profile/**` (T3 config) or `packs/**/rules/**` (T3 pack) | Prose triggering of the `knowledge-routing` block is NOT observable in the db; `profile/*.yaml` and `skill` tool invocations do not count |
| **Knowledge tokens per task** | approximate sum (bytes/4, ASCII) of the knowledge files READ (tool `read`) per session ÷ sessions that needed | Size on disk TODAY (not at read time); a partial read (offset/limit) counts as the whole file; 1st read per session+file |

Counting rules:

- Only tool calls with `state.status='completed'` (running/error excluded —
  counted as `blocks_skipped_status`).
- Fork dedupe by the `t_created|block_id` signature (analogous to IMP-062).
- grep/glob without `path` → `unclassified_paths` counter (never classify
  by guessing).
- Global hit rate = sessions that needed **AND** had a hit ÷ sessions that
  needed (keeps the rate within [0,100%] — hits outside the needing context
  are counted separately as `sessions_hit_outside`, a sign of routing with
  no observable demand).
- Rare store overlap (path matches 2 globs) resolves by priority
  T1 > T2 > T3.
- Model per session: `session_v2.model` normalized to the `id`
  (`{"id","providerID"}` → `id`); null → `unknown`. Multi-model
  sessions are a declared limitation (the engine rewrites the session's
  model — see gm-perf-auditor §Edge Cases).

## Reads (upstream)

- The runtime's SQLite database (read-only — via `node:sqlite`; `db-introspect` capability FULL-only)
- `packs/<active-pack>/domains/knowledge-management/KNOWLEDGE.md` — **domain foundation base
  (T1)** (v1.5.0): P-09 (metric pair), P-10 (granularity), P-11
  (hit rate per model), AP-11 (dead library), AP-13 (optimistic trigger)
  — canonical source of interpretation criteria
- `packs/<active-pack>/accumulation/nuances/plano-arquitetura-conhecimento.md`
  — v5 plan (D8/D12/D15/D17/D18, §6 spec of this skill)
- `packs/<active-pack>/accumulation/metrics/METRICS.md` — merge incremental target
- `gm-perf-auditor` — precedent of the db access pattern

## Generates (downstream)

- `packs/<active-pack>/accumulation/metrics/KNOWLEDGE_AUDIT_<yyyy-MM-dd-HHmm>.md`
  — full report (PROXY declaration, counters, global/per-store/per-model
  hit rate, tokens/task, methodology)
- Accumulated row in the `## Knowledge Hit Rate` section of
  `packs/<active-pack>/accumulation/metrics/METRICS.md` — **merge incremental**:
  creates the section (header + table) if it does not exist; otherwise inserts
  the row after the table's last one; **never** rewrites/deletes history
- `scripts/get-knowledge-metrics-v2.mjs` — collector (aggregated JSON +
  report + merge; interface below)

## Never edits

- The runtime database — **never** (no INSERT/UPDATE/DELETE/DDL; the collector
  opens with `readOnly: true`)
- `knowledge/**` (T1 bases — including the pack's nuances)
- Module artifacts (REQUIREMENTS, DATA_MODEL, TRACEABILITY, etc.)
- Skills, agents and engine config
- Pre-existing METRICS.md sections (the merge only inserts a row/creates a
  new section)

## Available tools

- `shell` + `db-introspect` capability (FULL-only) — runs the collector:
  `node <skill>/scripts/get-knowledge-metrics-v2.mjs --days <N>`
  (defaults write the report + merge into the active pack resolved from the
  AGENTS.md `pack_ativo`)
- `file` — foundation KNOWLEDGE.md, v5 plan, pack METRICS.md
- `ask` — confirm non-default parameters (window, alternative db)
- `skill` — invoke the golmet kit (`progress`)/`gm-perf-auditor` when the
  operator wants to cross with other telemetries (optional)

## Error mode

`warn` — a missing, unreadable database or an incompatible schema **does
not block**: the collector emits the error code (`DB_MISSING`, `DB_UNOPENABLE`,
`SCHEMA_V1`, `SCHEMA_UNKNOWN`), generates a report with the error **declared**,
counters **explicitly zeroed** and metrics **N/A** ("no data") — never
invented numbers — and **does not merge** into METRICS.md. A window without
data (0 observable sessions) follows the same path. Exit 0 in all these
cases; exit 1 only for incorrect script usage. Never interrupts the session.

## Commit format

```
docs(metrics): knowledge audit <yyyy-MM-dd HH:mm> — hit rate <X>% (<verdict>)
```

## Algorithm

### Step 1 — Confirm parameters

Window (`--days`, default **7** — like perf-auditor), database (default:
SQLite of the engine's data directory). Defaults write into the active pack
resolved from the AGENTS.md `pack_ativo`. Ask only if the operator requested
something non-default.

### Step 2 — Run the collector

```bash
node "<skill>/scripts/get-knowledge-metrics-v2.mjs" --days 7
```

Verifiable criteria: stdout carries the line
`sessions=<N> needed=<N> hit=<N> rate=<X>% tokens/task=<X>` and the
report/merge paths. `WARNING (warn…)` + "no data" = Edge case
(database/schema) — the error report was already generated; present it and
stop.

### Step 3 — Interpret against the foundation (P-09/P-11/AP-11/AP-13)

- Low hit rate with an existing store → suspect a **dead library**
  (AP-11) or an **optimistic trigger** for the model in use (AP-13/P-11) —
  compare the rate PER MODEL before concluding.
- High `sessions_hit_outside` → routing firing with no observable T4
  demand (review triggers).
- Rising tokens/task with a stable hit rate → granularity (AP-12/P-10)
  — candidate for a base split (Phase 4 of the v5 plan, conditioned on
  the baseline).
- **Never decide infrastructure with fewer than 2 measured cycles (D17).**

### Step 4 — Present the result

Report path, accumulated row in METRICS.md, global and per-model
hit rate, tokens/task, and the mandatory reminder: **denominators are
PROXY** (degraded mode; Jev calibration = Phase 5, conditioned on baseline
D17).

## Helper script — scripts/get-knowledge-metrics-v2.mjs

- **Interface:** `node get-knowledge-metrics-v2.mjs [--days 7] [--db <path>]
  [--out-file <path>] [--report-file <path>|none] [--metrics-file <path>|none]`
  (defaults: db from the homedir; JSON at `<tmp>/knowledge-metrics-v2.json`;
  report `KNOWLEDGE_AUDIT_<ts>.md` + merge into the active pack's METRICS.md).
- **Does:** opens the database read-only → schema detection → SELECT (only)
  the assistant messages of the window → extracts `completed` tool blocks
  read/grep/glob → dedupe forks → classifies paths by the PROXY globs →
  aggregates (global, per store, per model, per day) → estimates tokens
  (stat bytes/4) → writes JSON + report + merge into METRICS.md (only with
  data).
- **Invariants (mandatory):** absolutely read-only; never invent numbers
  (error ⇒ zeroed counters + N/A); no `%` in a report without data;
  no merge without data; dedupe `t_created|block_id`; only status
  `completed`; no hardcoded machine paths (IMP-016); UTF-8 without BOM;
  requires Node ≥ 22.5.

## Template — KNOWLEDGE_AUDIT_<timestamp>.md

```markdown
# Knowledge Audit — Hit Rate + Knowledge Tokens (DEGRADED MODE)

> **Generated at:** DD/MM/YYYY
> **Window: last N days**
> **Source:** runtime database (read-only)
> **Mode:** DEGRADED — denominators are PROXY (glob heuristics)

## PROXY declaration (mandatory)
<the 4 declarations — glob heuristics, prose routing limitation, bytes/4, Phase 5>

## Raw counters
| Counter | Value |  (observable/needed/with-hit sessions, hits, T4 reads, unclassified, skipped status, unstatable)

## Global Hit Rate
| Global hit rate | X.X% (hits/needers) |
| Knowledge tokens per task (average) | X.X |
| Knowledge tokens (window total) | X.X |

## Hit Rate per Store
| Store | Location | Hits | Sessions with hit |  (T1 knowledge/** · T2 patterns/INDEX.md + **/PATTERN.md · T3 rules/**.md)

## Hit Rate per Model (P-11)
| Model | Sessions that needed | Sessions with hit | Hit rate | Tokens | Tokens/task |

## Knowledge Tokens per Task (P-09)

## Window per Day

## Methodology and Limitations
```

## Accumulated row in METRICS.md (merge contract)

Section `## Knowledge Hit Rate` (created if absent, at the end of the file,
with the source note and the header below); if present, a new row after the
table's last one — **growing history, never rewritten**:

```markdown
| Date | Window (days) | Sessions that needed | Sessions with hit | Global hit rate | Hits outside context | Knowledge tokens/task | Models |
|------|---------------|------------------------|-----------------|-----------------|-----------------------|----------------------------|---------|
| DD/MM/YYYY | N | N | N | X.X% | N | X.X | N |
```

Keep every other METRICS.md section intact. A "no data" report **never**
merges.

## Baseline cycle (v5 plan — Phase 3)

1. **Cycle 1:** run the skill with the period's window (e.g. `--days 7`);
   note the METRICS.md row.
2. **Cycle 2:** after ~1 week of normal workflow use, run it again.
3. With 2 accumulated rows, the **baseline of the metric pair** is
   published — it is what decides (D17) whether Phases 4 (base split) and
   5 (point-by-point Jev calibration) have a gap that justifies activation.
