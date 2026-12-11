---
name: gm-gh-setup
description: >-
   GitHub CLI (gh) configuration wizard for the workflow — verifies installation, authenticates via gh auth login and validates access to the profile's GitHub org (`org_github` in `profile/client-profile.md` — IMP-103/IMP-105). Idempotent and executed on demand; delegated by gm-setup. Use when the user asks for "configurar gh", "setup do gh", "autenticar github cli", "instalar gh" or "onboarding github".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-gh-setup — GitHub CLI Setup Wizard

Sets up the `gh` CLI on a machine: ensures installation, authentication and
access to the profile's GitHub org (`org_github`). Precondition of the skills `gm-gh-issue-creator`
and `gm-gh-pr-creator` (and of `@gm-github-orchestrator`). Idempotent —
can be re-run; already-complete steps are skipped.

## Problem context it solves

The workflow's GitHub ecosystem depends on the `gh` CLI being installed and authenticated,
but there was no setup skill: `gm-gh-issue-creator`/`gm-gh-pr-creator`
only aborted with "guide the user through `gh auth login`", and `gm-setup` did
not validate `gh` in Step 6 nor delegate to a GitHub setup.

## Reads (upstream)

- Output of `gh --version` — installed?
- Output of `gh auth status` — active authentication? current org?

## Generates (downstream)

- Textual validation report (does not persist a file)
- Authenticated state of the `gh` CLI (side effect: `gh auth login`)

## Never edits

- Kit-generated agents and skills (`agents/gm-*.md`, `skills/gm-*/SKILL.md`) — cache of `golmet install`, never hand-edited
- Workflow module artifacts (REQUIREMENTS, TASKS, etc.)
- `AGENTS.md` / `opencode.jsonc` — this setup does not touch the OpenCode config
- Remote — never commits or pushes

## Tools

- `bash` (validation: `gh --version`, `gh auth status`; `gh auth login` is interactive)
- `question` (ask whether to install/authenticate when absent)
- `read` (optional: read the `<!-- repositorios -->` block in AGENTS.md for org context)

## Error mode

`warn` — failed validations do not block wizard completion:
they enter the report as ⚠️ with remediation guidance. Only `strict`
on the minimal final validation (without `gh` installed, it reports a clear failure and
guides installation before finishing).

## Commit format

None — this wizard does not edit versioned artifacts and never commits.

## Algorithm

### Synchronous flow (mandatory)

```
Step 1 → Step 2 → Step 3 → Step 4 → Step 5
              ↓           ↓           ↓
           [skip]     [skip]     [skip]
```

### Step 1 — Detect current state

```bash
gh --version 2>&1
gh auth status 2>&1
```

Build the diagnosis:

| Item | Source | Expected state |
|------|-------|----------------|
| `gh` installed | `gh --version` | version >= 2.x displayed |
| Authenticated | `gh auth status` | `Logged in to github.com` |
| Org/access | `gh auth status` / `gh api user` | access to the profile's `org_github` org |

Display the diagnosis before changing anything.

### Step 2 — Installation (if absent)

If `gh --version` fails:

- **Windows:** `winget install --id GitHub.cli -e`
- **macOS:** `brew install gh`
- **Linux (Debian/Ubuntu):** follow the official docs (GitHub CLI `apt` repo)

After installing, ask for confirmation to revalidate (`gh --version`). If still
absent (PATH not updated), guide restarting the terminal/session and
record ⚠️ in the report.

### Step 3 — Authentication (if absent)

If `gh auth status` fails:

```bash
gh auth login --web
```

Preferred flow: **GitHub.com → HTTPS → Login with a web browser**.
`gh` will display a one-time code and open the browser — the wizard guides the
user to complete it there. Wait for completion and revalidate with `gh auth status`.

### Step 4 — Validate the profile's org (`org_github`)

```bash
gh api user --jq .login
gh api orgs/<org-from-profile> --jq .login 2>&1
```

- If the org responds 200 → access OK.
- If 404/403 → the authenticated user does not have access to the
  profile's `<org_github>` org; guide requesting access from the org admin and
  record ⚠️.
- Org source: `profile/client-profile.md` (`org_github`, IMP-103/IMP-105) —
  the skill only validates; it does not change the `gh` global config. Without a profile,
  ask the operator for the org (grouped question).

### Step 5 — Final report

```text
═══ gm-gh-setup — <RESULT> ═══

✅ gh installed: <version>
✅ Authenticated: <login> @ github.com
✅ Org <org_github from the profile>: access confirmed | ⚠️ No access — request it from the admin

🔍 Validation:
| Check | State | Note |

Suggested next step: @gm-github-orchestrator for issues/PRs,
or continue gm-setup (Step 6 — environment validation).
```

## Edge cases

- **Re-run (idempotent):** items already OK are skipped; nothing is redone.
- **`gh` installed but outdated:** report the version; upgrade is optional
  (`gh upgrade`) — not blocking.
- **Multiple logged-in accounts:** `gh auth status` may list several —
  validate that at least one has access to the profile's org; do not switch accounts unasked.
- **Browser-less environment (SSH/headless):** `gh auth login --web` may
  fail — guide `gh auth login` with a PAT token (scope `repo`, `read:org`)
  as an alternative.
- **winget/brew unavailable:** guide manual installation via the
  `cli/cli` releases page on GitHub.
- **Delegated by gm-setup:** when done, return the report so the
  parent wizard can proceed to Step 6 (environment validation).
