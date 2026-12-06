---
name: gm-pattern-extractor
description: >-
   Extracts reusable patterns from retrospectives and documents them in the active pack's accumulation/patterns/ (T2 — generic per organization). Accumulates references from multiple projects; automatic INDEX.md; per-item staleness (data_ultima_revisao — MP-03) and invalidation by contradiction (status: ativo | superado + superado_por — P-05/MP-13). Boundary with stack playbooks documented.
requires: [file, write, glob, grep, ask]
degrades: [edit, shell, webfetch]
---


# gm-pattern-extractor — Pattern Extractor (T2 — pack accumulation)

Extracts reusable patterns from project retrospectives and documents them in
the pattern library of the `accumulation/patterns/` of the active pack of the
organization (e.g.: `packs/<active-pack>/accumulation/patterns/`). Accumulates references from
multiple projects under the same pattern. Updates INDEX.md automatically. Invoked by
`gm-project-retrospective` or manually via "extract patterns",
"pattern library", "document pattern". Maintains per-item staleness — the
`data_ultima_revisao` column (MP-03: temporal validity) and invalidation by
contradiction — `status: active | superseded` + `superado_por` (P-05/MP-13:
conflict invalidates, age does not).

## Boundary with stack playbooks (avoid duplication)

- **Playbook** (`gm-stack-dotnet-csharp`, `gm-stack-java-quarkus`, `gm-stack-rust`, `gm-stack-angular`): GENERAL stack conventions (structure, commands, pitfalls) — always apply, read during dev.
- **Pattern**: a solution to a specific SCENARIO, ideally multi-stack — consulted on demand.
- Rule: if it holds for the whole stack, always → playbook; if it answers a scenario → pattern.

## Destination resolution (IMP-061/IMP-111 — T2, generic per organization)

All `accumulation/patterns/` referenced in this skill are relative to the
**`accumulation/` of the active pack of the organization** (e.g.: `packs/<active-pack>/accumulation/`
— resolved via the client-profile's `packs:`), signaled by the accumulation
block (`<!-- gm-pack-accumulation -->`) of the global AGENTS.md:

1. Block present (active pack configured) → destination =
   `packs/<active-pack>/accumulation/patterns/`.
2. Block absent → ask the user which is the active pack
   (installed at `packs/<id>/`) and suggest configuring the block. **Never** use
   the engine config's docs directory as destination — the config of the
   workflow is generic/portable, with no business content.
3. Eval sandbox exception: resolve the paths relative to the sandbox root
   (fixtures use relative `docs/`).

## Reads (upstream)

- Project retrospectives (each documented project's `RETROSPECTIVE.md`) — source of patterns
- The active pack's `accumulation/patterns/INDEX.md` — current pattern index
- `accumulation/patterns/<type>/*/PATTERN.md` — existing patterns (for merge)
- Domain foundation (T1): `packs/<active-pack>/domains/knowledge-management/KNOWLEDGE.md` - (MP-03: staleness is an attribute of the ITEM, not of the store)

## Generates (downstream)

- The active pack's `accumulation/patterns/<type>/<slug>/PATTERN.md` — new pattern or update
- The active pack's `accumulation/patterns/INDEX.md` — updated index

## Never edits

- Retrospectives (read-only)
- Project source code

## Tools

- `file`/`glob`/`grep` — read retrospectives and existing patterns
- `write` — create/update patterns and index
- `ask` — ask the user (pattern too similar to an existing one; accumulation destination when the active pack is not configured — IMP-061/IMP-111)

## Workflow

### Step 1 — Read retrospectives

Read all available retrospectives (each project's `RETROSPECTIVE.md`).

For each retrospective, extract the "Patterns extracted" section.

### Step 2 — Identify new vs existing patterns

For each extracted pattern:
1. Classify the **Type**: `process | architecture | code | ui | test | data`
   (canonical EN taxonomy — the lint's `patternTypes` constant cites the SAME
   list and the **L10** check enforces the PT regression in the pack: `processo`,
   `arquitetura`, `codigo`, `teste`, `dados` are not valid types)
2. Normalize the name (slug: `kebab-case`)
3. Check whether the active pack's `accumulation/patterns/<type>/<slug>/PATTERN.md` already exists
4. **Conflict detection (P-05/MP-13 — invalidation by contradiction):** if the
   new pattern has the SAME problem-domain/trigger as an existing one with a
   CONTRADICTORY approach, do not create a duplicate nor overwrite: mark the
   old one `status: superseded` + `superado_por: <new pattern>` in the PATTERN.md and
   in the INDEX, preserving file/history (Zep: `invalid_at`, never delete).
   Age >6m remains only a REVIEW TRIGGER — conflict is what
   invalidates, not time.
5. If it exists (no conflict): add the new reference project **and
   update `data_ultima_revisao`** to the review date (YYYY-MM-DD)
6. If it does not exist: create a new pattern

### Step 3 — Create/update pattern

**Pattern template:**

```markdown
# <Pattern Name>

**Category:** <authentication | pagination | errors | validation | multi-tenancy | data-model | api-design | tests | deployment | other>
**Type:** <process | architecture | code | ui | test | data>
**Projects using it:** <list with dates>
**Applicable stacks:** <dotnet | java | rust | angular | all>
**Maturity:** <new | validated | consolidated>
**Last review:** <YYYY-MM-DD — fill in at creation; update at every review>
**Status:** <active | superseded — active by default>
**Superseded by:** <slug of the pattern that invalidated it — `—` when empty (default)>
**Evidence:** <repo/PR/DEC-XXX where it was applied — feeds maturity>

## Scenario

<for Type code/ui/test: the specific scenario that triggers the pattern ("when the endpoint needs to be idempotent...") — for Type process, merge into the Description>

## Description

<when to use this pattern, which problem it solves>

## Implementation

<for Type code/ui/test: compilable code per stack — MANDATORY at least on the main stack where it originated>

### <Stack 1> (e.g.: .NET C#)

```csharp
// example code
```

### <Stack 2> (e.g.: Java/Quarkus)

```java
// example code
```

## When NOT to use

<anti-patterns, situations where this pattern does not apply>

## Variations

<pattern variations by context>

## References

- Retrospective: `<project1>/RETROSPECTIVE.md`
- Retrospective: `<project2>/RETROSPECTIVE.md`
- Application evidence: repo/PR/DEC (required to promote maturity)
- External links (if applicable)
```

**`data_ultima_revisao` (MP-03 — temporal validity, Zep pattern):** staleness is
an attribute of the ITEM, not of the store — filled in at pattern creation and updated
at every review; never removed (merge incremental preserves entries). It is the
column that makes it possible to identify in the INDEX patterns without review for more
than 6 months.

**`status` / `superado_por` (P-05 — invalidation by contradiction; MP-13):** the
pattern's truth is settled by CONTRADICTION, not by age: a new pattern with
the same problem-domain/trigger and a contradictory approach marks the old one
as `superseded`, pointing `superado_por: <new>`, with file and history
preserved (Zep: `invalid_at`, never delete). Age >6m
(`data_ultima_revisao`) is only a review trigger — never a
truth verdict.

### Step 4 — Classify maturity

| Projects | Maturity |
|----------|------------|
| 1 | `new` |
| 2-3 | `validated` |
| 4+ | `consolidated` |

### Step 5 — Update INDEX.md

Generate/update the active pack's `accumulation/patterns/INDEX.md`:

```markdown
# Pattern Library — <active-pack> (accumulation/patterns)

> Reusable patterns extracted from project retrospectives.
> Updated automatically by `gm-pattern-extractor`.
> Staleness (MP-03): age (`data_ultima_revisao` > 6m) = REVIEW trigger,
> never a truth verdict (P-05). Truth is settled by invalidation by
> contradiction: a detected conflict marks the old one `status: superseded` +
> `superado_por` — history preserved, never delete (MP-13).

## Index

| Pattern | Type | Category | Projects | Maturity | data_ultima_revisao | status |
|--------|------|-----------|----------|------------|---------------------|--------|
| [jwt-auth](code/jwt-auth/PATTERN.md) | code | authentication | SiblingApp, MyApp | consolidated | 2026-01-15 | active |
| [api-pagination](code/api-pagination/PATTERN.md) | code | api-design | SiblingApp | new | 2026-02-01 | active |
| [sibling-product-adaptation](process/sibling-product-adaptation/PATTERN.md) | process | other | MyApp | new | 2026-02-10 | active |

## By Type

### Process
- [sibling-product-adaptation](process/sibling-product-adaptation/PATTERN.md) — reuse a sibling-product design (review: 2026-02-10)
- <invalidated pattern> — <description> (review: YYYY-MM-DD) [superseded by <new-pattern>]

### Architecture
- <pattern> — <description> (review: YYYY-MM-DD)

### Code
- [jwt-auth](code/jwt-auth/PATTERN.md) — JWT with refresh token (review: 2026-01-15)

### UI
- <pattern> — <description> (review: YYYY-MM-DD)

### Test
- <pattern> — <description> (review: YYYY-MM-DD)

### Data
- [api-pagination](code/api-pagination/PATTERN.md) — Offset/cursor pagination (review: 2026-02-01)
```

Invalidation convention in the INDEX: the `status` column of the main table
records `active | superseded`; the By Type and By Category listings mark the
invalidated pattern with the `[superseded by <slug>]` suffix when applicable — the
superseded pattern's file is preserved (never delete).

### Step 6 — Report

Show the summary:
```
══ gm-pattern-extractor ═══
patterns analyzed: N
new patterns: N
updated patterns: N
total in library: N
stale (>6m without review): N
superseded (conflict): N
```

## Error mode

`warn` — partial failures do not abort execution: they enter the final summary
as ⚠️ with guidance. Only writing is `strict`: without a resolved destination
(active pack not configured — accumulation block absent — and
the operator did not inform the pack) or without write permission in
`accumulation/patterns/`, the skill ends with a clear failure
and nothing is written.

## Edge Cases

- **Retrospective without a "Patterns extracted" section:** skip it, warn
- **Pattern with a name very similar to an existing one:** ask the user
  whether it is the same pattern or a new one
- **Pattern very specific to a single project:** classify as `new`,
  wait for confirmation from other projects to promote
