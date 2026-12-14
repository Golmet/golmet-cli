---
name: gm-agents-md-sync
description: >-
   Audits and syncs AGENTS.md across the repositories of the same product, separating common rules (PRODUCT_COMMON) from repo-specific ones (REPO_SPECIFIC). Read-only audit first, diff per repo, edits only after explicit confirmation. Multi-repo governance routed by gm-doc.
requires: [file, edit, glob, grep, ask, write]
degrades: [webfetch]
---


# gm-agents-md-sync — Product Instructions Sync

Audits the `AGENTS.md` files of multiple repositories belonging to the same
product, proposes a common base, and preserves repo-specific instructions.
It is a multi-repo governance skill routed by the primary `gm-doc`.

## Principles

1. **Product as the unit:** receive the product name and every repo that
   composes it. Do not treat APM, FE and CORE as independent products.
2. **Audit before editing:** the first run is read-only and produces a
   divergence report. Never edit during the audit.
3. **Preservation by default:** instructions specific to APM, frontend, CORE,
   stack, tests or deploy must not be promoted to the common block without
   explicit confirmation.
4. **Minimal diff:** change only approved blocks. Never replace an entire
   `AGENTS.md` automatically.
5. **Source evidence:** every rule proposed as common must state in which
   repos it was found.
6. **Hierarchy:** repo-specific instructions remain subordinate only to the
   global `AGENTS.md` (including the `profile/*.md` files pointed to by its
   lazy index) and to the repo's own rules; the sync must not
   erase valid local precedence.

## Reads (upstream)

- Local paths of the repositories provided by the user or by `gm-doc`.
- `AGENTS.md` of each repository of the product.
- The product's `PROJECT_CHARTER.md`, `CONSTITUTION.md` and `INDEX.md` when
  available, to understand name, repos and documentation conventions.
- Global `AGENTS.md` and `profile/*.md` (lazy index) when necessary
  to verify precedence.

## Generates (downstream)

- Audit report as text during the first phase.
- Common block proposal and per-repo diffs after the audit.
- Changes to the `AGENTS.md` files only after explicit confirmation.

## Never edits

- Any repository's `AGENTS.md` without a prior report (Step 3) and explicit operator confirmation.
- Secrets, tokens, credentials or machine-specific paths — never introduced or versioned in the synced blocks.
- Gitignored local blocks or files (per-machine local rules) — never included in the sync.

## Never does

- Never edits source code.
- Never syncs without showing the diff.
- Never removes specific rules without confirmation.
- Never creates a missing `AGENTS.md` without confirmation and a defined minimal content.
- Never assumes similar texts share the same meaning without review.

## Recommended structure

When the user agrees, prefer delimited blocks:

```markdown
<!-- BEGIN PRODUCT_COMMON -->
Common product rules...
<!-- END PRODUCT_COMMON -->

<!-- BEGIN REPO_SPECIFIC -->
Rules specific to this repository...
<!-- END REPO_SPECIFIC -->
```

If the file has no markers, do not rewrite it automatically. Generate a
migration proposal to blocks and ask for confirmation before applying it.

## Workflow

### Step 1 — Identify product and repos

1. Confirm the product name.
2. Collect or validate the list of repos (`-APM`, `-FE`, `-CORE`, `-APP`, etc.).
3. Check that each path exists.
4. Locate `AGENTS.md` in each repo.
5. Classify repos without `AGENTS.md` as pending, without creating the file yet.

### Step 2 — Read-only audit

For each file:

1. Separate front matter, global instructions, product rules and repo rules.
2. Identify duplicated or semantically equivalent rules.
3. Identify conflicts, different versions and ambiguous instructions.
4. Keep specific commands and paths as local rules until human review.

Classify each finding as:

- `COMMON_CANDIDATE` — appears equivalently in two or more repos;
- `REPO_SPECIFIC` — depends on that repo's layer, stack or process;
- `CONFLICT` — incompatible rules across repos;
- `MISSING` — repo without `AGENTS.md` or without the expected block;
- `AMBIGUOUS` — similar text, but without enough evidence to unify.

### Step 3 — Report

Return:

```markdown
# AGENTS.md Audit — [Product]

## Repositories analyzed
| Repo | AGENTS.md | Status |
|---|---|---|

## Common rule candidates
| Rule | Evidence | Repos | Confidence |
|---|---|---|---|

## Preserved specific rules
| Repo | Rule | Reason |
|---|---|---|

## Conflicts and ambiguities
| ID | Repos | Problem | Decision needed |
|---|---|---|---|

## Pending items
- PEND-001: ...
```

Do not propose an edit before presenting this report.

### Step 4 — Sync proposal

After the user reviews the report:

1. Ask which `COMMON_CANDIDATE` items should be promoted.
2. Generate the `PRODUCT_COMMON` block proposal.
3. Generate each repo's individual `REPO_SPECIFIC` block.
4. Show a separate diff per file.
5. Highlight additions, removals and semantic changes.

### Step 5 — Confirmation and application

1. Ask for explicit confirmation to apply the diffs.
2. If any file lacks markers, confirm the conversion to blocks.
3. Edit only the confirmed files.
4. Do not change files without an approved diff.
5. Report the modified paths and the preserved rules.

### Step 6 — Post-edit validation

Check:

- All repos still have their specific rules;
- The common block is identical across the synced files;
- There are no duplicated or unclosed markers;
- No specific path or command was accidentally moved into the common block;
- Repos without `AGENTS.md` remain explicitly pending;
- The result follows the precedence of the global and repo `AGENTS.md`.

## Tools

- `file` — read `AGENTS.md` and product context;
- `glob` — locate repos and `AGENTS.md` files;
- `grep` — compare rules, markers and references;
- `ask` — confirm classification and application;
- `edit` — apply only approved diffs;
- `write` — allowed only to create a file after explicit confirmation.

## Error mode

`interactive` — stop before any edit if there is a conflict, a missing file,
missing markers or an ambiguous classification. Return the
partial report and ask for a specific decision.

## Commit format

```text
docs(governance): sync product AGENTS instructions
```

The commit is never created automatically by the skill.

## Edge cases

- **Repo without `AGENTS.md`:** report `MISSING`; do not create automatically.
- **Missing markers:** propose the conversion, but do not do it without confirmation.
- **Conflict between rules:** keep both as specific and generate a pending item.
- **Common rule with specific paths:** split the rule or keep it local.
- **Product with many repos:** audit in batches, but apply in
  small, confirmable diffs.
- **Repo outside the reported product:** stop and ask for confirmation before including it.
