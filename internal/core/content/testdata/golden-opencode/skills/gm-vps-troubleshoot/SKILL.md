---
name: gm-vps-troubleshoot
description: >-
   Symptom-driven guided diagnosis for an already-configured VPS: unhealthy container, GHCR denied, failing SSH action, duplicate services, shared tunnel, occupied port, empty database. Guided mode with triage by symptom table (runbook).
requires: [file, glob, grep, ask, shell, ssh]
degrades: [edit, write]
---


# gm-vps-troubleshoot — Symptom-Based VPS Diagnosis

Guided diagnosis for an organization VPS that is **already configured**
(initial setup is `gm-vps-setup`'s job). It receives the symptom, triages
it in the symptom table, runs the diagnosis in verification order and
proposes the fix. Two execution modes (section below): **guided** (default —
commands are suggested with explanation and the operator executes on the VPS)
and **SSH** (optional — the skill runs the diagnosis directly on the VPS via
the `ssh` capability, always with confirmation).

## Differentiation

| Skill | Scope |
|-------|--------|
| `gm-vps-troubleshoot` (this one) | **Symptom-based** diagnosis on an existing VPS |
| `gm-vps-setup` | **Initial** setup of a new VPS (Docker, GHCR, SSH, tunnel, backup) |
| `gm-known-error` | Record a resolved incident in KNOWN_ERRORS.md (post-resolution) |

## Reads (upstream)

- `runbook.md` (in this folder) — symptoms, diagnostic commands, causes and
  fixes validated in production
- Local project repo when available (`docker-compose.prod.yml`,
  `scripts/deploy.sh`) — to compare the healthcheck port, service names
  and variables

## Generates (downstream)

- Guided diagnosis in chat: symptom → probable cause → commands → fix
- Final report with root cause, applied fix and verification

## Never edits

- Any file on the VPS in guided mode (default) — diagnosis only
  suggested; in SSH mode, execute EXCLUSIVELY diagnostic
  commands approved by the operator (destructive fixes ALWAYS require
  explicit confirmation, in both modes)
- Module artifacts and engine config
- Secrets: never ask for a PAT/private key/token in chat

## Capabilities

- `file` / `glob` / `grep` (runbook.md, scripts and compose of the local repo)
- `ask` (collect symptom and outputs; confirm destructive fix — without
  native ask, ask in chat and STOP)
- `shell` (local read-only — never direct SSH)
- `ssh` (ONLY in the optional SSH mode — session/commands on the VPS
  with confirmation; see the "Execution modes" section)

## Execution modes

| Mode | How to activate | Behavior |
|------|-----------------|----------|
| **Guided** (default) | — | Diagnostic commands suggested with explanation; operator executes on the VPS and pastes the output |
| **SSH** (optional) | Operator asks to "diagnose via SSH" | Skill uses the `ssh` capability (`ssh_session_start` for a persistent session, diagnostic commands in the session, `ssh_health_check`/`ssh_service_status` when applicable) |

**SSH mode rules (mandatory):**
- DIAGNOSTIC commands (read-only: `docker ps`, `docker logs`,
  `journalctl`, `curl`, `ss`, `nc`) may run in sequence after the
  operator authorizes starting the diagnosis on the VPS
- **Fix**: each fix is
  proposed and confirmed individually — destructive ones (`kill -9`,
  `systemctl stop/disable`, `rm` of a unit, `docker compose down`) require
  explicit confirmation ALWAYS
- Confirm the target server via `ssh_list_servers` before connecting — never
  assume by omission
- Each command's output validated against the step criterion before
  advancing in the verification order
- Server not configured in the `ssh` capability → guide the registration and fall
  back to guided mode

## Error mode

`warn` — a symptom not cataloged in the table does not abort: fall back to
the generic diagnosis (section 8 of the runbook: logs + connectivity) and, if
resolved, **propose registering the new pattern** in this skill's
`runbook.md` (with operator confirmation). Destructive fixes (removing a
systemd service, kill -9, `docker compose down`) require explicit confirmation
before suggesting execution.

## Commit format

```
docs: updates the gm-vps-troubleshoot runbook
```

## Algorithm

### Step 1 — Collect the symptom

Ask (one grouped `ask`): literal symptom, server, what
was done before, full error output. Compare against the triage table.

### Step 2 — Triage in the symptom table

| # | Symptom | Probable cause | Runbook section |
|---|---------|----------------|-----------------|
| 1 | Container `(unhealthy)` / deploy.sh times out: `💔 Container is not healthy` | Healthcheck port differs from the app's real port (e.g.: compose points to 8080 and the app runs on **8082**), or missing `/health` route, or the app has not finished starting | S1 |
| 2 | `Head "https://ghcr.io/v2/...": denied` / `unauthorized` on pull | No GHCR login or package visibility | S2 |
| 3 | `fatal: could not read Username for 'https://github.com'` | HTTPS remote in `deploy.sh` inside an Action | S3 |
| 4 | `ssh: handshake failed: ... no supported methods remain` | authorized_keys/permissions/ssh-action secret | S4 |
| 5 | `ssh.ParsePrivateKey: ssh: no key found` | Incomplete secret or wrong name | S5 |
| 6 | systemd service in `activating (auto-restart)` / two cloudflare services | Duplicate service after re-running the autostart script | S6 |
| 7 | Requests landing on the wrong server / intermittent unavailability | Tunnel shared across servers | S7 |
| 8 | `docker compose up` fails / strange behavior on the port | Process occupying the port (e.g.: orphan cloudflared vs Postgres) | S8 |
| 9 | API up but data missing — `Did not find any relations` | Empty database, migrations not applied | S9 |
| 10 | Backup/cron not running | Missing crond or rclone.conf under root | S10 |
| 11 | Symptom not listed | — | S8 (generic) |

### Step 3 — Run the section's diagnosis (verification order)

Follow the order of the corresponding section in `runbook.md` — each command has
an interpretation criterion (e.g.: `curl -i` ALWAYS with `-i` to see the HTTP
status: `404` is a missing route, `connection refused` is the wrong port —
different problems). Collect the output of each step before advancing.
Basic container diagnosis: `docker ps` (state/health) and `docker logs --tail 50`
(app output).

### Step 4 — Propose the fix (with confirmation)

Present the fix with the root cause explanation. Destructive
fixes (found in S6/S8) → confirm first. Never suggest two fixes at the same
time — one at a time, revalidating after each.

### Step 5 — Verification and report

Confirm the fix (e.g.: container `(healthy)`, `curl -I
https://<hostname>.<profile dns_domain>/health` OK from outside) and close:

```text
═══ gm-vps-troubleshoot — <RESULT> ═══

Symptom: <symptom>
Root cause: <cause>
Fix: <what was done>
Verification: <how it was confirmed>
Lesson: <new pattern? propose registering it in runbook.md>
```

If the lesson is new, offer: registering it in this skill's `runbook.md` or
formalizing the incident via `gm-known-error` / `gm-incident-postmortem`.

## Edge cases

- **Multiple symptoms (2+ from the table)**: handle in order — S8 (generic:
  logs/connectivity) first to isolate the layer (app vs tunnel vs DNS).
- **Shared tunnel confirmed (S7)**: do not "fix" the load balancing
  — create an exclusive tunnel (`gm-vps-setup` Phase 7) and migrate the hostnames.
- **Duplicate service (S6)**: run ONE command AT A TIME — pasting an explanation
  together with the command breaks the shell. Always `daemon-reload` +
  `reset-failed` at the end, and `ps aux | grep cloudflared` for orphans.
- **Deploy that failed but worked before**: start with S4/S3 (something changed
  in the key/secret) before S1.
- **Empty database (S9)**: Compose guarantees Postgres is up, not the schema —
  check migrations at startup (schema validation at app startup
  or equivalent) or run them manually.
- **New symptom resolved**: propose registering it in `runbook.md` (with
  confirmation) — the runbook is a living knowledge base.
