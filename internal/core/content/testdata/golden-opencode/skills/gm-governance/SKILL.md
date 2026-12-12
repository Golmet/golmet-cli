---
name: gm-governance
description: >-
   Reviews CONSTITUTION.md and PRODUCT_GOAL.md. Low frequency — only when the product principles need updating. Does not create from scratch, only reviews the existing. Use when the user asks for "revisar CONSTITUTION", "atualizar princípios do produto", "governança do workflow" or "revisar PRODUCT_GOAL".
requires: [file, edit, glob, grep, ask]
---


# gm-governance — Product Governance

Reviews `CONSTITUTION.md` and `PRODUCT_GOAL.md` at the root of the current module's product workspace when the product
principles or workflow conventions need updating.

## References

- CONSTITUTION.md: root of the current module's product workspace (detected by the session — never hardcode, IMP-016)
- Skill registry: `registry.yaml` (OpenCode config root — source of truth, IMP-027)

## Reads (upstream)

- `CONSTITUTION.md` at the root of the product docs repo (to be reviewed)
- `PRODUCT_GOAL.md` at the root of the product docs repo (if it exists, to be reviewed)
- `registry.yaml` (to check whether new skills need conventions)

## Generates (downstream)

- `CONSTITUTION.md` at the root of the product docs repo (review, not creation)
- `PRODUCT_GOAL.md` at the root of the product docs repo (review, not creation)

## Never edits

- No project-specific document

## Tools

- `read` (read CONSTITUTION.md, PRODUCT_GOAL.md, registry.yaml)
- `write` (update CONSTITUTION.md, PRODUCT_GOAL.md)
- `question` (propose changes, obtain approval)

## Error mode

`skip` — if it fails, logs a warning. Governance blocks no flow.

## Commit format

```
docs: update governance documents
```

## Workflow

1. Read the current CONSTITUTION.md and PRODUCT_GOAL.md
2. Read registry.yaml — identify new skills that may need conventions
3. Propose changes using `question`
4. Only after approval, write the changes

## Template

No template — this skill reviews existing documents, it does not create new ones.

## Edge Cases

- **New skill without a matching convention in CONSTITUTION.md**: propose the convention via `question` before writing — do not fix the skill to bypass the convention.
- **Proposed change conflicts with an existing principle**: present the conflict to the user; changing the principle requires explicit approval before writing.
- **PRODUCT_GOAL.md does not exist**: do not create from scratch — the skill only reviews the existing; report the absence.
- **A CONSTITUTION.md change impacts existing skills**: list in the proposal which skills/behaviors are affected, for re-run or later correction.
