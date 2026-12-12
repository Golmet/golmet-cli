---
name: gm-mcp-figma-setup
description: >-
   Figma MCP configuration wizard (figma-developer-mcp / Framelink) for OpenCode — verifies the server in the global opencode.jsonc or creates an entry in the project scope (.opencode/opencode.json), guides the registration of the FIGMA_API_KEY env var (never prints, logs or commits the token), enables enabled: true and validates the connection with the Figma API. Idempotent and executed on demand. Use when the user asks for "configurar MCP Figma", "setup figma mcp", "conectar figma ao opencode", "token do figma" or "configurar figma developer mcp".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-mcp-figma-setup - Figma MCP (figma-developer-mcp) setup wizard

Configures Figma access via MCP (`figma-developer-mcp`, the Framelink package) so that
skills like `gm-figma-tasks` can read real designs (frames, components, tokens)
as pipeline input. Idempotent: can be re-run at any time —
already satisfied steps are merely confirmed.

## Reads (upstream)

- `~/.config/opencode/opencode.jsonc` — global config (`figma` server already defined, `enabled: false` by default)
- Project `.opencode/opencode.json` — local config (per-project scope, optional)
- Env var `FIGMA_API_KEY` — EXISTENCE only (`[Environment]::GetEnvironmentVariable('FIGMA_API_KEY','User') -ne $null`); NEVER print the value
- Project `AGENTS.md` — to document the available tools (optional)

## Generates (downstream)

- Adjustment to the `mcp.figma` block (`enabled: true`) — global or per project
- User env var `FIGMA_API_KEY` (via Windows Environment Variables or PowerShell — the value comes from the operator, never echoed)
- `<!-- figma-mcp -->` section in the project `AGENTS.md` (optional)

## Never edits

- Application code
- `mcp` entries of other servers (azure-devops, playwright) — adds/adjusts ONLY the `figma` block
- **NO file containing the token value** — writing `FIGMA_API_KEY` into opencode.json(c), .env, docs, scripts, git is forbidden. The token lives EXCLUSIVELY in the user env var

## 1. Prerequisites

- **Node.js** >= 18 (for `npx figma-developer-mcp`)
- **Figma personal token** — the operator generates it in Figma → Settings → Account → Personal access tokens (the `file_content:read` scope is enough for reading designs)
- **OpenCode restart** after changes — config and env var are not hot-reloaded

## 2. Check the server in the config

The `figma` server is already defined in the global config (`~/.config/opencode/opencode.jsonc`):

```json
"figma": {
  "type": "local",
  "command": ["npx", "-y", "figma-developer-mcp", "--stdio"],
  "enabled": false
}
```

Check:
1. Does the block exist? If not (new machine), add it exactly as above.
2. Is `figma-developer-mcp` in the NPM registry? Test: `npx -y figma-developer-mcp --help`.

### Global vs project scope

| Scope | When to use |
|--------|-------------|
| Global (opencode.jsonc) — this repo's default | The workflow uses Figma as input in any project; the server stays defined but enabled |
| Project (.opencode/opencode.json) | When only one specific project consumes Figma |

If you opt for project scope, add to `.opencode/opencode.json`:

```json
{
  "mcp": {
    "figma": {
      "type": "local",
      "command": ["npx", "-y", "figma-developer-mcp", "--stdio"],
      "enabled": true
    }
  }
}
```

## 3. Register the FIGMA_API_KEY env var (without exposing the token)

`figma-developer-mcp` reads the `FIGMA_API_KEY` env var from the process. Since OpenCode inherits
the user environment, register the variable at the USER level of Windows.

**Option A — GUI (recommended, nothing goes to history):**
1. `Win+R` → `sysdm.cpl` → Advanced tab → Environment Variables
2. User variables → New → Name: `FIGMA_API_KEY`, Value: paste the token
3. OK and REOPEN the terminal/OpenCode

**Option B — PowerShell (the value does not go to history as a literal):**

```powershell
$v = Read-Host -Prompt 'Paste the FIGMA token (hidden input does not exist in Read-Host; paste carefully)'
[Environment]::SetEnvironmentVariable('FIGMA_API_KEY', $v, 'User')
$v = $null  # discard from session memory
```

**Absolute prohibitions:**
- NEVER `echo`, `Write-Host`, log or screenshot the token
- NEVER `setx FIGMA_API_KEY <value>` with the value inline (it goes to shell history and to the process command line)
- NEVER write the token into `opencode.json(c)`, `.env`, docs or commits

## 4. Enable the server

In the chosen scope (Step 2), change `"enabled": false` → `"enabled": true` in the `figma` block.
Edit ONLY that block — do not touch `azure-devops` or `playwright`.

## 5. Validation

After **restarting OpenCode** (reopening the terminal, so the env var takes effect):

1. **Available tools** — the server tools appear with the `figma_` prefix:
   `figma_get_metadata`, `figma_get_code`, `figma_get_screenshot`, `figma_get_variable_defs`.
2. **Real connection** — call `figma_get_metadata` with an operator-owned Figma file link
   (or a public test one). Expected URL: `https://www.figma.com/design/<fileKey>/<Name>?node-id=<x-y>`.
3. If it returns the file metadata (name, frames) → connection OK.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| `{"error": "..."}` 403/404 on the call | Token invalid/expired or no access to the file | Regenerate the token in Figma; check the `file_content:read` scope and permission on the file |
| `FIGMA_API_KEY` missing / Invalid API key | Env var not registered or stale session | Redo Step 3 and REOPEN the terminal/OpenCode (setx/env do not apply to already-open processes) |
| `npx: command not found` | Node.js missing | Install Node.js >= 18 |
| MCP server not responding | Server did not start | Check the `figma` block in the config and restart OpenCode |
| `figma_*` tools do not appear | Server `enabled: false` or invalid config | Step 4; validate the config JSON (commas/quotes) |

## Error mode

- Connection failure in validation: follow the Troubleshooting table; if it persists, ask the operator to regenerate the token (never ask them to PASTE the token in the chat).
- `figma` block already existing: idempotent — just confirm/change `enabled`; never duplicate the entry.
- Operator tries to paste the token into chat/file: refuse and point to Step 3 (env var).

## Edge Cases

- **CI/CD or service session:** register `FIGMA_API_KEY` as a runner environment secret (never in the repo).
- **Corporate proxy:** `figma-developer-mcp` respects `HTTPS_PROXY`; set the user env var if the Figma API requires a proxy.
- **Multiple tokens/accounts:** one token per env var; to switch accounts, replace the value of the same variable (do not create a second MCP entry).
- **Operator asks for the server enabled globally by default:** fine — the server only consumes context when OpenCode starts; if it feels heavy, keep `enabled: false` and enable it only in the project that uses Figma.
