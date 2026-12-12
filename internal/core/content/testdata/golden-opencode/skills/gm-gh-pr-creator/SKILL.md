---
name: gm-gh-pr-creator
description: >-
   Creates GitHub Pull Requests from a feature branch, linking the issue, with a standard template (covered RNs, test checklist, review). Gate: a task WITHOUT gm-dev-reviewer approval does NOT open a PR. The branch gate's branch-base (IMP-088) is the source of the base. Tracker capability FULL-only.
requires: [file, shell, ask, tracker]
degrades: [edit, write]
---


# gm-gh-pr-creator — GitHub Pull Request creation (`tracker` capability)

**`tracker` capability (FULL-only):** all tracker content (PRs,
remote branches, linked issues) is gated — engines without the tracker
capability do not run this skill; routing stays with
`gm-github-orchestrator`.

Creates PRs on GitHub with a standard template, linking the source issue
and including a quality checklist.

## Pre-conditions

- `gh` CLI installed and authenticated (`gh auth status`)
- Feature branch already pushed (`git push origin feature/<slug>`)
- Module feature folder available (source of the PR body — see Reads)
- Related issue number (optional but recommended)
- **Task approved by `gm-dev-reviewer`** — `approve` verdict informed
  in the delegation (or front matter `reviewed: true` in Feature.md). A task without
  review approval does NOT open a PR — return to `gm-dev` to run the
  formal review

## Reads (upstream)

- `branch-base` confirmed by the operator in the `gm-dev` branch gate
  (IMP-088) and informed in the delegation — preferred source of the PR base
- Repository state (current branch, commits)
- Module feature folder (IMP-035/037/040) — `delivery/<YYYY-MM>/RN-NNN*/RN-NNN — Analise-Funcional.md` (BODY content: description, behavior) and `RN-NNN — Analise-Tecnica.md` (**RNs** field, main issue, references). Since the title is variable, ALWAYS resolve by glob of the FOLDER prefix — NEVER build the exact name: glob `delivery/<current YYYY-MM>/RN-NNN*` (must return 1 folder; more than 1 → ask; 0 → next step) → previous sprints (most recent sprint folder) → legacy fallbacks (flat file pre-IMP-040; `delivery/RN-*.md` pre-IMP-035; `TASKS*.md` pre-IMP-032 — in those, extract RNs and description from the file itself)
- ISSUES_CREATED.md (if it exists, to link issues)

## Generates (downstream)

- PR on GitHub via `gh pr create`

## Never edits

- Source code
- Module artifacts
- Existing issues

## Tools

- `shell` (gh CLI — `gh pr create`, `gh pr view`)
- `ask` (confirm before creating)

## Error mode

`interactive` — if `gh` is not available, abort and guide.
If the branch has no push, abort and guide `git push`.

## Edge Cases

- **Task without review approval:** `gm-dev-reviewer` verdict absent or `request-changes` (no `reviewed: true`) → **refuse** to open the PR and return to `gm-dev` for formal review — never open an unreviewed PR.
- **Branch with no new commits vs. base:** empty `git log base..head` → abort — an empty PR is not created; guide to commit/push first.
- **`gh` CLI without auth (`gh auth status` fails) or not installed:** abort and refer to `gm-gh-setup` before retrying.
- **PR already existing for the branch:** `gh pr view feature/<slug>` returns an open PR → do not duplicate; report the existing URL and stop.
- **Informed `branch-base` does not exist on the remote:** do not fall back to `main` by inference — confirm with the operator (IMP-088) before creating.
- **Feature folder not found (glob returns 0):** abort with guidance to regenerate via `gm-taskspec` — never assemble a PR body without a functional source.

## Workflow

### Step 1 — Gather context

```bash
git branch --show-current
git log --oneline -5
```

### Step 2 — Assemble the PR body

The functional content comes from the feature folder files:

```markdown
## Description
<"What this delivery does" from RN-NNN — Analise-Funcional.md>

## RNs covered
- RN-XXX ✅ (**RNs** field of the main issue in RN-NNN — Analise-Tecnica.md)
- RN-YYY ✅

## Review
Approved by @gm-dev-reviewer (verdict: approve — `reviewed: true`)

## Docs updated in the cycle
<list of specs/glossaries artifacts touched by the executor in Step 9
(from the task report) — or "None", with justification>

## Checklist
- [ ] Tests green (`cargo test` / `mvn verify` / `ng test`)
- [ ] Lint passed (`cargo clippy` / `mvn checkstyle` / `ng lint`)
- [ ] Code follows stack standards
- [ ] Living docs updated only in affected sections (specs/glossaries) — REQUIREMENTS/DECISIONS untouched
- [ ] No spec was edited
- [ ] (if UI) Screenshots attached
- [ ] (if DB) Versioned migration

## Related issue
Closes #<number>

## Notes
<observations, decisions, pending items>
```

### Step 3 — Determine target branch and confirm

Determine the base in this order (IMP-088):
1. **Confirmed `branch-base` (preferred source):** base confirmed
   by the operator in the `gm-dev` branch gate and informed in the
   delegation — use it without re-inferring.
2. **Fallback (field absent):** legacy executor rule — compare
   `git log -1 --format=%ci main` and `git log -1 --format=%ci dev` — the
   most recent is the target; without `dev`, use `main`. Never hardcode `main`
   by default.

Use `ask` to display the summary and confirm:

- Repo: `<org>/<repo>`
- Base: `<determined target>`
- Head: `feature/<slug>`
- Title: `<feature title (RN-NNN)>`
- Body: (show summary)

### Step 4 — Create PR

```bash
gh pr create \
  --repo "<org>/<repo>" \
  --base "<target determined in Step 3>" \
  --head "feature/<slug>" \
  --title "<title>" \
  --body "<body>"
```
