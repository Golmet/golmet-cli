---
name: gm-charter
description: >-
   PROJECT_CHARTER.md from the first conversation: full and simplified modes (existing projects), legado/sistema_existente/ compliance fields, repos with frozen HEAD, artifact location rule.
requires: [file, ask]
---


# gm-charter — Project Charter

Generates `PROJECT_CHARTER.md` at the product workspace root from the
first conversation with the client.

## References

- Charter contract (states, preconditions): METHODOLOGY §7.1
- Workspace layout: METHODOLOGY §2

## Reads (upstream)

- None (first document of the workspace)
- T1 writing bases of the active pack (conditional — if they exist in `packs/<pack>/domains/`): `neurociencia-atencao-leitor` v1.0.0 (attention/engagement — opening hook, self-reference "you", narrative transportation, processing fluency) and `clareza-textual` v1.0.0 (comprehension/usage — plain language, given-new order, referential ambiguity forbidden; counterweight: **clarity > informality**) — source of the writing criteria for §2 Context (IMP-024; ROUTE, DO NOT REPLICATE — cite principles, never copy content)
- Accumulated organization patterns (pack overlay, if configured in
  `golmet.yaml` — conditional): when raising the scope, consult the
  applicable patterns — especially **process** patterns (e.g.: is there a
  sibling product in the domain whose features can be adapted?)

## Generates (downstream)

- `PROJECT_CHARTER.md` (root of the `<Product>/` workspace)

## Never edits

- `golmet.index.json` — written only by the kit
- No previous document (the charter is the first document)

## Capabilities

- `ask` — collect client information (no native ask: ask in chat and
  STOP — never guess)
- `file` — create and read workspace files

## Error mode

`strict` — if the charter is not generated, the project cannot start.

## Commit format

```
docs: add project charter for <name>
```

## Question Strategy

### General rules

1. **Group related questions** — never ask one field at a time.
   Maximum of 3 question blocks for the whole intake.

2. **NEVER include "Type now", "Other" or "Custom" as an option.**
   Native ask interfaces already offer a free-text answer; without native ask,
   ask in chat in open format and STOP for the answer.

3. **For free-text fields** (project name, client, sponsor,
   context, objective): provide 2-3 illustrative examples as options
   to guide the user, not to limit them. E.g.:

   ```
   // GOOD: generic examples that guide the format
   ask:
     header: "Project name"
     options:
       - { label: "MyApp", description: "Internal management system" }
       - { label: "MyOrg", description: "Organization platform" }
   // If the user wants another name, they type it freely

   // BAD: "Type now" as an option
   // BAD: single question "What is the name?" without context
   ```

4. **For categorical questions** (project type, yes/no): provide
   real, mutually exclusive options. E.g.:

   ```
   ask:
     header: "Project type"
     options:
       - { label: "Greenfield", description: "New system, no legacy" }
       - { label: "Migration", description: "Replacement of an existing system" }
   ```

5. **Use contextual descriptions** in options — instead of "Yes"/"No",
   explain what each choice means.

### Simplified mode for existing projects

When the user already has a project with implemented or in-development
code, use this alternative flow that skips blocks 2 and 3
(context/scope and stakeholders) — they will be filled naturally
during REQUIREMENTS.md generation.

#### Detection

If the user asks for "start documentation of an existing project", "apply
GOLMET to a project that already exists", "I have ready code", "my project
is already in development", or similar, activate simplified mode.

#### Simplified flow (2 blocks at most)

**Block 1 — Quick identification** (1 question):
- Project name (with examples)
- Existing repository (URL or name)
- Is there already a REQUIREMENTS.md or other GOLMET docs? (Yes / No)

**Block 2 — Minimal context** (1 question):
- What has already been implemented (quick summary, 1-2 lines)
- What still needs documenting
- Whether there is a legacy system to document (production / legacy / new)
- Whether the product handles personal data (Yes / No — if yes,
  `compliance: true` in the charter)

#### Outcome

- Create the workspace directory `<Product>/`
- Generate PROJECT_CHARTER.md with `sistema_existente: true` in the front matter
- If there is a legacy system, recommend `gm-reverse` as the next step
- If there is not, go straight to `gm-requirements`

#### Block 1 example (simplified mode)

```
ask:
  header: "Existing project"
  question: "What is the product name and which repositories does it have?"
  options:
    - { label: "MyApp", description: "Scheduling system — repos: MyApp-API, MyApp-FE" }
    - { label: "MyOrg", description: "Platform — repos: MyOrg-App, MyOrg-Web" }
```

#### Block 2 example (simplified mode)

```
ask:
  header: "Project context"
  question: "What already exists in this project and what still needs documenting?"
  options:
    - { label: "Ready API", description: "Backend implemented, requirements and contracts still need documenting" }
    - { label: "System in production", description: "Live system, I need to document what exists for evolutions" }
    - { label: "Starting now", description: "I have an empty repo, I want to define requirements before coding" }
```

### Question blocks (3 at most — full flow)

**Block 1 — Identification and type** (1 question):
- Project name (with examples)
- Client / contracting party (free text)
- Project type (greenfield / migration / integration / documentation of an existing system)
- **Demand recorded in an external tracker** (e.g.: `#123123`) — mandatory
  if the profile uses a tracker (FULL feature; in the minimum profile record `—`)
- **Does a project repository already exist?** — if yes, record name and URL
- **Does the workspace document something that already exists?** — live
  system/in production, code already implemented (Yes / No — pure greenfield)
- **Does the product handle personal data?** — collects user/citizen data
  (registration, contact, location, payment, health...)? (Yes / No).
  **If yes, mark `compliance: true` in the charter** — trigger for the
  data protection checklist via `gm-compliance`

**Block 2 — Context and scope** (1 question):
- Problem description (free text with examples)
- Main features (short list)
- What is out of scope

**Block 3 — Stakeholders and risks** (1 question):
- Sponsor, PO, technical lead
- Important assumptions
- Perceived risks
- External dependencies and open questions (IMP-019 — completes the RAID: services/teams/systems outside §1; pending decisions with an owner)

### Project origin (repository / existing system)

If the user informs an existing repository or that the workspace documents
something already implemented (live system/in production):

1. **Record ALL repositories in §1 of the charter** — table
   `| Repo | Branch | HEAD |` (METHODOLOGY §7.1: each product repo with path,
   branch and HEAD; the HEAD is frozen at charter confirmation)
2. **Mark in §5** the option **Documentation of an existing system** (not
   pure greenfield)
3. **Recommend `gm-reverse`** — the trigger is now `legado: true`
   **or** `sistema_existente: true` in the front matter. Distinction:
   - `legado` = a system that will be **replaced/migrated**
   - `sistema_existente` = document a **live/in-production system as it is**
4. **Never create folders per layer** — if the user asks to "create the doc
   for MyApp-API", ask whether there is a frontend and create the unified
   `MyApp/` workspace

### Full Block 1 example

```
ask:
  header: "Identification"
  question: "What is the product name and the client?"
  options:
    - { label: "MyApp", description: "Scheduling system — repos: MyApp-API, MyApp-FE" }
    - { label: "MyOrg", description: "Core platform — repos: MyOrg-API, MyOrg-FE" }
```

After obtaining the answers from the 3 blocks, write the charter.
Do not invent data not provided by the user.

## Scope Rule — the Unit Is the Product

> **⚠️ FUNDAMENTAL RULE:** create ONE charter per **product**, not per
> **technical layer**. A product may have N repos (API, FE, CORE, BATCHS,
> etc.), but the business rules belong to the whole product. Never create
> `MyApp-API/` and `MyApp-FE/` as separate projects — the correct form is
> `MyApp/` with all repos listed.

### How to apply

1. If the user asks to "create the doc for API X" or "create the doc for frontend Y", ask whether it is part of a larger product
2. If yes, create the charter of the **product** (e.g.: `MyApp/`) listing all repos
3. If not (isolated project, no sibling), create it as a single product (e.g.: `Quick/`)
4. §1 of the charter must list all repos of the product

### Example

```
User: "create the doc for the MyApp API"
Skill: "Is the MyApp API part of a larger product? Is there a frontend or other components?"
User: "Yes, there is also MyApp-FE"
Skill: creates MyApp/PROJECT_CHARTER.md with §1 listing MyApp-API and MyApp-FE
```

## Workflow

1. **Detect the mode:** if the project already exists (the user mentions ready code, an existing repo, "apply GOLMET"), use **simplified mode** (2 blocks). Otherwise, use the **full flow** (3 blocks).
2. **Check whether it is a composite product:** if the user mentions API + FE (or other layers) for the same product, create ONE unified charter. Ask whether there are more components before creating.
3. Ask using the blocks corresponding to the detected mode (via `ask`; no native ask, ask in chat and STOP — never guess)
4. Create the workspace folder `<Product>/` (name of the PRODUCT, not of the layer)
5. Write `PROJECT_CHARTER.md` with all repos listed in §1
6. List the files in `<Product>/meetings/`, find the highest sequential number in the `YYYY-MM-DD-NN.md` pattern and write `<Product>/meetings/YYYY-MM-DD-NN.md` (NN = next sequential) with the summary of the collected information + questions and answers
7. **Kit checkpoint (`post-create: validate`):** after creating the charter, run `golmet validate` in the workspace and fix whatever it points out before proceeding (the charter enters with `status: draft` — legal state §7.1). Without the kit available, note the pending item "run golmet validate" for the next step.

## Template - PROJECT_CHARTER.md

```yaml
---
status: draft
# optional fields depending on answers (METHODOLOGY §7.1):
# legado: true
# sistema_existente: true
# compliance: true
---
```

> **Language rule:** documents in Brazilian Portuguese (PT-BR) by default;
> follow the client's language. Titles, descriptions, questions and charter
> content in the agreed language. Only technical identifiers (API, SOAP)
> remain in the original.

```markdown
# Project Charter — [System Name]

## 1. Identification

| Field | Value |
|---|---|
| Project name | |
| Client / contracting party | |
| Demand (external tracker, if any) | — |
| Repositories | \`repo1\`, \`repo2\` — list all repos of the product |
| Start date | DD/MM/YYYY |

### §1.1 Repos (METHODOLOGY §7.1 — HEAD frozen at `confirmed`)

| Repo | Branch | HEAD |
|---|---|---|
| ../MyApp-API | main | |

## 2. Context

[Narrative of the problem or opportunity in 1-2 paragraphs of flowing prose, in
business language — NOT a list of technical features (IMP-024).
Storytelling with a beginning (the situation that originated the project), middle
(how the client operates today and where it hurts) and end (what changes with
this project). A specific fact that does not fit the narrative (lists, numbers,
restrictions) goes to §4 Scope or §7 Assumptions]

## 3. Objective

[What the project delivers, success criterion, metrics]

## 4. Scope

In scope:

- [item]

Out of scope:

- [item]

## 5. Project type

- [ ] New system (greenfield)
- [ ] Evolution / migration of an existing system
- [ ] Third-party integration
- [ ] Documentation of an existing system (live system/in production, no migration)

**Legacy:** ✅ Yes — an existing system will be analyzed (`legado: true`)
**Legacy:** ❌ No — new project, no prior system
**Existing system:** ✅ Yes — documentation of a live/in-production system (`sistema_existente: true`)
**Existing system:** ❌ No — pure greenfield

**Compliance:** ✅ Yes — `compliance: true` (the product handles personal data — mandatory data protection checklist: `specs/COMPLIANCE.md`)
**Compliance:** ❌ No — the product does not handle personal data

## 6. Stakeholders

| Role | Name | Contact |
|---|---|---|
| PO / Business | | |
| Technical lead | | |

## 7. Assumptions

- [assumption]

## 8. Initial risks

- [risk, probability, impact, mitigation]

## 9. Dependencies and open questions (optional — IMP-019)

- [external dependency — service/team/system outside §1, with impact]
- [open question — pending decision, who decides, deadline]
```

> **§2 Context writing rule (IMP-024):** narrative in flowing prose with
> beginning-middle-end, never a list of technical features. Sources of the
> criteria (conditional — active pack): T1 `neurociencia-atencao-leitor` v1.0.0
> (attention/engagement) and T1 `clareza-textual` v1.0.0 (comprehension/usage —
> clarity > informality).

## Template — Meeting (Checkpoint)

File: `<Product>/meetings/YYYY-MM-DD-NN.md` (NN = next sequential)

```markdown
# Intake — DD/MM/YYYY

**Summary:** [concise description of the project and objectives]

## Questions and Answers

### [question]

**Answer:** [answer]
```

## Artifact Location Rule

**⚠️ ABSOLUTE RULE: GOLMET artifacts must NEVER be created in source code folders.**

### Context

In workspaces with multiple repositories (code and docs mixed), the session
may be positioned in any repo. The skill MUST detect this and
redirect the artifacts to the correct documentation folder (the **product
workspace** — `<Product>/`, which can coexist with the repos in an organization
parent folder).

### Context Detection

When starting the intake, check whether the current directory is:
- A source code repository (contains `src/`, `pom.xml`, `package.json`, `.csproj`, etc.)
- A parent folder with multiple repos (contains subfolders with project/repo names)
- A dedicated documentation folder (an existing product workspace, with `golmet.yaml`)

### Location Question (when applicable)

If the directory is NOT a dedicated documentation folder, ask:

```
ask:
  header: "Documentation location"
  question: "Where should I save the GOLMET artifacts of this project?"
  options:
    - { label: "<products-folder>/<product>/", description: "Dedicated docs workspace (recommended)" }
    - { label: "docs/<product>/", description: "docs folder inside the current repo" }
```

### Save Rules

| Scenario | Correct location |
|---------|---------------------|
| Directory is a products parent folder | `<products-folder>/<Product>/` |
| Directory is a code repo (e.g.: `MyApp-API/`) | `<products-folder>/<Product>/` (unify with the other repos of the same product) |
| Directory is already a product workspace (has `golmet.yaml`) | `<Product>/` (root — charter at the workspace root, METHODOLOGY §2) |
| Directory is an organization container (`golmet.yaml` with `container: true`) | `<container>/<Product>/` — ask which product via `ask` (section below); a cross-cutting subject is NOT a charter |

> **Reminder:** the unit is the **product**, not the layer. If the directory is `MyApp-API/` but `MyApp-FE` exists, create the `MyApp/` workspace.

### Container context (org)

If the cwd is the root of an organization container (golmet.yaml with
`container: true` — METHODOLOGY §2), detect the context BEFORE writing:

- **(a) TRANSVERSAL org subject** (not a charter) →
  it is NOT a charter — record the cross-cutting checkpoint in the working
  zone of the container's kit (METHODOLOGY §2.3, M19):
  `<container>/.golmet/meetings/` (the canonical base territory
  CONSTITUTION.md/INDEX.md belongs to gm-governance/gm-init)
- **(b) Subject belongs to a child workspace** → ask which one via `ask`
  with the container's `products:` list and create/edit the charter there
  (`<container>/<Product>/PROJECT_CHARTER.md`)
- **(c) Product not declared in the `products:`** → ask via `ask`:
  "declare the product in the container (`golmet init <product> --into <container>`)
  or treat it as cross-cutting?" — never create a charter at the container root

### Never do

- ❌ Create `PROJECT_CHARTER.md` at the root of a code repo
- ❌ Create `meetings/` at the root of a code repo
- ❌ Mix GOLMET artifacts with source code
- ❌ Assume the current directory is the correct location for docs
- ❌ Create folders split by layer (e.g.: `MyApp-API/` and `MyApp-FE/` as distinct projects)
- ❌ Write `golmet.index.json` (the kit is the only writer)

### Example of the correct flow

```
User is in: <products-folder>/MyApp-API/
User asks: "start the MyApp doc"

Skill detects: the directory is a code repo (has pom.xml)
Skill asks: "Is the MyApp API part of a larger product? Is there a frontend?"
User answers: "Yes, there is also MyApp-FE"
Skill asks: "Where to save?"
User chooses: "<products-folder>/MyApp/"

Skill creates: <products-folder>/MyApp/PROJECT_CHARTER.md
Skill creates: <products-folder>/MyApp/meetings/YYYY-MM-DD-NN.md
Skill runs: golmet validate (post-create checkpoint)
```

## Edge Cases

- **PROJECT_CHARTER.md already exists in the workspace** — do not recreate it; inform and suggest updating via `gm-requirements` (new requirements) or `gm-change-request` (change to a confirmed requirement — if available in the profile).
- **User cannot answer a field** — do not invent; record it as a pending item in the charter and proceed (the field can be filled in later).
- **Duplicate folder name** — ask for a name variation before creating `<Product>/`.
- **Workspace documents an existing system** — mark `sistema_existente: true` and recommend `gm-reverse` as the next step.
- **Client without a tracker demand** — record `—` (not informed) instead of leaving it empty.
- **Operator unsure about personal data** — do not mark `compliance: true` by omission; record it as a pending item in the charter and recommend `gm-compliance` to decide with the checklist.
- **Existing project without REQUIREMENTS.md** — activate simplified mode; go straight to `gm-requirements` after the charter.
- **Existing project with a partial REQUIREMENTS.md** — activate simplified mode; recommend `gm-requirements` for merge incremental.
- **Directory is a source code repo** — NEVER create GOLMET artifacts at the root. Ask for the location or suggest `<products-folder>/<Product>/`.
- **User asks to create per layer (API/FE)** — ask whether it is part of a larger product. If yes, create the unified product. If not (isolated project), create it as a single product.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-create: validate` checkpoint depends on the golmet kit being available in the workspace. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" and the pending item is noted for the next step.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-charter` published in the kit covers the essential flow. This FULL
edition preserves the INTEGRAL twin (no minimum step removed) and adds the
FULL extras of the pipeline (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum had already consolidated the FULL content of the source.
