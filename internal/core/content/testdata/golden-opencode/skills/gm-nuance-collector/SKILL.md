---
name: gm-nuance-collector
description: >-
   Nuance collector (T2 — pack accumulation) — records specific discoveries and observations DURING the work ("we found that X fails when Y", "it behaved differently with Z") on the spot, with context, in packs/<active-pack>/accumulation/nuances/<theme>-nuances.md — one file per THEME; each nuance = light section with context (project/what was being done), observation, application/practice and data_observacao; a new theme creates the file. Append incremental — never deletes the theme's history. Explicit route difference: PATTERN is reusable with compilable implementation, heavy format, born in the retrospective (gm-pattern-extractor); NUANCE is a specific observation, light format, immediate. A nuance that evolves into a pattern → suggests promoting it via gm-pattern-extractor. Reminds about golmet pack publish (manual push by design). Writing restricted to the active pack's nuances/**; error mode continue. Use when the operator wants to record a discovery or observation with context on the spot.
requires: [file, write, edit, glob, grep, ask]
degrades: [shell, webfetch]
---


# gm-nuance-collector — Nuance Collector (T2 — pack accumulation)

Records specific discoveries and observations **DURING the work** — on
the spot, with context — in the `accumulation/nuances/` of the active pack of the
organization. It is the pattern library's light and immediate counterpart: the
nuance is born from day-to-day work; the pattern is born from the retrospective.

## Trigger

- "We discovered that X fails when Y" — a pitfall found during execution
- "It behaved differently with Z" — unexpected tool/process behavior
- Any observation with context worth recording **now** (does not wait
  for the project's retrospective)

## Route difference (avoid conflict with the pattern library)

| | PATTERN (gm-pattern-extractor) | NUANCE (this skill) |
|---|---|---|
| What it is | Reusable solution with compilable implementation | Specific observation with context |
| Format | Heavy (full template, type, maturity, evidence) | Light (short section per nuance) |
| When it is born | Retrospective of a completed project | Immediate, during the work |
| Store | `accumulation/patterns/<type>/<slug>/` | `accumulation/nuances/<theme>-nuances.md` |

A nuance that evolves into a reusable solution → **suggest promoting** it via
`gm-pattern-extractor` (the nuance stays in the history; the pattern references
the origin).

## Destination resolution (IMP-061/IMP-111 — T2, generic per organization)

All `accumulation/nuances/` referenced in this skill are relative to the
**`accumulation/` of the active pack of the organization** (e.g.:
`packs/<active-pack>/accumulation/` — resolved via the `packs:` of the
client-profile), signaled by the accumulation block of the global AGENTS.md:

1. Block present (active pack configured) → destination =
   `packs/<active-pack>/accumulation/nuances/<theme>-nuances.md`.
2. Block absent → ask the user which is the active pack (installed at
   `packs/<id>/`) and suggest configuring the block. **Never** use the
   engine config's docs directory as destination — the workflow config is
   generic/portable, with no business content.
3. Eval sandbox exception: resolve the paths relative to the sandbox root.

## Reads (upstream)

- The observation/discovery + request context (project, what was
  being done, evidence when available)
- `packs/<active-pack>/accumulation/nuances/` — existing themes (e.g.:
  `knowledge-management-nuances.md`, `reverse-engineering-nuances.md`) to
  decide between append to an existing theme vs new file
- The global AGENTS.md's `<!-- gm-pack-accumulation -->` block — active pack

## Generates (downstream)

- Append to `packs/<active-pack>/accumulation/nuances/<theme>-nuances.md` —
  **one file per THEME**; each nuance is a new section at the end (append
  incremental — never rewrites or removes the theme's history)
- New theme = creates the `<theme>-nuances.md` file (theme in kebab-case)
- Reminder to the operator: publish via `golmet pack publish` (the accumulation is
  working-copy data of the state pack — it only goes up to the org on publish)

## Never edits

- The theme's history — append incremental: never rewrites, moves or removes
  existing nuances (never delete)
- Retrospectives, source code, module artifacts (read-only)
- Other pack folders (`domains/`, `accumulation/patterns/`,
  `accumulation/metrics/`, `rules/`) — they have their own canonical writers
- Engine config (the business destination is the pack, never the config)

## Tools

- `file`/`glob` — read the existing theme and the nuances folder (allow)
- `write`/`edit` — restricted to `packs/<active-pack>/accumulation/nuances/**`
  (allow — it is working-copy data of the pack; the only write destination)
- `ask` — existing vs new theme when ambiguous; active pack not configured

## Workflow

### Step 1 — Resolve destination (active pack + theme)

Accumulation block present? Active pack configured? Glob
`accumulation/nuances/*-nuances.md` and decide:

- **Existing theme fits** (the observation's domain is the file's) →
  append to it.
- **New theme** → create `<theme>-nuances.md` with the template header.
- Ambiguous between two themes → `ask` (never invent a theme with a name close to
  an existing one — duplicated themes fragment the history).

### Step 2 — Draft the nuance (light format)

```markdown
## <short slug of the observation> (<date YYYY-MM-DD>)

- **Context:** <project + what was being done — 1-2 lines>
- **Observation:** <what was discovered/observed — the fact with teeth>
- **Application/practice:** <what to do differently next time — actionable>
- **data_observacao:** <YYYY-MM-DD>
```

Format rules:

- One section per nuance — the specific observation is the content, do not generalize
  (generalization with implementation is the path to the pattern library)
- `data_observacao` mandatory (per-item staleness, same spirit as MP-03)
- Citable evidence? (file/commit/error) → include it in the context
- Always append at the END of the file — growing history

### Step 3 — Check promotion to pattern

Does the observation generalize (solves a recurring scenario, has a reusable
implementation)? → **suggest** to the operator promoting it via `gm-pattern-extractor`
(the new pattern references the origin nuance; the nuance remains).

### Step 4 — Publish

Remind the operator: `golmet pack publish` — the accumulation lives in the
working copy of the state pack and only reaches the org on publish (manual
push by design; the skill does NOT publish).

### Step 5 — Report

```text
═══ gm-nuance-collector ═══
theme: <destination file>
action: append | new file
nuances in the theme: N (before → after)
promotion to pattern: suggested | not applicable
publish: reminder issued
```

## Error mode

`continue` — a failure to record does not block current work: report it and
move on (the observation stays with the operator to record later).

- **Active pack not configured**: ask; no answer → return the
  drafted nuance to the operator with the suggested relative destination
  (`packs/<id>/accumulation/nuances/<theme>-nuances.md`) — nothing written.
- **Theme file unreadable/corrupted**: do NOT rewrite — report it and
  return the nuance ready for manual append.
- **Write failure** (permission): report the path and the ready nuance;
  continue mode.

## Edge Cases

- **Observation contradicting an existing theme nuance** → append the new one
  ANYWAY (history is append-only) and note in the section
  "supersedes the nuance from <date>" — formal invalidation by contradiction
  (P-05/MP-13) belongs to the pattern library; in nuances, the chronological
  record with cross-reference suffices.
- **Same observation in two themes** → choose the dominant theme and cite the
  other in the context — never duplicate the whole section.
- **Sensitive nuance (credential/secret)** → NEVER record the value;
  record the behavior ("the environment X token expires in 1h") without the
  secret.
- **Nuance storm in the same theme** (3+ on the same day) → signal to the
  operator that the theme deserves a T1 foundation (`gm-domain-research`) or a
  pattern (`gm-pattern-extractor`) — the volume is the symptom.
