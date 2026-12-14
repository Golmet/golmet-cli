---
name: gm-skill-creator
description: >-
   Creates a new workflow skill in the engine config directory (skills/<name>/SKILL.md). Collects purpose and domain, generates the complete SKILL.md in the workflow pattern (front matter, Reads/Generates/Never edits, Tools, Error mode, Algorithm, Template, Commit format, Edge cases) and validates it against the schema. Closes the loop with the domain orchestrator and the checklist gate.
requires: [file, write, glob, grep, ask, skill]
degrades: [webfetch]
---


# gm-skill-creator — Skill Creation

Creates `skills/<name>/SKILL.md` (in the engine config directory) — a
complete skill, ready to be loaded via the `skill` capability,
following the pattern of the existing workflow skills (gm-handover,
gm-charter, etc.).

## Differentiation

| Skill | Creates |
|-------|------|
| `gm-subagent-creator` | Subagent (`mode: subagent`) — one-off task, invoked via `@name` |
| `gm-primary-agent-creator` | Primary agent (`mode: primary`) — main session, broad permission |
| `gm-skill-creator` | Skill (`SKILL.md`) — on-demand reference knowledge |

## Reads (upstream)

- `AGENTS.md` (engine config) — workflow conventions
- `ARCHITECTURE.md` (engine config) — delegation map (domains and orchestrators — to register the skill in the right domain)
- `skills/<example>/SKILL.md` — style patterns (e.g.: gm-handover, gm-charter)
- Skill `customize-opencode` — skill front matter schema (name, description, metadata)

## Generates (downstream)

- `skills/<name>/SKILL.md` — the skill
- Updates `ARCHITECTURE.md` — diagram (done by `gm-workflow-builder`)

## Never edits

- No module artifact, no agent, no code.

## Tools

- `ask` (collect requirements, confirm plan)
- `glob` (check name collision)
- `file` (examples, AGENTS.md, customize-opencode)
- `write` (create the SKILL.md)
- `skill` (load customize-opencode)

## Error mode

`strict` — a skill with invalid front matter (name ≠ folder, missing
description) is not loaded by the engine.

## Requirements questionnaire

### Block 1 — Identification (1 question via `ask`)

- **Name** (e.g.: `gm-coverage-audit`). Rules: lowercase-hyphen, ≤ 64
  chars, `gm-` prefix (workflow) or the project prefix, unique (check
  with `glob` in the config skills directory).
- **Purpose** (1-2 sentences: what the skill does).

### Block 2 — Domain and flow (1 question)

- Pipeline **domain/phase**: Intake, Requirements, Technical Translation,
  Quality, Support, Governance, Azure, Figma, External Factory, Handover,
  or cross-cutting. (Pipeline skills are accessed via phase
  orchestrators; cross-cutting skills via direct demand.)
- **Upstreams** (what the skill reads) and **downstreams** (what it generates).
- **Belongs to an orchestrator?** If so, which `@gm-*-orchestrator` registers
  it (the orchestrator needs to be updated afterwards to list the
  new skill).

### Block 3 — Behavior (1 question)

- **Error mode**: `strict` (failure blocks the pipeline) vs `warn`
  (partial failure does not block). Examples: gm-charter is strict;
  gm-handover is warn.
- Preferred **commit format** (e.g.: `docs: ...` for artifacts).

## Template — skills/<name>/SKILL.md

```markdown
---
name: gm-<name>
description: >-
  <description in 1-3 lines: what the skill does + when to use it. Front-load
  the keywords/file names the user will likely say.>
---
# gm-<name> — <title>

<short paragraph: what the skill does and what it answers>

## Differentiation

<if there are similar skills, a table comparing them — otherwise omit>

## Reads (upstream)

- <what the skill reads — files and formats>

## Generates (downstream)

- <what the skill generates/updates>

## Never edits

- <what is out of scope>

## Tools

- `glob` (<for what>)
- `read` (<for what>)
- `grep` (<for what>)
- `ask` (<for what>)
- `write` (<for what>)

> **Tool scope:** cite only capabilities the skill verifies as
> available in the session; an unavailable capability gets an alternative
> path (fallback) in the Algorithm — there are never steps that only work with the
> capability enabled.

## Error mode

`<strict|warn>` — <what happens if it fails>

## Commit format

```
<example commit message>
```

## Algorithm (or Workflow)

### Step 1 — <step name>

<detailed instruction with verifiable criteria>

### Step 2 — <step name>

<detailed instruction>

## Output template (if applicable)

```<format>
<template of the generated document/artifact>
```

## Edge Cases

- **<case>**: <behavior>
```

### Template rules

1. **Front matter**: `name` (required, lowercase-hyphen, ≤ 64 chars,
   **must match the folder name**), `description` (required — a skill
   without description is filtered and never discovered). Optional: `license`,
   `compatibility`, `metadata`.
2. **Structure**: use the template sections above (Reads/Generates/Never edits/
   Tools/Error mode/Commit format/Algorithm or Workflow/Template/
   Edge Cases). English.
3. **Verifiable Algorithm**: each step has a concrete criterion — never
   a vague instruction.
4. **Never put `prompt:` in the front matter** — the file body is the
   skill content.
5. **Tool scope:** the skill directs ONLY capabilities whose
   availability it itself verifies in the session — every tool/MCP cited in the
   Tools and Algorithm sections has a documented alternative path when
   unavailable (standard fallback clause). The skill never directs
   a call to a disabled capability.

## Workflow

1. Load `customize-opencode` (skill) to validate the front matter shape.
2. Collect requirements with the questionnaire (3 blocks, 1 question each).
3. Check name collision with `glob` in the config skills directory.
4. Create the `skills/<name>/` folder and write `SKILL.md`
   with the complete template (filled in, not placeholder).
5. Validate the front matter: `name` == folder name, `description` present
   and with "Use when..."/triggers.
6. **Tool scope:** check that every tool/MCP cited in the
   SKILL.md has an availability guard with an alternative path when not
   guaranteed by the session (optional MCP → fallback clause in the Algorithm);
   a hard-dependency tool without a guard → fix before closing.
7. **Closing with the orchestrator (mandatory)**: if the skill belongs to
   a domain with an orchestrator (check `ARCHITECTURE.md` §3-§4):
   - Check whether the orchestrator lists the skill in the "Available
     skills" table of its prompt (`agents/<orchestrator>.md`).
   - If it does not list it, **update the orchestrator's prompt** (add a row to the
     table) — do not merely instruct the user.
   - If the orchestrator does not exist, report it as "orchestrator to create" —
     `gm-workflow-builder` decides whether to chain the `gm-subagent-creator`.
8. Display the content for user review.
9. **Validation gate (mandatory)** — run the "Checklist for New
   Skill" from the workflow CHECKLISTS.md against the created SKILL.md. All
   mandatory items checked, or exceptions explicitly justified. The
   result (PASS + verified items / FAIL + violated items) goes in the
   "Validation" section of the IMP this creation will register.
   A violated mandatory item blocks the creation closing.
10. Inform that `gm-workflow-builder` will do the registration in
   `registry.yaml` and `ARCHITECTURE.md` and that the component only takes
   effect after restarting the engine.

## Commit format

```
chore(engine): add gm-<name> skill
```

## Final step — where the component will live

After creating and validating the skill, present the user with the 3 legitimate
versioning stories — the builder does NOT choose alone:

- **Option A — personal engine (default):** the skill stays in the engine config
  where it was created (e.g.: `~/.config/opencode/skills/<name>/`). Immediate
  personal use; versioning only if you version the config yourself.
- **Option B — project zone (`.golmet/`):** move it to the `.golmet/` zone
  of the golmet workspace and commit — the PROJECT's git starts versioning it and the
  whole team inherits it when cloning. Recommended when the skill is specific
  to that product.
- **Option C — pack (distribution):** when you want to take the skill to
  other projects/machines/people, package it: no pack yet → run the
  `gm-pack-scaffold` skill (creates the skeleton and the remote via `gh repo
  create`); existing pack → move the component into the pack's `provides` and
  publish with `gm-pack-publish`. Community pack discovery:
  `golmet pack search <term>` (GitHub topic `golmet-pack`).

**Routing rule:** present the 3 options with their consequences and
ask the user (`ask` capability when available; numbered options
in plain text as an alternative) BEFORE moving/copying any file.
Never move without confirmation.

## Edge Cases

- **Name already exists**: inform and ask — overwrite, rename, cancel.
- **Skill that belongs to an orchestrator**: besides the SKILL.md, update the
  orchestrator's "Available skills" table (step 7 of the Workflow) — the
  closing is mandatory, not optional.
- **Domain orchestrator does not exist**: report it as "orchestrator to create" —
  `gm-workflow-builder` chains the `gm-subagent-creator`
  (bottom-up) before registering the skill on the map.
- **Cross-cutting skill**: no orchestrator — accessed directly by the
  primary agent (e.g.: gm-handover); register it in the §3 map as accessed via
  `gm-req` or `gm-doc` (user demand).
- **Project-specific skill**: use the project prefix (e.g.:
  `<project>-test-generator`) and do not register it in the workflow section of the AGENTS.md.
