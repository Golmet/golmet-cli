---
name: gm-aws-setup
description: >-
   AWS access configuration wizard for the workflow — verifies AWS CLI v2 installed (winget id `Amazon.AWSCLI`; default path `C:\Program Files\Amazon\AWSCLIV2\aws.exe` when PATH was not updated), validates the PRESENCE of the official `aws-mcp` MCP server in opencode.jsonc (validates only — does not install nor edit the config), guides the creation of the access key pair in the IAM console (step executed by the OPERATOR in the web console), configures credentials ALWAYS via interactive `aws configure --profile <name>` in the operator's terminal (never receives, prints, logs or stores the console password nor access keys), validates with `aws sts get-caller-identity --profile <name>` and closes with mandatory hygiene (MFA on the IAM user, rotation of the exposed password, `~/.aws` never inside a repo). Idempotent and executed on demand; delegated by gm-setup. Use when the user asks for "configurar aws", "setup aws", "aws cli", "credenciais aws", "perfil aws" or "onboarding aws".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-aws-setup — AWS Access Setup Wizard

Sets up AWS access on a machine: ensures the AWS CLI is installed, the MCP server
`aws-mcp` is present, credentials are configured per profile and validated via
STS. Precondition for any AWS use by the workflow (deploy
infra, audit, AWS skills of the official MCP). Idempotent — can be re-run;
already-complete steps are skipped and an existing profile is not overwritten without
confirmation.

## Differentiation

| Component | Scope |
|------------|--------|
| `gm-aws-setup` (this one) | Configures **access** (CLI + per-profile credentials + MCP present); thin wizard — does NOT embed AWS domain knowledge |
| `signing-in-to-aws` (skill embedded in the `aws-mcp` MCP) | **Living reference for AWS authentication** — how to obtain/renew credentials at runtime; cite it for authentication questions, do not duplicate it here |
| AWS skills of the `aws-mcp` (e.g.: `aws-security`, `aws-storage`, `aws-deployment`) | AWS domain knowledge per service — they consume the access configured by this skill |
| `gm-setup` | Delegator — calls this skill in Step 5c |

Mirror of `gm-gh-setup` (which sets up the gh CLI for the GitHub domain).

## Reads (upstream)

- Output of `aws --version` — is the CLI present? If the PATH was not updated
  after a recent install, fallback: `Test-Path 'C:\Program Files\Amazon\AWSCLIV2\aws.exe'`
- `~/.config/opencode/opencode.jsonc` — is the `mcp."aws-mcp"` block present?
  `enabled: true`? (**READ-ONLY** — never edits the jsonc)
- Output of `aws configure list-profiles` — existing profiles (NAMES only;
  NEVER the contents of `~/.aws/credentials`)
- Output of `aws sts get-caller-identity --profile <name>` — identity ARN/account
  (validation)
- `profile/client-profile.md` — client profile (IMP-103), optional, to
  record the AWS provider (account/region/profile — NEVER a secret)

## Generates (downstream)

- Textual validation report (does not persist a file)
- Authenticated state of the AWS CLI (side effect: `aws configure
  --profile` executed INTERACTIVELY by the operator in the terminal — writes
  to `~/.aws`, outside any repo)
- Optional, under confirmation: the `<!-- provider-aws -->` block in
  `profile/client-profile.md` (account, region and profile — gitignored,
  IMP-103; NEVER the access key)

## Never edits

- `opencode.jsonc` — this skill ONLY validates the presence of the `aws-mcp` server;
  installing/enabling the server is the operator's decision (out of scope
  for this run)
- **NO file with credentials** — writing the IAM console
  password, Access Key ID or Secret Access Key to any file is forbidden (versioned OR
  gitignored: client-profile, .env, docs, scripts, commit). Credentials
  live EXCLUSIVELY in `~/.aws`, written by the operator's interactive `aws configure`
- Application code and workflow module artifacts
- Remote — never commits or pushes

## Tools

- `bash` (read-only validations: `aws --version`,
  `aws configure list-profiles`, `aws sts get-caller-identity`; Test-Path
  for the CLI and `~/.aws`)
- `question` (GROUPED questions — IMP-043: install the CLI? configure the
  profile now? register the provider in the client-profile?)
- `read` (opencode.jsonc for the `mcp."aws-mcp"` block;
  profile/client-profile.md when registering the provider)
- `edit` (ONLY under explicit confirmation: `profile/client-profile.md` —
  AWS provider block without secrets)

## Error mode

`warn` — failed validations do not block wizard completion:
they enter the report as ⚠️ with remediation guidance. Only `strict` on the
minimal final validation: without the AWS CLI installed, the report ends with
a clear failure and guides `winget install --id Amazon.AWSCLI -e`. **Security
exception, always strict:** a credential (console password or access key)
pasted into the chat or into a file → immediate refusal, guide DEACTIVATING the
exposed key in the IAM console and creating another one, redoing Steps 4-5.

## Commit format

None — this wizard does not edit versioned artifacts and never commits.

## Algorithm

### Synchronous flow (mandatory)

```
Step 1 → Step 2 → Step 3 → Step 4 → Step 5 → Step 6 → Step 7 → Step 8
            ↓                     ↓           ↓           ↓
         [skip]             [operator]   [operator]  [checklist]
```

### Step 1 — Detect current state

```powershell
aws --version 2>&1
# fallback if the PATH still lacks the CLI after a recent install:
Test-Path 'C:\Program Files\Amazon\AWSCLIV2\aws.exe'
aws configure list-profiles 2>&1   # profile names only
Test-Path "$HOME\.aws"
```

Build the diagnosis:

| Item | Source | Expected state |
|------|-------|----------------|
| AWS CLI installed | `aws --version` | `aws-cli/2.x` displayed |
| Profiles configured | `aws configure list-profiles` | >= 1 profile listed (names only) |
| MCP server `aws-mcp` | opencode.jsonc, `mcp."aws-mcp"` block | present + `enabled: true` |
| Valid identity | `aws sts get-caller-identity --profile <name>` | IAM user ARN |

Display the diagnosis before guiding any change.

### Step 2 — CLI installation (if absent)

If `aws --version` fails (and the path fallback too):

```powershell
winget install --id Amazon.AWSCLI -e
```

After installing, ask for confirmation to revalidate (`aws --version`). If still
absent (PATH not updated), guide REOPENING the terminal/session and use the
fallback `Test-Path 'C:\Program Files\Amazon\AWSCLIV2\aws.exe'`;
if the absence persists, record ⚠️ and end with a clear failure (strict).

### Step 3 — Validate the `aws-mcp` MCP server (presence only)

Read `~/.config/opencode/opencode.jsonc` and check the
`mcp."aws-mcp"` block:

| State | Action |
|--------|------|
| Absent | ⚠️ pending item — the skill does NOT edit the jsonc; installing/enabling the server is the operator's decision; re-run later |
| Present, `enabled: false` | ⚠️ pending item — enabling is the operator's decision (not edited by this skill); the embedded AWS skills only count after enabling + RESTARTING the OpenCode |
| Present + `enabled: true` | ✓ confirmed |

**KISS boundary:** this skill does not install, download or edit MCP
config — AWS domain knowledge already comes embedded in the official
server (skills like `signing-in-to-aws`); duplicating it here would violate the thin
wizard scope.

### Step 4 — Access key pair in the IAM console (operator executes)

Use case: programmatic access via CLI. Guide the OPERATOR (step in the
web console, outside the machine):

1. IAM console → Users → `<operator-iam-user>` → Security
   credentials
2. Create access key → use case **Command Line Interface (CLI)**
3. (Recommended) key description/tag for traceability
4. The console displays the Access Key ID + Secret Access Key **once only** —
   the operator uses them right away in Step 5, in the terminal

**Absolute prohibitions:**
- NEVER create an access key on the **root** account — IAM user only, with minimum
  scope
- NEVER paste the Access Key ID or Secret into this skill's chat (the wizard does
  not receive secrets)
- NEVER write to a file, global env var, log or commit
- In doubt about credential method/renewal → cite the
  `signing-in-to-aws` skill of the `aws-mcp` MCP (living reference), do not improvise

### Step 5 — Configure credentials (`aws configure --profile`, operator's terminal)

Configuration is ALWAYS interactive, executed by the OPERATOR in the terminal:

```powershell
aws configure --profile <profile-name>
# AWS Access Key ID:     <pasted by the operator directly into the terminal>
# AWS Secret Access Key: <same>
# Default region name:   <region, e.g.: us-east-1 / sa-east-1>
# Default output format: json
```

- The wizard NEVER runs this command with inline values, NEVER receives the
  answers and NEVER writes `~/.aws/credentials` on its own
- Existing profile with the same name → ask before guiding an
  overwrite (idempotency: without confirmation, skip and record
  ✓ "profile already exists")
- Advanced alternative (on the operator's request): `aws configure sso` —
  guide and validate the same way (Step 6)

### Step 6 — Validate credentials

```powershell
aws sts get-caller-identity --profile <profile-name>
```

- Success → JSON with `Arn`, `Account`, `UserId` — display the ARN and account
  (non-sensitive data) as confirmation
- `Unable to locate credentials` → Step 5 not completed for that profile
- `InvalidClientTokenId` / `SignatureDoesNotMatch` → invalid key or
  pasted wrong; redo Steps 4-5 (and deactivate the old key in IAM)
- `AccessDenied` on STS → the IAM user policy lacks
  `sts:GetCallerIdentity` (minimum permission)

### Step 7 — Security hygiene (mandatory in the report)

Checklist displayed at the end, with remediation guidance for each missing
item:

| Item | Guidance |
|------|-----------|
| MFA on the IAM user | IAM console → Security credentials → Assign MFA device; the CLI uses a temporary session (`sts get-session-token` + `--serial-number`/`token-code`) |
| Console password exposed/not rotated | Change the password in the console; if the password went through chat/e-mail/logs, change it IMMEDIATELY |
| `~/.aws` never inside a repo | `~/.aws` lives in `$HOME`, outside any repo; validate that the projects directory contains no loose `credentials`/`config` files |

### Step 8 — (optional, under confirmation) Register the AWS provider + final report

**Optional, only with explicit confirmation:** write to
`profile/client-profile.md` (gitignored — IMP-103) an AWS provider
block:

```markdown
<!-- provider-aws -->
AWS account: <12 digits — Account field from STS>
Default region: <region>
CLI profile: <profile-name>
<!-- /provider-aws -->
```

NEVER write the Access Key ID, Secret or password — non-sensitive data
only (account/region/profile). Without confirmation, skip and record ℹ️.

Final report:

```text
═══ gm-aws-setup — <RESULT> ═══

✅ AWS CLI: aws-cli/2.x | ⚠️ Absent — winget install --id Amazon.AWSCLI -e
✅ MCP server aws-mcp: present and enabled | ⚠️ <pending item — skill does not edit the jsonc>
✅ Profile <name>: ARN <user-arn> | ⚠️ <Step 6 error>
🔒 Hygiene: MFA ✓/⚠️ | rotation ✓/⚠️ | ~/.aws outside repo ✓/⚠️
ℹ️ Provider in the client-profile: registered | not registered (optional)

🔍 Validation:
| Check | State | Note |

Suggested next step: continue gm-setup (Step 6 — environment
validation), or use the official MCP's AWS skills with the access configured.
```

## Edge Cases

- **Re-run (idempotent):** steps already OK are skipped; an existing
  profile is not overwritten without confirmation — credential rotation =
  redo Step 5 with the SAME profile name (never create a second
  entry).
- **Multiple profiles:** `aws configure list-profiles` lists them all; validate
  the informed target profile (or ask with a grouped `question`) — never
  display credential contents, names only.
- **Credential pasted into chat/file:** immediate refusal (strict);
  guide DEACTIVATING the exposed key in the IAM console, creating another
  one and redoing Steps 4-5.
- **Root account:** refuse to create/guide a root access key — IAM user
  only.
- **aws-mcp absent/disabled:** ⚠️ pending item without blocking
  CLI/credentials (the CLI works independently of the MCP); AWS
  skills embedded only count after enabling + restarting the OpenCode.
- **SSO (IAM Identity Center):** advanced case — guide
  `aws configure sso` (operator's terminal); validation as in Step 6; the
  profile name comes from SSO.
- **PATH without the CLI after installation:** use the default path
  fallback (`C:\Program Files\Amazon\AWSCLIV2\aws.exe`); if it persists, guide
  reopening the terminal.
- **Corporate proxy:** the CLI respects proxy env vars; configure them if the
  network requires.
- **Delegated by gm-setup:** when done, return the report so the
  parent wizard can proceed to Step 6 (environment validation).
