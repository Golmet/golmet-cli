---
name: gm-observability
description: >-
   Sets up health checks and alerts for APIs on VPS: healthcheck of the compose, /health endpoint, watchdog with the profile's alert channel, cron and logs with rotation. Minimal KISS scope — no metrics stack without validated demand.
requires: [file, glob, grep, write, edit, shell, ask]
---


# gm-observability — Health, Logs and Alerts (APIs on VPS)

Sets up the minimum viable observability for an API hosted on an organization
VPS: the container **knows** it is unhealthy (healthcheck), the
operator **finds out** (alert on the profile channel via cron) and can
**investigate** (logs with rotation). **Validated alert channel recipe:
profile pack `§infra-observability`** — healthcheck
validated in production and the profile Telegram watchdog
(`alert_channel: telegram`); for another channel (slack/email), adapt the
watchdog delivery keeping the transition logic. Channel
(`alert_channel`), registry (`ghcr_registry`) and domain (`dns_domain`) come
from the client profile.

## Differentiation

| Skill | Scope |
|-------|--------|
| `gm-observability` (this one) | Set up health/logs/alerts — **before** the incident |
| `gm-vps-troubleshoot` | Diagnose an active symptom — **during** the incident |
| `gm-vps-setup` | Initial VPS setup (includes cloudflared logging §9 and backup + alert channel §11 of pack §infra-vps-setup) |
| `gm-known-error` | Formalize an already-diagnosed recurring error in KNOWN_ERRORS.md |

## Reads (upstream)

- Client profile — `alert_channel`,
  `ghcr_registry`, `dns_domain`
- Organization pack (`§infra-observability`) — validated recipes for
  healthcheck, watchdog script and alert on the configured channel
- `docker-compose.prod.yml` and `scripts/` of the target repo — to adapt the
  API's real port, service name and health endpoint

## Generates (downstream)

- `healthcheck` block for the `docker-compose.prod.yml` (diff shown before
  editing; local editing in the repo only with confirmation)
- `scripts/watchdog.sh` (endpoint check + notification on the profile
  channel) and a cron entry — files created in the repo with confirmation;
  activation on the VPS is guided to the operator (guided mode)
- Final report: OK / pending / ⚠️ items

## Workflow

1. **Context (one grouped `ask`):** repo/project, port and health
   endpoint of the API (e.g.: `/health`), public hostname (profile
   `<dns_domain>`), alert channel (`alert_channel`; for Telegram, existing
   chat_id — the token is NEVER asked in chat — reuse the one configured in
   the backup of pack §infra-vps-setup item 11).
2. **Healthcheck in the compose** — generate the block (pack §infra-observability
   item 1), diff dry-run, save with confirmation. Guide
   `docker compose up -d` to apply and validate `docker ps` → `(healthy)`.
3. **Watchdog + cron** — generate `scripts/watchdog.sh` (pack
   §infra-observability item 2; channel recipe in the same pack): curl the
   endpoint (short timeout, N retries) → failure → message on the channel with
   hostname+container+timestamp; anti-spam state (no re-alert while
   it keeps failing). Scheduled via cron every 5 min.
4. **Logs** — check existing rotation (cloudflared, pack
   §infra-vps-setup item 9); guide `docker logs --since` / `journalctl`
   as investigation practice; suggest logrotate retention if absent.
5. **End-to-end validation** — stop the container as a test (with the
   operator), confirm the alert on the channel, start it again and confirm recovery.

## Never edits

- VPS config remotely — guided mode: the skill suggests, the operator executes
- Alert channel token/secret in chat or in a versioned file — read it from the
  VPS (backup config) or env; non-secret identifiers (e.g.:
  Telegram `CHAT_ID`) may be versioned, the token must not
- Metrics stack (Prometheus, Grafana, APM) — outside KISS scope without
  validated explicit demand

## Available capabilities

- `file`, `glob`, `grep` — read the compose, scripts and the organization pack
- `write`/`edit` — healthcheck in the compose, watchdog.sh, documented cron entry
- `shell` — local only (validate the generated script's syntax, `bash -n`)
- `ask` — context and confirmations (without native ask, ask in chat and STOP)

## Error mode

- Repo without `docker-compose.prod.yml` → ask how the API runs on the VPS
  before generating the healthcheck (it may be plain systemd — then the watchdog checks
  the endpoint, not the container)
- API without a health endpoint → propose adding a minimal `/health` (200 OK) to the
  repo — route implementation to `gm-dev` if needed
- Alert channel not configured on the VPS → route to item 11 of pack
  §infra-vps-setup (backup + channel setup)

## Edge cases

- Multiple containers in the compose → healthcheck per service; the watchdog covers
  the public-facing service (the others inherit from the compose)
- Container restarting in a loop (unhealthy → restart) → the alert covers it, but the
  diagnosis belongs to `gm-vps-troubleshoot`
- False positive from cold start → generous `start_period` and retries in the watchdog
- Cron on a VPS without cronie → `sudo yum install -y cronie` (pack
  §infra-vps-setup item 11)
- Organization without a pack → derive the watchdog recipe for the profile
  channel (telegram | slack | email) keeping the transition logic;
  new channel recipes must be born in the org pack

## Commit format

`ops(<repo>): adds healthcheck and watchdog with <alert_channel> alert`
