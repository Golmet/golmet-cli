---
name: gm-subagent-creator
description: >-
   Creates a new workflow subagent (agents/<name>.md, mode: subagent). Collects the purpose, defines the permission scope by least privilege (4 profiles), generates the complete prompt and validates the front matter against the schema. Invoked skills verified with glob — missing ones become "skill to create" for the builder to chain.
requires: [file, write, glob, grep, ask, skill]
degrades: [webfetch]
---


# gm-subagent-creator — Subagent Creation

Creates `agents/<name>.md` (in the engine config directory) — a complete
subagent, ready to use, following the pattern of the workflow subagents
(next, progress, cr-propagation-guard, etc.).

## Differentiation

| Skill | Creates |
|-------|------|
| `gm-subagent-creator` | Subagent (`mode: subagent`) — one-off task, invoked via `@name` |
| `gm-primary-agent-creator` | Primary agent (`mode: primary`) — main session, broad permission |
| `gm-skill-creator` | Skill (`SKILL.md`) — on-demand reference knowledge |

## Reads (upstream)

- `AGENTS.md` (engine config) — workflow conventions
- `ARCHITECTURE.md` (engine config) — delegation map (skills per domain, to infer dependencies)
- `registry.yaml` — canonical manifest
- `agents/<example>.md` — style patterns (e.g.: next.md, cr-propagation-guard.md)
- Skill `customize-opencode` — front matter schema (allowed fields, modes, permissions)

## Generates (downstream)

- `agents/<name>.md` — the subagent
- Updates `registry.yaml` and the primary agents (`gm-req.md`, `gm-doc.md`, `gm-dev.md`) — subagent table (done by `gm-workflow-builder`)
- Updates `ARCHITECTURE.md` — diagram (done by `gm-workflow-builder`)

## Never edits

- No module artifact, no other agent, no code.

## Tools

- `ask` (collect requirements, confirm plan)
- `glob` (check name collision)
- `file` (examples, AGENTS.md, customize-opencode)
- `write` (create the subagent file)
- `skill` (load customize-opencode)

## Error mode

`strict` — a subagent with invalid front matter breaks the engine startup.

## Requirements questionnaire

### Block 1 — Identification (1 question via `ask`)

- **Name** (e.g.: `gm-coverage-audit`). Rules: lowercase-hyphen, ≤ 64
  chars, `gm-` prefix (workflow) or the project prefix, unique (check
  with `glob` in the config agents directory).
- **Purpose** (1-2 sentences: what it does, what it is for).

### Block 2 — Behavior (1 question)

- **What it does**: input (what it reads), output (what it generates), decision (algorithm).
- **Permission scope** — choose one of the profiles:

| Profile | Typical use | Permission |
|--------|-----------|-----------|
| **Read-only** | Diagnosis, recommendation, dashboards (next, progress) | read/glob/grep allow; edit/write/shell deny |
| **Restricted write** | Guard that persists 1 specific file (cr-propagation-guard) | edit/write `ask` (string) + target-path policy in the prompt body; shell deny |
| **Orchestrator** | Routes to skills (gm-azure-orchestrator) | read/glob/grep allow; edit/write ask or deny; shell ask |
| **Config write** | Edits the workflow's own configuration (gm-workflow-improver) | edit/write `ask` (string) + policy restricting to the engine config in the body; shell deny |

- **Skills the subagent invokes** (mandatory for orchestrators and
  subagents that run skills): list the skills the subagent will
  load via the `skill` capability to fulfill the function. Check
  `ARCHITECTURE.md` §3 (skills per domain) to select the
  existing ones. **Verify each one's existence with `glob`** in
  the config skills directory. If any does not exist, report it as
  **"skill to create"** — `gm-workflow-builder` decides whether to chain the
  `gm-skill-creator` (Phase 4 of its flow).

### Block 3 — Registration (1 question)

- Confirm whether it will be registered in `registry.yaml`, the primary agents and `ARCHITECTURE.md` (default: yes).

## Template — agents/<name>.md

```markdown
---
name: gm-<name>
description: >-
  <description in 1-3 lines: what it does + when to invoke. Front-load
  keywords and file names the user will likely say.>
mode: subagent
temperature: 0.1
permission:
  read: allow
  glob: allow
  grep: allow
  skill: <allow if it invokes skills; otherwise omit>
  edit: <allow|deny|ask>
  write: <allow|deny|ask>
  bash: <deny|ask>
---
You are **GOLMET <Formatted Name>**. <purpose in 1-2 sentences>.

## Principles

1. <principle 1>
2. <principle 2>

## Reads (upstream)

- <what this subagent reads — paths and formats>

## Generates (downstream)

- <what this subagent generates/persists>

## Never edits

- <what is out of scope>

## Available skills (if it invokes skills)

| Skill | When to use |
|-------|-------------|
| `gm-<skill-1>` | <when> |
| `gm-<skill-2>` | <when> |

## Available tools

- `read` — <for what>
- `glob` — <for what>
- `grep` — <for what>
- `skill` — <for what: load the skills listed above>
- `ask` — <for what>

## Algorithm

### Step 1 — <step name>

<detailed instruction with verifiable criteria>

### Step 2 — <step name>

<detailed instruction>

## Output format

```text
═══ gm-<name> — <title> ═══
<structured output>
```

## Edge Cases

- **<case>**: <behavior>
```

### Template rules

1. **Front matter**: `name` (required, matches the file name),
   `description` (required, effective), `mode: subagent`, `temperature: 0.1`
   (precision subagents) or 0.2 (creative ones). Extra fields only if
   necessary (`model` to delegate to a specific model).
2. **Permissions**: least privilege. `edit`/`write` are **never** broad `allow`
   for a subagent — always a STRING value (`allow`/`ask`/`deny`). The destination
   restriction is POLICY in the prompt body (e.g.: "write only to
   quality/") — NEVER a path-object in the front matter
   (`{path: allow, "*": deny}`): the runtime does NOT enforce per-pattern allow
   (evidence: a local pilot skill, 11/29/2026 — write denied at runtime
   despite the path allow). Live example: `gm-reverse-orchestrator`
   (`edit: ask` + `write: ask` + restricted-layer policy in the body).
3. **Forbidden front matter**: NEVER use `tools:` in the front matter — this
   field **does not exist** in the engine schema. The correct field is
   `permission:` with `allow`/`deny`/`ask` granularity in plain string
   values. If you see `tools:` in any external example, ignore it — it is a
   pattern from another framework.
4. **Body heading**: the tools section in the prompt body MUST be
   `## Available tools` (informative) — never `## Tools`. The real
   enforcement is in the `permission:` of the front matter.
5. **Prompt**: always in the template sections (Principles, Reads/Generates/Never
   edits, Available tools, Algorithm, Output format, Edge Cases). English.
6. **Verifiable Algorithm**: each step has a concrete criterion — never
   a vague instruction like "document it well".

## Workflow

1. Load `customize-opencode` (skill) to validate the front matter shape.
2. Collect requirements with the questionnaire (3 blocks, 1 question each — never
   field by field).
3. Check name collision with `glob` in the config agents directory.
4. **Verify the invoked skills** (if the subagent invokes skills): `glob`
   in the config skills directory for each skill listed in Block 2.
   Missing ones → report as "skill to create" (the builder chains the
   `gm-skill-creator`). If the subagent invokes skills, the front matter must
   have `skill: allow`.
5. Write `agents/<name>.md` with the complete template
   (filled in, not placeholder).
6. Validate the front matter: `name` ≤ 64 chars lowercase-hyphen; `description`
   present; `mode: subagent`; permissions with least privilege; `skill:
   allow` if it invokes skills.
7. **Validation gate (mandatory)** — run the "Checklist for a New
   Subagent" from the workflow CHECKLISTS.md against the created file (front
   matter, permissions without machine paths, sections, existing invoked
   skills, registration). Result (PASS + verified items / FAIL +
   violations) goes in the "Validation" section of the IMP. A violated mandatory item
   blocks the closing.
8. Display the content for user review (read + summary in the reply).
9. Inform that `gm-workflow-builder` will do the registration in
   `registry.yaml`, `ARCHITECTURE.md` and the primary agents and that the
   component only takes effect after restarting the engine.

## Commit format

```
chore(engine): add gm-<name> subagent
```

## Final step — where the component will live

After creating and validating the subagent, present the user with the 3 legitimate
versioning stories — the builder does NOT choose alone:

- **Option A — personal engine (default):** the subagent stays in the engine
  config where it was created (e.g.: `~/.config/opencode/agents/<name>.md`).
  Immediate personal use; versioning only if you version the config
  yourself.
- **Option B — project zone (`.golmet/`):** move it to the `.golmet/` zone
  of the golmet workspace and commit — the PROJECT's git starts versioning it and the
  whole team inherits it when cloning. Recommended when the subagent is specific
  to that product.
- **Option C — pack (distribution):** when you want to take the subagent to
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
- **Subagent without skills**: directly executable function (reads artifacts,
  diagnoses) — omit the "Available skills" section and do not force `skill: allow`.
- **Nonexistent invoked skills**: report as "skill to create" — never
  register a broken reference; `gm-workflow-builder` closes the chain
  (bottom-up) before the registration.
- **Ambiguous permission profile**: if the function writes module artifacts,
  revalidate — an execution subagent edits repo code; a workflow
  subagent edits only config; whoever writes REQUIREMENTS/specs is a domain
  skill, not a creator.
