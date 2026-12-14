---
name: gm-primary-agent-creator
description: >-
   Creates a new workflow primary agent (agents/<name>.md, mode: primary) in the Quadri pattern. Collects the domain of operation, defines documented broad permission, generates the complete prompt with identity, invoked subagents and behavior, and validates the front matter. Bottom-up: the new subagent is created before the primary.
requires: [file, write, glob, grep, ask, skill]
degrades: [webfetch]
---


# gm-primary-agent-creator — Primary Agent Creation

Creates `agents/<name>.md` with `mode: primary` (in the engine config
directory) — a main session agent, in the workflow's Quadri pattern
(`gm-req.md`, `gm-doc.md`, `gm-dev.md`, `gm-devops.md`). Primary agents
lead the session, invoke subagents and have broad permission (blast-radius
accepted and documented in AGENTS.md).

## Differentiation

| Skill | Creates |
|-------|------|
| `gm-subagent-creator` | Subagent (`mode: subagent`) — one-off task, invoked via `@name` |
| `gm-primary-agent-creator` | Primary agent (`mode: primary`) — main session, broad permission |
| `gm-skill-creator` | Skill (`SKILL.md`) — on-demand reference knowledge |

## Reads (upstream)

- `AGENTS.md` (engine config) — workflow conventions, permission model
- `agents/gm-req.md` / `gm-doc.md` / `gm-dev.md` — primary agent pattern (main reference)
- `ARCHITECTURE.md` (engine config) — delegation map (subagents per primary, skills per subagent — to infer the tree and the catalog for the prompt table)
- Skill `customize-opencode` — front matter schema (mode, allowed fields)

## Generates (downstream)

- `agents/<name>.md` — the primary agent
- Updates `ARCHITECTURE.md` — diagram (done by `gm-workflow-builder`)

## Never edits

- No module artifact, no other agent, no code.

## Tools

- `ask` (collect requirements, confirm plan)
- `glob` (check name collision, list existing subagents)
- `file` (gm-req.md, gm-doc.md, gm-dev.md, examples, customize-opencode)
- `write` (create the primary agent file)
- `skill` (load customize-opencode)

## Error mode

`strict` — a primary agent with invalid front matter breaks the engine startup.

## Requirements questionnaire

### Block 1 — Identification (1 question via `ask`)

- **Name** (e.g. `gm-req`, `gm-doc`). Rules: lowercase-hyphen, ≤ 64
  chars, `gm-` prefix (workflow) or the project prefix, unique (verify
  with `glob` in the config agents directory).
- **Domain of operation** (1-2 sentences: which area of the pipeline or product the
  agent leads).

### Block 2 — Subagents and routing (1 question)

- **Which existing subagents does it invoke?** List the relevant `@gm-*`
  (check `ARCHITECTURE.md` §1 — primary→subagents — and the L4 level).
- **Are there new subagents it must invoke?** If yes, the flow is:
  create the subagent(s) first (via `gm-subagent-creator`), then the primary.
- **Skill inference per subagent**: for each subagent the primary
  delegates to, check in `ARCHITECTURE.md` §2 which skills it invokes.
  If a new subagent needs skills that do not exist, report them as
  "skill to create" — the `gm-workflow-builder` chains `gm-skill-creator`
  (Phase 4 of its flow). The primary never references a nonexistent subagent/skill.

### Block 3 — Behavior (1 question)

- **Session rules**: session start (what to check first),
  default behavior, limits (e.g. confirm before commit/push/PR).
- **Permission**: the default is broad (same as `gm-req`/`gm-doc`/`gm-dev`). Only restrict if the
  user explicitly asks.

## Template — agents/<name>.md

```markdown
---
description: <description in 1-2 lines: domain of operation + when to use>
mode: primary
temperature: 0.3
permission:
  read: allow
  edit: allow
  glob: allow
  grep: allow
  list: allow
  bash: allow
  write: allow
  task: allow
  todowrite: allow
  question: allow
  skill: allow
  webfetch: allow
  websearch: allow
  lsp: allow
  external_directory: allow
---

You are **<Name>** — the primary agent for <domain of operation>.
You lead the main session when the work is <scope>.

## Identity and purpose

<paragraph: what the agent is and what it delivers>

## Precedence rules

Follow the hierarchy documented in AGENTS.md ("Precedence
Hierarchy" section): on instruction conflict, the most specific layer wins —
Global AGENTS.md → Project AGENTS.md → Agent (primary) → Subagent →
Skill. Never contradict the AGENTS.md conventions: `gm-` prefix, RN-XXX/PEND-XXX
IDs, document DAG, PT-BR docs language.

## Session start

<what to check at the start of each session — e.g. golmet kit next for the next action>

### Subagents

| Subagent | When to invoke |
|----------|----------------|
| `@gm-<name>` | <when> |
| ... | ... |

Detailed invocation:

- `@gm-<name>` — <detail of when and how to invoke>

### Domain routing

<which skills/orchestrators the agent accesses and how>

## Behavior

- <behavior rule 1>
- <behavior rule 2>
- Confirm with the user before irreversible actions (commit, push, PR).
```

### Template rules

1. **Front matter**: `description` (required), `mode: primary`,
   `temperature: 0.3` (Quadri default). **Do not** use `name:` in the front
   matter of primary agents — the workflow convention does not use it, and the
   name comes from the file.
2. **Broad permission**: copy the permission block from `gm-req.md`
   (all allow). It is the permission model documented in AGENTS.md.
3. **Prompt**: mandatory sections — Identity and purpose, Precedence
   rules, Session start, Subagents (table + detailed invocation),
   Domain routing, Behavior. English.
4. **Subagent table**: list only the subagents the agent
   actually invokes — do not copy the whole primary's list.

## Workflow

1. Load `customize-opencode` (skill) to validate the front matter shape.
2. Collect requirements with the questionnaire (3 blocks, 1 question each).
3. Check name collision with `glob` in the config agents directory.
4. **Check the delegation tree**: for each subagent the primary
   invokes, confirm existence with `glob` in the agents
   directory and its skills in `ARCHITECTURE.md` §2. Missing → report as
   "to create" (the builder chains `gm-subagent-creator`/`gm-skill-creator`).
5. If the primary invokes new subagents, create them first via
   `gm-subagent-creator` (and inform the user).
6. Write `agents/<name>.md` with the complete template.
7. Validate the front matter: `mode: primary`, `description` present,
   broad permissions, no `name:` in the front matter.
8. **Validation gate (mandatory)** — run the "Checklist for a New
   Primary Agent" ("Checklist para Novo Primary Agent" — PT checklist name in CHECKLISTS.md, kept verbatim) from the workflow's CHECKLISTS.md against the created file
   (front matter, broad permission, sections, existing subagents, registration).
   The result (PASS + verified items / FAIL + violations) goes in the
   "Validation" ("Validação" — PT section anchor in IMP entries, kept verbatim) section of the IMP. A violated mandatory item blocks closing.
9. Display the content for user review.
10. Inform that `gm-workflow-builder` will do the registration in
    `registry.yaml`/`ARCHITECTURE.md` and that the component only takes effect
    after restarting the engine.

## Commit format

```
chore(engine): add <name> primary agent
```

## Final step — where the component lives

After creating and validating the primary agent, present to the user the 3
legitimate versioning stories — the builder does NOT choose on its own:

- **Option A — personal engine (default):** the primary agent stays in the
  engine config where it was created (e.g. `~/.config/opencode/agents/<name>.md`).
  Immediate personal use; versioning only if you version the config
  yourself.
- **Option B — project zone (`.golmet/`):** move it to the `.golmet/`
  zone of the golmet workspace and commit — the PROJECT's git starts versioning it and the
  whole team inherits it on clone. Recommended when the primary agent is
  specific to that product.
- **Option C — pack (distribution):** when you want to take the primary agent
  to other projects/machines/people, package it: no pack yet →
  run the `gm-pack-scaffold` skill (creates the skeleton and the remote via
  `gh repo create`); existing pack → move the component to the
  pack's `provides` and publish with `gm-pack-publish`. Community pack
  discovery: `golmet pack search <term>` (GitHub topic
  `golmet-pack`).

**Routing rule:** present the 3 options with their consequences and
ask the user (`ask` capability when available; numbered
options in plain text as an alternative) BEFORE moving/copying any file.
Never move without confirmation.

## Edge Cases

- **Name already exists**: inform and ask — overwrite, rename, cancel.
- **Primary agent without subagents**: fine — omit the table and the routing,
  keep Identity, Precedence and Behavior.
- **Subagent vs primary confusion**: a primary leads the session and has broad
  permission; a subagent is a one-off task with scoped permission. If the request is
  "an agent that does X occasionally", it is a subagent.
- **Invoked subagent does not exist**: report as "to create" — the
  `gm-workflow-builder` chains `gm-subagent-creator` before creating the
  primary (bottom-up). Never create a primary referencing a nonexistent subagent.
- **Default agent**: if the user wants the new primary to be the project's default
  agent, that is engine config
  (`default_agent`), not in the agent file — guide them.
