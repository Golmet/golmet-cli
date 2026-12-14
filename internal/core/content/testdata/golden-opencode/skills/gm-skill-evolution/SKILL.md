---
name: gm-skill-evolution
description: >-
   Evolves workflow skills based on learnings accumulated from multiple projects: analyzes retrospectives, identifies recurring patterns (3+ occurrences), proposes changes, validates with a regression eval (golmet kit skill-eval) before applying and records IMPs. Includes periodic Jev calibration review.
requires: [file, edit, glob, grep, ask, skill]
degrades: [webfetch]
---


# gm-skill-evolution — Skill Evolution by Experience

Evolves workflow skills based on learnings accumulated across
multiple projects. Identifies recurring patterns in retrospectives
and applies validated improvements.

## Reads (upstream)

- Retrospectives of completed projects (`RETROSPECTIVE.md` of each project) — improvement actions
- `packs/<active-pack>/accumulation/patterns/INDEX.md` — accumulated
  patterns (the AGENTS.md accumulation block)
- `packs/<active-pack>/accumulation/metrics/METRICS.md` — quality
  trends (destination of `gm-metrics-collector`)
- Existing skills (read-only) — to propose changes

## Generates (downstream)

- Edited skills (with changes applied)
- `WORKFLOW_IMPROVEMENTS.md` — IMPs recorded for each change
- Evolution report

## Never edits

- Retrospectives (read-only)
- `DECISIONS.md` (ONLY if the change requires a new ADR)
- Project source code

## Tools

- `file`/`glob`/`grep` — analyze retrospectives and skills
- `edit` — apply changes to skills
- `skill` — run the regression eval (absorbed by the golmet kit `skill-eval`)
- `ask` — confirm changes with the user

## Error mode

`interactive` — all changes require user confirmation
before being applied. Never apply changes automatically.

## Workflow

### Step 1 — Aggregate improvement actions

Read all the retrospectives (`RETROSPECTIVE.md` of each documented
project) and extract the "Actions for the workflow" section from each.
(Legacy retrospectives use the PT heading `## Ações para o workflow` — kept verbatim, recognize both.)

### Step 2 — Identify recurring patterns

Group the actions by type:
- **Skills to improve** — the same skill mentioned in 2+ retrospectives
- **New patterns** — patterns that emerged in 2+ projects
- **Checklists to adjust** — checks that were missing
- **New skills needed** — unmet functionalities

### Step 3 — Prioritize

| Occurrences | Priority | Action |
|-------------|------------|------|
| 1 | low | Record, observe |
| 2 | medium | Prioritize for the next improvement |
| 3+ | high | Apply immediately |

### Step 4 — Propose changes

For each priority action, propose a specific change:

```
══ Skill Evolution ═══

Detected pattern: <description>
Occurrences: N projects (<list>)
Affected skill: gm-<skill>
Proposed change: <what to change>
Impact: <low|medium|high>

Apply this change? [yes/no/later]
```

### Step 5 — Apply (with validation)

If the user approves:

1. **Read the current skill** — understand the context
2. **Apply the change** — via `edit`
3. **Run the evals** — the skill's regression eval (absorbed by the golmet kit
   `skill-eval`) to validate that the change did not break existing fixtures
4. **If FAIL:** revert and report
5. **If PASS/WARN:** keep the change

### Step 6 — Record the IMP

For each applied change, record in `WORKFLOW_IMPROVEMENTS.md`:

```markdown
## IMP-XXX — <short title>

- **Date:** DD/MM/YYYY
- **Target:** `gm-<skill>`
- **Problem:** <what was missing in the skill>
- **Root cause:** <category>
- **Fix:** <what was changed>
- **Motivating projects:** <list>
- **Files:** <edited paths>
- **Status:** applied
```

(Legacy IMP entries in WORKFLOW_IMPROVEMENTS.md use the PT field labels `**Data:**`, `**Alvo:**`, `**Problema:**`, `**Causa raiz:**`, `**Correção:**`, `**Projetos que motivaram:**`, `**Arquivos:**`, `**Status:**` — kept verbatim for reading the existing ledger; new entries use the EN labels above.)

### Step 7 — Report

```text
══ gm-skill-evolution — report ═══

projects analyzed: N
recurring patterns: N
skills evolved: N
IMPs recorded: N
evaluated (3+ occurrences): N
```


### Jev calibration review (periodic)

Each evolution cycle (or on demand: "review Jev calibration"):

1. Read `evals/jev-calibration.md` (append-only).
2. Compute the **agreement rate** = Y / total (`N→Y` entries count
   as Y when the correction was cause-worthy — the judgment pointed at a real
   problem).
3. Compute the **trend** of over/under-confidence per p band
   (mean p of the Y vs mean p of the N).
4. Include the result in the evolution report:

   ```text
   Jev calibration: N judgments, agreement 0.XX (p range: ...)
   Trend: calibrated | over-confidence | under-confidence
   ```

5. **If agreement < 0.7:** recommend re-evaluating the prompts/criteria that
   use Jev (how the skills consume the verdict), NEVER tuning the model.

## Decision Logic

### When to EVOLVE a skill

- 3+ projects reported the same problem
- 3+ projects requested the same functionality
- Metrics show a downward trend in the same area
- The pattern library documents a pattern the skill does not cover

### When NOT to evolve

- Only 1 project reported (may be an isolated case)
- The change contradicts an existing ADR decision
- The change would break compatibility with previous projects
- The change is too specific to one project (not reusable)

### When to create a NEW skill

- No existing skill meets the need
- The need is cross-cutting (not specific to one stack)
- 3+ projects reported the same gap

## Edge Cases

- **Change contradicting an ADR:** do not apply — record it as
  a "new ADR proposal" and forward for decision
- **Change breaking evals:** do not apply — report which eval
  broke and suggest an adjustment
- **Multiple changes in the same skill:** apply once,
  grouping all the changes
- **Very old project:** discard retrospectives older than 1 year
- **No retrospectives available:** report
  `needs-retrospective.` — run `gm-project-retrospective` first

## Commit format

```
feat(quality): evolve <skill-name> — based on N projects of experience
```
