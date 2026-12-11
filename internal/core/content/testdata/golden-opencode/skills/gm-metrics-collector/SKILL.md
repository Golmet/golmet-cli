---
name: gm-metrics-collector
description: >-
   Collects project metrics and accumulates them in the accumulation/metrics/ METRICS.md of the active pack (T2 — generic per organization): skills used, quality issues, coverage, duplication, quality gate, Outcome Metrics (IMP-099 — declared source/period, N/A never faked as zero). Hand-off from the gm-perf-auditor (the append belongs to the collector). Append incremental — never rewrites history.
requires: [file, write, glob, grep, ask]
degrades: [edit, shell, webfetch]
---


# gm-metrics-collector — Metrics Collector (T2 — pack accumulation)

Collects metrics from each project and accumulates them in the `accumulation/metrics/METRICS.md`
of the active pack of the organization (e.g.: `packs/<active-pack>/accumulation/metrics/`) to
track quality trends over time.

## Destination resolution (IMP-061/IMP-111 — T2, generic per organization)

All `accumulation/metrics/` referenced in this skill are relative to the
**`accumulation/` of the active pack of the organization** (e.g.: `packs/<active-pack>/accumulation/`
— resolved via the client-profile's `packs:`), signaled by the accumulation
block of the global AGENTS.md:

1. Block present (active pack configured) → destination =
   `packs/<active-pack>/accumulation/metrics/METRICS.md`.
2. Block absent → ask the user which is the active pack
   (installed at `packs/<id>/`) and suggest configuring the block. **Never** use
   the engine config's docs directory as destination — the config of the
   workflow is generic/portable, with no business content.
3. Eval sandbox exception: resolve the paths relative to the sandbox root
   (fixtures use relative `docs/`).

## Reads (upstream)

- Project retrospectives — project metrics
- Eval reports (EVAL_REPORT_*.md)
- `quality/PERF_REPORT_*.md` in the engine config — gm-perf-auditor's per-feature roll-up (IMP-099)
- `packs/<active-pack>/accumulation/metrics/METRICS.md` — previous history

## Generates (downstream)

- `packs/<active-pack>/accumulation/metrics/METRICS.md` — updated accumulated metrics

## Never edits

- Retrospectives (read-only)
- Eval reports (read-only)

## Tools

- `file`/`glob`/`grep` — read input data
- `write` — update METRICS.md
- `ask` — ask which project to collect (Step 1)

## Error mode

`warn` — an unavailable metric enters the table as `N/A`; it never blocks
collecting the others. Missing `accumulation/metrics/METRICS.md` → create it with the
Step 5 template. Updates are always append incremental — never
rewrite or remove existing rows/sections.

## Metrics collected

| Metric | Source | Format |
|---------|-------|---------|
| Skills used | Retrospective | N |
| Quality issues | Retrospective / quality-gate | N |
| Test coverage | Retrospective / report | N% |
| Code duplication | Retrospective / report | N% |
| Final quality gate | Retrospective | PASS/WARN/FAIL |
| IMPs recorded | WORKFLOW_IMPROVEMENTS.md | N |
| ADRs made | DECISIONS.md | N |
| Active skills | registry.yaml | N |

## Hand-off from gm-perf-auditor (contract)

The `gm-perf-auditor` produces `quality/PERF_REPORT_<timestamp>.md` with a ready-made
block of the `## Performance do Runtime` section and delegates writing to
`accumulation/metrics/METRICS.md` of the active pack to this skill (the append is
the collector's responsibility). When invoked for this hand-off:

1. If the `## Performance do Runtime` section does not exist in
   `accumulation/metrics/METRICS.md` → create it at the end of the file.
2. If it exists → add a new row to the table (growing history; never
   rewrite old rows).
3. Keep all other sections of the METRICS.md intact.
4. If the block does not come in the prompt, extract it from the most recent
   PERF_REPORT in the engine config's `quality/` — the perf-auditor keeps the
   block intact in the report when the collector could not be invoked at
   the time.

## Outcome metrics (IMP-099)

Outcome metrics accumulated in
`accumulation/metrics/METRICS.md` of the active pack, in its own
`## Outcome Metrics` section. Each metric declares **source** and **period**
— a metric without a declared source = not collected (entry `N/A (sem dados)`,
never faked zero):

| Metric | Source | Period |
|---------|-------|---------|
| PEND resolution rate | golmet kit `progress` Block E (REQUIREMENTS.md §11) | collection window |
| % of CRs by origin (rework = `requisito-mal-capturado` fraction) | golmet kit `progress` Block E (support/CHANGE_REQUESTS.md) | collection window |
| Average time/tokens per feature | gm-perf-auditor (per-feature roll-up — heuristic join, approximate metric) | PERF_REPORT window |
| Features pending post-delivery drift-check (>14 days) | golmet kit `progress` Block E (front matter `entregue_em`) | collection time |
| Feature success (declared Measurement Criteria) | the `**Critério de Medição:**` block in the features' tasks (gm-taskspec — IMP-017; `N/A` for internal features) | collection window |

Section template (append incremental — never rewrite rows):

```markdown
## Outcome Metrics

| Date | PEND resolution | CRs by origin (rmc/evo/bug/dec) | Req. rework | Avg time/feature | Avg tokens/feature | Pending drift-checks | Source/Period |
|------|-----------------|----------------------------------|-----------------|---------------------|-----------------------|-----------------------|----------------|
| DD/MM/YYYY | 27% | 2/3/0/1 | 33% | 12 min | 45000 | 1 | progress + PERF_REPORT <ts> / 30d |
```

Invariants (IMP-099):

- A row without declared source/period is not written — a metric without a
  source = `N/A (sem dados)`, never faked zero.
- A CR without the `Origin` field counts as N/A (sem dados) — never invent
  an origin.
- Time/tokens per feature are approximate (the perf-auditor's heuristic
  join) — declare the approximation in the section.

## Workflow

### Step 1 — Identify project

Ask which project is being collected (or detect it
automatically if invoked by `gm-project-retrospective`).

### Step 2 — Collect metrics

1. Read the project's RETROSPECTIVE.md (if it exists)
2. Read the project's eval reports
3. Count the period's IMPs and ADRs
4. If invoked with the `gm-perf-auditor` hand-off, process the
   `## Performance do Runtime` block per the Hand-off section
5. Read the Measurement Criteria declared in the project's features
   (glob `analysis/RN-*/RN-* — Analise-Tecnica.md` + delivery tasks —
   IMP-017) and record them as the declared source of the Outcome Metrics
   (`N/A` when the feature marks an internal feature — never invent a metric)

### Step 3 — Add to history

Read `accumulation/metrics/METRICS.md` of the active pack (if it exists) and add a new row to the table.
If it does not exist, create it with the template below.

### Step 4 — Calculate trends

Compare with the previous project (if any):
- Coverage delta
- Issues delta
- Quality gate delta

### Step 5 — Generate/update METRICS.md

```markdown
# Accumulated Metrics — <active-pack> (accumulation/metrics)

> Updated automatically by `gm-metrics-collector`.
> Last update: DD/MM/YYYY

## By Project

| Project | Date | Skills | Issues | Coverage | Dupl. | Quality Gate | IMPs |
|---------|------|--------|--------|-----------|-------|--------------|------|
| SiblingApp | 2026-08 | 12 | 5 | 82% | 2.1% | PASS | 3 |
| MyApp | 2026-09 | 15 | 3 | 85% | 1.8% | PASS | 2 |

## Trends

| Metric | Current | Previous | Delta | Trend |
|---------|-------|----------|-------|-------|
| Average coverage | 85% | 82% | ↑ 3% | 📈 |
| Issues/project | 3 | 5 | ↓ 2 | 📈 |
| Duplication | 1.8% | 2.1% | ↓ 0.3% | 📈 |
| Active skills | 46 | 44 | ↑ 2 | 📈 |
| IMPs/month | 4 | 3 | ↑ 1 | 📈 |

## Overall Summary

| Metric | Value |
|---------|-------|
| Total projects | N |
| Average coverage | N% |
| Total issues | N |
| Most used skills | <top 5 list> |
| Patterns extracted | N |
```
