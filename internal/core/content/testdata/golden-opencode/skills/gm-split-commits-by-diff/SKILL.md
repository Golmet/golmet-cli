---
name: gm-split-commits-by-diff
description: >-
   Turns a mixed working tree into clean, scoped commits: grouping plan by intent before touching the index, staging by explicit paths (never git add -A), Conventional Commits messages in the repo's style. Safety rules: never rewritten history, never secrets, never an empty commit.
requires: [file, shell]
degrades: [edit, write, webfetch]
---


# gm-split-commits-by-diff — Organize Commits by Subject

Use this skill to turn a mixed working tree into clean, scoped
commits. Triggers: "split commits", "separate commits", "commits
separated", "commits by subject", "organize commits" — whenever the
working tree has mixed changes that should be committed in logical
groups.

## Reads (upstream)

- Working tree state of the target repo: `git status` and `git diff` (includes `git diff --cached`).
- Recent commit history of the target repo, to align the message style.

## Generates (downstream)

- Commit plan grouped by subject (intent), presented before touching the index.
- Atomic commits in the target repo — staging by explicit paths (`git add <file>` / `git add -p`) and Conventional Commits messages in the repo's style.

## Never edits

- File contents — acts only on the index/staging and the commit messages.
- `git add -A` / `git add .` — staging always by explicit paths.
- Push without the operator's explicit request (same as history rewriting and destructive commands).

## Error mode

- Conflicts/unmerged paths or working tree with ongoing conversations → ABORTS without committing and reports to the operator.
- If there are no real changes → reports "nothing to commit" and stops (never creates an empty commit).

## Outcomes

- Produce a commit plan before touching the index.
- Keep each commit focused on one intent (feature, fix, refactor, docs, test, chore).
- Preserve user changes while avoiding accidental staging.
- Create clear commit messages that explain why each commit exists.

## Safety Rules

- Never run destructive git commands (`reset --hard`, `checkout --`, force push) unless the user explicitly asks.
- Never rewrite history (`commit --amend`, rebase) unless the user explicitly asks.
- Never commit secrets or credential-like files (`.env`, key files, token dumps).
- If pre-commit hooks modify files, include those modifications in a new commit unless the user asks otherwise.
- If there are no real changes, do not create an empty commit.

## Workflow

### 1) Inspect the repository state

Run these first:

```bash
git status --short
git diff
git diff --cached
git log -n 12 --pretty=format:"%h %s"
```

Understand:

- Which files are changed and whether they are staged or unstaged.
- Whether the changes represent one concern or multiple concerns.
- The repository's commit message style.

### 2) Build a commit grouping plan

Create a grouping proposal before staging:

- Group by intent, not only by file path.
- Keep dependent changes together when splitting would break tests/build.
- Prefer 2-6 commits for a medium mixed diff. Avoid over-splitting tiny edits.

For each proposed group, define:

- Group name (short)
- Files/hunks included
- Rationale (why this grouping is coherent)
- Commit message draft

If one hunk belongs to a different intent than the rest of the file, use patch staging.

### 3) Stage only the intended changes for one group

Default staging strategy:

- Full-file stage when the file is single-intent: `git add <file>`
- Hunk-level stage when the file is mixed-intent: `git add -p <file>`

If interactive hunk selection is unavailable in the runtime, use this fallback:

1. Stage the full file.
2. Unstage unintended hunks or file parts with `git restore --staged` for specific files.
3. Iterate until `git diff --cached` matches the current group exactly.

### 4) Commit the current group

Commit with a concise message aligned to the repo style.

Message guidance:

- First line: short imperative summary.
- Optional body: 1-2 lines explaining why.
- Prefer semantic prefixes only if the repository already uses them.

Example styles:

- `fix(auth): avoid duplicate refresh token writes`
- `refactor(blog): extract locale normalization helper`
- `docs: clarify cache invalidation workflow`

### 5) Validate and continue

After each commit:

```bash
git show --stat --oneline -1
git status --short
```

Then repeat staging and commit for the next group until complete.

### 6) Final verification

- `git log --oneline -n <N>` shows the commits in the approved plan
- `git status` clean (no forgotten staging)
- No sensitive file committed (final check against the Safety Rules)
