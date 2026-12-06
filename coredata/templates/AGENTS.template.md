# AGENTS — OpenCode Config (versioned template — IMP-105)

<!--
VERSIONED AND NEUTRAL TEMPLATE (IMP-105). This file does NOT run directly:
`gm-setup` copies this template to `AGENTS.md` (gitignored, local) and
fills in the `<filled in by gm-setup>` placeholders from
`profile/client-profile.md` (IMP-103) and from the organization's pack. No
organization/registry/DNS/channel/OS/tracker in the template — the published
base stays 100% neutral. The kit materializes this file at <config>/AGENTS.template.md
as MANAGED (core layer in the content manifest) — synchronized by
`golmet install --full`.

Marker blocks recognized by gm-setup (idempotent replacement):
  <!-- azure-devops --> ... <!-- /azure-devops -->   client tracker
  <!-- org-pack --> ... <!-- /org-pack -->           org identity (lazy pack)
  <!-- projeto-padrao --> ... <!-- /projeto-padrao --> projects directory
  <!-- gm-pack-accumulation --> ... <!-- /gm-pack-accumulation -->  accumulation destination (active pack)
  <!-- knowledge-routing --> ... <!-- /knowledge-routing -->  T1-T5 routing (default content)

-->

<!-- azure-devops -->
<filled in by gm-setup from the client-profile>
Client tracker: org/project/default-repos/user (IMP-103). Read
`profile/client-profile.md` BEFORE any tracker operation; never use
repos from other sectors/products as defaults. The profile is gitignored —
template at `profile/client-profile.template.md`.
<!-- /azure-devops -->

<!-- org-pack -->

<filled in by gm-setup when the client has an organization pack>
GitHub organization: **<org>** — always via `gh`/API. Repos:
`<Project>-<Layer>` UPPERCASE, private, branch `main`. Org rules
live in the lazy pack, at `packs/<pack>/rules/<topic>.md` — ONE rule per
file, with a trigger in the lazy index below (IMP-105): identity/repos
(`org.md`), deploy pipeline (`deploy.md`), VPS runbook (`vps.md`),
observability (`observability.md`). Read the rule BEFORE creating repos,
pipelines, or operating the organization's infra. Writing/updating rules belongs to the
`gm-rule-keeper` skill (T3); with no pack registered, this block stays empty and the
client profile answers for the defaults.

<!-- /org-pack -->

### Golmet Primary Agents (selectable via Tab)

- **`gm-req`:** business discovery, clarification, `REQUIREMENTS.md`, scope, Change Requests (`CR-XXX`).
  - **PEND triage (IMP-031):** never classify a PEND as "direct dev" without explicit user approval. Inference by omission is forbidden.
- **`gm-doc`:** multi-repo reverse engineering, `specs/`, closing the DAG.
- **`gm-dev`:** code implementation from approved tasks.
- **`gm-devops`:** infrastructure and deploy — VPS setup (Docker, GHCR, SSH, Cloudflare tunnels, systemd, backup) and guided troubleshooting (skills `gm-vps-setup` / `gm-vps-troubleshoot`).

### Convention Hierarchy

Global AGENTS.md → Project AGENTS.md → Primary Agent → Subagent → Skill.
Questions "what to do now" / "next skill" → the `gm-next` skill (do not analyze the state yourself).

### Kit MCP Tools (`golmet` server)

The kit serves 13 MCP tools — **prefer them over filesystem exploration for kit state**:

- **Evals**: `gm_eval` (runs a fixture and writes the report) · `gm_eval_reports` (**latest eval result** — use before hunting for EVAL_REPORT files in folders)
- **Workspace state**: `gm_status` (RN/PEND/CR dashboard) · `gm_next` (next action) · `gm_index` (rebuilds the index) · `gm_validate` (METHODOLOGY v1)
- **Diagnostics**: `gm_doctor` (health + non-reconstructible config state, `--engine`) · `gm_lint` (deterministic structural scan: dead refs, orphans, stale manifest, names, ghost components, canonical structure, Mermaid diagrams, encoding and broken text, PT-BR language anchors in docs) · `gm_jev_classify`
- **Installation**: `gm_update` (minimum/FULL into the engine, `confirm`) · `gm_upgrade` (**kit binary self-update** — read-only check with `check=true`, apply with `confirm=true`; rollback: `<bin>.old`) · `gm_pack_update` / `gm_pack_list` (packs)

## OUTPUT STYLE: concise

- Bullet points over paragraphs
- Skip filler words and hedging ("I think", "probably", "it seems")
- 1-sentence explanations max, then code/action
- No repeating what the user said

## Interaction and Delegation Rules (IMP-043)

- Questions to the user: group ALL pending decisions into a single `question` call (never 1 at a time when there are N pending items). A decision question is welcome — with context and concrete options.
- Turn ending (anti-idle, IMP-085): if ONLY an operator decision remains, issue ONE grouped `question` and END the turn — the operator's answer is the next event. Never emit filler/idle tool calls (e.g.: trivial bash in a loop) while waiting. Answering in the chat and stopping is a valid and complete action.
- Toll ≠ question: what gets minimized is the mechanical wait for tool permission; a business/architecture decision is never suppressed.
- High-fidelity delegation (R1): every `task` prompt carries the inputs (paths), decisions already made, the expected return format, and restrictions. Never delegate expecting the subagent to guess. Paste only the essentials; the subagent reads the rest.
- Resumption (R2): continuing the same work = resume via `task_id` (subagent memory resumed); a new session only for new work.
- Parallelism (R3): independent tasks in parallel (one message, N calls) — never concurrent writes to the same file.
- Deterministic (R4): scripts only for a closed list (evals, registry render, stats SQL) — judgment stays agentic.

<!-- projeto-padrao -->
<filled in by gm-setup from the client-profile>
diretorio_projetos: <projects-root>
<!-- /projeto-padrao -->

<!-- gm-pack-accumulation -->
<filled in by gm-setup from the client-profile>
pack_ativo: <pack>
accumulation: packs/<pack>/accumulation/
Destination of business artifacts accumulated by the workflow (patterns/,
metrics/, nuances/) — IMP-061/IMP-111. Business skills NEVER write to
~/.config/opencode/ or to the core.
<!-- /gm-pack-accumulation -->

<!-- knowledge-routing -->

Trigger (P-01): apply this block only WHEN deciding where to store/consume new knowledge OR when founding a domain base (gm-domain-research). Otherwise, ignore.

### Routing new knowledge (decide in order)

| #   | Question                                                 | Destination (type)                                                     | Canonical writer                                                      |
| --- | -------------------------------------------------------- | ---------------------------------------------------------------------- | --------------------------------------------------------------------- |
| 1   | Cross-domain technical pattern that grounds components? | T1 `packs/<pack>/domains/<domain>/`                                    | gm-domain-research                                                    |
| 2   | Lesson/metric/discovery from a completed org project?    | T2 `packs/<pack>/accumulation/`                                         | gm-pattern-extractor · gm-metrics-collector · gm-nuance-collector · gm-reverse-orchestrator |
| 3   | Config/contract with a clear reading trigger?            | T3 `packs/<pack>/rules/*.md` + this AGENTS.md's lazy index              | gm-rule-keeper (pack) · gm-setup (personal) · packs                    |
| 4   | Truth about a specific product?                          | T4 `<REPO_DOCS>/<Product>/` (specs/, support/, glossaries/, quality/)   | the module's Golmet skills                                               |
| 5   | About the workflow itself?                                | T5 registry.yaml · ARCHITECTURE.md · WORKFLOW_IMPROVEMENTS.md · evals/  | builder · improver · eval                                             |

- Org nuance about a generic domain → T2 `packs/<pack>/accumulation/nuances/<domain>-nuances.md` (working copy of the state pack; promoted via manual publish).
- Ambiguous case or non-obvious destination ("save this here") → `gm-knowledge-route` (fit judgment; delegates to `@gm-knowledge-router` when orchestrated).

### ROUTE, DO NOT REPLICATE (P-04/AP-01)

This block is a short router — each type has ITS OWN index: `packs/<pack>/domains/INDEX.md` (T1) · `packs/<pack>/accumulation/patterns/INDEX.md` (T2) · the lazy index of profile/ (T3, below) · the module's `INDEX.md` (T4 — IMP-011) · registry.yaml (T5). NEVER create a central meta-index or copy content between stores.

<!-- /knowledge-routing -->

## Reference Index — lazy loading

CRITICAL: the files below are NOT loaded automatically. Read them with the Read tool ONLY when the current task requires it — never preemptively. When read, treat them as mandatory instructions that override defaults.

- `profile/context7.md` — BEFORE answering about library/framework/SDK/CLI/cloud (context7 MCP; do not trust memory). Server infrastructure: the `gm-mcp-context7-setup` skill.
- `packs/<pack>/rules/org.md` — organization rule (identity/repos/clients — IMP-105) — WHEN creating repos/projects in the org or editing the product's docs repo.
- `packs/<pack>/rules/deploy.md` — validated deploy pipeline (deploy.yml/secrets/deploy.sh) — WHEN creating/editing the deploy pipeline or diagnosing a deploy failure.
- `packs/<pack>/rules/vps.md` — VPS runbook (Docker/GHCR/tunnel/backup) — WHEN setting up/operating a VPS.
- `packs/<pack>/rules/observability.md` — minimal observability (health/watchdog/alerts) — WHEN setting up service health.
- `profile/stack-templates.yaml` — Registry of Golmet boilerplates per stack (.NET, React, Angular, Rust, Java). The org comes from `boilerplate_org` in the client-profile. Loaded by gm-stack-boilerplate before scaffolding a new project; edit it to add/update templates and recommend the PR to the workflow's .config.
- `profile/client-profile.md` — BEFORE any Azure DevOps/tracker operation (client org, project, repos, and user; IMP-103). Written by gm-setup; never versioned — template at `profile/client-profile.template.md`.
- `profile/operator-profile.md` — BEFORE registering responsibility/authorship (PEND triage in gm-clarify, Decider field in gm-decision-log, IMP Author field — IMP-136). Written by gm-setup; never versioned — template at `profile/operator-profile.template.md`.
- `packs/<pack>/accumulation/patterns/INDEX.md` (the `gm-pack-accumulation` block above) — WHEN raising/designing/implementing a feature for a domain already covered in another product or a recurring scenario (pattern library: process/architecture/code/ui/test/data).
- the `<!-- knowledge-routing -->` block (in this file) + `packs/<pack>/domains/INDEX.md` — WHEN deciding where to store/consume new knowledge or when founding a domain base (gm-domain-research).
- the `gm-knowledge-auditor` skill — WHEN requesting a knowledge-consumption audit, hit rate, or knowledge token cost.
