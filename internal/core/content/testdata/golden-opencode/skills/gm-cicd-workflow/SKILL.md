---
name: gm-cicd-workflow
description: >-
   Creates and maintains the GitHub Actions deploy pipeline of the product repos (build → registry → ssh-action → deploy.sh). Two modes: generate a new workflow and audit an existing workflow by symptom matrix.
requires: [file, glob, grep, write, edit, shell, ask, websearch, webfetch]
---


# gm-cicd-workflow — Deploy Pipeline (GitHub tracker)

Creates the organization-standard `deploy.yml` in product repos
(``<PROJECT>-API``, `-FE`, etc., branch `main`) and audits existing workflows
against the patterns validated in production. **Validated knowledge base:
profile pack `§infra-cicd`** — deploy.yml template,
secrets table and diagnosis matrix by symptom. Org/registry/hostnames
come from the client profile (`org_github`, `ghcr_registry`); for another
organization, derive the values from the org profile.

## Differentiation

| Skill | Scope |
|-------|--------|
| `gm-cicd-workflow` (this one) | The workflow file in the **repo** (deploy.yml, GitHub secrets, triggers, audit) |
| `gm-vps-setup` | The infra **on the VPS** that the workflow consumes (deploy key, action SSH key, registry login, tunnel) |
| `gm-vps-troubleshoot` | Symptoms **on the VPS** after the deploy ran (unhealthy, port, empty database) |
| `gm-gh-setup` | gh CLI on the local machine — authentication, not workflows |

Boundary rule: if the workflow never triggered or failed in build/push/SSH,
it is this skill; if deploy.sh ran and the container turned unhealthy on the
VPS, it is `gm-vps-troubleshoot`.

## Reads (upstream)

- Client profile — `org_github`,
  `ghcr_registry`, `dns_domain` (validation hostnames)
- Organization pack (`§infra-cicd`) —
  validated workflow template, secrets table and diagnosis
  matrix by symptom
- The target repo (local): existence of `Dockerfile`, `docker-compose.prod.yml`,
  `scripts/deploy.sh`, project structure — to adapt the template
- `gh` CLI for existing secrets: `gh secret list -R <org>/<repo>`
  (lists NAMES only — never the value)
- Current syntax of GitHub Actions/Compose/cloudflared/systemd — MCP context7

## Generates (downstream)

- `.github/workflows/deploy.yml` in the target repo (written with prior
  operator confirmation — dry-run showing the YAML before saving)
- `.github/workflows/governance.yml` in the target repo (Mode 3 — governance gate
  validate+lint in CI, IMP-021; canonical model in the <docs-repo> docs repo)
- Checklist of secrets to register in GitHub (names + where to obtain the value —
  never the value itself in chat)
- Audit report (diagnostic mode): root cause + fix per symptom

## Workflow

### Mode 1 — Generate a new workflow

1. **Repo inventory:** confirm the Dockerfile, production compose and
   `scripts/deploy.sh` (executable on the VPS). If deploy.sh does not exist,
   guide its creation following the pack §infra-cicd item 3 pattern
   (git pull + compose pull/up) BEFORE the workflow — the workflow assumes
   deploy.sh is present.
2. **Collect context (one grouped `ask`):** org/repo (`org_github`
   from the profile as default), target VPS server (host, user, port),
   service name in the compose, deploy branch (default `main`),
   image registry (profile `ghcr_registry`; e.g.: `ghcr.io/<org>`).
3. **Generate deploy.yml** from the pack template (§infra-cicd item 1)
   — image tags `<ghcr_registry>/<project>:latest` — dry-run: show
   the full YAML and the secrets checklist (`SSH_HOST`, `SSH_USERNAME`,
   `SSH_PRIVATE_KEY`, registry token with `write:packages`).
4. **Confirm** → write `.github/workflows/deploy.yml`.
5. **Validate end to end:** test push → Action run → `docker ps`
   on the VPS showing the container `(healthy)` (the operator pastes the output).

### Mode 2 — Audit an existing workflow

1. Read the repo's `deploy.yml` and `gh secret list` (names only).
2. Triage against the pack symptom matrix (§infra-cicd item 5):
   - Action never triggers → wrong trigger/path/branch or workflow disabled
   - SSH failure (handshake, ParsePrivateKey) → `SSH_PRIVATE_KEY` secret
     truncated or missing BEGIN/END; key swapped with the VPS Deploy Key
   - Manual connection works but the workflow fails → secret pasted wrong, not the VPS
   - `denied` on registry push → token without `write:packages` / package
     permission
   - Deploy runs but nothing changes → deploy.sh not executable or wrong compose
3. For fixes that change the workflow or secrets: show the diff/explanation and
   confirm before applying.

### Mode 3 — Governance gate (IMP-021)

Generates the target repo's `.github/workflows/governance.yml` and wires the status
check into branch protection: `golmet validate --strict --json` + `golmet
lint --json` with judging by SEVERITY via jq — NEVER the raw exit code
(`golmet lint` exits 1 even with warnings only). Pre-existing findings
go into an inline baseline block in the workflow itself (measured at
generation — updating the baseline requires fixing the finding and citing the IMP of
the fix; never update the baseline to silence a new finding). Canonical
working model: docs repo `<docs-repo>` (Phase 1 dogfooding).

1. **Inventory:** does the target repo have a golmet workspace (`golmet.yaml`)? Run
   `golmet validate . --strict --json` and `golmet lint --workspace . --json`
   LOCALLY to measure the baseline before generating the workflow (the baseline
   inline comes from those runs).
2. **Generate governance.yml** from the canonical model (dry-run with
   operator confirmation): push+PR trigger on `main`, job
   ubuntu-latest, CLI install from the `Golmet/golmet-cli` release +
   SHA-256 of checksums.txt, validate/lint/judgment/summary steps.
3. **Wire as required status check:** route to `gm-gh-setup`
   (Step 5b — protection via `gh api` with the gate `contexts`); the skill
   documents the recipe — the operator activates it.
4. **Phase 2 note (IMP-021):** package as a reusable workflow in the org
   (`workflow_call`) so products consume it without duplicating the template.

## Never edits

- `scripts/deploy.sh` on the VPS (remote) — guide the operator; local editing of
  deploy.sh in the repo only with explicit confirmation
- Secret values — never print, log or commit token/private key
- Workflows of other repos outside the confirmed target

## Available capabilities

- `file`, `glob`, `grep` — repo inventory, reading workflows and the pack
- `write`/`edit` — create/update `.github/workflows/deploy.yml` and
  `.github/workflows/governance.yml` (with confirmation)
- `shell` — local read-only `gh` only (`gh secret list`, `gh run list`)
- `ask` — context collection and confirmations (without native ask, ask in
  chat and STOP)
- `websearch`/`webfetch` — action versions (appleboy/ssh-action) when necessary

## Error mode

- Repo without Dockerfile → ABORT mode 1 with guidance (a workflow without an image
  to build makes no sense; suggest gm-dev to create the Dockerfile)
- `gh` not authenticated → route to `gm-gh-setup` and stop
- Undefined target server → do not generate the workflow with a host placeholder
- Profile without `ghcr_registry`/`org_github` → ask the operator (one
  grouped `ask`) before generating the workflow — never assume the org

## Edge cases

- FE repo without Docker (static build) → artifact build+deploy workflow
  only if there is a validated pattern in pack §infra-cicd; otherwise flag as a gap
- Multi-service monorepo → one deploy job per service, shared secrets
- Operator asks for deploy on tag push → acceptable, document it in the workflow
- Workflow with unknown third-party actions → audit SHA pinning
  and flag; do not rewrite out of taste
- Organization without a pack → derive the template
  from §infra-cicd adapting registry/org to the profile; new production
  lessons must be born in the org pack (propose creating it via gm-workflow-builder)

## Commit format

`ci(<repo>): adds/adjusts deploy pipeline (build → registry → ssh-action)`
