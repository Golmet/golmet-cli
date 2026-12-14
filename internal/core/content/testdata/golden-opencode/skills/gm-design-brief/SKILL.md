---
name: gm-design-brief
description: >-
   Generates specs/DESIGN_BRIEF.md — product context for the Figma Make AI: identity and positioning, visual style, current UI state and constraints. Single source of the product's style; reads only PROJECT_CHARTER.md, REQUIREMENTS.md and UI_SPEC.md (docs-only — never code). Incremental never-delete merge.
requires: [file, edit, write, glob, grep, ask]
degrades: [shell, webfetch]
---


# gm-design-brief — Product Design Brief for Figma Make

Generates `specs/DESIGN_BRIEF.md` — the **product** context that guides
design generation in Figma Make (the Figma AI): who the product is, how it
should look and what already exists. Unlike `gm-figma-prompt` (which
describes **screens** per feature), this brief is the identity/style/state
layer — it changes rarely and serves as a stable base for any prototyping
of the product.

## Differentiation

| Skill | Scope | Cadence |
|-------|--------|----------|
| `gm-design-brief` (this one) | Product context: identity, style, current UI state, constraints | Rare — changes with identity/positioning |
| `gm-figma-prompt` | Prompts per screen/feature: screens, fields, states, delta | Per feature |

## References

- Front matter: `CONSTITUTION.md §2`
- DAG: `CONSTITUTION.md §4`

## Path resolution (IMP-011)

The module's artifacts follow the subfolder structure (IMP-011): root
(PROJECT_CHARTER.md, REQUIREMENTS.md), `specs/` (UI_SPEC.md,
DESIGN_BRIEF.md and the other downstreams).

**Fallback rule (transition):** when **READING** an artifact, check the
new path first (e.g.: `specs/UI_SPEC.md`); if it doesn't exist, use the
legacy path at the module root (e.g.: `UI_SPEC.md`). When
**WRITING/GENERATING**, always use the new path (`specs/DESIGN_BRIEF.md`).

## Reads (upstream)

- `<module>/<project>/PROJECT_CHARTER.md` (mandatory — purpose,
  positioning, audience; the `legado`/`sistema_existente` fields indicate
  a product already in production)
- `<module>/<project>/REQUIREMENTS.md` (mandatory — §1 scope, §2 actors,
  §6 form data, §8 outputs/labels, Decisions and Out of Scope)
- `<module>/<project>/specs/UI_SPEC.md` (optional — §2 screens and
  component tree, §5 global UI rules; fallback: root)

**Does not read (scope delimitation):**

- Frontend application/repo code — NEVER sweeps theme tokens,
  `tailwind.config`, `styles/*` or the like. The greenfield/in-production
  fork comes exclusively from the DOCS.
- `FIGMA_PROMPTS.md` — neither input nor target of this skill.
- Previous Figma prototypes.

## Generates (downstream)

- `<module>/<project>/specs/DESIGN_BRIEF.md` — incremental merge
  (gm-glossary pattern: NEVER deletes; see "Merge rules")

## Never edits

- `PROJECT_CHARTER.md`
- `REQUIREMENTS.md`
- `UI_SPEC.md`
- `FIGMA_PROMPTS.md`
- Any application/repo code (FE, API, CORE)

## Tools

- `file` — read the 3 module docs
- `glob` — discover the project's module(s); detect an existing
  `DESIGN_BRIEF.md`
- `grep` — locate sections in the docs (e.g.: UI_SPEC §5, out-of-scope)
- `ask` — multiple modules; merge confirmation over manual content
- `write`/`edit` — create/update ONLY `specs/DESIGN_BRIEF.md`

## Error mode

`strict` — missing `PROJECT_CHARTER.md` ends with an oriented error
("generate the charter first via gm-charter"); missing `REQUIREMENTS.md`
likewise ("generate requirements first via gm-requirements"). Multiple
candidate modules → ask the operator to select.

## Commit format

```
docs: add design brief for <project>
```

## Workflow

### Step 1 — Resolve the module

1. Use `glob` to locate `PROJECT_CHARTER.md` in the module directory.
2. If there is more than one candidate module, ask which one to use.
3. If no charter exists: oriented error (Error mode) and stop.

### Step 2 — Detect the product state (docs-only)

Classify from the DOCS, never from code:

| Signal in the docs | Product state |
|----------------|-------------------|
| Charter with `legado: true` or `sistema_existente: true` | In production — UI already exists |
| UI_SPEC with detailed screens + RNs already marked as delivered in REQUIREMENTS | Under construction |
| None of the signals | Greenfield — nothing implemented |

### Step 3 — Extract content per section

- **Identity and purpose/audiences** → `PROJECT_CHARTER.md`
  (name, positioning, differentiator, tone of voice inferred from the
  charter)
- **Scope and actors** → `REQUIREMENTS.md` §1-§2 (who uses it, what each
  one sees)
- **Visual identity** → derive from UI_SPEC §5 (global UI rules:
  formatting, toasts, confirmations) and §2 (component tree — layout
  patterns); when the docs don't specify palette/typography, record it as
  "to be defined" with a suggestion coherent with the positioning —
  NEVER invent it as if it were a confirmed decision
- **Current UI state** → the Step 2 result, with the list of screens
  mentioned in UI_SPEC §2 / REQUIREMENTS §8
- **Constraints** → REQUIREMENTS (out-of-scope, Decisions), charter
  (client/platform restrictions), UI_SPEC (display rules)
- **Priority screens** → order the screens of UI_SPEC §2 / REQUIREMENTS §7
  by business value (main actors first, critical flow first)
- **Instructions for Figma Make** → do/don't derived from the brief itself
  (e.g.: "follow the described table density", "don't invent out-of-scope
  functionality")

### Step 4 — Incremental merge (never-delete)

1. Check with `glob` whether `specs/DESIGN_BRIEF.md` already exists.
2. If it doesn't exist: generate from the full template and write it.
3. If it exists: read the current brief and apply the Merge rules
   (below) — the operator's manual sections are authoritative.
4. If the merge runs into ambiguous manual content, ask the operator.

### Step 5 — Persist and report

1. Write/update `specs/DESIGN_BRIEF.md` (always the new path, IMP-011).
2. Show the summary: detected product state, sections added vs preserved.
3. Point to the natural next step: generate per-screen prompts with
   `gm-figma-prompt` (via `gm-design-orchestrator`).

## Merge rules (never-delete — gm-glossary pattern)

- Section absent from the current brief → **add it**.
- Existing section with manual content (not derivable from the inputs) →
  **PRESERVE** it and announce to the operator.
- Existing section derived from an input that changed → **update the
  content**, preserving recognizable manual passages.
- **NEVER remove** a section, style, term or decision already recorded.
- **Manual editing of the brief is the authoritative source** — it wins
  over inference.

## Output template

```markdown
---
project: <NAME>
module: design-brief
audience: [design]
status: draft
---
# DESIGN_BRIEF — <Product Name>

> Product context for design generation in Figma Make.
> Source: PROJECT_CHARTER.md, REQUIREMENTS.md, UI_SPEC.md — <date>

## 1. Product identity

- **Name:** <name>
- **Positioning:** <1-2 sentences>
- **Tone of voice:** <formal/friendly/technical — inferred or "to be defined">
- **Differentiator:** <what makes it unique>

## 2. Purpose and audiences

- **Purpose:** <from the charter>
- **Audiences/actors:** <actor — what they use and what they see>

## 3. Visual identity

- **Palette:** <hex or "to be defined — suggestion: ...">
- **Typography:** <fonts or "to be defined">
- **Density/general style:** <compact/spacious; corners; elevation>
- **Iconography:** <style or "to be defined">

## 4. Design system / visual patterns

- **Layout patterns:** <from the component tree of UI_SPEC §2>
- **Global UI rules:** <formatting, toasts, confirmations — UI_SPEC §5>

## 5. Current UI state

- **Product status:** greenfield | under construction | in production
- **Screens already specified/existing:** <list from UI_SPEC §2 / REQUIREMENTS §8>
- **Patterns already adopted:** <if documented in the docs>

## 6. Design constraints

- <responsiveness, accessibility, client branding, platform>
- **Out of scope (don't prototype):** <from Decisions/Out of Scope>

## 7. Priority screens

1. <screen> — <why it is a priority>
2. <screen> — <...>

## 8. Instructions for Figma Make

**Do:**
- <e.g.: follow the global UI rules of section 4>

**Don't:**
- <e.g.: invent out-of-scope functionality; change the defined palette>
```

## Edge Cases

- **Greenfield without UI_SPEC:** derive everything from PROJECT_CHARTER +
  REQUIREMENTS; section 5 marks "greenfield — nothing implemented";
  priority screens guide the first prototype.
- **Module with an existing system** (charter
  `legado`/`sistema_existente`): section 5 marks "in production" — Figma
  Make must generate designs coherent with what the product ALREADY is,
  not reinvent it.
- **Re-generation with a manually edited brief:** never-delete merge;
  manual content wins; never delete without the operator's explicit
  confirmation.
- **Pre-IMP-011 module (UI_SPEC at the root):** resolve with fallback to
  the root; always write to `specs/`.
