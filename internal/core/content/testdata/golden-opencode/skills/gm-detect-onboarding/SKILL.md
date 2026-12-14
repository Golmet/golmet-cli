---
name: gm-detect-onboarding
description: >-
   Read-only onboarding diagnostic skill: checks 5 criteria (suppression flag, readable AGENTS.md, populated projeto-padrao block, existing projects, charter count) and returns SUPRIMIDO/MÁQUINA NOVA/SEM PROJETOS/OPERANDO. Invoked automatically by the primaries on the session's 1st turn.
requires: [file, glob]
degrades: [shell]
---

# gm-detect-onboarding — Onboarding Diagnostics

Read-only skill that diagnoses whether the operator needs onboarding on the first
turn of the session. Replaces the duplicated inline block in the 4 primary agents
(gm-req, gm-doc, gm-dev, gm-devops).

## Reads (upstream)

- Engine-global `AGENTS.md` — `<!-- projeto-padrao -->` block
- `<workspace_docs>/**/PROJECT_CHARTER.md` — existing modules — the glob base is the `workspace_docs` declared in the `<!-- projeto-padrao -->` block of the AGENTS.md (that is where the PROJECT_CHARTER.md files live, one per module of the documentation repository); do NOT glob from `diretorio_projetos` — it sweeps the entire parent folder and returns matches from other products
- `.no_onboarding` flag in the engine config directory — suppression flag (if it exists)

## Generates (downstream)

- Chat diagnosis: "SUPPRESSED" | "NEW MACHINE" | "NO PROJECTS" | "OPERATIONAL"
  + evidence (which criterion failed/passed).

## Never edits

- Any file — the skill is exclusively read-only.
- `.no_onboarding` flag — the orchestrator touches it upon receiving a decline.

## Tools

- `file` — read AGENTS.md and `.no_onboarding`
- `glob` — discover PROJECT_CHARTER.md
- Shell allowed only: `Test-Path` for `.no_onboarding`

## Algorithm

5 criteria evaluated in order:

1. **Suppression flag active?** `.no_onboarding` in the engine config exists and was
   modified < 30 days ago? → return **SUPPRESSED** — do not offer onboarding.
   The operator may request it manually.
2. **AGENTS.md readable?** `<!-- projeto-padrao -->` block present?
3. **Block has a value?** projects directory populated?
4. **Projects exist?** `glob <workspace_docs>/**/PROJECT_CHARTER.md` returns 1+?
   (glob base = the `workspace_docs` from the `<!-- projeto-padrao -->` block, not `diretorio_projetos`)
5. **Charter count?** how many modules exist?

> Batch (performance): the `Test-Path` of the `.no_onboarding` flag (criterion 1) and the
> glob of charters (criteria 4-5) are independent — they may run in parallel
> in the same turn; verdict evaluation stays in order 1 → 5.

### Verdict

| Result | Condition | Action |
|-----------|----------|------|
| SUPPRESSED | `.no_onboarding` flag < 30 days | Do not offer. Operator invokes manually. |
| NEW MACHINE | AGENTS.md missing or without projeto-padrao block | Offer onboarding (area 1 → 2) |
| NO PROJECTS | Block ok, 0 PROJECT_CHARTER.md | Offer onboarding (area 2 → 3) |
| OPERATIONAL | 1+ charters | Do not offer automatic onboarding. Normal flow. |

## Error mode

`warn` — if AGENTS.md is not readable, treat as NEW MACHINE (safe default).
If the glob fails, treat as NO PROJECTS (does not block onboarding).

## Edge Cases

- **Expired `.no_onboarding` flag** (> 30 days) → ignore the flag and re-evaluate the
  other criteria from scratch.
- **Operator requested onboarding manually** → call the orchestrator directly;
  this skill stays out of the manual path.
- **Corrupted flag** (empty file or invalid dates) → treat as expired
  and re-evaluate.

## Output format

```text
gm-detect-onboarding: <SUPPRESSED | NEW MACHINE | NO PROJECTS | OPERATIONAL>
Suppression flag: <active/expired/absent>
AGENTS.md: <ok/missing/no-block>
PROJECT_CHARTERs: <N>
```
