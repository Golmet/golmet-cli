---
name: gm-mcp-sqlite-setup
description: >-
   Complete guide to configure the SQLite MCP (rusq/mcp-sqlite — native Go binary) in OpenCode — downloads the official release with SHA256 verification of checksums.txt (never installs a binary without a checked hash), installs in %LOCALAPPDATA%\Programs\mcp-sqlite\, writes the mcp.sqlite block in the global opencode.jsonc (no fixed database — the .db is chosen per session via open_database) and validates with a smoke test (MCP handshake + disposable database in Temp). Idempotent, executed on demand; delegated by gm-setup. Use when the user asks for "configurar MCP SQLite", "setup sqlite mcp", "conectar sqlite ao opencode" or "mcp de banco sqlite".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-sqlite-setup — SQLite MCP (rusq/mcp-sqlite) setup wizard

Step-by-step guide to integrate SQLite databases into OpenCode via MCP. Idempotent:
can be re-run at any time — already satisfied steps are merely
confirmed. The binary starts with NO database open; the `.db` file is chosen per
session with the `open_database` tool (a single MCP server serves N databases).

## Why rusq/mcp-sqlite (and not the alternatives)

| Server | Verdict | Reason |
|--------|----------|--------|
| `rusq/mcp-sqlite` (Go, native binary) | ✅ **chosen** | Starts without a database and exposes `open_database` — the `.db` is chosen per session |
| `@executeautomation/database-server` | ❌ do not use | Requires a fixed database path at startup (`process.exit(1)` without argument — verified in the source code) |
| `mcp-server-sqlite` (uvx/Python) | ❌ do not use | Same — fixed path mandatory at startup |

Validated version: **v0.0.3** (2026-08 release, the latest as of the validation date).

## Reads (upstream)

- `~/.config/opencode/opencode.jsonc` — global config (existing `mcp.sqlite` block?)
- `%LOCALAPPDATA%\Programs\mcp-sqlite\mcp-sqlite.exe` — binary already installed?
- Project `.opencode/opencode.json` — only if the operator asks for project scope

## Generates (downstream)

- `mcp.sqlite` block in `~/.config/opencode/opencode.jsonc` (global — default)
- `mcp-sqlite.exe` binary installed in `%LOCALAPPDATA%\Programs\mcp-sqlite\`
- `<!-- sqlite-mcp -->` section in the project `AGENTS.md` (optional, when project scope)

## Never edits

- Application code
- `mcp` entries of other servers (azure-devops, playwright, figma, postgres) — edits ONLY the `sqlite` block
- Content of the operator's real databases — smoke test ALWAYS with a disposable `.db` in Temp
- Never prints/logs tokens, connection strings or sensitive database data
- Never force-kills processes nor removes a `.db` locked by an active server handle
- Never installs the binary without checking the SHA256 against the release's `checksums.txt`

## 1. Prerequisites

- **Windows amd64** (arm64 → see Edge Cases)
- **Network** access to `github.com` (release + `checksums.txt`)
- **OpenCode restart** after editing the config — it is not hot-reloaded

## 2. Check current state (idempotency)

**Step 1 — config:** does the `mcp.sqlite` block already exist in `~/.config/opencode/opencode.jsonc`?
If it exists with `"enabled": true` → skip to Step 5 (validation) and confirm the binary.

> ⚠️ **PowerShell pitfall:** PS 5.1's `ConvertFrom-Json` does not parse JSONC
> (comments). Validate the config via OpenCode's hot-reload (the `sqlite_*`
> tools appear in the session catalog) or with a parser that supports comments — never
> with `ConvertFrom-Json` directly on the `.jsonc`.

**Step 2 — binary:** check the installation:

```powershell
Test-Path "$env:LOCALAPPDATA\Programs\mcp-sqlite\mcp-sqlite.exe"
```

> ℹ️ `mcp-sqlite.exe --help` prints the usage to **stderr** and exits with **code 1** —
> it is NOT a failure. Do not treat it as an error.

## 3. Download and install the binary (SHA256 mandatory)

Guided mode — the operator executes it on the machine; the skill suggests the commands.

```powershell
# 1. Download release and checksums (always from the official v0.0.3 release)
$dst = "$env:TEMP\mcp-sqlite"
New-Item -ItemType Directory -Force -Path $dst | Out-Null
$base = 'https://github.com/rusq/mcp-sqlite/releases/download/v0.0.3'
Invoke-WebRequest "$base/mcp-sqlite_0.0.3_windows_amd64.zip" -OutFile "$dst\mcp-sqlite.zip"
Invoke-WebRequest "$base/checksums.txt" -OutFile "$dst\checksums.txt"

# 2. Check SHA256 — MANDATORY before extracting/installing
$expected = (Get-Content "$dst\checksums.txt" |
  Select-String 'mcp-sqlite_0.0.3_windows_amd64.zip').Line.Split(' ')[0]
$actual = (Get-FileHash "$dst\mcp-sqlite.zip" -Algorithm SHA256).Hash.ToLower()
if ($expected.ToLower() -ne $actual) { throw 'SHA256 mismatch — DO NOT install.' }

# 3. Extract to the installation path (zip contains: mcp-sqlite.exe, LICENSE, README.md)
$ins = "$env:LOCALAPPDATA\Programs\mcp-sqlite"
New-Item -ItemType Directory -Force -Path $ins | Out-Null
Expand-Archive "$dst\mcp-sqlite.zip" -DestinationPath $ins -Force

# 4. Binary in place
Test-Path "$ins\mcp-sqlite.exe"
```

- **Hash mismatch or network failure → ABORT** (see Error mode) — never install a binary without a checked hash.
- Installation convention: `%LOCALAPPDATA%\Programs\mcp-sqlite\` (default validated on this machine).

## 4. Configure MCP in opencode.jsonc (global — default)

Add the `sqlite` block inside `"mcp"` in `~/.config/opencode/opencode.jsonc`:

```jsonc
"sqlite": {
  "type": "local",
  "command": ["C:\\Users\\<user>\\AppData\\Local\\Programs\\mcp-sqlite\\mcp-sqlite.exe"],
  "enabled": true,
  "timeout": 10000
}
```

- **Global scope is the default** (decision already made by the operator): local SQLite
  databases serve diagnostics in any project, and with no fixed database the server adds
  no cost beyond startup.
- Edit ONLY the `sqlite` block — do not touch `azure-devops`, `playwright`, `figma` or `postgres`.
- In JSON, path backslashes are escaped (`\\`) — paste the user's real path.
- `"timeout": 10000` covers the native binary's cold start.

### Project scope (optional)

If the operator asks for per-project scope, add the same block to the
project `.opencode/opencode.json` and document the tools in the project's
`AGENTS.md` (section `<!-- sqlite-mcp -->`).

## 5. Smoke test (disposable database in Temp)

> ⚠️ Always with a TEST `.db` in Temp — never open the operator's real database.

**a) MCP handshake** (validates the binary without a restarted OpenCode) — echo to the exe's stdin:

```
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"smoke","version":"1.0"}}}
```

The expected response contains: `"serverInfo":{"name":"sqlite-mcp-server","version":"0.0.3"}`.

**b) Database cycle** — after restarting OpenCode (the `sqlite_*` tools in the catalog):

1. **Create the test `.db` BEFORE opening it** — `open_database` fails with
   `database file not found` if the file does not exist:

   ```powershell
   New-Item -ItemType File -Force -Path "$env:TEMP\mcp-sqlite-smoke.db"
   ```

2. `open_database(path: "<TEMP>\mcp-sqlite-smoke.db")` — opens the session's database
3. `execute` with DDL + DML (bind params `?`):

   ```sql
   CREATE TABLE smoke_test (id INTEGER PRIMARY KEY, name TEXT)
   ```

   ```sql
   INSERT INTO smoke_test (name) VALUES (?)
   ```

4. `query` for reading: `SELECT * FROM smoke_test`
5. `get_schema` — validates that the schema is visible
6. **Cleanup:** the test `.db` stays locked by the server's handle until the session
   ends — schedule the removal for a future session (`Remove-Item` after closing).
   **NEVER force-kill a process** to unlock it.

## 6. Report final state

Wizard closing checklist:

- [ ] Binary installed in `%LOCALAPPDATA%\Programs\mcp-sqlite\` — SHA256 checked
- [ ] `mcp.sqlite` block in opencode.jsonc (global) — other servers intact
- [ ] MCP handshake OK (`serverInfo: sqlite-mcp-server`)
- [ ] Smoke test OK (open_database → execute → query → get_schema)
- [ ] Test `.db` scheduled for removal in a future session (active handle)
- [ ] **OpenCode restart pending?** — the config is not hot-reloaded

## Available tools

| Tool | Use | Example |
|------------|-----|---------|
| `open_database` | Opens a `.db` for the session (the file must exist) | `{ path: "C:\\...\\database.db" }` |
| `get_schema` | Schema: tables, columns, indexes, FKs | `{ mask: "USER_%" }` |
| `query` | SELECT/WITH/EXPLAIN — **read-only** | `SELECT * FROM users LIMIT 10` |
| `execute` | INSERT/UPDATE/DELETE/DDL — writes | `CREATE TABLE`, `INSERT INTO ... VALUES (?)` |

All tools accept **bind params** `?` (`params` array) — always use it when the
query takes user input.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| `database file not found` on `open_database` | The `.db` file does not exist | Create it with `New-Item` BEFORE opening (the tool does not create files) |
| `sqlite_*` tools do not appear | Server `enabled: false`, invalid config or no restart | Check the `sqlite` block and restart OpenCode |
| `ConvertFrom-Json` fails on the `.jsonc` | PS 5.1 does not parse JSONC (comments) | Validate via OpenCode's tool catalog or a parser that supports comments |
| `mcp-sqlite --help` exits with code 1 | Usage goes to stderr — normal behavior | NOT a failure; validate via the MCP handshake (Step 5a) |
| `SHA256 mismatch` | Corrupted download or wrong asset | Download again; check the architecture (amd64 vs arm64) |
| The test `.db` won't delete | Handle open by the server | Remove it in a future session — never force-kill |
| `MCP server not responding` | Short timeout or wrong path in `command` | Check the exe's real path and keep `"timeout": 10000` |

## Error mode

- **Network failure on download or hash mismatch: ABORT with manual instructions** — never install a binary without a checked hash; suggest downloading the release manually in the browser + checking the SHA256, and resume the wizard.
- **Corrupted opencode.jsonc (invalid JSON): abort and report** — never rewrite the config on your own; ask the operator to fix it.
- **`sqlite` block already existing:** idempotent — just confirm/adjust `enabled` or the path; never duplicate the entry.
- Smoke test failure: follow the Troubleshooting table; if it persists, report the exact error (handshake response or tool message).

## Edge cases

- **Binary already installed at another version:** suggest an optional upgrade to v0.0.3; never overwrite without the operator's explicit confirmation.
- **Windows ARM64:** use the `mcp-sqlite_0.0.3_windows_arm64.zip` asset (same release, check the matching hash in `checksums.txt`).
- **Project scope:** same block in the project `.opencode/opencode.json` — keep the default choices (global, no fixed database) unless the operator asks otherwise.
- **Multiple databases:** a single server serves N `.db` files — switch with `open_database` per session; do not create a second MCP entry.
- **`.db` locked by an active handle:** remove it in a future session — never `Stop-Process`.

## Suggested commit format

`feat(skills): add gm-mcp-sqlite-setup (IMP-105 MCP setup parity)`
