---
name: gm-rule-keeper
description: >-
   Keeper of pack rules (T3 — rules/) — creates and edits the organization's rules in packs/<active-pack>/rules/ with the canonical METHODOLOGY and the safe flow: classifies the subject (edit/append in the topic file or new file), enforces H1 header + explicit trigger ("AO fazer X, leia isto") + prescriptive content + cross-references, ONE rule per file (never a monolith — org lesson from the 544-line rule), proposes the lazy index line in AGENTS.md under ask (personal-by-design — never edits without confirmation) and publishes via golmet pack publish with operator confirmation. The skill does NOT decide the rule — content is an operator/org decision (IMP of origin); it guarantees format and flow. Never overwrites an existing rule without confirmation; error mode continue. Use when the operator asks for "criar/editar norma da org", "nova regra para o pack" or "documentar como a organização faz X".
requires: [file, write, edit, glob, grep, shell, ask]
degrades: [webfetch]
---


# gm-rule-keeper — Pack Rule Keeper (T3 — rules/)

Creates and edits **organization rules** in `packs/<active-pack>/rules/` with the
canonical METHODOLOGY and the safe write-and-publish flow. It is the writer
skill of the T3 store (the destination `gm-knowledge-route` points to when the
content is a rule that changes behavior).

## Trigger

- "Create/edit an org rule", "new rule for the pack"
- "Document how the organization does X" (with an actionable read trigger)
- `gm-knowledge-route`/`gm-knowledge-router` routed to T3

## Boundary — the skill does NOT decide the rule

The **content** of the rule is an operator/org decision (the IMP or the origin decision
belongs to its own process — `gm-decision-log` when formalizing): this
skill **guarantees the METHODOLOGY and the safe flow** — topic
classification, structure with trigger, lazy index and publication. A rule without a clear origin decision
→ ask who decides before writing (a rule is mandatory org
behavior, not a note).

## Reads (upstream)

- `packs/<active-pack>/rules/` — existing rules (topics and their triggers)
- The operator's AGENTS.md lazy index — triggers already
  referenced (editing an existing rule = existing trigger; new topic =
  new line in the lazy index)
- The rule content dictated by the operator + the origin decision/IMP
- `<!-- gm-pack-accumulation -->` block of the global AGENTS.md — active pack

## Generates (downstream)

- `packs/<active-pack>/rules/<subject>.md` — new rule (new file) or
  edit/append in the existing topic file
- Lazy index line in the operator's AGENTS.md (under `ask` — personal-by-design)
- Reminder of `golmet pack publish` (publishing belongs to the operator — manual
  push by design; the skill does NOT publish without confirmation)

## Never edits

- Existing rule without operator confirmation (overwriting/diverging from a
  published rule is an org behavior change — always `ask`)
- Other pack folders (`domains/`, `accumulation/**`) — they have their
  own canonical writers
- `AGENTS.md` without explicit `ask` — it is personal-by-design; the kit does not edit
  without confirmation
- Workflow components (`registry.yaml`, `ARCHITECTURE.md`)

## Tools

- `file`/`glob`/`grep` — read existing rules and the lazy index (allow)
- `write`/`edit` — restricted to the working copy `packs/<active-pack>/rules/**`
  (allow) + the operator's `AGENTS.md` **under `ask`** (the only write outside the
  pack, always confirmed)
- `shell` — `golmet pack publish` with operator confirmation (never
  runs the publish on its own)

## Workflow

### Step 1 — Classify the subject

Glob `packs/<active-pack>/rules/*.md` and decide:

- **Existing rule covers the topic** → edit/append in the topic file (e.g.:
  `org.md`, `deploy.md`, `vps.md`, `observability.md` — one file per
  subject). Preserve existing items (a rule is merge incremental —
  removing a rule item is an org decision, with `ask`).
- **New topic** → create `packs/<active-pack>/rules/<subject>.md`
  (subject in kebab-case, stable name — the lazy index references the path).
- **IRON RULE — one rule per file, never a monolith**: the org's
  lesson is the 544-line monolithic rule that preceded the split — it became
  unmaintainable and its read trigger non-actionable. If the new topic
  "fits" into an existing file only for convenience, prefer a new file
  with its own trigger.

### Step 2 — Write in the canonical METHODOLOGY

```markdown
# <subject> — <what the rule governs>

> Trigger: WHEN <doing X / deciding Y>, read this file BEFORE acting
> (when invoked: <concrete usage scenes>).

<prescriptive content — how the organization does it; imperative, not descriptive>

<explicit exceptions and limits>

## Cross-references

- <sibling rule> (<relative path>) — <when its pair applies>
```

Format rules:

- **H1 header** with the topic + **explicit trigger** ("WHEN doing X, read
  this") — the trigger IS the rule: without it the file is docs, not a rule (nothing
  loads it at the right time)
- **Prescriptive content** — imperative ("use", "never", "always"), not
  descriptive ("the org usually does")
- **Cross-references** to sibling rules — the lazy index points to the entry
  point; the rule connects the neighbors
- One rule per file (Step 1) — actionable trigger per topic

### Step 3 — Lazy index (under `ask`)

The operator's AGENTS.md is **personal-by-design** — the kit does not edit it without
confirmation:

1. Check whether the `rules/` lazy index line already references the file.
2. It exists and the trigger is still valid → nothing to do.
3. It does not exist (new rule) → propose the line (path + "WHEN ..." trigger) and
   edit the AGENTS.md **only after operator confirmation**.
4. Without confirmation → return the ready-made line in the report (declared
   pending — a rule without a lazy index is not loaded at the right time).

### Step 4 — Publish (with confirmation)

`golmet pack publish` **with explicit operator confirmation** —
publishing is a manual push by design (the skill does not push on its
own). Reminder: what is not published does not reach the org.

### Step 5 — Report

```text
═══ gm-rule-keeper ═══
rule: <path in the pack> | <edited topic file>
action: created | edited (what changed — 1 line)
trigger: <WHEN ...>
lazy index: updated (confirmed) | line proposed (pending — no ask ok)
origin decision: <IMP/DEC/question answered by the operator>
publish: executed (confirmed) | reminder issued
```

## Error mode

`continue` — a write/publish failure does not block the flow: the drafted rule
moves on with the operator (return the content + the pending step).

- **Diverging existing rule**: NEVER overwrite without confirmation —
  show the delta (what behavior changes) and `ask`; without ok, return the
  proposal as a diff.
- **No clear origin decision** (who decided the rule?): ask before
  writing — the skill formats and publishes, it does not legislate.
- **Weak/generic trigger** ("read when relevant"): rewrite it with the
  operator in "WHEN doing X" form — a non-actionable trigger becomes a dead rule.
- **Active pack not configured**: ask; without an answer → return the
  ready rule with the suggested relative destination.

## Edge Cases

- **Rule that conflicts with a sibling rule** (org.md vs deploy.md): do NOT edit
  either — report the conflict to the operator to decide which one changes (a rule is
  an org decision; the keeper executes the decision, it does not make it).
- **Content that looks like a rule but is theoretical foundation** ("how CAP
  works") → route to T1 (`gm-domain-research`) — a rule is prescriptive
  behavior with a trigger, not perennial knowledge (see `gm-knowledge-route`).
- **Temporary/experimental rule** → mark it in the header ("experimental until
  <date>/decision") — the lazy index only gains a permanent line when it is
  promoted.
- **Secret/credential in the rule content** → NEVER; the rule describes the
  behavior ("token in ADO_PAT_B64, never versioned"), the value lives
  in the operator's env var.
- **Two orgs/packs on the machine**: confirm the active pack — a rule written to the
  wrong pack is worse than a rule not written.
