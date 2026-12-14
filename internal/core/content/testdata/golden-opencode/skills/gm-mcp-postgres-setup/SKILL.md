---
name: gm-mcp-postgres-setup
description: >-
   Complete guide to configure the PostgreSQL MCP (@microsoft/postgres-mcp) in OpenCode projects, always in the project scope (.opencode/opencode.json). Use when the user asks for "configurar MCP postgres", "setup postgres mcp", "adicionar MCP de banco", "conectar postgres ao opencode", "criar profile de conexão postgres".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-postgres-setup

Step-by-step guide to integrate a PostgreSQL database into OpenCode via MCP.

## Reads (upstream)

- `~/.postgres-mcp/connections.yaml` — existing connection profiles
- Project `.opencode/opencode.json` — project local config
- Project `AGENTS.md` — existing instructions for the agent

## Generates (downstream)

- `mcp` entry in the project `opencode.json`
- Profile in `~/.postgres-mcp/connections.yaml`
- `<!-- postgres-mcp -->` section in the project `AGENTS.md`

## Never edits

- Application code
- Passwords in plain text — always via keyring (`set-password`)
- Existing `mcp` entries — adds, never overwrites
- Global config (`~/.config/opencode/opencode.jsonc`) — database MCP is always per project (see Step 4)

## 1. Prerequisites

- **PostgreSQL** accessible (local or remote)
- **Node.js** installed (for `npx`)
- **Docker** (optional) — if the database runs in a container with port mapping

## 2. Create the connection profile

Create or edit the `~/.postgres-mcp/connections.yaml` file:

```yaml
connections:
- name: my-project-local
  host: localhost
  port: 5432
  database: my_database
  user: postgres
  is_azure: false
  access_mode: ro
```

### Fields

| Field | Required | Description |
|-------|-------------|-----------|
| `name` | yes | Unique identifier of the profile (used later to connect) |
| `host` | yes | Server hostname or IP |
| `port` | yes | PostgreSQL port (default: 5432) |
| `database` | yes | Database name |
| `user` | yes | Database user |
| `is_azure` | no | `true` if it is Azure Database for PostgreSQL; `false` otherwise |
| `access_mode` | no | `ro` (read-only) or `rw` (read-write). Default: `rw` |

### Access mode

- **`ro` (read-only)** — blocks the write tools (`postgres_mcp_modify`). Ideal for queries and diagnostics.
- **`rw` (read-write)** — allows DDL/DML. Use with caution; writes still require user confirmation.

## 3. Security — set the password

> ⚠️ **NEVER** include the password in `connections.yaml`. The file holds only connection metadata.

The password is stored in the **operating system keyring**:

```bash
npx @microsoft/postgres-mcp connection set-password <profile-name>
```

Example:

```bash
npx @microsoft/postgres-mcp connection set-password my-project-local
```

The system will open a prompt to type the password. It is saved in:

- **Windows**: Windows Credential Manager
- **macOS**: Keychain
- **Linux**: Secret Service (GNOME Keyring, KDE Wallet)

### Environments without a keyring (Docker, CI)

Use the `POSTGRES_MCP_CONNECTION_STRING` environment variable:

```bash
export POSTGRES_MCP_CONNECTION_STRING="postgresql://user:password@host:5432/database?sslmode=require"
```

## 4. Configure MCP in the project

> **Always in the project scope.** Do not configure database MCP globally
> (`~/.config/opencode/opencode.jsonc`): a global MCP stays active in every
> OpenCode session — including projects that do not use a database — consuming
> context tokens unnecessarily. One MCP per project keeps the tools
> available only where they make sense.

Add the `mcp` block to the project `.opencode/opencode.json`:

```json
{
  "mcp": {
    "postgres": {
      "type": "local",
      "command": ["npx", "-y", "@microsoft/postgres-mcp", "run"],
      "enabled": true
    }
  }
}
```

- The server name (`postgres`) composes the tool identifier in the client; use distinct names if there are multiple postgres MCP servers.
- `npx -y` installs and runs the package automatically.
- `enabled: true` activates the MCP at session start — requires an **OpenCode restart** to take effect (config is not hot-reloaded).
- The per-project scope does not limit **which database** to connect to — that is the job of the profile (Step 2) or of `POSTGRES_MCP_CONNECTION_STRING`. A single MCP server serves N databases via profiles.

## 5. Instructions for the agent (AGENTS.md)

Add a section to the project `AGENTS.md`:

```markdown
<!-- postgres-mcp -->
PostgreSQL via MCP (@microsoft/postgres-mcp):
- Connection profile: `my-project-local`
- Database: `my_database` on `localhost:5432`
- User: `postgres` | Mode: read-only
- Key tables: users, orders, products
- Use postgres_mcp_query for SELECT, EXPLAIN and other read-only queries.
- Use postgres_mcp_db_context to fetch schema (tables, indexes, functions).
- Use postgres_mcp_modify for DDL/DML (CREATE, ALTER, INSERT, UPDATE, DELETE) — requires user confirmation.
<!-- postgres-mcp -->
```

### Available tools

| Tool | Use | Example |
|------------|-----|---------|
| `postgres_mcp_query` | SELECT, EXPLAIN queries | `SELECT * FROM users LIMIT 10` |
| `postgres_mcp_db_context` | Schema: tables, indexes, functions | `objectType: 'all'` |
| `postgres_mcp_modify` | DDL/DML (writes) | `CREATE TABLE`, `INSERT INTO` — **requires confirmation** |

### List available profiles

```
postgres_mcp_list_connection_profiles
```

### Connect to a profile

```
postgres_mcp_connect(profileId: '<profile-id>')
```

## Validated reference example (legacy project)

Production configuration, used as a template:

- **Profile:** `legacy-db-local` → `legacy_db` on `localhost:5434` (Docker with port mapping), user `admin`, `access_mode: ro`
- **MCP server:** `npx -y @microsoft/postgres-mcp run`
- **Tools in use:** `postgres_mcp_query` (SELECT/EXPLAIN), `postgres_mcp_db_context` (schema: tables, indexes, functions), `postgres_mcp_modify` (DDL/DML — always with user confirmation)
- **Agent instruction:** `<!-- rpg-postgres -->` block in the project AGENTS.md, listing profile, database, host:port, mode and key tables (Nodes, Campaigns, knowledge_chunks, ingestion_jobs)

Validated lessons:
- Default `access_mode: ro` — only use `rw` when the project requires day-to-day DDL/DML.
- Never a password in YAML; always keyring (`set-password`) or connection string in an environment variable.
- Documenting the key tables in AGENTS.md speeds up correct use by the agent.

## 6. Validation

After configuring, validate with these steps:

1. **List profiles** — confirms the YAML was read:
   ```
   postgres_mcp_list_connection_profiles
   ```

2. **Connect** — obtains a `connectionId`:
   ```
   postgres_mcp_connect(profileId: '<returned-id>')
   ```

3. **Query the schema** — verifies the database responds:
   ```
   postgres_mcp_db_context(connectionId: '<connection-id>', objectType: 'tables')
   ```

4. **Simple query** — validates permissions:
   ```
   postgres_mcp_query(connectionId: '<connection-id>', query: 'SELECT 1 AS test')
   ```

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| `Password not found` | Password not configured | Run `npx @microsoft/postgres-mcp connection set-password <profile>` |
| `Connection refused` | Wrong port or database offline | Check `host`/`port` in the YAML and whether PostgreSQL is running |
| `FATAL: password authentication failed` | Wrong password | Reconfigure the password with `set-password` |
| `Read-only violation` | `ro` access mode blocks writes | Change `access_mode` to `rw` in the YAML |
| `Port already in use` | Port mapped by another process | Use another port in the YAML or stop the conflict |
| `npx: command not found` | Node.js not installed | Install Node.js (>= 18) |

## Error mode

- Connection failure: follow the Troubleshooting table; if it persists, report the exact error to the user — never attempt a workaround with a plain-text password.
- Existing `mcp` entry in the project with the same name: never overwrite — propose another server name.

## Edge cases

- **Multiple databases:** create one profile per database in `connections.yaml`; all of them appear in `postgres_mcp_list_connection_profiles` on the same MCP server.
- **Azure PostgreSQL:** `is_azure: true` in the profile.
- **CI/Docker without a keyring:** use `POSTGRES_MCP_CONNECTION_STRING` (Step 3).
- **User asks for a global MCP:** explain the trade-off (a MCP active in every session consumes tokens even when unused) and configure per project; only accept global if the user explicitly insists after the warning.
