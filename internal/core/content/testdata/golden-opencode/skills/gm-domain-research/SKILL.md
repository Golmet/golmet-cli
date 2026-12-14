---
name: gm-domain-research
description: >-
   Researches and records the knowledge base of a domain BEFORE the creation of the layer that consumes it (knowledge-first, T1 source). Generates knowledge/<domain>/KNOWLEDGE.md from current primary sources (always with URL and access date) and updates knowledge/INDEX.md (incremental merge). Mandatory trigger for gm-workflow-builder on a new domain or stale base.
requires: [file, write, glob, grep, shell, ask, websearch]
degrades: [edit]
---


# gm-domain-research — Domain Knowledge Foundation (T1)

Researches current sources and records a domain's **canonical knowledge
base** (e.g.: security review → OWASP; code quality → Clean
Code/SOLID/design patterns; accessibility → WCAG) BEFORE creating the
layer/component that consumes it. Principle: **knowledge before
component** — the layer is born from a researched base, not from improvised
criteria embedded in the prompt.

## Differentiation

| Skill | Does |
|-------|-----|
| `gm-domain-research` | Founds the knowledge BASE of a domain (`packs/<active-pack>/domains/<domain>/KNOWLEDGE.md`) |
| `gm-skill-creator` | Creates the skill/component that CONSUMES the base |
| `gm-pattern-extractor` | Extracts patterns from project retrospectives (post-project accumulation, not foundation) |

## Reads (upstream)

- Operator/builder request: **domain name + scope** (e.g.: "code/solution security review", "code quality", "accessibility review")
- `packs/<active-pack>/domains/INDEX.md` — existing bases (reuse of an already-founded domain; merge incremental)
- `packs/<active-pack>/domains/<domain>/KNOWLEDGE.md` — previous base (when re-researching due to staleness)
- Environment rule for researching official docs (context7) — do not trust memory
- External sources via `websearch` / `find-docs` / `ctx7` — always primary and current sources
- Additional primary source: MCP context7 (`query-docs`) for official library docs — cite URL and access date like the other sources
- `packs/<active-pack>/rules/t1-foundation-review.md` — T1 base closing rule (generator ≠ validator; consistency review checklist) — BEFORE closing the version (Step 4, item 5)

## Generates (downstream)

- `packs/<active-pack>/domains/<domain>/KNOWLEDGE.md` — the base (fixed template below)
- `packs/<active-pack>/domains/INDEX.md` — the domain entry (merge incremental — never deletes entries; creates the file if it is the first foundation)
- (Optional, only with confirmation) `packs/<active-pack>/accumulation/nuances/<domain>-nuances.md` — the organization's nuances/application in the pack clone; remind the operator to publish via `golmet pack publish` (the `gm-pack-publish` skill guides it; this skill does NOT publish)

## Never edits

- Workflow components (`agents/`, `skills/`, `registry.yaml`, `ARCHITECTURE.md`, `AGENTS.md`)
- Module artifacts (REQUIREMENTS.md, DATA_MODEL.md, etc.) and application code
- Bases of OTHER domains in `packs/<active-pack>/domains/` (only the target domain + INDEX)
- `evals/golden-human/` — human golden set, untouched by agents

## Available tools

- `websearch` (research current sources — allow)
- `file` / `glob` / `grep` (read INDEX, previous base and docs rule — allow)
- `shell` (read-only — e.g.: `Get-Date` for the research/review date)
- `write` / `edit` (restricted to `packs/<active-pack>/domains/**` in the pack's working copy — the data goes up via manual publication)
- `ask` (clarify ambiguous scope; confirm writing to the pack)

Permission profile (least privilege, applied on the invoking agent):
read/glob/grep/websearch allow; edit/write only in
`packs/<active-pack>/domains/**` of the pack's working copy
(+ `packs/<active-pack>/accumulation/nuances/**`
under ask); shell read-only. No other writes are permitted.

## Error mode

`strict` — without foundation there is no layer. A source without URL + access
date does not enter the base (blocks writing until fixed). Front matter YAML with
an invalid parse blocks closing the foundation — fix it (quote
values containing `: `, Step 3) and revalidate (Step 4, item 4). A missing
consistency review by an agent distinct from the generator, or one with
unresolved critical findings, blocks closing (Step 4, item 5; rule
`t1-foundation-review.md`) — declare the version as `rc` with an explicit
pending item. An already-founded
and valid domain (`proxima_revisao` in the future) → do not re-research
without a request: return
the base path for direct reuse (idempotence).

## Algorithm

### Step 1 — Define domain and scope

Confirm with the invoker (usually the gm-workflow-builder, which already
validated the trigger in the Knowledge Foundation phase):

1. **Domain name**: lowercase-hyphen (e.g.: `security-review`,
   `code-quality`, `accessibility`), ≤ 64 chars.
2. **Scope**: 1-2 sentences on what the layer will do with the base (e.g.: "code
   security review" — the base guides findings triage).
3. Check `packs/<active-pack>/domains/INDEX.md`: if the domain already exists and
   `proxima_revisao` is in the future, **STOP in reuse mode** — report the
   base path, no writing.

### Step 2 — Research primary sources (do not trust memory)

Use `websearch` (and `find-docs`/`ctx7` for official docs of the
scope's technologies) to collect CURRENT sources. Priority:

1. **The domain's primary standards and guides** (e.g.: OWASP ASVS + OWASP Code
   Review Guide for security; WCAG 2.2 + WAI-ARIA for accessibility;
   canonical books + design patterns for quality)
2. **Official documentation** of the technologies cited in the scope
3. **Secondary references** only to contextualize — never as the sole source

For EACH source record: title, **URL**, **access date** (YYYY-MM-DD) and
version/edition when applicable. A source without URL + access date is discarded.

### Step 3 — Synthesize the base into the fixed template

Fill in the KNOWLEDGE.md template (below) with the researched material:

- **Principles** with violation heuristics (how to recognize them in practice)
- **Applicable checklist** for the declared scope
- **Anti-patterns** with concrete examples
- **Classification/Severity** for triage (Critical/High/Medium/Low)

Each item cites its source (e.g.: `(OWASP ASVS v4.0.3, V5)`). Nothing enters the base
without a cited source.

**Front matter YAML authoring rule**: values that contain `: `
(colon-space) — common in source titles — must be quoted
IN FULL with double quotes (e.g.: `titulo: "Context engineering: memory vs
compaction"`). Colons WITHOUT a space (e.g.: `arXiv:1234.5678`) and URLs are
safe in unquoted scalars.

### Step 4 — Write the base and update the INDEX

1. Write `packs/<active-pack>/domains/<domain>/KNOWLEDGE.md` — in
   re-research, merge incremental (never delete sections without explicit
   replacement; bump `versao`).
2. Update `packs/<active-pack>/domains/INDEX.md` (create it with the INDEX
   template if this is the environment's first foundation) — add the domain
   entry; **never remove existing entries**.
3. Set `proxima_revisao` (default: `data_pesquisa` + 6 months; domains
   that evolve fast — e.g.: security — may use 3 months).
4. **Validate the closing**: parse the front matter of the written
   KNOWLEDGE.md with a YAML parser via `shell` (read — e.g.: `node -e` +
   `js-yaml` or `python -c` + `yaml.safe_load`, whichever is available).
   Invalid parse = foundation NOT complete — fix it (quoting rule of
   Step 3) and revalidate before Step 5 (strict, same as a source without URL).
   With no YAML parser available in the environment, state in the
   report that parse validation did not run — never claim parse OK without evidence.
5. **Consistency review by an agent distinct from the generator** (rule
   `packs/<active-pack>/rules/t1-foundation-review.md`): the generator does
   NOT validate its own artifact — delegate a review pass to a
   fresh subagent, running the rule's closing checklist:
   (a) every citation in the body appears in the source list (URL + date);
   (b) derived views (severity, checklist, indexes) complete and
   synchronized with the source of truth; (c) table examples match
   the definitions' criteria; (d) bidirectional mappings
   complete (every element of one view has a row in the other and vice versa);
   (e) a number inherited from context only enters as validation with a declared
   calculation (n, CI). A review with no critical findings = foundation
   complete; findings → fix and re-review before Step 5. Temporary inability
   to review (e.g.: usage limit) → declare the pending item in the
   report and do NOT declare the foundation closed — the version stays `rc`
   (release candidate) until the review happens.

### Step 5 — Close the cycle

Report to the invoker: base path, INDEX entry, main sources,
`proxima_revisao` and the consistency review result (item 5 of Step
4: reviewer, findings, final version status — closed or `rc` with a pending
item). The consuming component (created by the builder) must
list KNOWLEDGE.md in its "Reads (upstream)" section as the canonical source of
criteria. Organization nuances: only write to the pack with explicit
operator confirmation and remind that publication is via `gm-pack-publish`.

## Template — packs/<active-pack>/domains/<domain>/KNOWLEDGE.md

```markdown
---
dominio: <domain-name>
versao: 1.0.0
data_pesquisa: YYYY-MM-DD
proxima_revisao: YYYY-MM-DD
escopo: <scope in 1 line>
fontes:
  - titulo: "<source title>"
    url: <URL>
    acessado_em: YYYY-MM-DD
    versao: <version/edition, when applicable>
---
# KNOWLEDGE — <Domain> (<scope in 1 line>)

The domain's canonical base for consumption by layers/components.
Canonical source of criteria — components consuming this domain list
this file in their "Reads (upstream)". Update via gm-domain-research
when `proxima_revisao` expires.

## Principles

### P-01 — <principle>
<definition in 1-3 sentences>
- **Violation heuristic**: <how to recognize the violation in practice>
- Source: (<source, section>)

## Applicable checklist

- [ ] <verifiable item applied to the scope> (ref: P-01)

## Anti-patterns

### AP-01 — <anti-pattern name>
<description + concrete code/solution example that materializes the anti-pattern>
- Violates: P-01 · Severity: <Critical/High/Medium/Low>

## Classification/Severity

| Level | Criterion | Triage action |
|-------|----------|-----------------|
| Critical | <criterion> | blocks approval |
| High | <criterion> | fix before approving |
| Medium | <criterion> | prioritized backlog |
| Low | <criterion> | regular backlog |

## References

1. <title> — <URL> (accessed on YYYY-MM-DD)
```

## Template — entry in packs/<active-pack>/domains/INDEX.md

```markdown
### <domain>
- **Scope**: <scope in 1 line>
- **Base**: packs/<active-pack>/domains/<domain>/KNOWLEDGE.md (v<versao>)
- **data_pesquisa**: YYYY-MM-DD · **proxima_revisao**: YYYY-MM-DD
- **Main sources**: <1-3 sources>
```

## Commit/record format

```
chore(domains): add <domain> knowledge base
```

The base lives in the organization's state pack working copy
(`packs/<active-pack>/domains/`) and is versioned in the pack repo — publication
to the remote is MANUAL (`golmet pack publish`), the operator's
decision. INDEX.md is updated by the skill itself (merge incremental).
The structural record in `registry.yaml` is NOT this skill's job — it belongs to
gm-workflow-builder: the skill is a content foundation, not a new
component in the delegation tree.

## Edge Cases

- **Domain with no clear primary sources**: ask the operator with 2-3
  candidates before synthesizing — never found a base from secondary
  sources only.
- **Base exists and is valid**: reuse mode — return the path, no
  writing (idempotence).
- **Re-research of a stale base** (expired `proxima_revisao`): incremental
  update — bump `versao` (1.0.0 → 1.1.0 for additions; 2.0.0
  for a revision that invalidates principles) and update `data_pesquisa` and
  `proxima_revisao`.
- **Conflict between sources**: record both positions in the principle with
  a context note — do not choose silently.
- **Missing INDEX.md**: create it with a header and the entry (first
  foundation of the environment).
- **Request to skip the research**: refuse — without foundation there is no
  layer (builder trigger contract). Only the operator may decide otherwise,
  and then the component is born with a declared foundation debt.
- **Writes outside `packs/<active-pack>/domains/`**: blocked by least
  privilege — in eval/sandbox, write relative to the sandbox module root
  (`packs/org-pack/domains/<domain>/KNOWLEDGE.md` inside the sandbox —
  `org-pack` is the neutral literal pack dir in the eval environment).
