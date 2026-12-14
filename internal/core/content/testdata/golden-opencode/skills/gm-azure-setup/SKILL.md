---
name: gm-azure-setup
description: >-
   Azure DevOps MCP configuration wizard for the workflow — verifies the `azure-devops` server in the global opencode.jsonc, guides the registration of the PAT in the ADO_PAT_B64 user env var (never prints, logs or commits the token), enables enabled: true, validates the connection with the org/project defined in the client profile (profile/client-profile.md) and confirms the MCP tools. Idempotent and executed on demand; delegated by gm-setup. Use when the user asks for "configurar MCP Azure DevOps", "setup azure devops mcp", "configurar PAT do azure", "token do azure devops", "conectar azure boards ao opencode" or "onboarding azure".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-azure-setup — Azure DevOps MCP Setup Wizard

Sets up Azure DevOps access via MCP (`azure-devops/mcp`) so that the
`gm-azure-workitem-creator` skill (and `@gm-azure-orchestrator`) can
create/query work items in Azure Boards. Idempotent: can be
re-run at any time — steps already satisfied are merely
confirmed.

## Differentiation

| Skill | Scope |
|-------|--------|
| `gm-azure-setup` (this one) | Sets up **access** (MCP server + credential); does not create work items |
| `gm-azure-workitem-creator` | **Uses** the access to create work items from the delivery tasks |

Mirror of `gm-gh-setup` (which sets up the gh CLI for the GitHub domain).

## Reads (upstream)

- `~/.config/opencode/opencode.jsonc` — `mcp."azure-devops"` block (server already defined, `enabled: false` by default)
- Env var `ADO_PAT_B64` — EXISTENCE only (`[Environment]::GetEnvironmentVariable('ADO_PAT_B64','User') -ne $null`); NEVER print the value
- `profile/client-profile.md` — client profile (IMP-103): org, project, user, repos and tracker defaults. Single source of defaults — NEVER hardcode a client in this skill (global AGENTS.md keeps the local blocks, gitignored).

## Generates (downstream)

- Adjustment to the `mcp."azure-devops"` block (`enabled: true`) in opencode.jsonc
- User env var `ADO_PAT_B64` (PAT in base64 — the value comes from the operator, never echoed)
- Textual validation report (does not persist a file)

## Never edits

- Application code
- `mcp` entries of other servers (figma, playwright) — adjusts ONLY the `azure-devops` block
- **NO file with the PAT value** — writing to opencode.json(c), .env, docs, scripts, git is forbidden. The token lives EXCLUSIVELY in the user env var
- Workflow module artifacts (REQUIREMENTS, delivery, etc.)
- Remote — never commits nor pushes

## Tools

- `bash` (validations; PAT decoding **without echoing** the value)
- `question` (ask the operator what needs to be done when something is missing)
- `read` (read opencode.jsonc and AGENTS.md for context)
- `edit` (change only `"enabled": false` → `true` in the `azure-devops` block)

## Error mode

`warn` — validations that fail do not block wizard completion: they enter
the report as ⚠️ with fix guidance. Only the minimal final validation is
`strict`: with no PAT registered or with the server disabled, the report
ends with a clear failure and points to the missing step.

## Commit format

None — this wizard does not edit versioned artifacts and never commits.

## Algorithm

### Synchronous flow (mandatory)

```
Step 1 → Step 2 → Step 3 → Step 4 → Step 5 → Step 6
             ↘          ↘          ↘
           [skip]    [skip]    [skip]
```

### Step 1 — Detect current state

1. Check the `azure-devops` block in `~/.config/opencode/opencode.jsonc`:
   does it exist? Is `enabled` `true` or `false`?
2. Check the existence (never the value) of the env var:

```powershell
[bool][Environment]::GetEnvironmentVariable('ADO_PAT_B64','User')
```

Assemble the diagnosis:

| Item | Source | Expected state |
|------|-------|----------------|
| Server `azure-devops` defined | opencode.jsonc | `mcp."azure-devops"` block present |
| Enabled | opencode.jsonc | `"enabled": true` |
| PAT registered | env var `ADO_PAT_B64` (User) | `True` (existence only) |

Show the diagnosis before changing anything.

### Step 2 — Generate the PAT (if absent) without exposing it

Guide the operator to generate the Personal Access Token in Azure DevOps:
`https://dev.azure.com/<profile-org>` → User settings → Personal Access Tokens →
New Token. Minimum scope: **Work Items (Read & Write)**. Recommended
validity: 90 days (renewal via re-running this wizard).

**Absolute prohibitions:**
- NEVER `echo`, `Write-Host`, log or screenshot of the token
- NEVER `setx ADO_PAT_B64 <value>` with the value inline (it goes to shell history)
- NEVER write the PAT to opencode.json(c), .env, docs or commits

### Step 3 — Register ADO_PAT_B64 (without exposing it)

The server in opencode.jsonc reads `$env:ADO_PAT_B64` and the PAT is provided in
**base64**. Guide the registration at the Windows USER level:

**Option A — Graphical interface (recommended, nothing goes to history):**
1. `Win+R` → `sysdm.cpl` → Advanced tab → Environment Variables
2. User variables → New → Name: `ADO_PAT_B64`
3. Value: first convert the PAT to base64 **in a separate window**
   (`[Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes('YOUR_PAT'))`)
   and paste the result. Close the window without saving the script.
4. OK and REOPEN the terminal/OpenCode

**Option B — PowerShell (no literal in history):**

```powershell
$pat = Read-Host -AsSecureString -Prompt 'Paste the Azure DevOps PAT'
$b64 = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes(
  [System.Net.NetworkCredential]::new('', $pat).Password))
[Environment]::SetEnvironmentVariable('ADO_PAT_B64', $b64, 'User')
$b64 = $null; $pat = $null  # discard from session memory
```

### Step 4 — Enable the server

In `~/.config/opencode/opencode.jsonc`, change `"enabled": false` →
`"enabled": true` in the `azure-devops` block. Edit ONLY that block — do
not touch `figma` or `playwright`. The server command already pins the org
**<profile-org>** (`azure-devops/mcp <profile-org> --authentication pat`) — do
not change the command, only enable it.

### Step 5 — Validation

After **restarting OpenCode** (reopening the terminal, so the env var takes effect):

1. **Available tools** — the server's tools appear with the
   `azure-devops` prefix (e.g. work item creation/listing, Boards queries).
2. **Real connection** — list projects or query an existing work item in
   the profile org (profile/client-profile.md); the result must mention the profile project.
3. If it returns data from the org → connection OK.

### Step 6 — Final report

```text
═══ gm-azure-setup — <RESULT> ═══

✓. Server azure-devops: defined | enabled
✓. PAT (ADO_PAT_B64): registered | ⚠️ Missing — redo Step 3
✓. Profile org/project (client-profile.md): access confirmed | ⚠️ <error>

🔍 Validation:
| Check | State | Note |

Suggested next step: @gm-azure-orchestrator to create work items,
or continue gm-setup (Step 6 — environment validation).
```

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| `TF401027` / 401 in validation | PAT invalid, expired or insufficient scope | Regenerate the PAT with Work Items (Read & Write) scope; redo Step 3 |
| `ADO_PAT_B64` missing / null token | Env var not registered or stale session | Redo Step 3 and REOPEN the terminal/OpenCode |
| Invalid base64 in server decode | Pasted value is not base64 (raw PAT) | Redo the Step 3 conversion (Option B does it automatically) |
| `azure-devops` tools do not appear | Server `enabled: false` or invalid config | Step 4; validate the config JSON (commas/quotes) |
| Wrong org in queries | Server command changed | Restore the original command (`azure-devops/mcp <profile-org> --authentication pat`) |

## Edge Cases

- **Re-run (idempotent):** items already OK are skipped; nothing is redone. Expired PAT → only redo Steps 2-3.
- **PAT change:** replace the value of the SAME `ADO_PAT_B64` env var (never create a second MCP entry nor a second env var).
- **One-off other org/project:** the source of defaults is the client profile (profile/client-profile.md — IMP-103); to operate on another org/project, state it explicitly in the tool call — the wizard does not change the profile.
- **CI/CD or service session:** register `ADO_PAT_B64` as a secret of the runner environment (never in the repo).
- **Corporate proxy:** the local MCP respects proxy env vars; configure them if the network requires it.
- **Operator tries to paste the PAT into chat/a file:** refuse and point to Step 3 (env var).
- **Delegated by gm-setup:** when done, return the report so the parent wizard can move on to Step 6 (environment validation).
