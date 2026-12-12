---
name: gm-project-retrospective
description: >-
   Post-project retrospective — captures learnings, patterns and metrics from each completed project (RETROSPECTIVE.md), with the Workflow Scorecard (IMP-048 — 14 segments, mandatory evidence). Invokes gm-pattern-extractor (patterns → T2) and gm-metrics-collector (metrics → T2). Accumulation in the active pack (IMP-061/112).
requires: [file, write, glob, grep, ask, skill]
degrades: [edit, shell, webfetch]
---


# gm-project-retrospective — Post-Project Retrospective (T2 driver)

Captures learnings from each project to feed the workflow's continuous
improvement cycle. Each retrospective becomes a document in
`<project-docs>/RETROSPECTIVE.md` that feeds the pattern library (T2)
and the metrics tracker. Invokes `gm-pattern-extractor` to extract patterns
automatically and `gm-metrics-collector` to accumulate metrics.

## Reads (upstream)

- Documented project state — learnings, decisions, generated artifacts
- `WORKFLOW_IMPROVEMENTS.md` — IMPs recorded during the project
- `DECISIONS.md` — ADRs made during the project
- `registry.yaml` — available skills
- The project repo's code (if accessible) — for metrics

## Generates (downstream)

- The project's `RETROSPECTIVE.md` — the retrospective document
- Invokes `gm-pattern-extractor` — extracts patterns automatically
- Invokes `gm-metrics-collector` — accumulates metrics
- Pattern and METRICS paths = active pack accumulation (T2:
  `packs/<active-pack>/accumulation/` — the AGENTS.md accumulation
  block — IMP-061/IMP-112); resolution done by the invoked skills

## Never edits

- Project source code
- Module spec artifacts
- `WORKFLOW_IMPROVEMENTS.md` (read-only here — IMPs are recorded
  by the improver, not by the retrospective)

## Tools

- `file`/`glob`/`grep` — inspect the project state
- `ask` — collect user feedback
- `write` — generate RETROSPECTIVE.md
- `skill` — invoke gm-pattern-extractor and gm-metrics-collector

## Error mode

`warn` — if the project folder does not exist, create the structure.
If the project has no recorded IMPs or ADRs, skip those sections
with a warning.

## Workflow

### Step 1 — Identify the project

Ask the user which project is being retro-reviewed.
The name must match the documented directory or the repo name.
If the project is new, create the structure:

```
<project-docs>/
└── RETROSPECTIVE.md
```

### Step 2 — Collect data automatically

Automatically read:
1. `WORKFLOW_IMPROVEMENTS.md` — filter IMPs from the project period
2. `DECISIONS.md` — filter ADRs from the project period
3. `registry.yaml` — count active skills
4. Existing eval reports

### Step 3 — Collect user feedback

Ask (one grouped call):

1. **What worked well?** (patterns, tools, processes)
2. **What didn't work?** (problems, bottlenecks, wrong decisions)
3. **New patterns discovered?** (reusable solutions)
4. **Missing skills?** (unmet needs)
5. **Subjective metrics?** (satisfaction, complexity, risk)

### Step 4 — Generate RETROSPECTIVE.md

Generate the document with the template below:

```markdown
# Retrospective — <Project Name>

**Date:** DD/MM/YYYY
**Project:** <name> (<repo>)
**Duration:** <estimate or "N/A">
**Skills used:** <list>

## What worked

- <pattern that worked>
- <tool that surprised>
- <process that flowed well>

## What didn't work

- <recurring problem>
- <decision that had to be reverted>
- <identified bottleneck>

## Extracted patterns

- <new pattern discovered> → see `patterns/<name>/PATTERN.md`
- <convention that emerged naturally>

## Project metrics

| Metric | Value |
|---------|-------|
| Skills used | N |
| Quality issues | N |
| Implemented RNs | N |
| Final quality gate | PASS/WARN/FAIL |
| IMPs recorded | N |
| ADRs made | N |

## Actions for the workflow

| Action | Type | Priority |
|------|------|------------|
| <improvement in skill X> | IMP | high |
| <new pattern> | pattern | medium |
| <checklist to adjust> | IMP | low |

## Workflow Scorecard (IMP-048)

Score 0-10 per segment, **only with period evidence** (no use = N/A,
never guess). Every score cites its evidence. Fixed taxonomy:

**Phases:** Intake · Requirements & client · Technical translation · Delivery/tasks ·
Development · Verification & quality · Support & post-production

**Cross-cutting:** Config governance · Meta-improvement · Observability &
efficiency (latency/context/cost) · Patterns & learning · Security ·
External integrations · Portability & onboarding

| Segment | Type | Score | Evidence |
|----------|------|:----:|-----------|
| <14 rows, one per segment> | phase/cross-cutting | 0-10 or N/A | <period fact or "no use"> |

**Rules:** overall score = average of the phases WITH evidence (cross-cutting listed
separately); trend vs previous milestone goes to the pack's METRICS.md
(`§Scorecard do Workflow` — PT section anchor in the pack's METRICS.md, kept verbatim; EN gloss: Workflow Scorecard — append-only via `gm-metrics-collector`).
```

(Dual-pattern notes: legacy RETROSPECTIVE.md files use the PT headings `## Ações para o workflow` and `## Padrões extraídos` — kept verbatim; consumers recognize both the EN forms above and the PT legacy forms.)

### Step 4b — Workflow Scorecard (IMP-048)

Fill the `## Workflow Scorecard` section of RETROSPECTIVE.md:
1. For each of the 14 segments, look for evidence in the period (generated
   artifacts, evals, metrics, incidents). No evidence → N/A.
2. Overall score = average of the PHASES with evidence; cross-cutting inform context.
3. Append the milestone row to the pack's METRICS.md `§Scorecard do Workflow` table (via hand-off to
   `gm-metrics-collector`, as the performance block — IMP-041).

### Step 5 — Extract patterns automatically

Invoke `gm-pattern-extractor` to:
1. Read the "Extracted patterns" section of the retrospective (legacy PT heading `## Padrões extraídos` also recognized)
2. Create/update `accumulation/patterns/<type>/<name>/PATTERN.md` for each pattern (T2 — active pack)
3. Update `accumulation/patterns/INDEX.md`

### Step 6 — Collect metrics

Invoke `gm-metrics-collector` to:
1. Extract metrics from the retrospective
2. Add a row to `accumulation/metrics/METRICS.md` (T2 — active pack)
3. Calculate trends vs previous projects
