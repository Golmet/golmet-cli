---
name: gm-knowledge-route
description: >-
   Workflow knowledge router — decides the DESTINATION of an artifact to be saved when there is no deterministic trigger ("save this here", "where do I record X?", "is this a rule or a lesson?"). The knowledge-routing table (T1-T5) of AGENTS.md is the contract; 4 fit questions IN ORDER: engine component (does not route — gm-skill-creator/gm-subagent-creator), behavioral rule (packs/<id>/rules/<topic>.md — one rule per file with its own trigger; guides edit in the working copy + golmet pack publish, never writes), perennial domain foundation (delegates to gm-domain-research) or completed-project lesson (delegates to gm-pattern-extractor/gm-metrics-collector). Tie-break calibrated via gm_jev_classify; without the tool, manual judgment by order with declared uncertainty. Auditable output: destination + canonical writer + format + why (1 line). The skill does NOT write content — it routes and delegates. Error mode continue. Out of scope: deterministic triggers (gm-workflow-builder, gm-project-retrospective) — destination resolved by the process. Use when the operator or an agent wants to save something without an obvious destination.
requires: [file, glob, grep, ask, skill]
degrades: [edit, write, webfetch]
---


# gm-knowledge-route — Knowledge Router (T1-T5)

Decides the **DESTINATION** of an artifact/state someone wants to save when there
is no deterministic trigger — the generic case ("save this here", "where do I record
X?", "is this a rule or a lesson?"). The **knowledge-routing** table of the
global AGENTS.md (block `<!-- knowledge-routing -->`) is the **contract**: this
skill is the structured judgment that applies it, with auditable output. The skill
**routes and delegates — never writes content**.

## Boundary — out of scope (destination already resolved by the process)

- `gm-workflow-builder` founding a domain base (T1) — `gm-domain-research`
  is a mandatory trigger of its process.
- `gm-project-retrospective` extracting pattern/metric (T2) — direct hand-off
  to `gm-pattern-extractor`/`gm-metrics-collector`.
- New engine component (workflow skill/agent) — the `gm-workflow-builder`'s own
  path (question 1 below only CONFIRMS and returns it).

Detected one of these triggers in the request → return it to the process, do not route.

## Reads (upstream)

- `<!-- knowledge-routing -->` block of the global AGENTS.md — T1-T5 table (the
  contract) and the new-knowledge routing
- `<!-- gm-pack-accumulation -->` block of the global AGENTS.md — active pack
  (`packs/<active-pack>/`) to resolve the relative destinations
- `packs/<active-pack>/domains/INDEX.md` and
  `packs/<active-pack>/accumulation/patterns/INDEX.md` — does the destination
  already exist? (routing becomes an UPDATE — merge incremental)
- The text/state to save + context of the request (who asked, at which phase)

## Generates (downstream)

- Nothing on disk — the routing verdict (destination + canonical writer +
  expected format + why) in the output format below
- Delegation happens in the executor (caller or `gm-knowledge-router`),
  not in this skill

## Never edits

- **ANY content** — the skill judges; the canonical writers do the writing
  (`gm-domain-research`, `gm-pattern-extractor`,
  `gm-metrics-collector`) or the operator themself
- Pack `rules/` — a rule is an ORG decision: guide the edit in the working copy
  + `golmet pack publish`, never write the rule
- Workflow components (`registry.yaml`, `ARCHITECTURE.md`, `AGENTS.md`)
- Engine config as a knowledge destination — the workflow config is
  generic/portable, with no business content (same pattern as the
  accumulation skills — IMP-061/IMP-111)

## Tools

- `file`/`glob`/`grep` — read the AGENTS.md blocks and the destination indexes
- `ask` — real ambiguity left over (neither order nor tie-break resolves it)
- `gm_jev_classify` (kit MCP tool — server `golmet`) — calibrated
  tie-break in overlapping cases 2-4

## Algorithm — fit questions IN ORDER

The knowledge-routing table is the contract; the questions below operate it.
Go in order — the FIRST that fits wins (the order is the default
tie-break). Questions 1-4 route to the contract's stores; question 5
is the **escape valve** — the router never leaves a "save this here" without
a route:

1. **Is it a component the engine loads (skill/agent)?** → the pack's `skills/`/
   `agents/` (via `gm-skill-creator`/`gm-subagent-creator` +
   `golmet pack publish`). Do NOT route here — it is a workflow component, not
   business knowledge.
2. **Is it a RULE that changes behavior (trigger "WHEN doing X, read this")?**
   → `packs/<id>/rules/<topic>.md` — **one rule per file with its own
   trigger** (the lazy index line is born with the file). Guide the edit in the
   pack's working copy + `golmet pack publish` — a rule is an org decision; the
   skill does NOT write rules.
3. **Is it a perennial domain foundation (valid without the org)?** →
   `packs/<id>/domains/<domain>/` — DELEGATE to `gm-domain-research`
   (format: `KNOWLEDGE.md` with primary sources URL + access date).
4. **Is it a completed-project lesson?** →
   `packs/<id>/accumulation/{patterns|metrics|nuances}/` — DELEGATE to
   `gm-pattern-extractor` (pattern) or `gm-metrics-collector` (metric);
   org nuances → `accumulation/nuances/<domain>-nuances.md`.
5. **ESCAPE VALVE — none of these?** (draft, ad-hoc report,
   analysis dump, artifact with no defined function) → route to
   the container's `.golmet/` (working zone, temporary — METHODOLOGY §2.3)
   and ask the operator whether it deserves to become canonical structure (**promote**,
   via the corresponding canonical writer) or stay temporary. The
   temporary is born IN THE ZONE, never loose at the root — and dies ignored by
   Git (`.golmet/` is gitignored in the container).

## Ambiguous cases (2-4 overlapping)

Calibrated tie-break with `gm_jev_classify` — questions in the TypeSafe format:

```json
{"destination": {"type": "choice", "criteria": {
  "rule": "changes behavior with a WHEN doing X, read this trigger (T3 rules/)",
  "domain": "perennial foundation of the area, valid without the org (T1 domains/)",
  "learning": "outcome/lesson of a completed project (T2 accumulation/)"
}}}
```

Input: the artifact text + questions 2-4. With the tool unavailable:
manual judgment by the order of the questions and **declare the uncertainty** in
the output (never disguise the tie-break as certainty).

## Output contract

```text
═══ gm-knowledge-route ═══
content:     <1-line summary>
destination: <resolved T1-T5 path (or relative, without active pack) | .golmet/<name> temporary (escape valve, question 5)>
writer:      <canonical skill | operator (rules/component) | operator (promote later, valve)>
format:      <KNOWLEDGE.md | PATTERN.md | METRICS.md | RULES.md | skill/agent | free (temporary)>
why:         <1-line justification — auditable | "no defined function — escape valve">
uncertainty: <low | medium — tie-break criterion | declared (manual fallback)>
action:      <delegate to <skill> | guide edit + golmet pack publish | return to the process | write to .golmet/<name> and ask the operator: promote or stay temporary>
```

## Error mode

`continue` — failed routing does NOT block the flow: report the partial
verdict or the failure and return the content to the operator (never discard, never
write "so it isn't lost").

- **Active pack not configured** (accumulation block missing): ask which
  pack is installed; no answer → verdict with a RELATIVE destination
  (`packs/<id>/...`) + a pending item to configure the block.
- **Neither order nor Jev resolves it**: `ask` the operator with the 2 hypotheses
  and the why of each — never guess a destination.
- **Destination already exists in the index**: route as an UPDATE (the canonical
  writers do merge incremental — never delete).

## Edge Cases

- **Looks like a rule but is too generic to have a clear trigger** ("always
  do it this way" without "WHEN doing X, read this") → probably a domain
  foundation (question 3) — a foundation becomes a rule when it gains an actionable trigger.
- **Metric without a completed project** (outcome of a current task) → does not
  route to metrics: T2 metrics is for retrospective/completed project;
  return it to the project cycle.
- **Lesson with perennial theoretical content inside** → the pattern stays in T2
  with the foundation cited; the theoretical part can justify founding/updating the
  T1 via `gm-domain-research` (two entries, one delegation each).
- **Operator asks "save it in AGENTS.md"** → refuse at this level: AGENTS.md is
  a lazy index/interaction rules, not a content store — run the algorithm.
