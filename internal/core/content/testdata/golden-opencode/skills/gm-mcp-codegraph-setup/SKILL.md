---
name: gm-mcp-codegraph-setup
description: >-
   MCP configuration wizard for codebase-memory-mcp (DeusData — code knowledge graph via tree-sitter + Hybrid LSP) in OpenCode — detects an existing installation (idempotent), downloads the official release with MANDATORY supply-chain verification (SHA-256 of checksums.txt + gh attestation verify SLSA L3 + Windows Defender scan), configures MANUALLY in the global opencode.jsonc (current scope of this machine — repo-agnostic server, operator decision 2026-10-23; project scope only if requested; install.ps1 NEVER executed) and validates with a smoke test. Use when the user asks for "configurar MCP codegraph", "setup codebase-memory", "codegraph mcp", "grafo de código via MCP", "indexar repo no grafo" or "codebase-memory-mcp".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-codegraph-setup — codebase-memory-mcp MCP Setup Wizard

Code knowledge graph via MCP (tree-sitter + Hybrid LSP, single C binary,
MIT) for assisted reverse engineering. **Stance adopted in the workflow: the graph
is a deterministic complement to grep (P-01 of the reverse-engineering base) — it never
replaces the per-stack pattern matrix.**

Knowledge-first foundation:
`~/.config/opencode/knowledge/reverse-engineering/KNOWLEDGE.md` §"Validated
tool — codebase-memory-mcp (pilot 2026-10-23)" — read that section before
operating; it contains the measured gains and the canonical limitations.

- Canonical repo: **DeusData/codebase-memory-mcp** — NEVER `elarsaks/` (mirror
  with 0 stars; distrust unofficial forks).
- Version validated in the pilot: **v0.12.1** (client .NET product: 5,832 nodes /
  25,322 edges in 8.5s).
- **`install.ps1` is NEVER executed** — the installer writes to agent configs
  automatically (security decision from the pilot). Manual MCP config
  only.
- Idempotent: a second run re-validates and reports "already configured".

## Reads (upstream)

- `~/.config/opencode/knowledge/reverse-engineering/KNOWLEDGE.md` — domain
  base (version >= 1.1.0; validated tool section)
- `%LOCALAPPDATA%\Programs\cbm\codebase-memory-mcp.exe` (Windows) or
  `~/.local/bin/codebase-memory-mcp` (Linux/Mac) — binary already installed?
- `~/.config/opencode/opencode.jsonc` (current scope) or
  the project's `.opencode/opencode.json` (if project scope) — entry
  `mcp.codebase-memory-mcp` already exists?
- Latest release from DeusData on GitHub via `gh release view` (tag + assets)

## Generates (downstream)

- `mcp.codebase-memory-mcp` block in the global `opencode.jsonc` (current scope)
  or in the project's `.opencode/opencode.json` (if project scope)
- Binary in `%LOCALAPPDATA%\Programs\cbm\` (Windows) or `~/.local/bin/`
  (Linux/Mac)
- Derived cache `~/.cache/codebase-memory-mcp/` — **contains the indexed code
  graph (data derived from client code — treat under LGPD; see
  Uninstall)**

## Never edits

- Anything else in the global config `~/.config/opencode/opencode.jsonc`
  (permission, plugins, other servers) — edits ONLY the block
  `mcp.codebase-memory-mcp`; global scope only with an explicit operator
  decision (current on this machine since 2026-10-23)
- `mcp` entries of other servers (azure-devops, playwright, figma, sqlite,
  postgres) — edits ONLY the `codebase-memory-mcp` block
- **Runs the project's `install.ps1` — NEVER** (writes to agent configs
  automatically)
- Application code and workflow module artifacts
- `agents/*.md` — this skill does NOT enable the `mcp.*` permission for
  `@gm-reverse-orchestrator` (separate improver/builder task)
- `evals/golden-human/`

## 1. Prerequisites

- **gh CLI authenticated** (release view + attestation verify)
- **Windows amd64** or Linux/Mac (arm64 → Edge cases)
- **Network** to `github.com` (release, checksums, attestation)
- **OpenCode restart** after editing config — it is not hot-reloaded

## 2. Current state (idempotency)

**Step 1 — binary:**

```powershell
Test-Path "$env:LOCALAPPDATA\Programs\cbm\codebase-memory-mcp.exe"
# Linux/Mac: test -x ~/.local/bin/codebase-memory-mcp
```

Binary present → jump to Step 3 (version re-validation) and check
Step 4.

**Step 2 — config:** does the `mcp.codebase-memory-mcp` block already exist in
the global `opencode.jsonc` (current scope) or in the project's
`.opencode/opencode.json` (if project scope) with `"enabled": true`?

- Binary + config OK → jump to Step 5 (smoke test) and report
  "already configured".
- Both OK including smoke test → finish with the checklist filled in.

## 3. Download and verify the supply chain (MANDATORY — strict error mode)

If the binary does not exist. Guided mode — the operator runs it; the skill
suggests the commands. **NEVER extract/install before the 3 checks are green.**

```powershell
# 1. Discover the official latest release (DeusData — NEVER elarsaks)
gh release view --repo DeusData/codebase-memory-mcp --json tagName,assets |
  ConvertFrom-Json

# 2. Download asset + checksums to Temp
$dst = "$env:TEMP\cbm"
New-Item -ItemType Directory -Force -Path $dst | Out-Null
$tag = '<release-tag>'            # e.g. v0.12.1
$asset = '<codebase-memory-mcp_windows_amd64.zip>'   # exact asset name
$base = "https://github.com/DeusData/codebase-memory-mcp/releases/download/$tag"
Invoke-WebRequest "$base/$asset" -OutFile "$dst\$asset"
Invoke-WebRequest "$base/checksums.txt" -OutFile "$dst\checksums.txt"

# 3a. SHA-256 vs checksums.txt — mismatch = ABORT
$expected = (Get-Content "$dst\checksums.txt" |
  Select-String [regex]::Escape($asset)).Line.Split(' ')[0]
$actual = (Get-FileHash "$dst\$asset" -Algorithm SHA256).Hash.ToLower()
if ($expected.ToLower() -ne $actual) { throw 'SHA256 mismatch — do NOT install.' }

# 3b. SLSA attestation — failure = ABORT
gh attestation verify "$dst\$asset" `
  --repo DeusData/codebase-memory-mcp `
  --signer-workflow "DeusData/codebase-memory-mcp/.github/workflows/_build.yml"

# 3c. Windows Defender — detection = ABORT
& "$env:ProgramData\Microsoft\Windows Defender\Platforms\*\MpCmdRun.exe" `
  -Scan -ScanType 3 -File "$dst\$asset"

# 4. Only now extract and install
$ins = "$env:LOCALAPPDATA\Programs\cbm"
New-Item -ItemType Directory -Force -Path $ins | Out-Null
Expand-Archive "$dst\$asset" -DestinationPath $ins -Force
Test-Path "$ins\codebase-memory-mcp.exe"
# Linux/Mac: extract tar.gz to ~/.local/bin/ and chmod +x
```

**Any failure in the 3 checks (hash, attestation, Defender) = ABORT**
with an explicit instruction NOT to proceed (see Error mode).

> ⚠️ `install.ps1` in the zip: do NOT run it — extract only the binary.

## 4. MCP config (global scope — current)

Add the `codebase-memory-mcp` block inside `"mcp"` in the
global `~/.config/opencode/opencode.jsonc`:

```json
{
  "mcp": {
    "codebase-memory-mcp": {
      "type": "local",
      "command": ["C:\\Users\\<user>\\AppData\\Local\\Programs\\cbm\\codebase-memory-mcp.exe"],
      "enabled": true
    }
  }
}
```

- **Global scope is the current one on this machine** (explicit operator
  decision on 2026-10-23): the server is repo-agnostic (indexes any
  `repo_path` via tools) and `@gm-reverse-orchestrator` operates over N
  product repos; accepted cost: MCP tools in every session.
- **On new machines/scopes:** ask — global = recommended for workflow
  docs; project (`.opencode/opencode.json` of the target, same JSON block
  above) = restricted use. Never touch other config blocks.
- Escaped backslashes (`\\`) in JSON; paste the binary's real path.
- Edit ONLY the `codebase-memory-mcp` block — other servers untouched.
- **OpenCode restart** for the `codebase-memory-mcp_*` tools to appear.

## 5. Smoke test

After restarting OpenCode, with the MCP tools in the catalog:

1. `list_projects` — live server handshake.
2. `index_repository` with an **absolute** `repo_path` of a small repo (or
   the operator's repo, with a warning that the indexed code graph lands in
   `~/.cache/codebase-memory-mcp/` — LGPD).
3. `search_graph` with a simple `name_pattern` regex (e.g. `.*Configuration.*`)
   and a small `limit` — confirm it returns nodes with file + lines.

A response with nodes and metadata = smoke test OK. Failure →
Troubleshooting table (CLI as the diagnostic fallback — §6).

## 6. Operation commands — CLI fallback (pre-restart/troubleshooting)

Primary usage = MCP tools (§5). The CLI below serves for diagnostics when
MCP fails and for the pre-restart smoke test. Rules — they save
troubleshooting time:

| Rule | Detail |
|-------|---------|
| **Always `--args-file <path.json>`** | Inline JSON is fragile in PowerShell — write the args to a `.json` in Temp and pass the path |
| **Exit code 1 even on success** | Cosmetic CLI behavior — NOT a failure; validate via stdout/JSON |
| **Filter stderr** | `2>$null` — suppresses the allocator warning on stderr |

```powershell
# CLI invocation pattern
@{ repo_path = 'C:\Users\<user>\...\target-repo' } | ConvertTo-Json |
  Set-Content "$env:TEMP\cbm-args.json" -Encoding ASCII
& "$env:LOCALAPPDATA\Programs\cbm\codebase-memory-mcp.exe" `
  --tool index_repository --args-file "$env:TEMP\cbm-args.json" 2>$null
```

Relevant flags:

| Tool | Args | Notes |
|------|------|-------|
| `index_repository` | `repo_path` (absolute) | Indexes the repo into the graph |
| `search_graph` | `name_pattern` (regex), `label`, `limit` | Searches nodes — e.g. `*Configuration*` listed 19 EF configs with file+lines in 1 query |
| `trace_path` | `function_name`, `direction` (callers/callees), `depth` (1–5) | Multi-file call chains — 47 callers traced with hop-distance in the pilot; grep cannot do that |
| `get_architecture` | `aspects`: `clusters`, `boundaries`, `layers`, `routes` | Louvain clusters + boundaries by real fan-in/fan-out (confirms architecture by call graph, not by folders — P-07) |
| `list_projects` | — | Indexed projects |
| `delete_project` | project | Removes a repo's graph |

Useful labels: `Class`, `Method`, `Function`, `Route`, `File`, `Folder`,
`Module`.

## 7. Report final state

Wizard closing checklist:

- [ ] Binary in `%LOCALAPPDATA%\Programs\cbm\` — supply chain verified
      (SHA-256 ✓ · SLSA attestation ✓ · Defender ✓)
- [ ] `mcp.codebase-memory-mcp` block in the chosen scope (global:
      `opencode.jsonc` · project: `.opencode/opencode.json`) — other servers
      and blocks untouched
- [ ] `install.ps1` NOT executed
- [ ] Smoke test OK (`list_projects` → `index_repository` → `search_graph`)
- [ ] Operator aware: cache `~/.cache/codebase-memory-mcp/` contains the
      indexed code graph (LGPD)
- [ ] **OpenCode restart pending?** — config is not hot-reloaded

## Declared limitation (consult before operating)

- `Route` nodes **do not capture ASP.NET attributes** (`[HttpGet]`, `[Route]`) —
  for **endpoint inventory**, keep the per-stack grep matrix
  (Slice 3 of gm-reverse-orchestrator); the graph comes in as a complement for
  handler **call chains** (`trace_path`).
- The graph is a complement to grep (P-01) — never the primary source of
  evidence; citations remain anchored to file+line (P-02).

## Available tools

| Tool | Usage | Example |
|------|-----|---------|
| `index_repository` | Indexes a repo into the graph | `{ repo_path: "C:\\...\\repo" }` |
| `search_graph` | Searches nodes (regex/label) | `{ name_pattern: ".*Config.*", limit: 20 }` |
| `trace_path` | Call chains (callers/callees) | `{ function_name: "X", depth: 3 }` |
| `get_architecture` | Clusters/boundaries/layers/routes | `{ aspects: ["clusters","boundaries"] }` |
| `list_projects` | Indexed projects | `{}` |
| `delete_project` | Removes a project's graph | `{ project: "<name>" }` |

## Uninstall

1. Remove the `mcp.codebase-memory-mcp` block from the config where it was
   written (global: `~/.config/opencode/opencode.jsonc` · project:
   `.opencode/opencode.json`).
2. Remove the binary (`%LOCALAPPDATA%\Programs\cbm\` or `~/.local/bin/`).
3. Remove `~/.cache/codebase-memory-mcp/` — **LGPD: the cache contains the
   indexed code graph (data derived from client code)**; remove on
   uninstall, machine change or contract termination.
4. Restart OpenCode.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| CLI exits with **exit code 1** on a successful operation | Known cosmetic behavior | NOT a failure — validate via the JSON on stdout |
| JSON parsing error in PowerShell | Inline JSON in the command | Always `--args-file <path.json>` (Step 6) |
| Noisy warning on stderr | Binary allocator | Filter with `2>$null` |
| MCP tools do not appear | Config not loaded / no restart | Check the block in the global `opencode.jsonc` (or `.opencode/opencode.json`) and restart |
| `gh attestation verify` fails | Asset from a mirror/fork or unofficial release | ABORT — use only the DeusData repo; never `elarsaks/` |
| `SHA256 mismatch` | Corrupted download or wrong asset | Download again; check the asset and architecture |
| Empty `search_graph` | Repo not indexed or pattern does not match | Run `index_repository` first; try a broader regex |
| Incomplete endpoint inventory via the graph | `Route`/ASP.NET attribute limitation | Use grep for endpoints; the graph only for call chains |
| Slow indexing on a large repo | Repo size | Wait (pilot: 5.8k nodes/25.3k edges in 8.5s on a medium .NET repo); avoid re-indexing every session |

## Error mode

- **Any supply-chain verification failure (SHA-256, attestation,
  Defender): ABORT with an explicit instruction NOT to install/proceed** —
  suggest manual download + verification and resume the wizard only with
  the 3 checks green.
- **`install.ps1` present in the zip: do NOT run it** — extract only the
  binary.
- **Config with invalid JSON (global or project): abort and report** —
  never rewrite the config on your own.
- **`codebase-memory-mcp` block already present:** idempotent — confirm the
  path and `enabled`; never duplicate the entry.
- **Target repository is not the client's/out of scope: ask for
  confirmation** before indexing (the cache will then contain the graph of
  that code).

## Edge cases

- **Binary already installed (pilot):** detect and report "already
  configured" — re-validate the version vs latest; never overwrite without
  explicit confirmation.
- **Linux/Mac:** binary in `~/.local/bin/codebase-memory-mcp` (`chmod +x`);
  same supply chain (checksums + attestation; Defender does not apply).
- **Windows ARM64:** check whether the release publishes an arm64 asset;
  if not, report unavailability — do not use the amd64 asset.
- **Scope not decided / new machine:** ask (IMP-043) — warn about the
  context cost in every session and the client-code cache; only configure
  globally after explicit confirmation (on this machine: current since
  2026-10-23).
- **Multiple projects in project scope:** one MCP entry per project
  pointing to the SAME binary — do not duplicate the binary (in global
  scope, a single entry serves all).
- **Indexed repo went stale:** re-run `index_repository` after large code
  changes; `delete_project` first if the old index is no longer needed.
- **Environment without `gh`:** attestation verify is mandatory — without
  gh, instruct installation/authentication (gm-gh-setup) or manual
  download with manual hash verification; never skip the check.

## Suggested commit format

`feat(skills): add gm-mcp-codegraph-setup (codegraph MCP — pilot v0.12.1)`
