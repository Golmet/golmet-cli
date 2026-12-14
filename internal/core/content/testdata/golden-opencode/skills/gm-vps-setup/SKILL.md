---
name: gm-vps-setup
description: >-
   Guided wizard for setting up a new VPS: system, Docker+Compose+buildx, registry, deploy keys, GitHub Actions SSH key, EXCLUSIVE-per-server Cloudflare tunnel, systemd, logging, deploy pipeline and RClone backup. Guided mode — the operator executes on the VPS. 12 phases in order.
requires: [file, glob, grep, ask, shell, ssh]
degrades: [edit, write]
---


# gm-vps-setup — VPS Setup Wizard

Assists the complete setup of a **new** VPS (profile OS — `infra_os`;
e.g.: Amazon Linux 2/2023) to host an organization API, from scratch up to
the deploy pipeline working and backup scheduled. **Validated knowledge
base: profile pack `§infra-vps-setup`** — commands
validated by theme and lessons learned. OS (`infra_os`), deploy
email (`deploy_email`), DNS domain (`dns_domain`), alert channel
(`alert_channel`) and registry (`ghcr_registry`) come from the client profile;
for another organization, derive the values from the org profile. Two execution
modes (section below): **guided** (default — the skill suggests each command
with an explanation and the operator executes on the VPS) and **SSH** (optional —
the skill executes the commands directly on the VPS via the `ssh` capability,
always with per-phase confirmation).

## Differentiation

| Skill | Scope |
|-------|--------|
| `gm-vps-setup` (this one) | **Initial** setup of a new VPS — deploy infra (Docker, registry, SSH, tunnel, systemd, backup) |
| `gm-vps-troubleshoot` | **Symptom-based** diagnosis on an already-configured VPS (unhealthy, failing SSH action, tunnel, empty database) |
| `gm-setup` | Operator's **local** machine config (AGENTS.md, engine config) — does not touch the VPS |
| `gm-gh-setup` | gh CLI on the **local** machine — does not cover VPS deploy keys/SSH |

## Reads (upstream)

- Client profile — `infra_os`, `deploy_email`,
  `dns_domain`, `alert_channel`, `ghcr_registry`
- Organization pack (`§infra-vps-setup`) —
  knowledge base: validated commands, causes and lessons learned by
  theme
- Project repos when they exist locally (`scripts/deploy.sh`,
  `scripts/setup-cloudflare-autostart.sh`, `docker-compose.prod.yml`) —
  to adapt service names, ports and hostnames to the target project
- Current syntax of GitHub Actions/Compose/cloudflared/systemd — MCP context7

## Generates (downstream)

- Setup checklist contextualized to the server/project, presented in
  chat (the skill does not write files)
- Final completion report with OK / pending / ⚠️ items

## Execution modes

| Mode | How to activate | Behavior |
|------|-----------------|----------|
| **Guided** (default) | — | Commands suggested with explanation; operator executes on the VPS and pastes the output; skill validates against the phase criterion |
| **SSH** (optional) | Operator asks to "run via SSH" at the start (or per phase) | Skill uses the `ssh` capability (persistent session, command execution in the session, `ssh_upload` for local scripts, `ssh_health_check`/`ssh_service_status` for diagnostics) |

**SSH mode rules (mandatory):**
- Confirmation **per phase** — present the phase's commands and wait for the operator's
  OK before executing (never chain phases without approval)
- Destructive fixes (`kill -9`, `docker compose down`, removal of a
  systemd service) require explicit confirmation EVEN in SSH mode
- **Secrets**: never pass PAT/private key/token through a command that echoes it in the
  output — prefer `--password-stdin` via stdin and guide the operator
- Before executing: list the configured servers (`ssh_list_servers`) and
  confirm which server/VPS is the target — never assume by omission
- Each command's output is validated against the phase criterion before
  moving on (same validation as guided mode, without manually pasting output)
- If the `ssh` capability has no server configured, guide the registration and
  **fall back to guided mode** — the skill does not edit the capability config

## Never edits

- Any file on the VPS in guided mode (default) — commands are only
  suggested; in SSH mode, execute EXCLUSIVELY commands approved by the
  operator phase by phase (never bulk mutation scripts)
- Module artifacts (REQUIREMENTS, DATA_MODEL, etc.)
- Engine config (`~/.config/<engine>/**`) — that is `gm-setup`'s job
- Secrets: never ask/request that the operator paste a PAT, private
  key or token in chat — guide the use of `--password-stdin`, GitHub
  secrets and local files

## Capabilities

- `file` (org pack, project repo scripts)
- `glob` / `grep` (locate the project's scripts and compose in the local repo)
- `ask` (collect server context and confirm each phase — without native
  ask, ask in chat and STOP)
- `shell` (local read-only — check script existence)
- `ssh` (ONLY in the optional SSH mode — session/commands on the VPS
  with per-phase confirmation; see the "Execution modes" section)

## Error mode

`warn` — a phase that could not be confirmed (command failed, output
unavailable) does not block the following ones: it stays marked ⚠️ in the
checklist and in the final report, with fix guidance. Only the security rule is
`strict`: **Cloudflare tunnel exclusive per server** — if the operator
proposes reusing an existing tunnel from another server, abort the phase
with an explanation of the lesson learned (load balancing across
connectors lands on the wrong server).

## Commit format

```
docs: updates the organization infra pack
```

## Algorithm (sequential phases)

Context: ask **once** (one grouped `ask`) at the start:
server name, API project/repo, desired public hostname
(``<something>.<profile dns_domain>``), API local port and architecture
(x86_64/amd64 or ARM/aarch64-Graviton). Then execute the phases in order,
confirming each one's completion before moving on (the operator pastes the
output; the skill validates against the phase criterion).

### Phase 1 — Initial system setup

1. `sudo yum update -y` (AL2023 without yum → `sudo dnf update -y`; adapt to
   the profile's `infra_os` — Amazon Linux, Debian/Ubuntu, etc. follow the
   pack §infra-vps-setup equivalent)
2. `sudo yum install -y git wget nano unzip` + confirm `git --version`
3. **curl-minimal caveat (AL2023):** do NOT install the `curl` package — the
   pre-installed `curl-minimal` is enough and installing the full one creates a
   dependency conflict. If you really need the full one:
   `sudo yum install -y curl --allowerasing`. Criterion: `curl --version` OK.
4. Git config: `git config --global user.name "<Server Name>"` and
   `user.email "<profile deploy_email>"` (e.g.: `deploy@<profile dns_domain>`).
5. Deploy SSH key: `ssh-keygen -t ed25519 -C "<profile deploy_email>"`
   **without passphrase** (an automated script has no interactive terminal).
   If the VPS already has a key for another purpose (e.g.: SSH-action), generate a
   **separate** key — GitHub does not accept the same public key in two places.

### Phase 2 — Docker, Compose plugin and Buildx

1. `sudo yum install -y docker` → `sudo systemctl enable --now docker` →
   confirm `active (running)` and `docker --version`.
2. Docker group: `sudo usermod -aG docker $USER` + `newgrp docker` →
   `groups` must list `docker`.
3. Compose plugin: `mkdir -p ~/.docker/cli-plugins`, resolve the
   latest release URL via the GitHub API (never a fixed link), download
   `docker-compose` (`linux-x86_64` or `linux-aarch64` binary depending on the
   architecture), `chmod +x`. Criterion: `docker compose version` OK
   (`docker compose` syntax, no hyphen).
4. Buildx: same pattern (`docker-buildx` in cli-plugins). Criterion:
   `docker buildx version` OK.

### Phase 3 — Script permissions

`chmod +x scripts/deploy.sh` (or recursive:
`find scripts/ -type f -name "*.sh" -exec chmod +x {} \;`). Criterion:
`test -x scripts/deploy.sh && echo OK`. `ls -Z` showing `user_home_t` is
normal (SELinux does not block execution in that context).

### Phase 4 — Registry authentication (e.g.: ghcr.io)

1. `echo <PAT> | docker login <ghcr_registry> -u <user> --password-stdin`
   (classic PAT with `read:packages` scope; Packages read
   permission on fine-grained). The token is pasted directly in the VPS
   terminal — **never** in chat.
2. Validate with `docker compose -f docker-compose.prod.yml pull` before `up`.
3. Private package failing even with a public repo? Check the
   **package visibility** separately from the repo visibility
   (`github.com/orgs/<org>/packages` → Package settings → Manage access) —
   they are independent settings.

### Phase 5 — Git via SSH (deploy keys)

1. `git remote -v` — if `https://github.com/...`, change it:
   `git remote set-url origin git@github.com:<ORG>/<REPO>.git`
   (**colon** after `github.com`, not a slash).
2. Register the Phase 1 public key as the repo's **Deploy Key**
   (Settings → Deploy keys → read-only access is enough for `git pull`).
3. Test: `ssh -T git@github.com` and a manual `git pull` BEFORE depending
   on the automated script.

### Phase 6 — GitHub Actions SSH key (appleboy/ssh-action)

1. Generate a **dedicated** key (different from the Phase 5 deploy key):
   `ssh-keygen -t ed25519 -f ~/.ssh/deploy_action_key`.
2. Public key (`deploy_action_key.pub`) in the VPS's `~/.ssh/authorized_keys`;
   private key in the workflow secret (`SSH_PRIVATE_KEY`/`INPUT_KEY`).
3. Permissions: `chmod 700 ~/.ssh` and `chmod 600 ~/.ssh/authorized_keys`.
4. Test manually outside the Action:
   `ssh -i <key> <user>@<VPS_IP>` — manual connection works but the
   workflow fails → problem in the secret (pasted wrong), not the VPS.

### Phase 7 — Cloudflare tunnel EXCLUSIVE per server

> **Lesson learned (strict rule of this skill):** NEVER share the
> same tunnel across servers — Cloudflare load-balances across all the
> tunnel connectors and requests land on the wrong server (it caused
> production unavailability). One tunnel per server, always.

1. `cloudflared tunnel login` (once per server; generates
   `~/.cloudflared/cert.pem`).
2. `cloudflared tunnel create <server-name>`.
3. Edit `~/.cloudflared/config.yml`: one `ingress` per hostname pointing
   to the correct local service (e.g.: `http://localhost:8082`); ALWAYS
   end with `- service: http_status:404` (catch-all).
4. `cloudflared tunnel route dns <server-name> <hostname>.<profile
   dns_domain>` (once per hostname).
5. Manual test: `cloudflared tunnel run <server-name>` before
   turning it into a service. Criterion: `curl -I https://<hostname>.<profile
   dns_domain>/health` responds.

### Phase 8 — Tunnels as a systemd service (autostart)

1. **Before running** `./scripts/setup-cloudflare-autostart.sh`: review
   the variables at the top of the script (database TCP tunnel hostname etc.) —
   a wrong hostname is only noticed later in the `ExecStart` of
   `systemctl status`.
2. Run the script. It creates the services (HTTP tunnel + database
   TCP tunnel), `enable` + `restart`. **The name shown in the final summary is
   the real service name** — use exactly that value.
3. Validate: `sudo systemctl status <service>` active.

### Phase 9 — cloudflared logging with rotation

`sudo ./scripts/setup-cloudflared-logging.sh` — **needs `sudo`**
(edits `ExecStart` in `/etc/systemd/system/`; `chmod +x` on the script does
not solve it — the problem is write permission on a system folder). Note:
the script installs helpers in `~/scripts/` (user home), which is
different from the project repository's `scripts/` folder — create
`mkdir -p ~/scripts` if the script does not do it itself.

### Phase 10 — Deploy pipeline validation

Target flow (no manual command once configured):

```
push main → deploy.yml fires → image build → push to the profile registry
           → deploy via SSH (appleboy/ssh-action) → scripts/deploy.sh runs
             on the VPS (git pull + docker compose pull/up)
```

Validate with a test push and watch: green Action run +
`docker ps` showing the container `(healthy)`.

### Phase 11 — Automated backup (RClone + cronie + profile alert channel)

1. `sudo yum install -y cronie` → `systemctl enable crond` → `start crond`
   (Amazon Linux does not ship with cron by default).
2. If RClone was configured as `root`: copy
   `/root/.config/rclone/rclone.conf` to `~/.config/rclone/` and
   `chown <user>` — the backup scripts run as the deploy
   user via the user's cron, otherwise the remote is not seen.
3. `./scripts/setup-backup.sh` — **without `sudo`** (different from the
   Phase 9 logging script): installs RClone, configures the remote (OAuth),
   validates the alert channel (profile `alert_channel` — Telegram
   recipe validated in pack §infra-vps-setup item 11), schedules a daily cron (03:00).
4. Test: `rclone lsd <remote>:` (authentication) and `./scripts/backup_db.sh`
   (manual end-to-end run) before trusting the cron.

### Phase 12 — Final report

Checklist of the 11 phases with ✅/⚠️ state, the real names of the
created systemd services, the configured hostname/tunnel and pending items.
If something fails in production later, route to `gm-vps-troubleshoot`.

## Output template

```text
═══ gm-vps-setup — <RESULT> ═══

Server: <name> | Project: <repo> | Hostname: <something>.<profile dns_domain>
Architecture: x86_64 | Tunnel: <tunnel-name> (exclusive)

| Phase | Item | State |
|-------|------|-------|
| 1 | yum update + git + curl-minimal OK | ✅ |
| 2 | Docker 24.x + compose + buildx | ✅ |
...

⚠️ Pending items: <list or none>
Next step: test push to validate the pipeline (Phase 10).
```

## Edge cases

- **VPS already partially configured**: skip confirmed phases (idempotent
  in diagnosis — validate the criterion before suggesting the command).
- **ARM/Graviton**: swap `linux-x86_64`/`linux-amd64` for
  `linux-aarch64`/`linux-arm64` in the compose/buildx downloads.
- **AL2023 without yum**: use the `dnf` equivalent.
- **Operator proposes reusing another server's tunnel**: abort
  Phase 7 with the lesson learned (strict rule) — create a new tunnel.
- **Autostart script re-run** (name/hostname fix): the
  script creates the new service but does NOT remove the old one — follow
  with the duplicate services section of `gm-vps-troubleshoot`.
- **Action secret with the wrong key pasted**: generate a new dedicated
  key instead of debugging the old secret (faster and safer).
- **Organization without a pack**: the phases are
  neutral — derive OS/registry/domain/channel from the profile; new
  production lessons must be born in the org pack (propose creating it
  via gm-workflow-builder).
- **New production symptom/lesson**: register it in the organization pack
  (with operator confirmation) or via
  `gm-workflow-improver`.
