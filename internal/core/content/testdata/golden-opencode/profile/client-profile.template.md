# Client Profile (IMP-103/IMP-105)

<!-- Source of truth for this machine's client defaults. -->
<!-- Written by `gm-setup` (Step 2b). NEVER versioned (gitignore). -->
<!-- This template is the versioned skeleton; the filled copy lives in profile/client-profile.md (gitignored). -->
<!-- Consumed by: gm-azure-setup, gm-azure-workitem-creator, @gm-azure-orchestrator, -->
<!-- gm-gh-setup, gm-cicd-workflow, gm-vps-setup, gm-observability, gm-stack-boilerplate (IMP-105). -->

## Tracker

| Field | Value |
|-------|-------|
| Azure DevOps organization | `<org>` |
| Default Azure project | `<project>` |
| User | `<name> <email>` |
| Default repos (tracker_repos) | `<PREFIX.*>` |
| Default tracker | `azure-devops` |

## Identity and infrastructure (IMP-105)

| Field | Value |
|-------|-------|
| GitHub organization (org_github) | `<org-github>` |
| Image registry (ghcr_registry) | `<ghcr.io/<org-in-lowercase>>` |
| Deploy DNS domain (dns_domain) | `<company.example>` |
| Deploy e-mail (deploy_email) | `<deploy@company.example>` |
| Alert channel (alert_channel) | `telegram` \| `slack` \| `email` |
| VPS OS (infra_os) | `<e.g. Amazon Linux 2023>` |
| Boilerplate org (boilerplate_org) | `<org-github>` |
| Projects directory | `<path>` |
| Products workspace (docs) | `<path>` |

## Packs (IMP-111)

| Field | Value |
|-------|-------|
| Installed packs (packs) | `<id>@<range>` \| `<none>` |
| Pack repos (pack_repos) | `<id>` → `<pack repo URL>` |
| Organization rule | `rules/packs/<id>.md` (installed by gm-setup from the pack) |
